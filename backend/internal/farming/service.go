package farming

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func NewService(db *pgxpool.Pool, rdb *redis.Client) *Service {
	return &Service{db: db, rdb: rdb}
}

func (s *Service) ListZones(ctx context.Context) ([]Zone, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id,slug,name,story_arc,tier,unlock_level,COALESCE(unlock_rank,''),base_speed,drop_pool_min_rarity
		 FROM farm_zones WHERE is_active=TRUE ORDER BY tier`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var zones []Zone
	for rows.Next() {
		var z Zone
		rows.Scan(&z.ID,&z.Slug,&z.Name,&z.StoryArc,&z.Tier,&z.UnlockLevel,&z.UnlockRank,&z.BaseSpeed,&z.DropPoolMinRarity)
		subRows, sErr := s.db.Query(ctx, `
			SELECT id, zone_id, slug, name, npc_name, COALESCE(archetype_focus,''), rotation_week
			FROM farm_subzones WHERE zone_id = $1 ORDER BY rotation_week ASC`, z.ID)
		if sErr == nil {
			for subRows.Next() {
				var sz SubZone
				if subRows.Scan(&sz.ID, &sz.ZoneID, &sz.Slug, &sz.Name, &sz.NPCName, &sz.ArchetypeFocus, &sz.RotationWeek) == nil {
					z.SubZones = append(z.SubZones, sz)
				}
			}
			subRows.Close()
		}
		zones = append(zones, z)
	}
	return zones, nil
}

func (s *Service) StartFarm(ctx context.Context, accountID string, zoneID, subZoneID int) (*FarmSession, error) {
	_, err := s.db.Exec(ctx,
		`UPDATE player_farm_sessions SET is_active=FALSE WHERE account_id=$1 AND is_active=TRUE`,
		accountID)
	if err != nil {
		return nil, fmt.Errorf("deactivate: %w", err)
	}
	var sess FarmSession
	err = s.db.QueryRow(ctx, `
		INSERT INTO player_farm_sessions (account_id,zone_id,subzone_id,speed_multiplier,is_active)
		VALUES ($1,$2,$3,1.0,TRUE)
		RETURNING id,account_id,zone_id,subzone_id,started_at,last_collected,offline_cap_hours,speed_multiplier,is_active`,
		accountID, zoneID, subZoneID,
	).Scan(&sess.ID,&sess.AccountID,&sess.ZoneID,&sess.SubZoneID,
		&sess.StartedAt,&sess.LastCollected,&sess.OfflineCapHours,&sess.SpeedMultiplier,&sess.IsActive)
	return &sess, err
}

func (s *Service) CollectFarm(ctx context.Context, accountID string) (*FarmReward, error) {
	var sess FarmSession
	var zoneBaseSpeed float64
	err := s.db.QueryRow(ctx, `
		SELECT pfs.id,pfs.account_id,pfs.zone_id,pfs.last_collected,pfs.offline_cap_hours,
		       pfs.speed_multiplier,fz.base_speed
		FROM player_farm_sessions pfs
		JOIN farm_zones fz ON fz.id=pfs.zone_id
		WHERE pfs.account_id=$1 AND pfs.is_active=TRUE`, accountID,
	).Scan(&sess.ID,&sess.AccountID,&sess.ZoneID,&sess.LastCollected,
		&sess.OfflineCapHours,&sess.SpeedMultiplier,&zoneBaseSpeed)
	if err != nil {
		return nil, fmt.Errorf("no active session: %w", err)
	}

	hours := time.Since(sess.LastCollected).Hours()
	if hours > float64(sess.OfflineCapHours) {
		hours = float64(sess.OfflineCapHours)
	}

	reward := s.calcRewards(hours, zoneBaseSpeed*sess.SpeedMultiplier)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE account_wallets SET
			duel_points=duel_points+$1,card_dust=card_dust+$2,
			card_fragments=card_fragments+$3,shadow_essence=shadow_essence+$4,updated_at=NOW()
		WHERE account_id=$5`,
		reward.DuelPoints, reward.CardDust, reward.CardFragments, reward.ShadowEssence, accountID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE player_farm_sessions SET last_collected=NOW() WHERE id=$1`, sess.ID)
	if err != nil {
		return nil, err
	}

	// Replace placeholder drop IDs with real Season 1 Edition cards matching this zone tier
	if dropCount := len(reward.CardsDropped); dropCount > 0 {
		rows, err := tx.Query(ctx, `
			SELECT DISTINCT c.id
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
			ORDER BY RANDOM() LIMIT $2`, sess.ZoneID, dropCount)
		if err != nil {
			rows, err = tx.Query(ctx, `SELECT id FROM cards ORDER BY RANDOM() LIMIT $1`, dropCount)
		}
		if err == nil {
			var realIDs []int64
			for rows.Next() {
				var cid int64
				if rows.Scan(&cid) == nil {
					realIDs = append(realIDs, cid)
				}
			}
			rows.Close()
			reward.CardsDropped = realIDs
			for _, cid := range realIDs {
				tag, err := tx.Exec(ctx, `
					UPDATE player_cards SET quantity = quantity + 1
					WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, cid)
				if err == nil && tag.RowsAffected() == 0 {
					_, _ = tx.Exec(ctx, `
						INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
						VALUES ($1, $2, 1, TRUE)`, accountID, cid)
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	reward.HoursElapsed = math.Round(hours*100) / 100
	return reward, nil
}

func (s *Service) calcRewards(hours, speed float64) *FarmReward {
	r := &FarmReward{
		DuelPoints:    int64(hours * speed * 500),
		CardDust:      int64(hours * speed * 10),
		CardFragments: int64(hours * speed * 5),
		ShadowEssence: int64(hours * speed * 1),
	}
	drops := hours * speed * 0.5
	for drops >= 1.0 {
		r.CardsDropped = append(r.CardsDropped, rand.Int63n(1_000_000))
		drops--
	}
	if drops > 0 && rand.Float64() < drops {
		r.CardsDropped = append(r.CardsDropped, rand.Int63n(1_000_000))
	}
	return r
}

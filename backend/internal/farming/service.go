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
	// Verify zone exists, is active, and player meets unlock_level
	var unlockLvl int
	var isActive bool
	if err := s.db.QueryRow(ctx, `SELECT unlock_level, is_active FROM farm_zones WHERE id = $1`, zoneID).Scan(&unlockLvl, &isActive); err != nil || !isActive {
		return nil, fmt.Errorf("farm zone %d is unavailable", zoneID)
	}
	var playerLvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, accountID).Scan(&playerLvl); err != nil {
		playerLvl = 1
	}
	if playerLvl < unlockLvl {
		return nil, fmt.Errorf("duelist level %d required to unlock this zone (current: %d)", unlockLvl, playerLvl)
	}

	var subArg interface{}
	if subZoneID > 0 {
		var validSub int
		if err := s.db.QueryRow(ctx, `SELECT id FROM farm_subzones WHERE id = $1 AND zone_id = $2`, subZoneID, zoneID).Scan(&validSub); err == nil {
			subArg = validSub
		}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE player_farm_sessions SET is_active=FALSE WHERE account_id=$1 AND is_active=TRUE`,
		accountID); err != nil {
		return nil, fmt.Errorf("deactivate: %w", err)
	}
	// Apply player's VIP tier speed multiplier & offline cap when starting a farm session
	vipMult := 1.0
	vipCap := 12
	var vipLvl int
	if err := tx.QueryRow(ctx, `SELECT vip_level FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl); err == nil && vipLvl > 0 {
		mults := []float64{1.0, 1.25, 1.5, 2.0, 2.5, 3.0}
		caps := []int{12, 18, 24, 36, 48, 72}
		if vipLvl > 5 {
			vipLvl = 5
		}
		vipMult = mults[vipLvl]
		vipCap = caps[vipLvl]
	}

	var sess FarmSession
	err = tx.QueryRow(ctx, `
		INSERT INTO player_farm_sessions (account_id,zone_id,subzone_id,offline_cap_hours,speed_multiplier,is_active)
		VALUES ($1,$2,$3,$4,$5,TRUE)
		RETURNING id,account_id,zone_id,subzone_id,started_at,last_collected,offline_cap_hours,speed_multiplier,is_active`,
		accountID, zoneID, subArg, vipCap, vipMult,
	).Scan(&sess.ID, &sess.AccountID, &sess.ZoneID, &sess.SubZoneID,
		&sess.StartedAt, &sess.LastCollected, &sess.OfflineCapHours, &sess.SpeedMultiplier, &sess.IsActive)
	if err != nil {
		return nil, err
	}
	return &sess, tx.Commit(ctx)
}

func (s *Service) CollectFarm(ctx context.Context, accountID string) (*FarmReward, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var sess FarmSession
	var zoneBaseSpeed float64
	var zoneTier int
	var boostExpiresAt *time.Time
	var archetypeFocus string
	var rotWeek int
	err = tx.QueryRow(ctx, `
		SELECT pfs.id,pfs.account_id,pfs.zone_id,pfs.last_collected,pfs.offline_cap_hours,
		       pfs.speed_multiplier,pfs.boost_expires_at,fz.base_speed,fz.tier,
		       COALESCE(fs.archetype_focus, ''), COALESCE(fs.rotation_week, -1)
		FROM player_farm_sessions pfs
		JOIN farm_zones fz ON fz.id=pfs.zone_id
		LEFT JOIN farm_subzones fs ON fs.id=pfs.subzone_id
		WHERE pfs.account_id=$1 AND pfs.is_active=TRUE
		FOR UPDATE OF pfs`, accountID,
	).Scan(&sess.ID, &sess.AccountID, &sess.ZoneID, &sess.LastCollected,
		&sess.OfflineCapHours, &sess.SpeedMultiplier, &boostExpiresAt, &zoneBaseSpeed, &zoneTier,
		&archetypeFocus, &rotWeek)
	if err != nil {
		return nil, fmt.Errorf("no active session: %w", err)
	}

	hours := time.Since(sess.LastCollected).Hours()
	if hours > float64(sess.OfflineCapHours) {
		hours = float64(sess.OfflineCapHours)
	}

	// Respect boost_expires_at so expired speed boosts don't stay permanent
	effectiveMult := sess.SpeedMultiplier
	if boostExpiresAt != nil && time.Now().After(*boostExpiresAt) {
		effectiveMult = 1.0
		_, _ = tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 1.0, boost_expires_at = NULL WHERE id = $1`, sess.ID)
	}

	// Weekly Spotlight Sub-Zone bonus (+50% DP & 2x card drops)
	_, isoWeek := time.Now().UTC().ISOWeek()
	isSpotlight := rotWeek >= 0 && rotWeek == (isoWeek%3)

	reward := s.calcRewards(hours, zoneBaseSpeed*effectiveMult)
	// Apply VIP DP bonus (+10% .. +75%)
	var vipLvl int
	if err := tx.QueryRow(ctx, `SELECT vip_level FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl); err == nil && vipLvl > 0 {
		dpBonuses := []float64{1.0, 1.10, 1.20, 1.35, 1.50, 1.75}
		if vipLvl > 5 {
			vipLvl = 5
		}
		reward.DuelPoints = int64(float64(reward.DuelPoints) * dpBonuses[vipLvl])
	}
	if isSpotlight {
		reward.DuelPoints = int64(float64(reward.DuelPoints) * 1.5)
		if len(reward.CardsDropped) > 0 {
			reward.CardsDropped = append(reward.CardsDropped, reward.CardsDropped...)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE account_wallets SET
			duel_points=duel_points+$1,card_dust=card_dust+$2,
			shadow_essence=shadow_essence+$3,updated_at=NOW()
		WHERE account_id=$4`,
		reward.DuelPoints, reward.CardDust, reward.ShadowEssence, accountID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE player_farm_sessions SET last_collected=NOW() WHERE id=$1`, sess.ID)
	if err != nil {
		return nil, err
	}

	// Replace placeholder drop IDs with Archetype-Targeted Season 1 Edition cards!
	if dropCount := len(reward.CardsDropped); dropCount > 0 {
		var realIDs []int64
		if archetypeFocus != "" {
			rowsA, errA := tx.Query(ctx, `
				SELECT DISTINCT c.id
				FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
				  AND (c.archetype ILIKE $2 OR c.race ILIKE $2 OR c.name ILIKE $2)
				ORDER BY RANDOM() LIMIT $3`, zoneTier, "%"+archetypeFocus+"%", dropCount)
			if errA == nil {
				for rowsA.Next() {
					var cid int64
					if rowsA.Scan(&cid) == nil {
						realIDs = append(realIDs, cid)
					}
				}
				rowsA.Close()
			}
		}
		if len(realIDs) < dropCount {
			need := dropCount - len(realIDs)
			rows, err := tx.Query(ctx, `
				SELECT DISTINCT c.id
				FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
				ORDER BY RANDOM() LIMIT $2`, zoneTier, need)
			if err == nil {
				for rows.Next() {
					var cid int64
					if rows.Scan(&cid) == nil {
						realIDs = append(realIDs, cid)
					}
				}
				rows.Close()
			}
		}
		if len(realIDs) == 0 {
			rows2, err2 := tx.Query(ctx, `SELECT id FROM cards WHERE is_in_pool = TRUE ORDER BY RANDOM() LIMIT $1`, dropCount)
			if err2 == nil {
				for rows2.Next() {
					var cid int64
					if rows2.Scan(&cid) == nil {
						realIDs = append(realIDs, cid)
					}
				}
				rows2.Close()
			}
		}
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

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	reward.HoursElapsed = math.Round(hours*100) / 100
	return reward, nil
}

func (s *Service) calcRewards(hours, speed float64) *FarmReward {
	// Millennium Shards consolidated into Card Dust (10 base + 5 merged = 15 Dust/hr)
	r := &FarmReward{
		DuelPoints:    int64(hours * speed * 500),
		CardDust:      int64(hours * speed * 15),
		CardFragments: 0,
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

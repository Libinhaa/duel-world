package farming

import (
	"context"
	"strings"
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

func currentSpotlightWeek() int {
	_, isoWeek := time.Now().UTC().ISOWeek()
	return isoWeek % 3
}

func rankTierOrder(tier string) int {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case "bronze":
		return 1
	case "silver":
		return 2
	case "gold":
		return 3
	case "platinum":
		return 4
	case "diamond":
		return 5
	case "king of games":
		return 6
	default:
		return 0
	}
}

func (s *Service) ListZones(ctx context.Context, accountID string) ([]Zone, int, string, error) {
	playerLvl := 1
	playerRank := "Rookie"
	if s.db != nil && accountID != "" {
		_ = s.db.QueryRow(ctx, `SELECT duelist_level, COALESCE(rank_tier, 'Rookie') FROM account_progression WHERE account_id = $1`, accountID).Scan(&playerLvl, &playerRank)
		if playerLvl < 1 {
			playerLvl = 1
		}
	}

	spotWeek := currentSpotlightWeek()
	rows, err := s.db.Query(ctx,
		`SELECT id,slug,name,story_arc,tier,unlock_level,COALESCE(unlock_rank,''),base_speed,drop_pool_min_rarity
		 FROM farm_zones WHERE is_active=TRUE ORDER BY tier ASC, unlock_level ASC`)
	if err != nil {
		return nil, playerLvl, playerRank, err
	}
	defer rows.Close()
	var zones []Zone
	for rows.Next() {
		var z Zone
		if err := rows.Scan(&z.ID, &z.Slug, &z.Name, &z.StoryArc, &z.Tier, &z.UnlockLevel, &z.UnlockRank, &z.BaseSpeed, &z.DropPoolMinRarity); err != nil {
			continue
		}
		z.Unlocked = playerLvl >= z.UnlockLevel && (z.UnlockRank == "" || rankTierOrder(playerRank) >= rankTierOrder(z.UnlockRank))
		zones = append(zones, z)
	}
	rows.Close()

	if len(zones) > 0 {
		idxByZoneID := make(map[int]int, len(zones))
		for i := range zones {
			idxByZoneID[zones[i].ID] = i
		}
		subRows, sErr := s.db.Query(ctx, `
			SELECT id, zone_id, slug, name, npc_name, COALESCE(archetype_focus,''), rotation_week
			FROM farm_subzones
			ORDER BY zone_id ASC, rotation_week ASC, id ASC`)
		if sErr == nil {
			for subRows.Next() {
				var sz SubZone
				if subRows.Scan(&sz.ID, &sz.ZoneID, &sz.Slug, &sz.Name, &sz.NPCName, &sz.ArchetypeFocus, &sz.RotationWeek) == nil {
					if idx, ok := idxByZoneID[sz.ZoneID]; ok {
						sz.IsSpotlight = sz.RotationWeek == spotWeek
						zones[idx].SubZones = append(zones[idx].SubZones, sz)
					}
				}
			}
			subRows.Close()
		}
	}
	return zones, playerLvl, playerRank, nil
}

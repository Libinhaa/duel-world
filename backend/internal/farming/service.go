package farming

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	minCollectSeconds = 1800 // Players can collect offline farm rewards every 30 minutes
	baseDPPerHour     = 180.0 // Rebalanced so free packs feel earned rather than instant
	baseDustPerHour   = 15.0 // Consolidated Card Dust (10 base + 5 former shards)
	baseEssPerHour    = 1.0
	baseXPPerHour     = 30.0
	baseCardsPerHour  = 0.5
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

func vipProfile(vipLvl int) (speedMult float64, capHrs int, dpBonusMult float64, dpBonusPct int) {
	// Unified Temporary VIP: Free (0) vs Active VIP (>= 1)
	if vipLvl >= 1 {
		return 2.0, 36, 1.30, 30
	}
	return 1.0, 12, 1.0, 0
}

func minCollectForVIP(vipLvl int) int64 {
	if vipLvl >= 1 {
		return 900 // 15 minutes for Active VIP
	}
	return minCollectSeconds // 30 minutes for Free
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

// computePreviewAndRates computes deterministic pending rewards and hourly rates using
// the exact same multipliers as CollectFarm so UI preview and actual payout always match.
func computePreviewAndRates(hours, zoneBaseSpeed, sessionMult float64, vipLvl int, isSpotlight bool) (FarmPendingPreview, FarmRates) {
	_, _, vipDPBonus, _ := vipProfile(vipLvl)
	effSpeed := zoneBaseSpeed * sessionMult
	if effSpeed <= 0 {
		effSpeed = 1.0
	}
	spotDPMult := 1.0
	spotCardMult := 1.0
	if isSpotlight {
		spotDPMult = 1.5
		spotCardMult = 2.0
	}

	dpPerHr := baseDPPerHour * effSpeed * vipDPBonus * spotDPMult
	dustPerHr := baseDustPerHour * effSpeed
	essPerHr := baseEssPerHour * effSpeed
	xpPerHr := baseXPPerHour * effSpeed
	cardsPerHr := baseCardsPerHour * effSpeed * spotCardMult

	rawCards := hours * cardsPerHr
	guaranteed := int(math.Floor(rawCards))
	nextPct := int(math.Round((rawCards - float64(guaranteed)) * 100))
	if nextPct < 0 {
		nextPct = 0
	}
	if nextPct > 99 {
		nextPct = 99
	}

	prev := FarmPendingPreview{
		DuelPoints:      int64(math.Floor(hours * dpPerHr)),
		CardDust:        int64(math.Floor(hours * dustPerHr)),
		ShadowEssence:   int64(math.Floor(hours * essPerHr)),
		DuelistXP:       int64(math.Floor(hours * xpPerHr)),
		GuaranteedCards: guaranteed,
		NextCardPct:     nextPct,
	}
	rates := FarmRates{
		DPPerHour:      int64(math.Round(dpPerHr)),
		DustPerHour:    int64(math.Round(dustPerHr)),
		EssencePerHour: math.Round(essPerHr*100) / 100,
		XPPerHour:      int64(math.Round(xpPerHr)),
		CardsPerHour:   math.Round(cardsPerHr*100) / 100,
	}
	return prev, rates
}

func (s *Service) GetFarmStatus(ctx context.Context, accountID string) (*FarmStatus, error) {
	var sess FarmSession
	var rotWeek int
	err := s.db.QueryRow(ctx, `
		SELECT pfs.id, pfs.account_id, pfs.zone_id, pfs.subzone_id,
		       fz.name, fz.story_arc, fz.tier, fz.base_speed,
		       COALESCE(fs.name, ''), COALESCE(fs.npc_name, ''), COALESCE(fs.archetype_focus, ''), COALESCE(fs.rotation_week, -1),
		       pfs.started_at, pfs.last_collected, pfs.offline_cap_hours, pfs.speed_multiplier, pfs.boost_expires_at, pfs.is_active
		FROM player_farm_sessions pfs
		JOIN farm_zones fz ON fz.id = pfs.zone_id
		LEFT JOIN farm_subzones fs ON fs.id = pfs.subzone_id
		WHERE pfs.account_id = $1 AND pfs.is_active = TRUE
		ORDER BY pfs.started_at DESC
		LIMIT 1`, accountID,
	).Scan(
		&sess.ID, &sess.AccountID, &sess.ZoneID, &sess.SubZoneID,
		&sess.ZoneName, &sess.StoryArc, &sess.ZoneTier, &sess.ZoneBaseSpeed,
		&sess.SubZoneName, &sess.NPCName, &sess.ArchetypeFocus, &rotWeek,
		&sess.StartedAt, &sess.LastCollected, &sess.OfflineCapHours, &sess.SpeedMultiplier, &sess.BoostExpiresAt, &sess.IsActive,
	)
	if err != nil {
		if err != pgx.ErrNoRows {
			return nil, err
		}
		return &FarmStatus{
			Active:            false,
			MinCollectSeconds: minCollectSeconds,
		}, nil
	}

	var vipLvl, vipPts int
	var vipExp *time.Time
	_ = s.db.QueryRow(ctx, `SELECT vip_level, vip_points, vip_expires_at FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl, &vipPts, &vipExp)
	// Enforce time-based VIP expiry (legacy accounts without expiry keep points-based tier)
	if vipExp != nil && time.Now().After(*vipExp) {
		vipLvl = 0
	} else if vipExp == nil && vipPts < 100 {
		vipLvl = 0
	}
	vipSpeed, vipCap, _, dpPct := vipProfile(vipLvl)

	// Respect expired boost while honoring live VIP speed & cap upgrades
	effMult := sess.SpeedMultiplier
	if sess.BoostExpiresAt != nil && time.Now().After(*sess.BoostExpiresAt) {
		effMult = vipSpeed
	} else if vipSpeed > effMult {
		effMult = vipSpeed
	}
	if vipCap > sess.OfflineCapHours {
		sess.OfflineCapHours = vipCap
	}

	sess.VIPLevel = vipLvl
	sess.VIPDPBonusPct = dpPct
	sess.IsSpotlight = rotWeek >= 0 && rotWeek == currentSpotlightWeek()
	sess.EffectiveSpeed = math.Round(sess.ZoneBaseSpeed*effMult*100) / 100

	capSec := int64(sess.OfflineCapHours) * 3600
	elapsedSec := int64(math.Floor(time.Since(sess.LastCollected).Seconds()))
	if elapsedSec < 0 {
		elapsedSec = 0
	}
	if elapsedSec > capSec {
		elapsedSec = capSec
	}
	fillPct := 0
	if capSec > 0 {
		fillPct = int(math.Min(100, math.Round((float64(elapsedSec)/float64(capSec))*100)))
	}
	minCol := minCollectForVIP(vipLvl)
	secToCollect := minCol - elapsedSec
	if secToCollect < 0 {
		secToCollect = 0
	}
	hours := float64(elapsedSec) / 3600.0
	prev, rates := computePreviewAndRates(hours, sess.ZoneBaseSpeed, effMult, vipLvl, sess.IsSpotlight)

	return &FarmStatus{
		Active:            true,
		Session:           &sess,
		ElapsedSeconds:    elapsedSec,
		CapSeconds:        capSec,
		FillPct:           fillPct,
		MinCollectSeconds: minCol,
		SecondsToCollect:  secToCollect,
		CanCollect:        elapsedSec >= minCol,
		Pending:           &prev,
		Rates:             &rates,
	}, nil
}

// StartFarm deploys the player to a Story-Arc Zone & Sub-Zone.
// If another session is already active with >= 60s elapsed, its pending rewards are auto-collected first
// so switching zones NEVER loses offline progress!
func (s *Service) StartFarm(ctx context.Context, accountID string, zoneID, subZoneID int) (*FarmSession, *FarmReward, error) {
	var unlockLvl int
	var unlockRank string
	var isActive bool
	if err := s.db.QueryRow(ctx, `SELECT unlock_level, COALESCE(unlock_rank, ''), is_active FROM farm_zones WHERE id = $1`, zoneID).Scan(&unlockLvl, &unlockRank, &isActive); err != nil || !isActive {
		return nil, nil, fmt.Errorf("farm zone %d is unavailable", zoneID)
	}
	var playerLvl int
	var playerRank string
	if err := s.db.QueryRow(ctx, `SELECT duelist_level, COALESCE(rank_tier, 'Rookie') FROM account_progression WHERE account_id = $1`, accountID).Scan(&playerLvl, &playerRank); err != nil {
		playerLvl = 1
		playerRank = "Rookie"
	}
	if playerLvl < unlockLvl {
		return nil, nil, fmt.Errorf("duelist level %d required to unlock this zone (current: %d)", unlockLvl, playerLvl)
	}
	if unlockRank != "" && rankTierOrder(playerRank) < rankTierOrder(unlockRank) {
		return nil, nil, fmt.Errorf("rank %s required to unlock this zone (current: %s)", unlockRank, playerRank)
	}

	var resolvedSubID int
	if subZoneID > 0 {
		_ = s.db.QueryRow(ctx, `SELECT id FROM farm_subzones WHERE id = $1 AND zone_id = $2`, subZoneID, zoneID).Scan(&resolvedSubID)
	}
	if resolvedSubID == 0 {
		// Default to the current spotlight sub-zone in this zone (or first sub-zone)
		_ = s.db.QueryRow(ctx, `
			SELECT id FROM farm_subzones WHERE zone_id = $1
			ORDER BY (rotation_week = $2) DESC, rotation_week ASC, id ASC LIMIT 1`,
			zoneID, currentSpotlightWeek(),
		).Scan(&resolvedSubID)
	}
	var subArg interface{}
	if resolvedSubID > 0 {
		subArg = resolvedSubID
	}

	// Check if already farming the exact same zone + subzone (avoid wiping progress on accidental re-click!)
	var curZone int
	var curSub *int
	var curLast time.Time
	errCur := s.db.QueryRow(ctx, `
		SELECT zone_id, subzone_id, last_collected FROM player_farm_sessions
		WHERE account_id = $1 AND is_active = TRUE
		ORDER BY started_at DESC LIMIT 1`, accountID,
	).Scan(&curZone, &curSub, &curLast)
	if errCur == nil {
		sameSub := (curSub == nil && resolvedSubID == 0) || (curSub != nil && *curSub == resolvedSubID)
		if curZone == zoneID && sameSub {
			st, _ := s.GetFarmStatus(ctx, accountID)
			if st != nil && st.Session != nil {
				return st.Session, nil, nil
			}
		}
	}

	// Auto-collect existing active session before switching so players never lose accrued AFK rewards!
	var autoCollected *FarmReward
	if errCur == nil && time.Since(curLast).Seconds() >= minCollectSeconds {
		if r, err := s.CollectFarm(ctx, accountID); err == nil {
			autoCollected = r
		}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, autoCollected, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE player_farm_sessions SET is_active=FALSE WHERE account_id=$1 AND is_active=TRUE`,
		accountID); err != nil {
		return nil, autoCollected, fmt.Errorf("deactivate: %w", err)
	}

	var vipLvl int
	_ = tx.QueryRow(ctx, `SELECT vip_level FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl)
	vipMult, vipCap, _, _ := vipProfile(vipLvl)

	var sess FarmSession
	err = tx.QueryRow(ctx, `
		INSERT INTO player_farm_sessions (account_id,zone_id,subzone_id,offline_cap_hours,speed_multiplier,is_active)
		VALUES ($1,$2,$3,$4,$5,TRUE)
		RETURNING id,account_id,zone_id,subzone_id,started_at,last_collected,offline_cap_hours,speed_multiplier,is_active`,
		accountID, zoneID, subArg, vipCap, vipMult,
	).Scan(&sess.ID, &sess.AccountID, &sess.ZoneID, &sess.SubZoneID,
		&sess.StartedAt, &sess.LastCollected, &sess.OfflineCapHours, &sess.SpeedMultiplier, &sess.IsActive)
	if err != nil {
		return nil, autoCollected, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, autoCollected, err
	}
	if st, err := s.GetFarmStatus(ctx, accountID); err == nil && st.Session != nil {
		return st.Session, autoCollected, nil
	}
	return &sess, autoCollected, nil
}

// StopFarm recalls the active expedition, auto-collecting any accrued rewards (>= 60s) first.
func (s *Service) StopFarm(ctx context.Context, accountID string) (*FarmReward, error) {
	var autoCollected *FarmReward
	var curLast time.Time
	err := s.db.QueryRow(ctx, `
		SELECT last_collected FROM player_farm_sessions
		WHERE account_id = $1 AND is_active = TRUE
		ORDER BY started_at DESC LIMIT 1`, accountID,
	).Scan(&curLast)
	if err != nil {
		return nil, fmt.Errorf("no active farm session to stop")
	}
	if time.Since(curLast).Seconds() >= minCollectSeconds {
		if r, cErr := s.CollectFarm(ctx, accountID); cErr == nil {
			autoCollected = r
		}
	}
	if _, err := s.db.Exec(ctx, `UPDATE player_farm_sessions SET is_active = FALSE WHERE account_id = $1 AND is_active = TRUE`, accountID); err != nil {
		return autoCollected, err
	}
	return autoCollected, nil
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
	var zoneName, subZoneName, archetypeFocus string
	var boostExpiresAt *time.Time
	var rotWeek int
	err = tx.QueryRow(ctx, `
		SELECT pfs.id, pfs.account_id, pfs.zone_id, pfs.last_collected, pfs.offline_cap_hours,
		       pfs.speed_multiplier, pfs.boost_expires_at, fz.base_speed, fz.tier, fz.name,
		       COALESCE(fs.name, ''), COALESCE(fs.archetype_focus, ''), COALESCE(fs.rotation_week, -1)
		FROM player_farm_sessions pfs
		JOIN farm_zones fz ON fz.id = pfs.zone_id
		LEFT JOIN farm_subzones fs ON fs.id = pfs.subzone_id
		WHERE pfs.account_id = $1 AND pfs.is_active = TRUE
		ORDER BY pfs.started_at DESC
		LIMIT 1
		FOR UPDATE OF pfs`, accountID,
	).Scan(&sess.ID, &sess.AccountID, &sess.ZoneID, &sess.LastCollected,
		&sess.OfflineCapHours, &sess.SpeedMultiplier, &boostExpiresAt, &zoneBaseSpeed, &zoneTier, &zoneName,
		&subZoneName, &archetypeFocus, &rotWeek)
	if err != nil {
		return nil, fmt.Errorf("no active farm session — deploy to a Story-Arc Zone first")
	}

	var vipLvl int
	_ = tx.QueryRow(ctx, `SELECT vip_level FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl)
	vipSpeed, vipCap, _, _ := vipProfile(vipLvl)
	if vipCap > sess.OfflineCapHours {
		sess.OfflineCapHours = vipCap
		_, _ = tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = $1 WHERE id = $2`, vipCap, sess.ID)
	}

	elapsedSec := int64(math.Floor(time.Since(sess.LastCollected).Seconds()))
	minCol := minCollectForVIP(vipLvl)
	if elapsedSec < minCol {
		wait := minCol - elapsedSec
		if wait < 1 {
			wait = 1
		}
		return nil, fmt.Errorf("expedition just started — wait %ds before collecting", wait)
	}

	capSec := int64(sess.OfflineCapHours) * 3600
	if elapsedSec > capSec {
		elapsedSec = capSec
	}
	hours := float64(elapsedSec) / 3600.0

	// Respect boost_expires_at while preserving live VIP speed upgrades
	effectiveMult := sess.SpeedMultiplier
	if boostExpiresAt != nil && time.Now().After(*boostExpiresAt) {
		effectiveMult = vipSpeed
		_, _ = tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = $1, boost_expires_at = NULL WHERE id = $2`, vipSpeed, sess.ID)
	} else if vipSpeed > effectiveMult {
		effectiveMult = vipSpeed
		_, _ = tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = $1 WHERE id = $2`, vipSpeed, sess.ID)
	}

	isSpotlight := rotWeek >= 0 && rotWeek == currentSpotlightWeek()
	reward := s.calcRewardsWithMultipliers(hours, zoneBaseSpeed, effectiveMult, vipLvl, isSpotlight)
	reward.ElapsedSeconds = elapsedSec
	reward.HoursElapsed = math.Round(hours*100) / 100
	reward.IsSpotlight = isSpotlight
	reward.ZoneName = zoneName
	reward.SubZoneName = subZoneName

	// Ensure at least 1 DP when elapsed >= 60s so a valid collect never feels empty
	if reward.DuelPoints < 1 {
		reward.DuelPoints = 1
	}

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET
			duel_points = duel_points + $1,
			card_dust = card_dust + $2,
			shadow_essence = shadow_essence + $3,
			updated_at = NOW()
		WHERE account_id = $4`,
		reward.DuelPoints, reward.CardDust, reward.ShadowEssence, accountID); err != nil {
		return nil, err
	}

	// Award AFK Duelist XP & process level-ups cleanly
	if reward.DuelistXP > 0 {
		var curLvl int
		var curXP int64
		if err := tx.QueryRow(ctx, `SELECT duelist_level, duelist_xp FROM account_progression WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&curLvl, &curXP); err == nil {
			startLvl := curLvl
			curXP += reward.DuelistXP
			for {
				need := int64(curLvl) * 200
				if curLvl >= 100 {
					need = int64(curLvl) * 500
				}
				if need <= 0 || curXP < need {
					break
				}
				curXP -= need
				curLvl++
			}
			if _, err := tx.Exec(ctx, `UPDATE account_progression SET duelist_level = $1, duelist_xp = $2 WHERE account_id = $3`, curLvl, curXP, accountID); err != nil {
				return nil, err
			}
			if curLvl > startLvl {
				reward.LeveledUp = true
				reward.NewDuelistLevel = curLvl
			}
		}
	}

	if _, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET last_collected = NOW() WHERE id = $1`, sess.ID); err != nil {
		return nil, err
	}

	// Roll real rarity-weighted, archetype-targeted card drops & return rich metadata
	if dropCount := len(reward.CardsDropped); dropCount > 0 {
		dropped := s.rollDroppedCards(ctx, tx, zoneTier, archetypeFocus, dropCount)
		realIDs := make([]int64, 0, len(dropped))
		for _, dc := range dropped {
			realIDs = append(realIDs, dc.ID)
			tag, err := tx.Exec(ctx, `
				UPDATE player_cards SET quantity = quantity + 1
				WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, dc.ID)
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `
					INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
					VALUES ($1, $2, 1, 0, TRUE)`, accountID, dc.ID); err != nil {
					return nil, err
				}
			}
		}
		reward.CardsDropped = realIDs
		reward.DroppedCards = dropped
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return reward, nil
}

func (s *Service) rollDroppedCards(ctx context.Context, tx pgx.Tx, zoneTier int, archetypeFocus string, dropCount int) []FarmDroppedCard {
	if dropCount <= 0 {
		return nil
	}
	var out []FarmDroppedCard

	// Query rarity-weighted pool (Common/Rare weighted higher than Ultra/Secret to preserve player-driven scarcity)
	fetch := func(useArchetype bool, limit int) []FarmDroppedCard {
		var rows pgx.Rows
		var err error
		if useArchetype && archetypeFocus != "" {
			rows, err = tx.Query(ctx, `
				SELECT c.id, c.name, c.card_type, COALESCE(csm.set_rarity, 'Common'), COALESCE(c.image_url_small, '')
				FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
				  AND (c.archetype ILIKE $2 OR c.race ILIKE $2 OR c.name ILIKE $2)
				ORDER BY (
					CASE
						WHEN csm.set_rarity ILIKE '%Secret%' OR csm.set_rarity ILIKE '%Ultimate%' THEN RANDOM() * 0.12
						WHEN csm.set_rarity ILIKE '%Ultra%' THEN RANDOM() * 0.28
						WHEN csm.set_rarity ILIKE '%Super%' THEN RANDOM() * 0.55
						WHEN csm.set_rarity ILIKE '%Rare%' THEN RANDOM() * 0.85
						ELSE RANDOM()
					END
				) DESC
				LIMIT $3`, zoneTier, "%"+archetypeFocus+"%", limit)
		} else {
			rows, err = tx.Query(ctx, `
				SELECT c.id, c.name, c.card_type, COALESCE(csm.set_rarity, 'Common'), COALESCE(c.image_url_small, '')
				FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
				ORDER BY (
					CASE
						WHEN csm.set_rarity ILIKE '%Secret%' OR csm.set_rarity ILIKE '%Ultimate%' THEN RANDOM() * 0.12
						WHEN csm.set_rarity ILIKE '%Ultra%' THEN RANDOM() * 0.28
						WHEN csm.set_rarity ILIKE '%Super%' THEN RANDOM() * 0.55
						WHEN csm.set_rarity ILIKE '%Rare%' THEN RANDOM() * 0.85
						ELSE RANDOM()
					END
				) DESC
				LIMIT $2`, zoneTier, limit)
		}
		if err != nil {
			return nil
		}
		defer rows.Close()
		var list []FarmDroppedCard
		for rows.Next() {
			var dc FarmDroppedCard
			if rows.Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Rarity, &dc.ImageSmall) == nil {
				list = append(list, dc)
			}
		}
		return list
	}

	if archetypeFocus != "" {
		out = append(out, fetch(true, dropCount)...)
	}
	if len(out) < dropCount {
		out = append(out, fetch(false, dropCount-len(out))...)
	}
	if len(out) == 0 {
		rows, err := tx.Query(ctx, `SELECT id, name, card_type, 'Common', COALESCE(image_url_small, '') FROM cards WHERE is_in_pool = TRUE ORDER BY RANDOM() LIMIT $1`, dropCount)
		if err == nil {
			for rows.Next() {
				var dc FarmDroppedCard
				if rows.Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Rarity, &dc.ImageSmall) == nil {
					out = append(out, dc)
				}
			}
			rows.Close()
		}
	}
	return out
}

func (s *Service) calcRewardsWithMultipliers(hours, zoneBaseSpeed, sessionMult float64, vipLvl int, isSpotlight bool) *FarmReward {
	prev, rates := computePreviewAndRates(hours, zoneBaseSpeed, sessionMult, vipLvl, isSpotlight)
	r := &FarmReward{
		DuelPoints:    prev.DuelPoints,
		CardDust:      prev.CardDust,
		CardFragments: 0,
		ShadowEssence: prev.ShadowEssence,
		DuelistXP:     prev.DuelistXP,
	}
	drops := hours * rates.CardsPerHour
	for drops >= 1.0 {
		r.CardsDropped = append(r.CardsDropped, rand.Int63n(1_000_000))
		drops--
	}
	if drops > 0 && rand.Float64() < drops {
		r.CardsDropped = append(r.CardsDropped, rand.Int63n(1_000_000))
	}
	return r
}

func (s *Service) calcRewards(hours, speed float64) *FarmReward {
	return s.calcRewardsWithMultipliers(hours, speed, 1.0, 0, false)
}

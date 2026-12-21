package battle

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ==================== DIFFICULTY & 3-STAR MASTERY ====================

type DifficultyConfig struct {
	Key         string
	RewardMult  float64
	NPCATKBonus int
	ShadowEss   int64
}

func NormalizeDifficulty(d string) DifficultyConfig {
	switch strings.ToLower(strings.TrimSpace(d)) {
	case "hard":
		return DifficultyConfig{Key: "hard", RewardMult: 2.2, NPCATKBonus: 200, ShadowEss: 1}
	case "shadow":
		return DifficultyConfig{Key: "shadow", RewardMult: 3.8, NPCATKBonus: 400, ShadowEss: 3}
	default:
		return DifficultyConfig{Key: "normal", RewardMult: 1.0, NPCATKBonus: 0, ShadowEss: 0}
	}
}

// ComputeMasteryStars computes 0..3 stars for a PvE duel:
// 1★ Win | 2★ Win with >= 4000 LP | 3★ Win in <= 6 turns OR Manual PvE win.
func ComputeMasteryStars(won bool, playerLP, turns int, isManual bool) int {
	if !won {
		return 0
	}
	stars := 1
	if playerLP >= 4000 {
		stars = 2
	}
	if (turns <= 6 || isManual) && playerLP >= 4000 {
		stars = 3
	}
	return stars
}

// RecordSubZoneProgress updates 3-star mastery, awards one-time First-Clear bonus (+500 DP, +25 SC),
// and tracks drop pity (returns true if pity guarantees a card drop).
func (s *Service) RecordSubZoneProgress(ctx context.Context, tx pgx.Tx, accountID string, subZoneID int, diff string, won bool, playerLP, turns int, isManual bool) (stars int, firstClear bool, pityTriggered bool) {
	if subZoneID <= 0 {
		return 0, false, false
	}
	stars = ComputeMasteryStars(won, playerLP, turns, isManual)
	if !won {
		return 0, false, false
	}

	var prevStars, prevBest, prevPity int
	var prevClaimed bool
	prevErr := tx.QueryRow(ctx, `
		SELECT stars, best_turns, first_clear_claimed, pity_counter
		FROM player_subzone_progress
		WHERE account_id = $1 AND subzone_id = $2 AND difficulty = $3 FOR UPDATE`,
		accountID, subZoneID, diff,
	).Scan(&prevStars, &prevBest, &prevClaimed, &prevPity)

	newStars := stars
	if prevStars > newStars {
		newStars = prevStars
	}
	newBest := turns
	if prevErr == nil && prevBest > 0 && prevBest < newBest {
		newBest = prevBest
	}
	newPity := prevPity + 1
	if newPity >= 10 {
		pityTriggered = true
		newPity = 0
	}
	var claimedNow bool
	if err := tx.QueryRow(ctx, `
		INSERT INTO player_subzone_progress (account_id, subzone_id, difficulty, stars, best_turns, wins, first_clear_claimed, pity_counter, updated_at)
		VALUES ($1, $2, $3, $4, $5, 1, TRUE, $6, NOW())
		ON CONFLICT (account_id, subzone_id, difficulty) DO UPDATE SET
			stars = GREATEST(player_subzone_progress.stars, EXCLUDED.stars),
			best_turns = LEAST(player_subzone_progress.best_turns, EXCLUDED.best_turns),
			wins = player_subzone_progress.wins + 1,
			first_clear_claimed = TRUE,
			pity_counter = EXCLUDED.pity_counter,
			updated_at = NOW()
		RETURNING (xmax = 0) AS inserted`,
		accountID, subZoneID, diff, newStars, newBest, newPity).Scan(&claimedNow); err != nil {
		return 0, false, false
	}
	if claimedNow || (prevErr == nil && !prevClaimed) {
		firstClear = true
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + 500, soul_crystals = soul_crystals + 25, updated_at = NOW()
			WHERE account_id = $1`, accountID); err != nil {
			return stars, false, pityTriggered
		}
	}
	return stars, firstClear, pityTriggered
}

// ==================== CAMPAIGN OVERVIEW & QUICK-SWEEP ====================

type SubZoneProgressDTO struct {
	SubZoneID      int    `json:"subzone_id"`
	ZoneID         int    `json:"zone_id"`
	ZoneName       string `json:"zone_name"`
	ZoneTier       int    `json:"zone_tier"`
	UnlockLevel    int    `json:"unlock_level"`
	Name           string `json:"name"`
	NPCName        string `json:"npc_name"`
	ArchetypeFocus string `json:"archetype_focus"`
	IsSpotlight    bool   `json:"is_spotlight"`
	NormalStars    int    `json:"normal_stars"`
	HardStars      int    `json:"hard_stars"`
	ShadowStars    int    `json:"shadow_stars"`
	TotalWins      int    `json:"total_wins"`
	PityCounter    int    `json:"pity_counter"`
}

func (s *Service) GetCampaignOverview(ctx context.Context, accountID string) ([]SubZoneProgressDTO, int, error) {
	_, isoWeek := time.Now().UTC().ISOWeek()
	spotWeek := isoWeek % 3

	rows, err := s.db.Query(ctx, `
		SELECT fs.id, fz.id, fz.name, fz.tier, fz.unlock_level, fs.name, fs.npc_name,
		       COALESCE(fs.archetype_focus,''), fs.rotation_week,
		       COALESCE(MAX(CASE WHEN p.difficulty='normal' THEN p.stars END), 0),
		       COALESCE(MAX(CASE WHEN p.difficulty='hard'   THEN p.stars END), 0),
		       COALESCE(MAX(CASE WHEN p.difficulty='shadow' THEN p.stars END), 0),
		       COALESCE(SUM(p.wins), 0),
		       COALESCE(MAX(p.pity_counter), 0)
		FROM farm_subzones fs
		JOIN farm_zones fz ON fz.id = fs.zone_id
		LEFT JOIN player_subzone_progress p ON p.subzone_id = fs.id AND p.account_id = $1
		GROUP BY fs.id, fz.id, fz.name, fz.tier, fz.unlock_level, fs.name, fs.npc_name, fs.archetype_focus, fs.rotation_week
		ORDER BY fz.tier ASC, fs.id ASC`, accountID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []SubZoneProgressDTO
	totalStars := 0
	for rows.Next() {
		var r SubZoneProgressDTO
		var rot int
		if err := rows.Scan(&r.SubZoneID, &r.ZoneID, &r.ZoneName, &r.ZoneTier, &r.UnlockLevel,
			&r.Name, &r.NPCName, &r.ArchetypeFocus, &rot,
			&r.NormalStars, &r.HardStars, &r.ShadowStars, &r.TotalWins, &r.PityCounter); err != nil {
			return nil, 0, err
		}
		r.IsSpotlight = rot == spotWeek
		totalStars += r.NormalStars + r.HardStars + r.ShadowStars
		out = append(out, r)
	}
	return out, totalStars, nil
}

type SweepResult struct {
	SubZoneID     int          `json:"subzone_id"`
	Difficulty    string       `json:"difficulty"`
	Runs          int          `json:"runs"`
	DPAwarded     int64        `json:"dp_awarded"`
	XPAwarded     int64        `json:"xp_awarded"`
	ShadowEssence int64        `json:"shadow_essence"`
	CardsDropped  []DroppedCard `json:"cards_dropped"`
}

func (s *Service) QuickSweepSubZone(ctx context.Context, accountID string, subZoneID int, diffKey string, runs int) (*SweepResult, error) {
	if runs <= 0 {
		runs = 1
	}
	if runs > 5 {
		runs = 5
	}
	dc := NormalizeDifficulty(diffKey)

	// Require 3-star mastery on this sub-zone + difficulty to Quick-Sweep!
	var stars, zoneTier int
	if err := s.db.QueryRow(ctx, `
		SELECT p.stars, fz.tier
		FROM player_subzone_progress p
		JOIN farm_subzones fs ON fs.id = p.subzone_id
		JOIN farm_zones fz ON fz.id = fs.zone_id
		WHERE p.account_id = $1 AND p.subzone_id = $2 AND p.difficulty = $3`,
		accountID, subZoneID, dc.Key,
	).Scan(&stars, &zoneTier); err != nil || stars < 3 {
		return nil, fmt.Errorf("achieve 3★ Mastery on this Guardian (%s) to unlock Instant Quick-Sweep", dc.Key)
	}

	dp := int64(float64(280*zoneTier)*dc.RewardMult) * int64(runs)
	xp := int64(float64(120*zoneTier)*dc.RewardMult) * int64(runs)
	ess := dc.ShadowEss * int64(runs)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, shadow_essence = shadow_essence + $2, updated_at = NOW()
		WHERE account_id = $3`, dp, ess, accountID); err != nil {
		return nil, err
	}

	var curLvl int
	var curXP int64
	if err := tx.QueryRow(ctx, `SELECT duelist_level, duelist_xp FROM account_progression WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&curLvl, &curXP); err == nil {
		curXP += xp
		for curXP >= xpForNextLevel(curLvl) {
			curXP -= xpForNextLevel(curLvl)
			curLvl++
		}
		if _, err := tx.Exec(ctx, `UPDATE account_progression SET duelist_level = $1, duelist_xp = $2, total_wins = total_wins + $3, updated_at = NOW() WHERE account_id = $4`,
			curLvl, curXP, runs, accountID); err != nil {
			return nil, err
		}
	}

	var drops []DroppedCard
	for r := 0; r < runs; r++ {
		if rand.Float64() < cardDropChance {
			var drop DroppedCard
			if err := tx.QueryRow(ctx, `
				SELECT c.id, c.name, c.card_type, COALESCE(c.image_url_small,'')
				FROM cards c JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
				ORDER BY RANDOM() LIMIT 1`, zoneTier,
			).Scan(&drop.ID, &drop.Name, &drop.CardType, &drop.Image); err == nil && drop.ID > 0 {
				tag, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, drop.ID)
				if err != nil {
					return nil, err
				}
				if tag.RowsAffected() == 0 {
					if _, err := tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, 1, TRUE)`, accountID, drop.ID); err != nil {
						return nil, err
					}
				}
				drops = append(drops, drop)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &SweepResult{
		SubZoneID: subZoneID, Difficulty: dc.Key, Runs: runs,
		DPAwarded: dp, XPAwarded: xp, ShadowEssence: ess, CardsDropped: drops,
	}, nil
}

// ==================== MILLENNIUM TOWER (50-FLOOR GAUNTLET) ====================

type TowerStatus struct {
	Season             int    `json:"season"`
	CurrentFloor       int    `json:"current_floor"`
	BestFloor          int    `json:"best_floor"`
	CurrentLP          int    `json:"current_lp"`
	ActiveBlessing     string `json:"active_blessing"`
	BlessingFloorsLeft int    `json:"blessing_floors_left"`
	PendingSanctuary   bool   `json:"pending_sanctuary"`
	FloorModifier      string `json:"floor_modifier"`
	FloorBoss          string `json:"floor_boss"`
	IsBossFloor        bool   `json:"is_boss_floor"`
}

func TowerFloorModifier(floor int) string {
	if floor < 1 {
		floor = 1
	}
	mods := []string{
		"Standard Duel",
		"Spellcaster Surge (+500 ATK to Spellcasters)",
		"Jinzo Aura (No Traps Allowed)",
		"Double Burn (Effect Damage ×2)",
		"Chaos Realm (LIGHT + DARK energy surges)",
	}
	return mods[(floor-1)%len(mods)]
}

func TowerFloorOpponent(floor int) string {
	bosses := []string{"Pegasus (Tower Guardian)", "Seto Kaiba (Blue-Eyes Warden)", "Yami Bakura (Shadow Keeper)", "Marik Ishtar (Flame Warden)", "Pharaoh Atem (Millennium King)"}
	if floor%5 == 0 {
		return bosses[((floor/5)-1)%len(bosses)]
	}
	return fmt.Sprintf("Millennium Sentinel F%d", floor)
}

// TowerLeaderboardEntry represents a player's competitive standing in the Millennium Tower.
type TowerLeaderboardEntry struct {
	Rank         int       `json:"rank"`
	AccountID    string    `json:"account_id"`
	Username     string    `json:"username"`
	AvatarID     string    `json:"avatar_id"`
	FrameID      string    `json:"frame_id"`
	DuelistLevel int       `json:"duelist_level"`
	RankTier     string    `json:"rank_tier"`
	BestFloor    int       `json:"best_floor"`
	CurrentFloor int       `json:"current_floor"`
	CurrentLP    int       `json:"current_lp"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (s *Service) GetTowerLeaderboard(ctx context.Context, accountID string, limit int) ([]TowerLeaderboardEntry, *TowerLeaderboardEntry, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.Query(ctx, `
		WITH ranked AS (
			SELECT
				ROW_NUMBER() OVER (ORDER BY tr.best_floor DESC, tr.current_floor DESC, tr.current_lp DESC, tr.updated_at ASC)::int AS rank,
				a.id::text AS account_id,
				a.username,
				COALESCE(a.avatar_id, 'yami') AS avatar_id,
				COALESCE(a.frame_id, 'gold') AS frame_id,
				COALESCE(ap.duelist_level, 1) AS duelist_level,
				COALESCE(ap.rank_tier, 'Rookie') AS rank_tier,
				tr.best_floor,
				tr.current_floor,
				tr.current_lp,
				tr.updated_at
			FROM pve_tower_runs tr
			JOIN accounts a ON a.id = tr.account_id
			LEFT JOIN account_progression ap ON ap.account_id = a.id
			WHERE tr.season = 1 AND a.is_banned = FALSE
		)
		SELECT rank, account_id, username, avatar_id, frame_id, duelist_level, rank_tier, best_floor, current_floor, current_lp, updated_at
		FROM ranked
		ORDER BY rank ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	list := make([]TowerLeaderboardEntry, 0, limit)
	var me *TowerLeaderboardEntry
	for rows.Next() {
		var e TowerLeaderboardEntry
		if rows.Scan(&e.Rank, &e.AccountID, &e.Username, &e.AvatarID, &e.FrameID, &e.DuelistLevel, &e.RankTier, &e.BestFloor, &e.CurrentFloor, &e.CurrentLP, &e.UpdatedAt) == nil {
			list = append(list, e)
			if e.AccountID == accountID {
				cp := e
				me = &cp
			}
		}
	}

	if me == nil && accountID != "" {
		var e TowerLeaderboardEntry
		err := s.db.QueryRow(ctx, `
			WITH ranked AS (
				SELECT
					ROW_NUMBER() OVER (ORDER BY tr.best_floor DESC, tr.current_floor DESC, tr.current_lp DESC, tr.updated_at ASC)::int AS rank,
					a.id::text AS account_id,
					a.username,
					COALESCE(a.avatar_id, 'yami') AS avatar_id,
					COALESCE(a.frame_id, 'gold') AS frame_id,
					COALESCE(ap.duelist_level, 1) AS duelist_level,
					COALESCE(ap.rank_tier, 'Rookie') AS rank_tier,
					tr.best_floor,
					tr.current_floor,
					tr.current_lp,
					tr.updated_at
				FROM pve_tower_runs tr
				JOIN accounts a ON a.id = tr.account_id
				LEFT JOIN account_progression ap ON ap.account_id = a.id
				WHERE tr.season = 1 AND a.is_banned = FALSE
			)
			SELECT rank, account_id, username, avatar_id, frame_id, duelist_level, rank_tier, best_floor, current_floor, current_lp, updated_at
			FROM ranked
			WHERE account_id = $1`, accountID).Scan(
			&e.Rank, &e.AccountID, &e.Username, &e.AvatarID, &e.FrameID, &e.DuelistLevel, &e.RankTier, &e.BestFloor, &e.CurrentFloor, &e.CurrentLP, &e.UpdatedAt,
		)
		if err == nil {
			me = &e
		}
	}
	return list, me, nil
}

func (s *Service) GetTowerStatus(ctx context.Context, accountID string) (*TowerStatus, error) {
	_, _ = s.db.Exec(ctx, `INSERT INTO pve_tower_runs (account_id, season) VALUES ($1, 1) ON CONFLICT DO NOTHING`, accountID)
	var st TowerStatus
	err := s.db.QueryRow(ctx, `
		SELECT season, current_floor, best_floor, current_lp, active_blessing, blessing_floors_left, pending_sanctuary
		FROM pve_tower_runs WHERE account_id = $1 AND season = 1`, accountID,
	).Scan(&st.Season, &st.CurrentFloor, &st.BestFloor, &st.CurrentLP, &st.ActiveBlessing, &st.BlessingFloorsLeft, &st.PendingSanctuary)
	if err != nil {
		return nil, err
	}
	st.FloorModifier = TowerFloorModifier(st.CurrentFloor)
	st.FloorBoss = TowerFloorOpponent(st.CurrentFloor)
	st.IsBossFloor = st.CurrentFloor%5 == 0
	return &st, nil
}

type TowerFightResult struct {
	FloorCleared   int          `json:"floor_cleared"`
	Won            bool         `json:"won"`
	OpponentName   string       `json:"opponent_name"`
	Modifier       string       `json:"modifier"`
	PlayerLPAfter  int          `json:"player_lp_after"`
	DPAwarded      int64        `json:"dp_awarded"`
	SCAwarded      int          `json:"sc_awarded"`
	EssenceAwarded int64        `json:"essence_awarded"`
	Summary        string       `json:"summary"`
	Tower          *TowerStatus `json:"tower"`
}

func (s *Service) FightTowerFloor(ctx context.Context, accountID string) (*TowerFightResult, error) {
	deckCards, _, err := s.loadPlayerDeck(ctx, accountID, "")
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, `INSERT INTO pve_tower_runs (account_id, season) VALUES ($1, 1) ON CONFLICT DO NOTHING`, accountID)
	var curFloor, bestFloor, curLP, blessLeft int
	var blessing string
	var pendingSanc bool
	if err := tx.QueryRow(ctx, `
		SELECT current_floor, best_floor, current_lp, active_blessing, blessing_floors_left, pending_sanctuary
		FROM pve_tower_runs WHERE account_id = $1 AND season = 1 FOR UPDATE`, accountID,
	).Scan(&curFloor, &bestFloor, &curLP, &blessing, &blessLeft, &pendingSanc); err != nil {
		return nil, err
	}
	if pendingSanc {
		return nil, fmt.Errorf("choose your Sanctuary Blessing before climbing to Floor %d", curFloor)
	}
	if curFloor > 50 {
		return nil, fmt.Errorf("you conquered all 50 Floors! Reset your run to climb again")
	}

	// Calculate player deck average ATK + blessing + modifier
	totalATK := 0
	monCount := 0
	for _, c := range deckCards {
		if !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap") {
			totalATK += c.ATK + (c.ATK*c.FoilLevel*5)/100
			monCount++
		}
	}
	playerPower := 1500
	if monCount > 0 {
		playerPower = totalATK / monCount
	}
	if blessing == "atk_250" && blessLeft > 0 {
		playerPower += 250
	}
	oppPower := 1150 + curFloor*45
	if curFloor%5 == 0 {
		oppPower += 250
	}

	// Carry-over LP clash
	pLP := curLP
	oLP := 5500 + curFloor*150
	for t := 0; t < 10 && pLP > 0 && oLP > 0; t++ {
		pRoll := playerPower + rand.Intn(850)
		oRoll := oppPower + rand.Intn(750)
		if pRoll >= oRoll {
			oLP = maxInt(0, oLP-maxInt(600, pRoll-oRoll+500))
		} else {
			pLP = maxInt(0, pLP-maxInt(450, oRoll-pRoll+350))
		}
	}
	won := oLP == 0 || pLP >= oLP

	var dp, ess int64
	var sc int
	oppName := TowerFloorOpponent(curFloor)
	mod := TowerFloorModifier(curFloor)
	cleared := curFloor

	if won {
		dp = int64(250 + curFloor*35)
		if curFloor%5 == 0 {
			sc = 20
			ess = 2
			pendingSanc = true
		}
		if curFloor > bestFloor {
			bestFloor = curFloor
		}
		curFloor++
		if blessLeft > 0 {
			blessLeft--
			if blessLeft == 0 {
				blessing = ""
			}
		}
		_, _ = tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, shadow_essence = shadow_essence + $3, updated_at = NOW()
			WHERE account_id = $4`, dp, sc, ess, accountID)
	} else {
		// Defeat resets tower run back to Floor 1 with 8000 LP (keeps best_floor!)
		dp = 80
		pLP = 8000
		curFloor = 1
		blessing = ""
		blessLeft = 0
		pendingSanc = false
		_, _ = tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, dp, accountID)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE pve_tower_runs
		SET current_floor = $1, best_floor = $2, current_lp = $3, active_blessing = $4, blessing_floors_left = $5, pending_sanctuary = $6, updated_at = NOW()
		WHERE account_id = $7 AND season = 1`,
		curFloor, bestFloor, pLP, blessing, blessLeft, pendingSanc, accountID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if won && cleared%5 == 0 {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
			SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
			       'tower_boss', $2
			FROM accounts a WHERE a.id = $1::uuid`,
			accountID, fmt.Sprintf("conquered Millennium Tower Boss Floor %d (%s)!", cleared, oppName))
	}

	tStatus, _ := s.GetTowerStatus(ctx, accountID)
	summary := fmt.Sprintf("🗼 Cleared Floor %d vs %s! Carry-over LP: %d (+%d DP%s)", cleared, oppName, pLP, dp,
		map[bool]string{true: fmt.Sprintf(", +%d SC, +%d Essence — Sanctuary unlocked!", sc, ess), false: ""}[sc > 0])
	if !won {
		summary = fmt.Sprintf("💀 Defeated on Floor %d by %s! Run reset to Floor 1 (Best: F%d).", cleared, oppName, bestFloor)
	}
	return &TowerFightResult{
		FloorCleared: cleared, Won: won, OpponentName: oppName, Modifier: mod,
		PlayerLPAfter: pLP, DPAwarded: dp, SCAwarded: sc, EssenceAwarded: ess, Summary: summary, Tower: tStatus,
	}, nil
}

func (s *Service) ChooseTowerBlessing(ctx context.Context, accountID, choice string) (*TowerStatus, error) {
	switch choice {
	case "heal":
		tag, err := s.db.Exec(ctx, `
			UPDATE pve_tower_runs SET current_lp = LEAST(8000, current_lp + 3000), pending_sanctuary = FALSE, updated_at = NOW()
			WHERE account_id = $1 AND season = 1 AND pending_sanctuary = TRUE`, accountID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("no Sanctuary blessing available — defeat a Tower Boss floor first")
		}
	case "atk_250":
		tag, err := s.db.Exec(ctx, `
			UPDATE pve_tower_runs SET active_blessing = 'atk_250', blessing_floors_left = 3, pending_sanctuary = FALSE, updated_at = NOW()
			WHERE account_id = $1 AND season = 1 AND pending_sanctuary = TRUE`, accountID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("no Sanctuary blessing available — defeat a Tower Boss floor first")
		}
	case "reset":
		_, err := s.db.Exec(ctx, `
			UPDATE pve_tower_runs SET current_floor = 1, current_lp = 8000, active_blessing = '', blessing_floors_left = 0, pending_sanctuary = FALSE, updated_at = NOW()
			WHERE account_id = $1 AND season = 1`, accountID)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("blessing must be 'heal', 'atk_250', or 'reset'")
	}
	return s.GetTowerStatus(ctx, accountID)
}

// ==================== 6 CURATED 1-TURN LETHAL MANUAL PVE PUZZLES ====================

type DuelPuzzleInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Expansion   string `json:"expansion"`
	Difficulty  string `json:"difficulty"`
	Description string `json:"description"`
	RewardSC    int    `json:"reward_sc"`
	RewardDust  int64  `json:"reward_dust"`
	Cleared     bool   `json:"cleared"`
}

var catalogPuzzles = []DuelPuzzleInfo{
	{ID: "puz_lob_basics", Title: "1. Spellcaster's Precision", Expansion: "LOB", Difficulty: "Beginner", Description: "Use Fissure + Yami + Dark Magician to clear the blocker and deal exact lethal!", RewardSC: 50, RewardDust: 100},
	{ID: "puz_mrd_heart", Title: "2. Change of Heart Reversal", Expansion: "MRD", Difficulty: "Beginner", Description: "Steal opponent's Blue-Eyes White Dragon with Change of Heart and swing for game!", RewardSC: 50, RewardDust: 100},
	{ID: "puz_srl_revive", Title: "3. Graveyard Resurrection", Expansion: "SRL", Difficulty: "Intermediate", Description: "Revive Summoned Skull with Monster Reborn, equip Axe of Despair, and crush the opponent!", RewardSC: 50, RewardDust: 100},
	{ID: "puz_psv_limiter", Title: "4. Machine Overdrive OTK", Expansion: "PSV", Difficulty: "Intermediate", Description: "Activate Limiter Removal on Jinzo to double its ATK and finish the duel in 1 strike!", RewardSC: 50, RewardDust: 100},
	{ID: "puz_lon_pierce", Title: "5. Pierce the Wall", Expansion: "IOC", Difficulty: "Advanced", Description: "Equip Fairy Meteor Crush or summon Enraged Battle Ox to pierce through a 2000 DEF wall!", RewardSC: 50, RewardDust: 100},
	{ID: "puz_ioc_chaos", Title: "6. Envoy of the Beginning", Expansion: "IOC", Difficulty: "Master", Description: "Special Summon Black Luster Soldier (banishing LIGHT+DARK from GY), banish the blocker, or double-strike for lethal!", RewardSC: 50, RewardDust: 100},
}

func (s *Service) ListPuzzles(ctx context.Context, accountID string) ([]DuelPuzzleInfo, error) {
	cleared := map[string]bool{}
	rows, err := s.db.Query(ctx, `SELECT puzzle_id FROM player_puzzle_clears WHERE account_id = $1`, accountID)
	if err == nil {
		for rows.Next() {
			var pid string
			if rows.Scan(&pid) == nil {
				cleared[pid] = true
			}
		}
		rows.Close()
	}
	out := make([]DuelPuzzleInfo, len(catalogPuzzles))
	for i, p := range catalogPuzzles {
		p.Cleared = cleared[p.ID]
		out[i] = p
	}
	return out, nil
}

func BuildPuzzleState(accountID, puzzleID string) (*ManualDuelState, error) {
	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        1,
		ZoneTier:      1,
		Turn:          2,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      2000,
		PuzzleID:      puzzleID,
		updated:       time.Now(),
	}

	switch puzzleID {
	case "puz_lob_basics":
		st.OpponentName = "Puzzle 1: Spellcaster's Precision"
		st.OpponentLP = 2700
		st.PlayerField = []ManualCard{{Name: "Dark Magician", CardType: "Normal Monster", ATK: 2500, DEF: 2100, Level: 7, Race: "Spellcaster", Attribute: "DARK", Position: "ATK",
			Desc:   "The ultimate wizard in terms of attack and defense.",
			DescPT: "O mago definitivo em termos de ataque e defesa.",
			DescES: "El más grande de los magos en cuanto al ataque y la defensa."}}
		st.OpponentField = []ManualCard{{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Level: 4, Position: "ATK",
			Desc:   "An elf who learned to wield a sword, he baffles enemies with lightning-swift attacks.",
			DescPT: "Um elfo que aprendeu a empunhar uma espada e confunde os inimigos com ataques relâmpago.",
			DescES: "Un elfo que aprendió a blandir la espada, desconcierta a los enemigos con ataques relámpago."}}
		st.Hand = []ManualCard{
			{Name: "Fissure", CardType: "Spell Card",
				Desc:   "Destroy the 1 face-up monster your opponent controls that has the lowest ATK.",
				DescPT: "Destrua o 1 monstro com a face para cima que seu oponente controla com o menor ATK.",
				DescES: "Destruye el monstruo boca arriba que controle tu adversario que tenga el ATK más bajo."},
			{Name: "Yami", CardType: "Spell Card",
				Desc:   "All Fiend and Spellcaster monsters on the field gain 200 ATK and DEF.",
				DescPT: "Todos os monstros Demônio e Mago no campo ganham 200 de ATK e DEF.",
				DescES: "Todos los monstruos Demonio y Lanzador de Conjuros en el campo ganan 200 ATK y DEF."},
		}
	case "puz_mrd_heart":
		st.OpponentName = "Puzzle 2: Change of Heart Reversal"
		st.OpponentLP = 3000
		st.OpponentField = []ManualCard{{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Level: 8, Race: "Dragon", Attribute: "LIGHT", Position: "ATK",
			Desc:   "This legendary dragon is a powerful engine of destruction.",
			DescPT: "Este dragão lendário é uma poderosa máquina de destruição.",
			DescES: "Este legendario dragón es una poderosa máquina de destrucción."}}
		st.Hand = []ManualCard{
			{Name: "Change of Heart", CardType: "Spell Card",
				Desc:   "Target 1 monster your opponent controls; take control of it until the End Phase.",
				DescPT: "Escolha 1 monstro que seu oponente controla; tome o controle dele até a Fase Final.",
				DescES: "Selecciona 1 monstruo que controle tu adversario; toma su control hasta la End Phase."},
		}
	case "puz_srl_revive":
		st.OpponentName = "Puzzle 3: Graveyard Resurrection"
		st.OpponentLP = 3500
		st.PlayerGY = []ManualCard{{Name: "Summoned Skull", CardType: "Normal Monster", ATK: 2500, DEF: 1200, Level: 6, Race: "Fiend", Attribute: "DARK",
			Desc:   "A fiend with dark powers for confusing the enemy.",
			DescPT: "Um demônio com poderes das trevas para confundir o inimigo.",
			DescES: "Un demonio con poderes oscuros para confundir al enemigo."}}
		st.PlayerGYCount = 1
		st.Hand = []ManualCard{
			{Name: "Monster Reborn", CardType: "Spell Card",
				Desc:   "Special Summon 1 monster from your Graveyard.",
				DescPT: "Invoque por Invocação-Especial 1 monstro do seu Cemitério.",
				DescES: "Invoca de Modo Especial 1 monstruo desde tu Cementerio."},
			{Name: "Axe of Despair", CardType: "Spell Card",
				Desc:   "The equipped monster gains 1000 ATK.",
				DescPT: "O monstro equipado ganha 1000 de ATK.",
				DescES: "El monstruo equipado gana 1000 ATK."},
		}
	case "puz_psv_limiter":
		st.OpponentName = "Puzzle 4: Machine Overdrive OTK"
		st.OpponentLP = 4800
		st.PlayerField = []ManualCard{{Name: "Jinzo", CardType: "Effect Monster", ATK: 2400, DEF: 1500, Level: 6, Race: "Machine", Attribute: "DARK", Position: "ATK",
			Desc:   "Trap Cards, and their effects on the field, cannot be activated. Negate all Trap effects on the field.",
			DescPT: "Cards de Armadilha, e seus efeitos no campo, não podem ser ativados. Negue todos os efeitos de Armadilha no campo.",
			DescES: "Las Cartas de Trampa, y sus efectos en el Campo, no pueden ser activados. Niega todos los efectos de Trampa en el Campo."}}
		st.Hand = []ManualCard{
			{Name: "Limiter Removal", CardType: "Spell Card",
				Desc:   "Double the ATK of all Machine monsters you currently control until the End Phase.",
				DescPT: "Dobre o ATK de todos os monstros Máquina que você controla atualmente até a Fase Final.",
				DescES: "Duplica el ATK de todos los monstruos Máquina que controles en este momento hasta la End Phase."},
		}
	case "puz_lon_pierce":
		st.OpponentName = "Puzzle 5: Pierce the Wall"
		st.OpponentLP = 1500
		st.OpponentField = []ManualCard{{Name: "Mystical Elf", CardType: "Normal Monster", ATK: 800, DEF: 2000, Level: 4, Position: "DEF",
			Desc:   "A delicate elf that lacks offense, but has a terrific defense backed by mystical power.",
			DescPT: "Uma elfa delicada com pouco ataque, mas uma defesa formidável apoiada por poder místico.",
			DescES: "Una elfa delicada que carece de ofensiva, pero tiene una defensa formidable respaldada por poder místico."}}
		st.PlayerField = []ManualCard{{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Level: 8, Race: "Dragon", Attribute: "LIGHT", Position: "ATK",
			Desc:   "This legendary dragon is a powerful engine of destruction.",
			DescPT: "Este dragão lendário é uma poderosa máquina de destruição.",
			DescES: "Este legendario dragón es una poderosa máquina de destrucción."}}
		st.Hand = []ManualCard{
			{Name: "Fairy Meteor Crush", CardType: "Spell Card",
				Desc:   "If the equipped monster attacks a Defense Position monster, inflict piercing battle damage.",
				DescPT: "Se o monstro equipado atacar um monstro em Posição de Defesa, cause dano de batalha perfurante.",
				DescES: "Si el monstruo equipado ataca a un monstruo en Posición de Defensa, inflige daño de batalla de penetración."},
			{Name: "Hinotama", CardType: "Spell Card",
				Desc:   "Inflict 500 damage to your opponent.",
				DescPT: "Cause 500 de dano ao seu oponente.",
				DescES: "Inflige 500 puntos de daño a tu adversario."},
		}
	case "puz_ioc_chaos":
		st.OpponentName = "Puzzle 6: Envoy of the Beginning"
		st.OpponentLP = 3000
		st.PlayerGY = []ManualCard{
			{Name: "Shining Angel", CardType: "Effect Monster", ATK: 1400, Attribute: "LIGHT",
				Desc:   "When this card is destroyed by battle and sent to the GY: Special Summon 1 LIGHT monster with 1500 or less ATK from your Deck.",
				DescPT: "Quando este card for destruído em batalha e enviado para o Cemitério: Invoque por Invocação-Especial 1 monstro de LUZ com 1500 ou menos de ATK do seu Deck.",
				DescES: "Cuando esta carta es destruida en batalla y mandada al Cementerio: Invoca de Modo Especial, desde tu Deck, 1 monstruo de LUZ con 1500 ATK o menos."},
			{Name: "Mystic Tomato", CardType: "Effect Monster", ATK: 1400, Attribute: "DARK",
				Desc:   "When this card is destroyed by battle and sent to the GY: Special Summon 1 DARK monster with 1500 or less ATK from your Deck.",
				DescPT: "Quando este card for destruído em batalha e enviado para o Cemitério: Invoque por Invocação-Especial 1 monstro de TREVAS com 1500 ou menos de ATK do seu Deck.",
				DescES: "Cuando esta carta es destruida en batalla y mandada al Cementerio: Invoca de Modo Especial, desde tu Deck, 1 monstruo de OSCURIDAD con 1500 ATK o menos."},
		}
		st.PlayerGYCount = 2
		st.OpponentField = []ManualCard{{Name: "Kuriboh", CardType: "Effect Monster", ATK: 300, DEF: 200, Level: 1, Position: "ATK",
			Desc:   "During damage calculation, if your opponent's monster attacks (Quick Effect): You can discard this card; you take no battle damage from that battle.",
			DescPT: "Durante o cálculo de dano, se um monstro do seu oponente atacar (Efeito Rápido): você pode descartar este card; você não sofre dano de batalha dessa batalha.",
			DescES: "Durante el cálculo de daño, si el monstruo de tu adversario ataca (Efecto Rápido): puedes descartar esta carta; no recibes daño de batalla de esa batalla."}}
		st.Hand = []ManualCard{
			{Name: "Black Luster Soldier - Envoy of the Beginning", CardType: "Effect Monster", ATK: 3000, DEF: 2500, Level: 8, Race: "Warrior", Attribute: "LIGHT",
				Desc:   "Banish 1 LIGHT and 1 DARK from GY to Special Summon. Can make a second attack or banish 1 monster.",
				DescPT: "Bana 1 monstro de LUZ e 1 de TREVAS do Cemitério para Invocar por Invocação-Especial. Pode realizar um segundo ataque ou banir 1 monstro.",
				DescES: "Destierra 1 monstruo de LUZ y 1 de OSCURIDAD de tu Cementerio para Invocar de Modo Especial. Puede hacer un segundo ataque o desterrar 1 monstruo."},
		}
	default:
		return nil, fmt.Errorf("unknown puzzle %q", puzzleID)
	}

	st.LastEvents = []DuelEvent{{
		Turn: 2, Actor: "system", Action: "system",
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("🧩 PUZZLE START: %s — Reduce Opponent LP (%d) to 0 this turn!", st.OpponentName, st.OpponentLP),
	}}
	st.allEvs = append(st.allEvs, st.LastEvents...)
	return st, nil
}

func (s *Service) enrichPuzzleSlice(ctx context.Context, list []ManualCard) {
	if s.db == nil || len(list) == 0 {
		return
	}
	for i := range list {
		var id int64
		var imgSmall, imgFull, namePT, nameES, descEN, descPT, descES string
		err := s.db.QueryRow(ctx, `
			SELECT id, COALESCE(image_url_small, ''), COALESCE(image_url, ''),
			       COALESCE(name_pt, ''), COALESCE(name_es, ''),
			       COALESCE(description, ''), COALESCE(description_pt, ''), COALESCE(description_es, '')
			FROM cards WHERE LOWER(name) = LOWER($1) LIMIT 1`, list[i].Name,
		).Scan(&id, &imgSmall, &imgFull, &namePT, &nameES, &descEN, &descPT, &descES)
		if err == nil {
			list[i].ID = id
			if list[i].ImageURL == "" {
				list[i].ImageURL = imgSmall
			}
			if list[i].ImageFull == "" {
				list[i].ImageFull = imgFull
			}
			if namePT != "" {
				list[i].NamePT = namePT
			}
			if nameES != "" {
				list[i].NameES = nameES
			}
			if list[i].Desc == "" && descEN != "" {
				list[i].Desc = descEN
			}
			if descPT != "" {
				list[i].DescPT = descPT
			}
			if descES != "" {
				list[i].DescES = descES
			}
		}
	}
}

func (s *Service) StartPuzzleDuel(ctx context.Context, accountID, puzzleID string) (*ManualDuelState, error) {
	st, err := BuildPuzzleState(accountID, puzzleID)
	if err != nil {
		return nil, err
	}
	s.enrichPuzzleSlice(ctx, st.PlayerField)
	s.enrichPuzzleSlice(ctx, st.OpponentField)
	s.enrichPuzzleSlice(ctx, st.PlayerGY)
	s.enrichPuzzleSlice(ctx, st.Hand)
	return s.registerInteractiveDuel(ctx, accountID, st), nil
}

// StartTowerDuel launches a real turn-by-turn playmat duel for the player's current Millennium Tower floor.
func (s *Service) StartTowerDuel(ctx context.Context, accountID string) (*ManualDuelState, error) {
	tStatus, err := s.GetTowerStatus(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if tStatus.PendingSanctuary {
		return nil, fmt.Errorf("choose your Sanctuary Blessing before climbing to Floor %d", tStatus.CurrentFloor)
	}
	if tStatus.CurrentFloor > 50 {
		return nil, fmt.Errorf("you conquered all 50 Floors! Reset your run to climb again")
	}

	rawDeck, _, err := s.loadPlayerDeck(ctx, accountID, "")
	if err != nil {
		return nil, err
	}
	rawExtra := s.loadPlayerExtraDeck(ctx, accountID, "")
	extraDeck := make([]ManualCard, 0, len(rawExtra))
	for _, ec := range rawExtra {
		extraDeck = append(extraDeck, toManualCard(ec))
	}
	pDeck := make([]ManualCard, 0, len(rawDeck))
	for _, c := range rawDeck {
		mc := toManualCard(c)
		if tStatus.ActiveBlessing == "atk_250" && tStatus.BlessingFloorsLeft > 0 && isMonsterCard(mc) {
			mc.ATK += 250
		}
		pDeck = append(pDeck, mc)
	}
	rand.Shuffle(len(pDeck), func(i, j int) { pDeck[i], pDeck[j] = pDeck[j], pDeck[i] })

	tier := (tStatus.CurrentFloor-1)/10 + 1
	rawNPC := s.loadNPCDeck(ctx, "", tier)
	npcPool := make([]ManualCard, 0, len(rawNPC))
	for _, c := range rawNPC {
		mc := toManualCard(c)
		mc.ATK += tStatus.CurrentFloor * 20
		npcPool = append(npcPool, mc)
	}
	rand.Shuffle(len(npcPool), func(i, j int) { npcPool[i], npcPool[j] = npcPool[j], npcPool[i] })

	oppLP := 5500 + tStatus.CurrentFloor*150
	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        1,
		ZoneTier:      tier,
		TowerFloor:    tStatus.CurrentFloor,
		TowerModifier: tStatus.FloorModifier,
		OpponentName:  tStatus.FloorBoss,
		Turn:          1,
		Phase:         "MAIN1",
		CanAttackTurn: false,
		PlayerLP:      tStatus.CurrentLP,
		OpponentLP:    oppLP,
		ExtraDeck:     extraDeck,
		pDeck:         pDeck,
		npcPool:       npcPool,
		updated:       time.Now(),
	}
	st.draw(5)
	st.LastEvents = []DuelEvent{{
		Turn: 1, Actor: "system", Action: "system",
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("🗼 MILLENNIUM TOWER F%d vs %s! Modifier: %s (Carry-over LP: %d).", tStatus.CurrentFloor, tStatus.FloorBoss, tStatus.FloorModifier, st.PlayerLP),
	}}
	st.allEvs = append(st.allEvs, st.LastEvents...)

	return s.registerInteractiveDuel(ctx, accountID, st), nil
}

// StartRaidDuel launches a real turn-by-turn playmat duel against the active weekly Shadow Boss Raid.
func (s *Service) StartRaidDuel(ctx context.Context, accountID string) (*ManualDuelState, error) {
	status, err := s.GetBossRaidStatus(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if status.KeysRemaining <= 0 {
		return nil, fmt.Errorf("all 3 daily Raid Keys used — return tomorrow!")
	}
	rawDeck, _, err := s.loadPlayerDeck(ctx, accountID, "")
	if err != nil {
		return nil, err
	}
	rawExtra := s.loadPlayerExtraDeck(ctx, accountID, "")
	extraDeck := make([]ManualCard, 0, len(rawExtra))
	for _, ec := range rawExtra {
		extraDeck = append(extraDeck, toManualCard(ec))
	}
	pDeck := make([]ManualCard, 0, len(rawDeck))
	for _, c := range rawDeck {
		pDeck = append(pDeck, toManualCard(c))
	}
	rand.Shuffle(len(pDeck), func(i, j int) { pDeck[i], pDeck[j] = pDeck[j], pDeck[i] })

	rawNPC := s.loadNPCDeck(ctx, "", 3)
	npcPool := make([]ManualCard, 0, len(rawNPC))
	for _, c := range rawNPC {
		mc := toManualCard(c)
		mc.ATK += 250
		npcPool = append(npcPool, mc)
	}
	rand.Shuffle(len(npcPool), func(i, j int) { npcPool[i], npcPool[j] = npcPool[j], npcPool[i] })

	const bossStartLP = 50000
	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        1,
		ZoneTier:      3,
		RaidID:        status.RaidID,
		RaidStartLP:   bossStartLP,
		OpponentName:  fmt.Sprintf("👹 %s", status.Name),
		Turn:          1,
		Phase:         "MAIN1",
		CanAttackTurn: false,
		PlayerLP:      8000,
		OpponentLP:    bossStartLP,
		ExtraDeck:     extraDeck,
		pDeck:         pDeck,
		npcPool:       npcPool,
		updated:       time.Now(),
	}
	st.draw(5)
	st.LastEvents = []DuelEvent{{
		Turn: 1, Actor: "system", Action: "system",
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("👹 SHADOW BOSS RAID vs %s! Every LP of damage you inflict counts toward your personal & Guild Co-op chests!", status.Name),
	}}
	st.allEvs = append(st.allEvs, st.LastEvents...)

	return s.registerInteractiveDuel(ctx, accountID, st), nil
}

// ==================== WEEKLY SHADOW BOSS RAIDS ====================

type BossRaidLeader struct {
	Username    string `json:"username"`
	TotalDamage int64  `json:"total_damage"`
}

type BossRaidStatus struct {
	RaidID         string           `json:"raid_id"`
	Name           string           `json:"name"`
	Title          string           `json:"title"`
	MaxLP          int64            `json:"max_lp"`
	PassiveSkill   string           `json:"passive_skill"`
	ActiveUntil    time.Time        `json:"active_until"`
	MyTotalDamage  int64            `json:"my_total_damage"`
	KeysRemaining  int              `json:"keys_remaining"`
	IsEnraged      bool             `json:"is_enraged"`
	ChestsClaimed  []int            `json:"chests_claimed"`
	Leaderboard    []BossRaidLeader `json:"leaderboard"`
}

func (s *Service) GetBossRaidStatus(ctx context.Context, accountID string) (*BossRaidStatus, error) {
	var st BossRaidStatus
	err := s.db.QueryRow(ctx, `
		SELECT id::text, name, title, max_lp, passive_skill, active_until
		FROM pve_boss_raids ORDER BY active_until DESC LIMIT 1`,
	).Scan(&st.RaidID, &st.Name, &st.Title, &st.MaxLP, &st.PassiveSkill, &st.ActiveUntil)
	if err != nil {
		return nil, fmt.Errorf("no active Shadow Boss Raid")
	}

	_ = s.db.QueryRow(ctx, `SELECT COALESCE(SUM(damage_dealt), 0) FROM pve_boss_attempts WHERE raid_id = $1 AND account_id = $2`,
		st.RaidID, accountID).Scan(&st.MyTotalDamage)
	var usedToday int
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM pve_boss_attempts
		WHERE raid_id = $1 AND account_id = $2 AND created_at >= NOW() - INTERVAL '24 hours'`,
		st.RaidID, accountID).Scan(&usedToday)
	st.KeysRemaining = maxInt(0, 3-usedToday)
	st.IsEnraged = st.MyTotalDamage >= st.MaxLP/2

	cRows, _ := s.db.Query(ctx, `SELECT tier FROM pve_boss_chest_claims WHERE raid_id = $1 AND account_id = $2 ORDER BY tier`, st.RaidID, accountID)
	if cRows != nil {
		for cRows.Next() {
			var tier int
			if cRows.Scan(&tier) == nil {
				st.ChestsClaimed = append(st.ChestsClaimed, tier)
			}
		}
		cRows.Close()
	}

	lRows, _ := s.db.Query(ctx, `
		SELECT a.username, SUM(ba.damage_dealt) AS dmg
		FROM pve_boss_attempts ba
		JOIN accounts a ON a.id = ba.account_id
		WHERE ba.raid_id = $1
		GROUP BY a.username
		ORDER BY dmg DESC LIMIT 10`, st.RaidID)
	if lRows != nil {
		for lRows.Next() {
			var l BossRaidLeader
			if lRows.Scan(&l.Username, &l.TotalDamage) == nil {
				st.Leaderboard = append(st.Leaderboard, l)
			}
		}
		lRows.Close()
	}
	return &st, nil
}

type BossRaidAttackResult struct {
	DamageDealt   int             `json:"damage_dealt"`
	TurnsSurvived int             `json:"turns_survived"`
	EnragedHit    bool            `json:"enraged_hit"`
	DPAwarded     int64           `json:"dp_awarded"`
	ChestsOpened  []string        `json:"chests_opened"`
	Raid          *BossRaidStatus `json:"raid"`
}

func (s *Service) AttackBossRaid(ctx context.Context, accountID string) (*BossRaidAttackResult, error) {
	status, err := s.GetBossRaidStatus(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if status.KeysRemaining <= 0 {
		return nil, fmt.Errorf("all 3 daily Raid Keys used — return tomorrow!")
	}
	deckCards, _, err := s.loadPlayerDeck(ctx, accountID, "")
	if err != nil {
		return nil, err
	}

	totalATK, monCount := 0, 0
	for _, c := range deckCards {
		if !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap") {
			totalATK += c.ATK + (c.ATK*c.FoilLevel*5)/100
			monCount++
		}
	}
	avgATK := 1500
	if monCount > 0 {
		avgATK = totalATK / monCount
	}

	// 8-turn Raid Battle with Shadow Game 400 burn/turn + 50% Enraged Boss Phase
	pLP := 8000
	bossATK := 1900
	if status.IsEnraged {
		bossATK += 400
	}
	totalDmg := 0
	turns := 0
	for turns < 8 && pLP > 0 {
		turns++
		hit := maxInt(500, avgATK+rand.Intn(900)-bossATK/3)
		totalDmg += hit
		pLP = maxInt(0, pLP-400-rand.Intn(650))
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Serialize daily 3-key check per account inside the transaction to prevent concurrent bypass
	if _, err := tx.Exec(ctx, `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, accountID); err != nil {
		return nil, err
	}
	var todayAttempts int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM pve_boss_attempts
		WHERE raid_id = $1 AND account_id = $2 AND created_at >= CURRENT_DATE`,
		status.RaidID, accountID).Scan(&todayAttempts); err != nil {
		return nil, err
	}
	if todayAttempts >= 3 {
		return nil, fmt.Errorf("all 3 daily Raid Keys used — return tomorrow!")
	}

	dp := int64(totalDmg / 10)
	if dp < 200 {
		dp = 200
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO pve_boss_attempts (raid_id, account_id, damage_dealt, turns_survived, dp_awarded)
		VALUES ($1, $2, $3, $4, $5)`, status.RaidID, accountID, totalDmg, turns, dp); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, dp, accountID); err != nil {
		return nil, err
	}

	// Automatically open damage-tier milestone chests (5k, 15k, 25k total damage)
	newTotal := status.MyTotalDamage + int64(totalDmg)
	var opened []string
	milestones := []struct {
		tier int
		dmg  int64
		sc   int
		ess  int64
		lbl  string
	}{
		{1, 5000, 25, 2, "Tier 1 Chest (5,000 Dmg): +25 SC, +2 Shadow Essence"},
		{2, 15000, 50, 5, "Tier 2 Chest (15,000 Dmg): +50 SC, +5 Shadow Essence"},
		{3, 25000, 100, 10, "Tier 3 Boss Slain (25,000 Dmg): +100 SC, +10 Shadow Essence"},
	}
	for _, m := range milestones {
		if newTotal >= m.dmg {
			tag, err := tx.Exec(ctx, `
				INSERT INTO pve_boss_chest_claims (raid_id, account_id, tier)
				VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, status.RaidID, accountID, m.tier)
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() > 0 {
				if _, err := tx.Exec(ctx, `
					UPDATE account_wallets SET soul_crystals = soul_crystals + $1, shadow_essence = shadow_essence + $2, updated_at = NOW()
					WHERE account_id = $3`, m.sc, m.ess, accountID); err != nil {
					return nil, err
				}
				opened = append(opened, m.lbl)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if len(opened) > 0 {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
			SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
			       'raid_milestone', $2
			FROM accounts a WHERE a.id = $1::uuid`,
			accountID, fmt.Sprintf("dealt %d DMG to %s and unlocked a Shadow Raid chest!", totalDmg, status.Name))
	}
	updatedRaid, _ := s.GetBossRaidStatus(ctx, accountID)
	return &BossRaidAttackResult{
		DamageDealt: totalDmg, TurnsSurvived: turns, EnragedHit: status.IsEnraged,
		DPAwarded: dp, ChestsOpened: opened, Raid: updatedRaid,
	}, nil
}

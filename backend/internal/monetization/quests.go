package monetization

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type DailyQuest struct {
	ID        string    `json:"id"`
	QuestType string    `json:"quest_type"`
	Category  string    `json:"category"` // "daily" | "weekly" | "monthly" | "season"
	Title     string    `json:"title"`
	Target    int       `json:"target"`
	Progress  int       `json:"progress"`
	RewardDP  int64     `json:"reward_dp"`
	RewardSC  int       `json:"reward_sc"`
	Completed bool      `json:"completed"`
	ExpiresAt time.Time `json:"expires_at"`
}

var questTitles = map[string]string{
	// Daily
	"win_duel_1":   "Win a Duel Today",
	"farm_collect": "Win a Duel Today", // legacy alias for unexpired rows created earlier today
	"pve_duel":     "Battle in Arena Duels (3x)",
	"pvp_match":    "Fight in Ranked PvP Arena",
	// Weekly
	"wk_pve_15":  "Complete 15 PvE Duels",
	"wk_pvp_5":   "Play 5 PvP Matches",
	"wk_wins_10": "Win 10 Duels",
	// Monthly
	"mo_pve_60":  "Complete 60 PvE Duels",
	"mo_pvp_20":  "Play 20 PvP Matches",
	"mo_wins_40": "Win 40 Duels",
	// Season
	"sn_pve_150":  "Season Veteran: 150 PvE Duels",
	"sn_pvp_50":   "Season Competitor: 50 PvP Matches",
	"sn_wins_100": "King of Games: 100 Wins",
}

func questCategory(qType string) string {
	switch {
	case strings.HasPrefix(qType, "wk_"):
		return "weekly"
	case strings.HasPrefix(qType, "mo_"):
		return "monthly"
	case strings.HasPrefix(qType, "sn_"):
		return "season"
	default:
		return "daily"
	}
}

func nextUTCMonday(now time.Time) time.Time {
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	daysAhead := (8 - int(d.Weekday())) % 7
	if daysAhead == 0 {
		daysAhead = 7
	}
	return d.AddDate(0, 0, daysAhead)
}

func startOfUTCWeek(now time.Time) time.Time {
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	offset := (int(d.Weekday()) + 6) % 7 // Monday = 0
	return d.AddDate(0, 0, -offset)
}

func (s *Service) GetDailyQuests(ctx context.Context, accountID string) ([]DailyQuest, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var lockDummy int
	_ = tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&lockDummy)

	now := time.Now().UTC()
	dailyExp := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	weeklyExp := nextUTCMonday(now)
	monthlyExp := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	seasonExp := now.AddDate(0, 0, 90)

	// Check which categories already have active unexpired quests
	activeTypes := map[string]bool{}
	cRows, err := tx.Query(ctx, `
		SELECT quest_type FROM daily_quests
		WHERE account_id = $1 AND expires_at > NOW()`, accountID)
	if err == nil {
		for cRows.Next() {
			var qt string
			if cRows.Scan(&qt) == nil {
				activeTypes[qt] = true
			}
		}
		cRows.Close()
	}

	type seedDef struct {
		qType  string
		target int
		dp     int64
		sc     int
		exp    time.Time
	}
	allSeeds := []seedDef{
		// Daily (rebalanced DP so boosters feel meaningful)
		{"win_duel_1", 1, 120, 10, dailyExp},
		{"pve_duel", 3, 160, 15, dailyExp},
		{"pvp_match", 1, 220, 20, dailyExp},
		// Weekly
		{"wk_pve_15", 15, 800, 40, weeklyExp},
		{"wk_pvp_5", 5, 650, 50, weeklyExp},
		{"wk_wins_10", 10, 900, 60, weeklyExp},
		// Monthly
		{"mo_pve_60", 60, 2500, 120, monthlyExp},
		{"mo_pvp_20", 20, 2200, 150, monthlyExp},
		{"mo_wins_40", 40, 3000, 180, monthlyExp},
		// Season
		{"sn_pve_150", 150, 6000, 300, seasonExp},
		{"sn_pvp_50", 50, 5500, 350, seasonExp},
		{"sn_wins_100", 100, 8000, 500, seasonExp},
	}
	if activeTypes["farm_collect"] {
		activeTypes["win_duel_1"] = true
	}
	for _, q := range allSeeds {
		if activeTypes[q.qType] {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO daily_quests (account_id, quest_type, target, progress, reward_dp, reward_sc, expires_at)
			VALUES ($1, $2, $3, 0, $4, $5, $6)`,
			accountID, q.qType, q.target, q.dp, q.sc, q.exp); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Compute live progress across daily / weekly / monthly / season windows
	utcDayStart := now.Truncate(24 * time.Hour)
	utcWeekStart := startOfUTCWeek(now)
	utcMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	utcSeasonStart := now.AddDate(0, 0, -90)

	var pveDay, pvpDay, winsDay int
	var pveWk, pvpWk, winsWk int
	var pveMo, pvpMo, winsMo int
	var pveSn, pvpSn, winsSn int

	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pve_farm' AND created_at >= $2`, accountID, utcDayStart).Scan(&pveDay)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at >= $2`, accountID, utcDayStart).Scan(&pvpDay)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND player_won = TRUE AND created_at >= $2`, accountID, utcDayStart).Scan(&winsDay)

	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pve_farm' AND created_at >= $2`, accountID, utcWeekStart).Scan(&pveWk)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at >= $2`, accountID, utcWeekStart).Scan(&pvpWk)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND player_won = TRUE AND created_at >= $2`, accountID, utcWeekStart).Scan(&winsWk)

	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pve_farm' AND created_at >= $2`, accountID, utcMonthStart).Scan(&pveMo)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at >= $2`, accountID, utcMonthStart).Scan(&pvpMo)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND player_won = TRUE AND created_at >= $2`, accountID, utcMonthStart).Scan(&winsMo)

	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pve_farm' AND created_at >= $2`, accountID, utcSeasonStart).Scan(&pveSn)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at >= $2`, accountID, utcSeasonStart).Scan(&pvpSn)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND player_won = TRUE AND created_at >= $2`, accountID, utcSeasonStart).Scan(&winsSn)

	rows, err := s.db.Query(ctx, `
		SELECT id, quest_type, target, progress, reward_dp, reward_sc, completed, expires_at
		FROM daily_quests
		WHERE account_id = $1 AND expires_at > NOW()
		ORDER BY created_at ASC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liveMap := map[string]int{
		"pve_duel":     pveDay,
		"pvp_match":    pvpDay,
		"win_duel_1":   winsDay,
		"farm_collect": winsDay,
		"wk_pve_15":    pveWk,
		"wk_pvp_5":     pvpWk,
		"wk_wins_10":   winsWk,
		"mo_pve_60":    pveMo,
		"mo_pvp_20":    pvpMo,
		"mo_wins_40":   winsMo,
		"sn_pve_150":   pveSn,
		"sn_pvp_50":    pvpSn,
		"sn_wins_100":  winsSn,
	}

	var quests []DailyQuest
	for rows.Next() {
		var q DailyQuest
		if err := rows.Scan(&q.ID, &q.QuestType, &q.Target, &q.Progress, &q.RewardDP, &q.RewardSC, &q.Completed, &q.ExpiresAt); err != nil {
			return nil, err
		}
		q.Category = questCategory(q.QuestType)
		q.Title = questTitles[q.QuestType]
		if q.Title == "" {
			q.Title = q.QuestType
		}
		if live, ok := liveMap[q.QuestType]; ok && live > q.Progress {
			q.Progress = live
		}
		if q.Progress > q.Target {
			q.Progress = q.Target
		}
		quests = append(quests, q)
	}
	return quests, nil
}

func (s *Service) ClaimDailyQuest(ctx context.Context, accountID, questID string) (*DailyQuest, error) {
	quests, err := s.GetDailyQuests(ctx, accountID)
	if err != nil {
		return nil, err
	}
	var target *DailyQuest
	for i := range quests {
		if quests[i].ID == questID {
			target = &quests[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("mission not found")
	}
	if target.Completed {
		return nil, fmt.Errorf("mission already claimed")
	}
	if target.Progress < target.Target {
		return nil, fmt.Errorf("mission not completed yet (%d/%d)", target.Progress, target.Target)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE daily_quests SET completed = TRUE, progress = target
		WHERE id = $1 AND account_id = $2 AND completed = FALSE`, questID, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("mission already claimed")
	}

	var scAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, updated_at = NOW()
		WHERE account_id = $3 RETURNING soul_crystals`,
		target.RewardDP, target.RewardSC, accountID,
	).Scan(&scAfter); err != nil {
		return nil, err
	}

	if target.RewardSC > 0 {
		_, _ = tx.Exec(ctx, `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
			VALUES ($1, $2, $3, $4)`,
			accountID, target.RewardSC, scAfter, "quest_"+target.QuestType)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	target.Completed = true
	return target, nil
}

func (h *Handler) GetDailyQuests(c *fiber.Ctx) error {
	quests, err := h.svc.GetDailyQuests(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"quests": quests})
}

func (h *Handler) ClaimDailyQuest(c *fiber.Ctx) error {
	q, err := h.svc.ClaimDailyQuest(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"quest": q})
}

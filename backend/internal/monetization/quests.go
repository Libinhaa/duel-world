package monetization

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

type DailyQuest struct {
	ID        string    `json:"id"`
	QuestType string    `json:"quest_type"`
	Title     string    `json:"title"`
	Target    int       `json:"target"`
	Progress  int       `json:"progress"`
	RewardDP  int64     `json:"reward_dp"`
	RewardSC  int       `json:"reward_sc"`
	Completed bool      `json:"completed"`
	ExpiresAt time.Time `json:"expires_at"`
}

var questTitles = map[string]string{
	"farm_collect": "Collect Idle Farm Rewards",
	"pve_duel":     "Battle in PvE Auto-Duel",
	"pvp_match":    "Fight in Ranked PvP Arena",
}

func (s *Service) GetDailyQuests(ctx context.Context, accountID string) ([]DailyQuest, error) {
	// Atomically seed today's 3 quests under a per-account wallet lock (prevents duplicate quests on concurrent calls)
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var lockDummy int
	_ = tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&lockDummy)

	var count int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM daily_quests
		WHERE account_id = $1 AND expires_at > NOW()`, accountID).Scan(&count)

	if count == 0 {
		// Anchor expiry to next UTC midnight
		now := time.Now().UTC()
		exp := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
		seeds := []struct {
			qType  string
			target int
			dp     int64
			sc     int
		}{
			{"farm_collect", 1, 300, 10},
			{"pve_duel", 1, 400, 15},
			{"pvp_match", 1, 500, 25},
		}
		for _, q := range seeds {
			_, _ = tx.Exec(ctx, `
				INSERT INTO daily_quests (account_id, quest_type, target, progress, reward_dp, reward_sc, expires_at)
				VALUES ($1, $2, $3, 0, $4, $5, $6)`,
				accountID, q.qType, q.target, q.dp, q.sc, exp)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Compute live progress anchored to UTC midnight today
	utcDayStart := time.Now().UTC().Truncate(24 * time.Hour)
	var pveToday, pvpToday, farmToday int
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pve_farm' AND created_at >= $2`, accountID, utcDayStart).Scan(&pveToday)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at >= $2`, accountID, utcDayStart).Scan(&pvpToday)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM player_farm_sessions WHERE account_id = $1 AND last_collected >= $2 AND last_collected > started_at + INTERVAL '5 seconds'`, accountID, utcDayStart).Scan(&farmToday)

	rows, err := s.db.Query(ctx, `
		SELECT id, quest_type, target, progress, reward_dp, reward_sc, completed, expires_at
		FROM daily_quests
		WHERE account_id = $1 AND expires_at > NOW()
		ORDER BY created_at ASC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quests []DailyQuest
	for rows.Next() {
		var q DailyQuest
		if err := rows.Scan(&q.ID, &q.QuestType, &q.Target, &q.Progress, &q.RewardDP, &q.RewardSC, &q.Completed, &q.ExpiresAt); err != nil {
			return nil, err
		}
		q.Title = questTitles[q.QuestType]
		if q.Title == "" {
			q.Title = q.QuestType
		}
		switch q.QuestType {
		case "pve_duel":
			if pveToday > q.Progress {
				q.Progress = pveToday
			}
		case "pvp_match":
			if pvpToday > q.Progress {
				q.Progress = pvpToday
			}
		case "farm_collect":
			if farmToday > q.Progress {
				q.Progress = farmToday
			}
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
		return nil, fmt.Errorf("daily quest not found")
	}
	if target.Completed {
		return nil, fmt.Errorf("quest already claimed")
	}
	if target.Progress < target.Target {
		return nil, fmt.Errorf("quest not completed yet (%d/%d)", target.Progress, target.Target)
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
		return nil, fmt.Errorf("quest already claimed")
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
			accountID, target.RewardSC, scAfter, "daily_quest_"+target.QuestType)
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

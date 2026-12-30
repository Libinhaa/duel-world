package monetization

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	PassMaxLevel   = 30
	PassXPPerLevel = 250
	PassGoldCostSC = 600
	PassShadCostSC = 1100
)

type PassReward struct {
	Type   string `json:"type"` // "dp" | "sc" | "dust" | "essence" | "card" | "foil_card"
	Amount int64  `json:"amount"`
	Label  string `json:"label"`
	Icon   string `json:"icon"`
}

type PassTierView struct {
	Level          int        `json:"level"`
	XPRequired     int        `json:"xp_required"`
	Unlocked       bool       `json:"unlocked"`
	FreeReward     PassReward `json:"free_reward"`
	PremiumReward  PassReward `json:"premium_reward"`
	FreeClaimed    bool       `json:"free_claimed"`
	PremiumClaimed bool       `json:"premium_claimed"`
}

type BattlePassOverview struct {
	Season         int            `json:"season"`
	Tier           string         `json:"tier"` // "free" | "gold" | "shadow"
	IsPremium      bool           `json:"is_premium"`
	XP             int            `json:"xp"`
	Level          int            `json:"level"`
	XPInLevel      int            `json:"xp_in_level"`
	XPPerLevel     int            `json:"xp_per_level"`
	MaxLevel       int            `json:"max_level"`
	ClaimableCount int            `json:"claimable_count"`
	GoldCostSC     int            `json:"gold_cost_sc"`
	ShadowCostSC   int            `json:"shadow_cost_sc"`
	ExpiresAt      *time.Time     `json:"expires_at,omitempty"`
	Tiers          []PassTierView `json:"tiers"`
}

func buildSeason1Tiers() []PassTierView {
	out := make([]PassTierView, 0, PassMaxLevel)
	for lvl := 1; lvl <= PassMaxLevel; lvl++ {
		var freeR, premR PassReward
		switch {
		case lvl%10 == 0:
			freeR = PassReward{Type: "card", Amount: 1, Label: "Random Card", Icon: "🎴"}
			premR = PassReward{Type: "card", Amount: 1, Label: "Bonus Card", Icon: "🌟"}
		case lvl == 15:
			freeR = PassReward{Type: "sc", Amount: 25, Label: "25 SC", Icon: "💎"}
			premR = PassReward{Type: "card", Amount: 1, Label: "Bonus Card", Icon: "🌟"}
		case lvl%5 == 0:
			freeR = PassReward{Type: "sc", Amount: 20, Label: "20 SC", Icon: "💎"}
			premR = PassReward{Type: "sc", Amount: 60, Label: "60 SC", Icon: "💎"}
		case lvl%3 == 0:
			freeR = PassReward{Type: "dust", Amount: 40 + int64(lvl*5), Label: fmt.Sprintf("%d Dust", 40+lvl*5), Icon: "✨"}
			premR = PassReward{Type: "dust", Amount: 120 + int64(lvl*12), Label: fmt.Sprintf("%d Dust", 120+lvl*12), Icon: "✨"}
		case lvl%2 == 0:
			freeR = PassReward{Type: "dp", Amount: 100 + int64(lvl*15), Label: fmt.Sprintf("%d DP", 100+lvl*15), Icon: "🪙"}
			premR = PassReward{Type: "dust", Amount: 100 + int64(lvl*10), Label: fmt.Sprintf("%d Dust", 100+lvl*10), Icon: "✨"}
		default:
			freeR = PassReward{Type: "dp", Amount: 80 + int64(lvl*12), Label: fmt.Sprintf("%d DP", 80+lvl*12), Icon: "🪙"}
			premR = PassReward{Type: "dp", Amount: 250 + int64(lvl*25), Label: fmt.Sprintf("%d DP", 250+lvl*25), Icon: "💰"}
		}
		out = append(out, PassTierView{
			Level:         lvl,
			XPRequired:    lvl * PassXPPerLevel,
			FreeReward:    freeR,
			PremiumReward: premR,
		})
	}
	return out
}

func (s *Service) computeBattlePassXP(ctx context.Context, accountID string) int {
	var storedXP int
	_ = s.db.QueryRow(ctx, `
		SELECT xp FROM duel_pass_progress WHERE account_id = $1 AND season = $2`,
		accountID, currentSeason).Scan(&storedXP)
	var duels int
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM duel_logs WHERE account_id = $1`, accountID).Scan(&duels)
	return storedXP + duels*40
}

func (s *Service) GetBattlePassOverview(ctx context.Context, accountID string) (*BattlePassOverview, error) {
	status, _ := s.GetDuelPass(ctx, accountID)
	tier := "free"
	var exp *time.Time
	if status != nil {
		tier = status.Tier
		exp = status.ExpiresAt
	}
	isPrem := tier == "gold" || tier == "shadow"
	xp := s.computeBattlePassXP(ctx, accountID)
	lvl := xp / PassXPPerLevel
	if lvl > PassMaxLevel {
		lvl = PassMaxLevel
	}
	xpInLvl := xp % PassXPPerLevel
	if lvl == PassMaxLevel {
		xpInLvl = PassXPPerLevel
	}

	claimedFree := map[int]bool{}
	claimedPrem := map[int]bool{}
	if rows, err := s.db.Query(ctx, `
		SELECT level, track FROM duel_pass_claims WHERE account_id = $1 AND season = $2`,
		accountID, currentSeason); err == nil {
		defer rows.Close()
		for rows.Next() {
			var lv int
			var tr string
			if rows.Scan(&lv, &tr) == nil {
				if tr == "free" {
					claimedFree[lv] = true
				} else if tr == "premium" {
					claimedPrem[lv] = true
				}
			}
		}
	}

	tiers := buildSeason1Tiers()
	claimable := 0
	for i := range tiers {
		t := &tiers[i]
		t.Unlocked = lvl >= t.Level
		t.FreeClaimed = claimedFree[t.Level]
		t.PremiumClaimed = claimedPrem[t.Level]
		if t.Unlocked && !t.FreeClaimed {
			claimable++
		}
		if t.Unlocked && isPrem && !t.PremiumClaimed {
			claimable++
		}
	}

	return &BattlePassOverview{
		Season:         currentSeason,
		Tier:           tier,
		IsPremium:      isPrem,
		XP:             xp,
		Level:          lvl,
		XPInLevel:      xpInLvl,
		XPPerLevel:     PassXPPerLevel,
		MaxLevel:       PassMaxLevel,
		ClaimableCount: claimable,
		GoldCostSC:     PassGoldCostSC,
		ShadowCostSC:   PassShadCostSC,
		ExpiresAt:      exp,
		Tiers:          tiers,
	}, nil
}

func (s *Service) ClaimBattlePassReward(ctx context.Context, accountID string, level int, track string) (*BattlePassOverview, string, error) {
	if level < 1 || level > PassMaxLevel {
		return nil, "", fmt.Errorf("invalid battle pass level")
	}
	if track != "free" && track != "premium" {
		return nil, "", fmt.Errorf("track must be 'free' or 'premium'")
	}
	ov, err := s.GetBattlePassOverview(ctx, accountID)
	if err != nil {
		return nil, "", err
	}
	if ov.Level < level {
		return nil, "", fmt.Errorf("level %d is not unlocked yet", level)
	}
	if track == "premium" && !ov.IsPremium {
		return nil, "", fmt.Errorf("Gold or Shadow Pass required for premium rewards")
	}

	reward := ov.Tiers[level-1].FreeReward
	if track == "premium" {
		reward = ov.Tiers[level-1].PremiumReward
	}
	mult := int64(1)
	if track == "premium" && ov.Tier == "shadow" && reward.Type != "card" && reward.Type != "foil_card" {
		mult = 2 // Shadow Pass doubles numeric premium track rewards!
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO duel_pass_claims (account_id, season, level, track)
		VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		accountID, currentSeason, level, track)
	if err != nil {
		return nil, "", err
	}
	if tag.RowsAffected() == 0 {
		return nil, "", fmt.Errorf("reward already claimed")
	}

	amt := reward.Amount * mult
	summary := reward.Label
	switch reward.Type {
	case "dp":
		_, err = tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, amt, accountID)
		summary = fmt.Sprintf("+%d DP", amt)
	case "sc":
		var bal int
		err = tx.QueryRow(ctx, `UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW() WHERE account_id = $2 RETURNING soul_crystals`, amt, accountID).Scan(&bal)
		if err == nil {
			_, _ = tx.Exec(ctx, `INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason) VALUES ($1, $2, $3, $4)`,
				accountID, amt, bal, fmt.Sprintf("battlepass_s%d_l%d_%s", currentSeason, level, track))
		}
		summary = fmt.Sprintf("+%d SC", amt)
	case "dust":
		_, err = tx.Exec(ctx, `UPDATE account_wallets SET card_dust = card_dust + $1, updated_at = NOW() WHERE account_id = $2`, amt, accountID)
		summary = fmt.Sprintf("+%d Card Dust", amt)
	case "essence":
		_, err = tx.Exec(ctx, `UPDATE account_wallets SET shadow_essence = shadow_essence + $1, updated_at = NOW() WHERE account_id = $2`, amt, accountID)
		summary = fmt.Sprintf("+%d Shadow Essence", amt)
	case "card", "foil_card":
		var cid int64
		var cname, crarity string
		if err = tx.QueryRow(ctx, `
			SELECT c.id, c.name, COALESCE(csm.set_rarity, 'Common')
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE
			ORDER BY (
				CASE
					WHEN csm.set_rarity ILIKE '%Secret%' OR csm.set_rarity ILIKE '%Ultimate%' THEN RANDOM() * 0.12
					WHEN csm.set_rarity ILIKE '%Ultra%' THEN RANDOM() * 0.28
					WHEN csm.set_rarity ILIKE '%Super%' THEN RANDOM() * 0.55
					WHEN csm.set_rarity ILIKE '%Rare%' THEN RANDOM() * 0.85
					ELSE RANDOM()
				END
			) DESC
			LIMIT 1`).Scan(&cid, &cname, &crarity); err != nil {
			return nil, "", err
		}
		utag, uErr := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, cid)
		if uErr != nil {
			return nil, "", uErr
		}
		if utag.RowsAffected() == 0 {
			_, err = tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable) VALUES ($1, $2, 1, 0, TRUE)`, accountID, cid)
		}
		summary = fmt.Sprintf("🎴 %s [%s]", cname, crarity)
	}
	if err != nil {
		return nil, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}
	updated, err := s.GetBattlePassOverview(ctx, accountID)
	return updated, summary, err
}

func (s *Service) ClaimAllBattlePassRewards(ctx context.Context, accountID string) (*BattlePassOverview, int, []string, error) {
	ov, err := s.GetBattlePassOverview(ctx, accountID)
	if err != nil {
		return nil, 0, nil, err
	}
	claimed := 0
	var summaries []string
	var lastErr error
	for _, t := range ov.Tiers {
		if !t.Unlocked {
			continue
		}
		if !t.FreeClaimed {
			if _, sum, err := s.ClaimBattlePassReward(ctx, accountID, t.Level, "free"); err == nil {
				claimed++
				summaries = append(summaries, sum)
			} else {
				lastErr = err
				log.Printf("[battlepass] claim-all free failed acct=%s lvl=%d err=%v", accountID, t.Level, err)
			}
		}
		if ov.IsPremium && !t.PremiumClaimed {
			if _, sum, err := s.ClaimBattlePassReward(ctx, accountID, t.Level, "premium"); err == nil {
				claimed++
				summaries = append(summaries, sum)
			} else {
				lastErr = err
				log.Printf("[battlepass] claim-all premium failed acct=%s lvl=%d err=%v", accountID, t.Level, err)
			}
		}
	}
	if claimed == 0 && lastErr != nil {
		return nil, 0, nil, lastErr
	}
	updated, err := s.GetBattlePassOverview(ctx, accountID)
	return updated, claimed, summaries, err
}

// BuyBattlePassWithSC unlocks Gold or Shadow Pass using Soul Crystals (no Stripe required).
func (s *Service) BuyBattlePassWithSC(ctx context.Context, accountID, tier string) (*BattlePassOverview, int, error) {
	var cost, bonusSC int
	switch tier {
	case "gold":
		cost, bonusSC = PassGoldCostSC, 150
	case "shadow":
		cost, bonusSC = PassShadCostSC, 300
	default:
		return nil, 0, fmt.Errorf("tier must be 'gold' or 'shadow'")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	// Serialize concurrent pass purchases on the player's wallet row
	var walletLock int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM account_wallets WHERE account_id = $1::uuid FOR UPDATE`, accountID).Scan(&walletLock); err != nil {
		return nil, 0, fmt.Errorf("wallet not found")
	}

	var existing int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM duel_pass_subscriptions
		WHERE account_id = $1 AND season = $2 AND is_active = TRUE AND expires_at > NOW() AND tier = $3`,
		accountID, currentSeason, tier).Scan(&existing)
	if existing > 0 {
		return nil, 0, fmt.Errorf("you already own the %s Battle Pass for Season %d", tier, currentSeason)
	}

	var balAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals - $1 + $2, updated_at = NOW()
		WHERE account_id = $3 AND soul_crystals >= $1
		RETURNING soul_crystals`, cost, bonusSC, accountID).Scan(&balAfter); err != nil {
		return nil, 0, fmt.Errorf("insufficient Soul Crystals (need %d SC)", cost)
	}

	expires := time.Now().Add(90 * 24 * time.Hour)
	subID := "sc_pass_" + uuid.New().String()[:10]
	_, _ = tx.Exec(ctx, `UPDATE duel_pass_subscriptions SET is_active = FALSE WHERE account_id = $1 AND season = $2`, accountID, currentSeason)
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_pass_subscriptions (account_id, tier, season, stripe_subscription_id, expires_at, is_active)
		VALUES ($1, $2, $3, $4, $5, TRUE)`, accountID, tier, currentSeason, subID, expires); err != nil {
		return nil, 0, err
	}
	_, _ = tx.Exec(ctx, `
		INSERT INTO duel_pass_progress (account_id, season, xp, tier_reached)
		VALUES ($1, $2, 0, 1) ON CONFLICT (account_id, season) DO NOTHING`, accountID, currentSeason)
	_, _ = tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
		VALUES ($1, $2, $3, $4, $5)`, accountID, bonusSC-cost, balAfter, "duel_pass_sc_"+tier, subID)

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	ov, err := s.GetBattlePassOverview(ctx, accountID)
	return ov, balAfter, err
}

// ==================== BATTLE PASS FIBER HANDLERS ====================

func (h *Handler) GetBattlePassTiers(c *fiber.Ctx) error {
	ov, err := h.svc.GetBattlePassOverview(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"pass": ov})
}

func (h *Handler) ClaimBattlePass(c *fiber.Ctx) error {
	var req struct {
		Level int    `json:"level"`
		Track string `json:"track"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	ov, summary, err := h.svc.ClaimBattlePassReward(c.Context(), c.Locals("account_id").(string), req.Level, req.Track)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"pass": ov, "reward_summary": summary})
}

func (h *Handler) ClaimAllBattlePass(c *fiber.Ctx) error {
	ov, cnt, summaries, err := h.svc.ClaimAllBattlePassRewards(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"pass": ov, "claimed_count": cnt, "summaries": summaries})
}

func (h *Handler) BuyBattlePassSC(c *fiber.Ctx) error {
	var req struct {
		Tier string `json:"tier"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	ov, bal, err := h.svc.BuyBattlePassWithSC(c.Context(), c.Locals("account_id").(string), req.Tier)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"pass": ov, "soul_crystals": bal})
}

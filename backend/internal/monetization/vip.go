package monetization

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

type VIPTierInfo struct {
	Level              int     `json:"level"`
	Name               string  `json:"name"`
	RequiredPoints     int     `json:"required_points"`
	FarmSpeedMult      float64 `json:"farm_speed_mult"`
	OfflineCapHours    int     `json:"offline_cap_hours"`
	OfflineCooldownMin int     `json:"offline_cooldown_min"`
	DPBonusPct         int     `json:"dp_bonus_pct"`
	XPBonusPct         int     `json:"xp_bonus_pct"`
	DropBonusPct       int     `json:"drop_bonus_pct"`
	MarketTaxPct       int     `json:"market_tax_pct"`
	ShopDiscountPct    int     `json:"shop_discount_pct"`
	AutoBgStepMs       int     `json:"auto_bg_step_ms"`
	AutoFarmLoop       bool    `json:"autofarm_loop"`
	AutoCollectIdle    bool    `json:"auto_collect_idle"`
	LoopSpeedMs        int     `json:"loop_speed_ms"`
	PerksSummary       string  `json:"perks_summary"`
}

var (
	FreeTierInfo = VIPTierInfo{
		Level: 0, Name: "Free Duelist",
		FarmSpeedMult: 1.0, OfflineCapHours: 12, OfflineCooldownMin: 30,
		DPBonusPct: 0, XPBonusPct: 0, DropBonusPct: 0,
		MarketTaxPct: 5, ShopDiscountPct: 0, AutoBgStepMs: 850,
		PerksSummary: "1.0x Offline Farm • 12h Cap • 30m Collect • 5% Market Tax",
	}
	ActiveVIPTierInfo = VIPTierInfo{
		Level: 3, Name: "VIP Duelist",
		FarmSpeedMult: 2.0, OfflineCapHours: 36, OfflineCooldownMin: 15,
		DPBonusPct: 30, XPBonusPct: 35, DropBonusPct: 20,
		MarketTaxPct: 2, ShopDiscountPct: 20, AutoBgStepMs: 500,
		AutoCollectIdle: true,
		PerksSummary:    "2.0x Offline Farm • 36h Cap • 15m Collect • +30% DP • +35% XP • +20% Drops • 2% Market Tax • 20% Boost Discount",
	}
	VIPTiers = []VIPTierInfo{FreeTierInfo, ActiveVIPTierInfo}
)

func ComputeVIPLevel(points int) VIPTierInfo {
	if points >= 100 {
		return ActiveVIPTierInfo
	}
	return FreeTierInfo
}

type VIPPassOffer struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	DurationDay int    `json:"duration_days"`
	CostSC      int    `json:"cost_sc"`
	Level       int    `json:"level"`
	Badge       string `json:"badge"`
	DiscountPct int    `json:"discount_pct,omitempty"`
}

var VIPPasses = []VIPPassOffer{
	{Code: "vip_7d", Name: "VIP 7 Days", DurationDay: 7, CostSC: 150, Level: 3, Badge: "Starter", DiscountPct: 0},
	{Code: "vip_30d", Name: "VIP 30 Days", DurationDay: 30, CostSC: 450, Level: 3, Badge: "Popular • -25%", DiscountPct: 25},
	{Code: "vip_90d", Name: "VIP 90 Days", DurationDay: 90, CostSC: 1100, Level: 3, Badge: "Best Value • -43%", DiscountPct: 43},
}

type VIPStatus struct {
	VIPLevel           int            `json:"vip_level"`
	TierName           string         `json:"tier_name"`
	VIPPoints          int            `json:"vip_points"`
	NextTierPoints     int            `json:"next_tier_points"`
	IsActive           bool           `json:"is_active"`
	ExpiresAt          *time.Time     `json:"expires_at,omitempty"`
	DaysRemaining      int            `json:"days_remaining"`
	FarmSpeedMult      float64        `json:"farm_speed_mult"`
	OfflineCapHours    int            `json:"offline_cap_hours"`
	OfflineCooldownMin int            `json:"offline_cooldown_min"`
	DPBonusPct         int            `json:"dp_bonus_pct"`
	XPBonusPct         int            `json:"xp_bonus_pct"`
	DropBonusPct       int            `json:"drop_bonus_pct"`
	MarketTaxPct       int            `json:"market_tax_pct"`
	ShopDiscountPct    int            `json:"shop_discount_pct"`
	AutoBgStepMs       int            `json:"auto_bg_step_ms"`
	AutoFarmUnlocked   bool           `json:"autofarm_unlocked"`
	AutoFarmEnabled    bool           `json:"autofarm_enabled"`
	AutoCollect        bool           `json:"auto_collect"`
	LoopSpeedMs        int            `json:"loop_speed_ms"`
	CanDailyClaim      bool           `json:"can_daily_claim"`
	Passes             []VIPPassOffer `json:"passes"`
	Tiers              []VIPTierInfo  `json:"tiers"`
}

func (s *Service) GetVIPStatus(ctx context.Context, accountID string) (*VIPStatus, error) {
	_, _ = s.db.Exec(ctx, `INSERT INTO player_vip (account_id) VALUES ($1) ON CONFLICT DO NOTHING`, accountID)

	var pts, storedLvl int
	var afEnabled, autoCol bool
	var lastClaim, expiresAt *time.Time
	err := s.db.QueryRow(ctx, `
		SELECT vip_points, vip_level, autofarm_enabled, auto_collect, last_daily_vip_claim, vip_expires_at
		FROM player_vip WHERE account_id = $1`, accountID,
	).Scan(&pts, &storedLvl, &afEnabled, &autoCol, &lastClaim, &expiresAt)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	isActive := expiresAt != nil && expiresAt.After(now)
	daysRem := 0
	if isActive {
		daysRem = int(expiresAt.Sub(now).Hours()/24) + 1
	}

	// Unified temporary VIP: if active, grant full VIP Duelist perks; otherwise Free Duelist.
	tier := FreeTierInfo
	if isActive {
		tier = ActiveVIPTierInfo
	}

	canClaim := isActive && (lastClaim == nil || time.Since(*lastClaim) >= 24*time.Hour)

	return &VIPStatus{
		VIPLevel:           tier.Level,
		TierName:           tier.Name,
		VIPPoints:          pts,
		NextTierPoints:     0,
		IsActive:           isActive,
		ExpiresAt:          expiresAt,
		DaysRemaining:      daysRem,
		FarmSpeedMult:      tier.FarmSpeedMult,
		OfflineCapHours:    tier.OfflineCapHours,
		OfflineCooldownMin: tier.OfflineCooldownMin,
		DPBonusPct:         tier.DPBonusPct,
		XPBonusPct:         tier.XPBonusPct,
		DropBonusPct:       tier.DropBonusPct,
		MarketTaxPct:       tier.MarketTaxPct,
		ShopDiscountPct:    tier.ShopDiscountPct,
		AutoBgStepMs:       tier.AutoBgStepMs,
		AutoFarmUnlocked:   false,
		AutoFarmEnabled:    false,
		AutoCollect:        autoCol && tier.AutoCollectIdle,
		LoopSpeedMs:        0,
		CanDailyClaim:      canClaim,
		Passes:             VIPPasses,
		Tiers:              VIPTiers,
	}, nil
}

// ActivateVIPPass purchases or extends a time-based VIP subscription using Soul Crystals.
func (s *Service) ActivateVIPPass(ctx context.Context, accountID, passCode string) (*VIPStatus, int, error) {
	var offer *VIPPassOffer
	for i := range VIPPasses {
		if VIPPasses[i].Code == passCode {
			offer = &VIPPasses[i]
			break
		}
	}
	if offer == nil {
		return nil, 0, fmt.Errorf("unknown VIP pass %q (choose vip_7d, vip_30d, or vip_90d)", passCode)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var balAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
		WHERE account_id = $2 AND soul_crystals >= $1
		RETURNING soul_crystals`, offer.CostSC, accountID).Scan(&balAfter); err != nil {
		return nil, 0, fmt.Errorf("insufficient Soul Crystals (need %d SC)", offer.CostSC)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO player_vip (account_id) VALUES ($1) ON CONFLICT DO NOTHING`, accountID); err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE player_vip
		SET vip_level = GREATEST(vip_level, $1),
		    vip_expires_at = GREATEST(NOW(), COALESCE(vip_expires_at, NOW())) + make_interval(days => $2),
		    updated_at = NOW()
		WHERE account_id = $3`, offer.Level, offer.DurationDay, accountID); err != nil {
		return nil, 0, err
	}
	tier := ActiveVIPTierInfo
	if _, err := tx.Exec(ctx, `
		UPDATE player_farm_sessions
		SET offline_cap_hours = GREATEST(offline_cap_hours, $1),
		    speed_multiplier = GREATEST(speed_multiplier, $2)
		WHERE account_id = $3 AND is_active = TRUE`,
		tier.OfflineCapHours, tier.FarmSpeedMult, accountID); err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, $4)`, accountID, -offer.CostSC, balAfter, "vip_pass_"+offer.Code); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	st, err := s.GetVIPStatus(ctx, accountID)
	return st, balAfter, err
}

// UpgradeVIP spends Soul Crystals (1 SC = 1 VIP Point) to advance VIP Tier and immediately
// applies the new speed multiplier & offline cap to any active farm session.
func (s *Service) UpgradeVIP(ctx context.Context, accountID string, scAmount int) (*VIPStatus, int, error) {
	if scAmount < 50 || scAmount > 5000 {
		return nil, 0, fmt.Errorf("spend between 50 and 5000 Soul Crystals to upgrade VIP")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var balAfter int
	err = tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
		WHERE account_id = $2 AND soul_crystals >= $1
		RETURNING soul_crystals`, scAmount, accountID,
	).Scan(&balAfter)
	if err != nil {
		return nil, 0, fmt.Errorf("insufficient Soul Crystals (need %d SC)", scAmount)
	}

	_, _ = tx.Exec(ctx, `INSERT INTO player_vip (account_id) VALUES ($1) ON CONFLICT DO NOTHING`, accountID)
	var newPts int
	if err := tx.QueryRow(ctx, `
		UPDATE player_vip SET vip_points = vip_points + $1, updated_at = NOW()
		WHERE account_id = $2 RETURNING vip_points`, scAmount, accountID,
	).Scan(&newPts); err != nil {
		return nil, 0, err
	}

	tier := ComputeVIPLevel(newPts)
	if _, err := tx.Exec(ctx, `
		UPDATE player_vip SET vip_level = $1, auto_collect = $2, updated_at = NOW()
		WHERE account_id = $3`, tier.Level, tier.AutoCollectIdle, accountID); err != nil {
		return nil, 0, err
	}

	// Immediately upgrade active farm session cap & base speed
	_, _ = tx.Exec(ctx, `
		UPDATE player_farm_sessions
		SET offline_cap_hours = GREATEST(offline_cap_hours, $1),
		    speed_multiplier = GREATEST(speed_multiplier, $2)
		WHERE account_id = $3 AND is_active = TRUE`,
		tier.OfflineCapHours, tier.FarmSpeedMult, accountID)

	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, 'vip_upgrade')`, accountID, -scAmount, balAfter); err != nil {
		return nil, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	st, err := s.GetVIPStatus(ctx, accountID)
	return st, balAfter, err
}

func (s *Service) ToggleVIPAutoFarm(ctx context.Context, accountID string, enabled bool) (*VIPStatus, error) {
	return nil, fmt.Errorf("VIP Auto-Farm is currently disabled and reserved for a future VIP feature")
}

func (s *Service) ClaimDailyVIP(ctx context.Context, accountID string) (*VIPStatus, int64, int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, `INSERT INTO player_vip (account_id) VALUES ($1) ON CONFLICT DO NOTHING`, accountID)
	var lastClaim, expiresAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT last_daily_vip_claim, vip_expires_at FROM player_vip WHERE account_id = $1 FOR UPDATE`, accountID,
	).Scan(&lastClaim, &expiresAt); err != nil {
		return nil, 0, 0, err
	}
	if expiresAt == nil || !expiresAt.After(time.Now()) {
		return nil, 0, 0, fmt.Errorf("activate a VIP pass to claim daily VIP rewards")
	}
	if lastClaim != nil && time.Since(*lastClaim) < 24*time.Hour {
		return nil, 0, 0, fmt.Errorf("daily VIP check-in already claimed in the last 24 hours")
	}

	const (
		dpReward   = int64(150)
		scReward   = 10
		dustReward = int64(50)
	)

	if _, err := tx.Exec(ctx, `
		UPDATE player_vip SET last_daily_vip_claim = NOW(), updated_at = NOW()
		WHERE account_id = $1`, accountID); err != nil {
		return nil, 0, 0, err
	}
	var scAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1,
		    soul_crystals = soul_crystals + $2,
		    card_dust = card_dust + $3,
		    updated_at = NOW()
		WHERE account_id = $4
		RETURNING soul_crystals`, dpReward, scReward, dustReward, accountID).Scan(&scAfter); err != nil {
		return nil, 0, 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, 'vip_daily_checkin')`,
		accountID, scReward, scAfter); err != nil {
		return nil, 0, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, 0, err
	}
	st, err := s.GetVIPStatus(ctx, accountID)
	return st, dpReward, scReward, err
}

// ==================== VIP FIBER HANDLERS ====================

func (h *Handler) GetVIPStatus(c *fiber.Ctx) error {
	st, err := h.svc.GetVIPStatus(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"vip": st})
}

func (h *Handler) UpgradeVIP(c *fiber.Ctx) error {
	var req struct {
		SCAmount int `json:"sc_amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, bal, err := h.svc.UpgradeVIP(c.Context(), c.Locals("account_id").(string), req.SCAmount)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"vip": st, "soul_crystals": bal})
}

func (h *Handler) ToggleVIPAutoFarm(c *fiber.Ctx) error {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, err := h.svc.ToggleVIPAutoFarm(c.Context(), c.Locals("account_id").(string), req.Enabled)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"vip": st})
}

func (h *Handler) ActivateVIPPass(c *fiber.Ctx) error {
	var req struct {
		PassCode string `json:"pass_code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, bal, err := h.svc.ActivateVIPPass(c.Context(), c.Locals("account_id").(string), req.PassCode)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"vip": st, "soul_crystals": bal})
}

func (h *Handler) ClaimDailyVIP(c *fiber.Ctx) error {
	st, dp, sc, err := h.svc.ClaimDailyVIP(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"vip": st, "dp_awarded": dp, "sc_awarded": sc, "vip_points_awarded": 25})
}

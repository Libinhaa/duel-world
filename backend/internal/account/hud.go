package account

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

type HUDSnapshot struct {
	AccountID         string     `json:"account_id"`
	DuelistID         int64      `json:"duelist_id"`
	Username          string     `json:"username"`
	IsAlt             bool       `json:"is_alt"`
	DuelistLevel      int        `json:"duelist_level"`
	DuelistXP         int64      `json:"duelist_xp"`
	XPToNextLevel     int64      `json:"xp_to_next_level"`
	RankTier          string     `json:"rank_tier"`
	RankDivision      int        `json:"rank_division"`
	RankPoints        int        `json:"rank_points"`
	TotalWins         int64      `json:"total_wins"`
	TotalLosses       int64      `json:"total_losses"`
	DuelPoints        int64      `json:"duel_points"`
	SoulCrystals      int64      `json:"soul_crystals"`
	CardDust          int64      `json:"card_dust"`
	CardFragments     int64      `json:"card_fragments"`
	ShadowEssence     int64      `json:"shadow_essence"`
	RMTUSDCents       int64      `json:"rmt_usd_cents"`
	StaminaCurrent    int        `json:"stamina_current"`
	StaminaMax        int        `json:"stamina_max"`
	ActiveFarmZone    string     `json:"active_farm_zone"`
	ActiveFarmSpeed   float64    `json:"active_farm_speed"`
	FarmLastCollected *time.Time `json:"farm_last_collected,omitempty"`
	FarmOfflineCapHrs int        `json:"farm_offline_cap_hours"`
	ActiveDeckName    string     `json:"active_deck_name"`
	ActiveDeckStrat   string     `json:"active_deck_strategy"`
	GuildTag          string     `json:"guild_tag"`
	GuildName         string     `json:"guild_name"`
	DuelPassTier       string     `json:"duel_pass_tier"`
	VIPLevel           int        `json:"vip_level"`
	VIPAutoFarmEnabled bool       `json:"vip_autofarm_enabled"`
	QuestsReadyCount   int        `json:"quests_ready_count"`
	TotalCardsOwned    int        `json:"total_cards_owned"`
}

func (s *Service) GetHUDSnapshot(ctx context.Context, accountID string) (*HUDSnapshot, error) {
	h := &HUDSnapshot{
		AccountID:    accountID,
		DuelPassTier: "free",
		StaminaMax:   100,
	}

	// Account + Progression + Wallet
	if err := s.db.QueryRow(ctx, `
		SELECT a.duelist_id, a.username, a.is_alt,
		       ap.duelist_level, ap.duelist_xp, ap.rank_tier, ap.rank_division, ap.rank_points, ap.total_wins, ap.total_losses,
		       aw.duel_points, aw.soul_crystals, aw.card_dust, aw.card_fragments, aw.shadow_essence
		FROM accounts a
		JOIN account_progression ap ON ap.account_id = a.id
		JOIN account_wallets aw ON aw.account_id = a.id
		WHERE a.id = $1`, accountID,
	).Scan(
		&h.DuelistID, &h.Username, &h.IsAlt,
		&h.DuelistLevel, &h.DuelistXP, &h.RankTier, &h.RankDivision, &h.RankPoints, &h.TotalWins, &h.TotalLosses,
		&h.DuelPoints, &h.SoulCrystals, &h.CardDust, &h.CardFragments, &h.ShadowEssence,
	); err != nil {
		return nil, err
	}

	if h.DuelistLevel >= 100 {
		h.XPToNextLevel = int64(h.DuelistLevel) * 500
	} else {
		h.XPToNextLevel = int64(h.DuelistLevel) * 200
	}

	// RMT Wallet (shared with main if alt)
	_ = s.db.QueryRow(ctx, `
		SELECT rw.available_usd_cents
		FROM accounts a
		JOIN rmt_wallets rw ON rw.account_id = COALESCE(a.main_account_id, a.id)
		WHERE a.id = $1`, accountID,
	).Scan(&h.RMTUSDCents)

	// Stamina (with real-time elapsed regeneration)
	var regenRate int
	var lastUpd time.Time
	if err := s.db.QueryRow(ctx, `
		SELECT current, max_stamina, regen_rate, last_updated FROM player_stamina WHERE account_id = $1`, accountID,
	).Scan(&h.StaminaCurrent, &h.StaminaMax, &regenRate, &lastUpd); err == nil {
		mins := int(time.Since(lastUpd).Minutes())
		if mins > 0 && regenRate > 0 {
			h.StaminaCurrent += mins * regenRate
			if h.StaminaCurrent > h.StaminaMax {
				h.StaminaCurrent = h.StaminaMax
			}
		}
	}

	// Active farm session
	var collected time.Time
	if err := s.db.QueryRow(ctx, `
		SELECT fz.name, (fz.base_speed * pfs.speed_multiplier), pfs.last_collected, pfs.offline_cap_hours
		FROM player_farm_sessions pfs
		JOIN farm_zones fz ON fz.id = pfs.zone_id
		WHERE pfs.account_id = $1 AND pfs.is_active = TRUE
		LIMIT 1`, accountID,
	).Scan(&h.ActiveFarmZone, &h.ActiveFarmSpeed, &collected, &h.FarmOfflineCapHrs); err == nil {
		h.FarmLastCollected = &collected
	}

	// Active deck
	_ = s.db.QueryRow(ctx, `
		SELECT name, strategy FROM player_decks
		WHERE account_id = $1 ORDER BY is_active DESC, slot ASC LIMIT 1`, accountID,
	).Scan(&h.ActiveDeckName, &h.ActiveDeckStrat)

	// Guild
	_ = s.db.QueryRow(ctx, `
		SELECT g.tag, g.name FROM guild_members gm
		JOIN guilds g ON g.id = gm.guild_id
		WHERE gm.account_id = $1 LIMIT 1`, accountID,
	).Scan(&h.GuildTag, &h.GuildName)

	// Duel Pass
	_ = s.db.QueryRow(ctx, `
		SELECT tier FROM duel_pass_subscriptions
		WHERE account_id = $1 AND is_active = TRUE AND expires_at > NOW()
		ORDER BY activated_at DESC LIMIT 1`, accountID,
	).Scan(&h.DuelPassTier)

	// VIP Auto-Farm status
	_ = s.db.QueryRow(ctx, `
		SELECT vip_level, autofarm_enabled FROM player_vip WHERE account_id = $1`, accountID,
	).Scan(&h.VIPLevel, &h.VIPAutoFarmEnabled)

	// Total cards owned
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity), 0) FROM player_cards WHERE account_id = $1`, accountID,
	).Scan(&h.TotalCardsOwned)

	// Unclaimed quests count
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM daily_quests
		WHERE account_id = $1 AND completed = FALSE AND expires_at > NOW()`, accountID,
	).Scan(&h.QuestsReadyCount)

	return h, nil
}

func (h *Handler) GetHUD(c *fiber.Ctx) error {
	snap, err := h.svc.GetHUDSnapshot(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(snap)
}

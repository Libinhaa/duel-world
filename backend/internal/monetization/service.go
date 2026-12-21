package monetization

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const currentSeason = 1

var CatalogItems = []StoreItem{
	// Boosts & Time (Idle Essentials)
	{Code: "instant_collect_2h", Name: "Time Warp (2h)", CostSC: 60, Category: "boosts", Icon: "⏩", Badge: "HOT", Description: "Instantly collects 2 hours of Duel Points, Dust, Shadow Essence & XP"},
	{Code: "farm_speed_2x_1h", Name: "Farm Speed Boost (1h)", CostSC: 40, Category: "boosts", Icon: "⚡", Description: "2x offline farm speed for 1 hour"},
	{Code: "farm_speed_2x_6h", Name: "Hyper Speed Boost (6h)", CostSC: 180, Category: "boosts", Icon: "🚀", Badge: "BEST VALUE", Description: "2x offline farm speed for 6 hours (save 60 SC)"},
	{Code: "xp_booster_24h", Name: "XP Booster (24h)", CostSC: 80, Category: "boosts", Icon: "📈", Description: "+50% Duelist XP for 24 hours"},
	{Code: "offline_extender_24h", Name: "Offline Extender (24h)", CostSC: 50, Category: "boosts", Icon: "⏳", Description: "Increases offline farm cap to 24 hours"},
	{Code: "offline_extender_48h", Name: "Millennium Clock (48h)", CostSC: 120, Category: "boosts", Icon: "🕰️", Badge: "NEW", Description: "Increases offline farm cap to 48 hours"},

	// Forging & Resources
	{Code: "bundle_duelist_chest", Name: "Duelist Supply Chest", CostSC: 160, Category: "resources", Icon: "🧰", Badge: "POPULAR", Description: "+3,000 DP, +350 Card Dust & +10 Shadow Essence"},
	{Code: "bundle_dp_2500", Name: "Duelist Coin Pouch", CostSC: 75, Category: "resources", Icon: "🪙", Description: "+2,500 Duel Points for boosters & tournaments"},
	{Code: "bundle_dust_500", Name: "Arcane Dust Chest", CostSC: 45, Category: "resources", Icon: "✨", Description: "+500 Card Dust to craft tradeable cards"},
	{Code: "bundle_essence_15", Name: "Shadow Essence Vial", CostSC: 55, Category: "resources", Icon: "🔮", Description: "+15 Shadow Essence for Foil Evolution"},

	// Packs & Relics
	{Code: "card_pack_standard", Name: "Standard Pack (5 Cards)", CostSC: 150, Category: "packs", Icon: "🎴", Description: "5 cards from the Season 1 farmable pool"},
	{Code: "card_pack_triple", Name: "Triple Pack Combo (15)", CostSC: 400, Category: "packs", Icon: "🎁", Badge: "BEST VALUE", Description: "15 Season 1 cards — save 50 SC"},
	{Code: "card_pack_foil", Name: "Premium Foil Pack (3)", CostSC: 220, Category: "packs", Icon: "🌟", Badge: "NEW", Description: "3 guaranteed Foil Lv.1 cards (+5% ATK)"},
}

var CatalogBundles = []SCBundle{
	{
		Code: "mini_pack", Name: "Mini Pack (Mín. 50 SC)", SoulCrystals: 50, BonusSC: 0,
		PriceUSDCents: 49, PriceBRLCents: 250,
		PaymentMethodsBR: []string{"Pix", "Cartão"}, PaymentMethodsIntl: []string{"Card", "PayPal"},
	},
	{
		Code: "starter_pack", Name: "Starter Pack", SoulCrystals: 100, BonusSC: 0,
		PriceUSDCents: 99, PriceBRLCents: 490,
		PaymentMethodsBR: []string{"Pix", "Cartão"}, PaymentMethodsIntl: []string{"Card", "PayPal"},
	},
	{
		Code: "duelist_pack", Name: "Duelist Pack", SoulCrystals: 500, BonusSC: 50,
		PriceUSDCents: 499, PriceBRLCents: 2490,
		PaymentMethodsBR: []string{"Pix", "Cartão"}, PaymentMethodsIntl: []string{"Card", "PayPal"},
	},
	{
		Code: "champion_pack", Name: "Champion Pack", SoulCrystals: 1200, BonusSC: 200,
		PriceUSDCents: 999, PriceBRLCents: 4990,
		PaymentMethodsBR: []string{"Pix", "Cartão"}, PaymentMethodsIntl: []string{"Card", "PayPal"},
	},
	{
		Code: "kings_hoard", Name: "King's Hoard", SoulCrystals: 2800, BonusSC: 800,
		PriceUSDCents: 1999, PriceBRLCents: 9990,
		PaymentMethodsBR: []string{"Pix", "Cartão"}, PaymentMethodsIntl: []string{"Card", "PayPal"},
	},
}

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) ClaimDailyBonus(ctx context.Context, accountID string) (int, int, error) {
	const bonus = 15
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	// Lock wallet row to prevent concurrent double-claims
	var curSC int
	if err := tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&curSC); err != nil {
		return 0, 0, err
	}

	var already int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM soul_crystal_transactions
		WHERE account_id = $1 AND reason = 'daily_bonus' AND created_at >= NOW() - INTERVAL '24 hours'`,
		accountID,
	).Scan(&already); err != nil {
		return 0, 0, err
	}
	if already > 0 {
		return 0, 0, fmt.Errorf("daily bonus already claimed in the last 24 hours")
	}

	var balanceAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
		WHERE account_id = $2 RETURNING soul_crystals`,
		bonus, accountID,
	).Scan(&balanceAfter); err != nil {
		return 0, 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, 'daily_bonus')`,
		accountID, bonus, balanceAfter,
	); err != nil {
		return 0, 0, err
	}

	return bonus, balanceAfter, tx.Commit(ctx)
}

func (s *Service) SpendSC(ctx context.Context, accountID, itemCode string) (int, string, error) {
	var item *StoreItem
	for i := range CatalogItems {
		if CatalogItems[i].Code == itemCode {
			item = &CatalogItems[i]
			break
		}
	}
	if item == nil {
		return 0, "", fmt.Errorf("unknown store item %q", itemCode)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback(ctx)

	// Apply 20% VIP discount on Boosts category for active VIP subscribers
	effectiveCost := item.CostSC
	if item.Category == "boosts" {
		var vipActive bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_vip WHERE account_id = $1 AND vip_expires_at > NOW())`, accountID).Scan(&vipActive)
		if vipActive {
			effectiveCost = (item.CostSC * 80) / 100
			if effectiveCost < 1 {
				effectiveCost = 1
			}
		}
	}

	var balanceAfter int
	err = tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
		WHERE account_id = $2 AND soul_crystals >= $1
		RETURNING soul_crystals`,
		effectiveCost, accountID,
	).Scan(&balanceAfter)
	if err != nil {
		return 0, "", fmt.Errorf("insufficient Soul Crystals (need %d SC)", effectiveCost)
	}

	// Apply pay-to-fast effect (all checked; rollback on failure)
	effectMsg := item.Description
	switch item.Code {
	case "offline_extender_24h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = GREATEST(offline_cap_hours, 24) WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before extending offline cap")
		}
		effectMsg = "Offline farm cap extended to 24h!"
	case "offline_extender_48h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = GREATEST(offline_cap_hours, 48) WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before extending offline cap")
		}
		effectMsg = "Millennium Clock activated: offline farm cap extended to 48h!"
	case "farm_speed_2x_1h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 2.0, boost_expires_at = GREATEST(NOW(), COALESCE(boost_expires_at, NOW())) + INTERVAL '1 hour' WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before activating 2x Farm Speed")
		}
		effectMsg = "2x Farm Speed active (+1 hour)!"
	case "farm_speed_2x_6h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 2.0, boost_expires_at = GREATEST(NOW(), COALESCE(boost_expires_at, NOW())) + INTERVAL '6 hours' WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before activating 2x Farm Speed")
		}
		effectMsg = "Hyper 2x Farm Speed active (+6 hours)!"
	case "instant_collect_2h":
		// Classic Idle "Time Warp" — instant 2h worth of resources scaled by VIP level!
		var vipLvl int
		_ = tx.QueryRow(ctx, `
			SELECT CASE WHEN vip_expires_at IS NOT NULL AND vip_expires_at <= NOW() THEN 0 ELSE vip_level END
			FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl)
		mult := 1.0 + float64(vipLvl)*0.25
		dpGain := int64(360.0 * mult)
		dustGain := int64(30.0 * mult)
		essGain := int64(2.0 * mult)
		xpGain := int64(60.0 * mult)
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, card_dust = card_dust + $2, shadow_essence = shadow_essence + $3, updated_at = NOW()
			WHERE account_id = $4`, dpGain, dustGain, essGain, accountID); err != nil {
			return 0, "", err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_progression SET duelist_xp = duelist_xp + $1, updated_at = NOW()
			WHERE account_id = $2`, xpGain, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = fmt.Sprintf("⏩ Time Warp (2h): +%d DP, +%d Dust, +%d Ess., +%d XP!", dpGain, dustGain, essGain, xpGain)
	case "xp_booster_24h":
		if _, err := tx.Exec(ctx, `UPDATE account_progression SET xp_boost_expires_at = GREATEST(NOW(), COALESCE(xp_boost_expires_at, NOW())) + INTERVAL '24 hours', updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = "+50% Duelist XP Booster active (+24 hours)!"
	case "bundle_duelist_chest":
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + 3000, card_dust = card_dust + 350, shadow_essence = shadow_essence + 10, updated_at = NOW()
			WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = "Opened Duelist Supply Chest: +3,000 DP, +350 Dust & +10 Shadow Essence!"
	case "bundle_dp_2500":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + 2500, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = "Claimed Duelist Coin Pouch: +2,500 DP!"
	case "bundle_dust_500":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET card_dust = card_dust + 500, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = "Opened Arcane Dust Chest: +500 Card Dust!"
	case "bundle_essence_15":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET shadow_essence = shadow_essence + 15, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
		effectMsg = "Claimed Shadow Essence Vial: +15 Shadow Essence!"
	case "card_pack_standard", "card_pack_triple", "card_pack_foil":
		pullCount := 5
		foilLvl := 0
		label := "Standard Pack"
		if item.Code == "card_pack_triple" {
			pullCount = 15
			label = "Triple Pack Combo"
		} else if item.Code == "card_pack_foil" {
			pullCount = 3
			foilLvl = 1
			label = "Premium Foil Pack"
		}
		rows, err := tx.Query(ctx, `SELECT id FROM cards WHERE is_in_pool = TRUE ORDER BY RANDOM() LIMIT $1`, pullCount)
		if err != nil {
			return 0, "", err
		}
		var pulledIDs []int64
		for rows.Next() {
			var cid int64
			if err := rows.Scan(&cid); err == nil {
				pulledIDs = append(pulledIDs, cid)
			}
		}
		rows.Close()
		for _, cid := range pulledIDs {
			tag, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND foil_level = $3 AND is_tradeable = TRUE`, accountID, cid, foilLvl)
			if err != nil {
				return 0, "", err
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable) VALUES ($1, $2, 1, $3, TRUE)`, accountID, cid, foilLvl); err != nil {
					return 0, "", err
				}
			}
		}
		if foilLvl > 0 {
			effectMsg = fmt.Sprintf("Opened %s: +%d guaranteed Foil Lv.1 cards added to your Vault!", label, len(pulledIDs))
		} else {
			effectMsg = fmt.Sprintf("Opened %s: +%d Season 1 cards added to your Vault!", label, len(pulledIDs))
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, $4)`,
		accountID, -effectiveCost, balanceAfter, item.Code,
	); err != nil {
		return 0, "", err
	}

	return balanceAfter, effectMsg, tx.Commit(ctx)
}

func (s *Service) GetDuelPass(ctx context.Context, accountID string) (*DuelPassStatus, error) {
	status := &DuelPassStatus{Season: currentSeason, Tier: "free"}

	var tier string
	var expires time.Time
	err := s.db.QueryRow(ctx, `
		SELECT tier, expires_at FROM duel_pass_subscriptions
		WHERE account_id = $1 AND season = $2 AND is_active = TRUE AND expires_at > NOW()
		ORDER BY activated_at DESC LIMIT 1`, accountID, currentSeason,
	).Scan(&tier, &expires)
	if err == nil {
		status.Tier = tier
		status.ExpiresAt = &expires
	}

	_ = s.db.QueryRow(ctx, `
		SELECT xp, tier_reached FROM duel_pass_progress WHERE account_id = $1 AND season = $2`,
		accountID, currentSeason,
	).Scan(&status.XP, &status.TierReached)

	return status, nil
}

func (s *Service) SubscribeDuelPass(ctx context.Context, accountID, tier string) (*DuelPassStatus, int, error) {
	if os.Getenv("SERVER_ENV") == "production" && os.Getenv("STRIPE_SECRET_KEY") == "" {
		return nil, 0, fmt.Errorf("Duel Pass checkout requires Stripe configuration in production")
	}
	var bonusSC int
	switch tier {
	case "gold":
		bonusSC = 500
	case "shadow":
		bonusSC = 1000
	default:
		return nil, 0, fmt.Errorf("tier must be 'gold' or 'shadow'")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	// Lock wallet row & block duplicate active subscription in the same season
	var curSC int
	if err := tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&curSC); err != nil {
		return nil, 0, err
	}
	var existing int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM duel_pass_subscriptions
		WHERE account_id = $1 AND season = $2 AND is_active = TRUE AND expires_at > NOW()`,
		accountID, currentSeason,
	).Scan(&existing); err != nil {
		return nil, 0, err
	}
	if existing > 0 {
		return nil, 0, fmt.Errorf("you already have an active Season %d Duel Pass", currentSeason)
	}

	expires := time.Now().Add(90 * 24 * time.Hour)
	subID := "sub_sandbox_" + uuid.New().String()[:10]
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_pass_subscriptions (account_id, tier, season, stripe_subscription_id, expires_at, is_active)
		VALUES ($1, $2, $3, $4, $5, TRUE)`,
		accountID, tier, currentSeason, subID, expires,
	); err != nil {
		return nil, 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_pass_progress (account_id, season, xp, tier_reached)
		VALUES ($1, $2, 0, 1)
		ON CONFLICT (account_id, season) DO NOTHING`, accountID, currentSeason); err != nil {
		return nil, 0, err
	}

	var balanceAfter int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
		WHERE account_id = $2 RETURNING soul_crystals`,
		bonusSC, accountID,
	).Scan(&balanceAfter); err != nil {
		return nil, 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
		VALUES ($1, $2, $3, $4, $5)`,
		accountID, bonusSC, balanceAfter, "duel_pass_"+tier, subID,
	); err != nil {
		return nil, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}

	return &DuelPassStatus{
		Season:      currentSeason,
		Tier:        tier,
		TierReached: 1,
		ExpiresAt:   &expires,
	}, balanceAfter, nil
}

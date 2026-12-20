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
	{Code: "offline_extender_24h", Name: "Offline Gain Extender", CostSC: 50, Description: "Increases offline farm cap to 24h"},
	{Code: "farm_speed_2x_1h", Name: "Farm Speed Boost (1h)", CostSC: 40, Description: "2x farm speed for 1 hour"},
	{Code: "xp_booster_24h", Name: "XP Booster (24h)", CostSC: 80, Description: "+50% Duelist XP for 24 hours"},
	{Code: "card_pack_standard", Name: "Card Pack (Standard)", CostSC: 150, Description: "5-card pack from the same farmable season pool"},
}

var CatalogBundles = []SCBundle{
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

	var balanceAfter int
	err = tx.QueryRow(ctx, `
		UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
		WHERE account_id = $2 AND soul_crystals >= $1
		RETURNING soul_crystals`,
		item.CostSC, accountID,
	).Scan(&balanceAfter)
	if err != nil {
		return 0, "", fmt.Errorf("insufficient Soul Crystals (need %d SC)", item.CostSC)
	}

	// Apply pay-to-fast effect (all checked; rollback on failure)
	effectMsg := item.Description
	switch item.Code {
	case "offline_extender_24h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = 24 WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before extending offline cap")
		}
	case "farm_speed_2x_1h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 2.0, boost_expires_at = NOW() + INTERVAL '1 hour' WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return 0, "", err
		}
		if tag.RowsAffected() == 0 {
			return 0, "", fmt.Errorf("deploy to an active farm zone before activating 2x Farm Speed")
		}
	case "xp_booster_24h":
		if _, err := tx.Exec(ctx, `UPDATE account_progression SET xp_boost_expires_at = NOW() + INTERVAL '24 hours', updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return 0, "", err
		}
	case "card_pack_standard":
		rows, err := tx.Query(ctx, `SELECT id FROM cards WHERE is_in_pool = TRUE ORDER BY RANDOM() LIMIT 5`)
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
			tag, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, cid)
			if err != nil {
				return 0, "", err
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, 1, TRUE)`, accountID, cid); err != nil {
					return 0, "", err
				}
			}
		}
		effectMsg = fmt.Sprintf("Opened Standard Pack: +%d Season 1 cards added to your Vault!", len(pulledIDs))
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
		VALUES ($1, $2, $3, $4)`,
		accountID, -item.CostSC, balanceAfter, item.Code,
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

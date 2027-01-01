package monetization

import "time"

type StoreItem struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CostSC      int    `json:"cost_sc"`
	Description string `json:"description"`
	Category    string `json:"category"` // "boosts" | "resources" | "packs"
	Icon        string `json:"icon"`
	Badge       string `json:"badge,omitempty"`
}

type SCBundle struct {
	Code               string   `json:"code"`
	Name               string   `json:"name"`
	SoulCrystals       int      `json:"soul_crystals"`
	BonusSC            int      `json:"bonus_sc"`
	VIPDays            int      `json:"vip_days,omitempty"`
	PriceUSDCents      int64    `json:"price_usd_cents"`
	PriceBRLCents      int64    `json:"price_brl_cents"`
	PaymentMethodsBR   []string `json:"payment_methods_br"`
	PaymentMethodsIntl []string `json:"payment_methods_intl"`
}

type SpendSCRequest struct {
	ItemCode string `json:"item_code"`
}

type SubscribePassRequest struct {
	Tier string `json:"tier"` // "gold" | "shadow"
}

type DuelPassStatus struct {
	Season      int        `json:"season"`
	Tier        string     `json:"tier"` // "free" | "gold" | "shadow"
	XP          int        `json:"xp"`
	TierReached int        `json:"tier_reached"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

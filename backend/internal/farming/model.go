package farming

import "time"

type Zone struct {
	ID                int       `json:"id"`
	Slug              string    `json:"slug"`
	Name              string    `json:"name"`
	StoryArc          string    `json:"story_arc"`
	Tier              int       `json:"tier"`
	UnlockLevel       int       `json:"unlock_level"`
	UnlockRank        string    `json:"unlock_rank"`
	BaseSpeed         float64   `json:"base_speed"`
	DropPoolMinRarity string    `json:"drop_pool_min_rarity"`
	Unlocked          bool      `json:"unlocked"`
	SubZones          []SubZone `json:"subzones,omitempty"`
}

type SubZone struct {
	ID             int    `json:"id"`
	ZoneID         int    `json:"zone_id"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	NPCName        string `json:"npc_name"`
	ArchetypeFocus string `json:"archetype_focus"`
	RotationWeek   int    `json:"rotation_week"`
	IsSpotlight    bool   `json:"is_spotlight"`
}

type FarmSession struct {
	ID              string     `json:"id"`
	AccountID       string     `json:"account_id"`
	ZoneID          int        `json:"zone_id"`
	SubZoneID       *int       `json:"subzone_id"`
	ZoneName        string     `json:"zone_name,omitempty"`
	StoryArc        string     `json:"story_arc,omitempty"`
	ZoneTier        int        `json:"zone_tier,omitempty"`
	ZoneBaseSpeed   float64    `json:"zone_base_speed,omitempty"`
	SubZoneName     string     `json:"subzone_name,omitempty"`
	NPCName         string     `json:"npc_name,omitempty"`
	ArchetypeFocus  string     `json:"archetype_focus,omitempty"`
	IsSpotlight     bool       `json:"is_spotlight"`
	EffectiveSpeed  float64    `json:"effective_speed,omitempty"`
	VIPLevel        int        `json:"vip_level"`
	VIPDPBonusPct   int        `json:"vip_dp_bonus_pct"`
	StartedAt       time.Time  `json:"started_at"`
	LastCollected   time.Time  `json:"last_collected"`
	OfflineCapHours int        `json:"offline_cap_hours"`
	SpeedMultiplier float64    `json:"speed_multiplier"`
	BoostExpiresAt  *time.Time `json:"boost_expires_at,omitempty"`
	IsActive        bool       `json:"is_active"`
}

type FarmDroppedCard struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CardType   string `json:"type"`
	Rarity     string `json:"rarity"`
	ImageSmall string `json:"image_url_small"`
}

type FarmReward struct {
	DuelPoints      int64             `json:"duel_points"`
	CardDust        int64             `json:"card_dust"`
	CardFragments   int64             `json:"card_fragments"`
	ShadowEssence   int64             `json:"shadow_essence"`
	DuelistXP       int64             `json:"duelist_xp"`
	CardsDropped    []int64           `json:"cards_dropped"`
	DroppedCards    []FarmDroppedCard `json:"dropped_cards,omitempty"`
	HoursElapsed    float64           `json:"hours_elapsed"`
	ElapsedSeconds  int64             `json:"elapsed_seconds"`
	IsSpotlight     bool              `json:"is_spotlight"`
	ZoneName        string            `json:"zone_name,omitempty"`
	SubZoneName     string            `json:"subzone_name,omitempty"`
	LeveledUp       bool              `json:"leveled_up,omitempty"`
	NewDuelistLevel int               `json:"new_duelist_level,omitempty"`
}

type FarmPendingPreview struct {
	DuelPoints      int64 `json:"duel_points"`
	CardDust        int64 `json:"card_dust"`
	ShadowEssence   int64 `json:"shadow_essence"`
	DuelistXP       int64 `json:"duelist_xp"`
	GuaranteedCards int   `json:"guaranteed_cards"`
	NextCardPct     int   `json:"next_card_pct"`
}

type FarmRates struct {
	DPPerHour      int64   `json:"dp_per_hour"`
	DustPerHour    int64   `json:"dust_per_hour"`
	EssencePerHour float64 `json:"essence_per_hour"`
	XPPerHour      int64   `json:"xp_per_hour"`
	CardsPerHour   float64 `json:"cards_per_hour"`
}

type FarmStatus struct {
	Active            bool                `json:"active"`
	Session           *FarmSession        `json:"session,omitempty"`
	ElapsedSeconds    int64               `json:"elapsed_seconds"`
	CapSeconds        int64               `json:"cap_seconds"`
	FillPct           int                 `json:"fill_pct"`
	MinCollectSeconds int64               `json:"min_collect_seconds"`
	SecondsToCollect  int64               `json:"seconds_to_collect"`
	CanCollect        bool                `json:"can_collect"`
	Pending           *FarmPendingPreview `json:"pending,omitempty"`
	Rates             *FarmRates          `json:"rates,omitempty"`
}

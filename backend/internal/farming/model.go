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
}

type FarmSession struct {
	ID               string     `json:"id"`
	AccountID        string     `json:"account_id"`
	ZoneID           int        `json:"zone_id"`
	SubZoneID        *int       `json:"subzone_id"`
	StartedAt        time.Time  `json:"started_at"`
	LastCollected    time.Time  `json:"last_collected"`
	OfflineCapHours  int        `json:"offline_cap_hours"`
	SpeedMultiplier  float64    `json:"speed_multiplier"`
	BoostExpiresAt   *time.Time `json:"boost_expires_at"`
	IsActive         bool       `json:"is_active"`
}

type FarmReward struct {
	DuelPoints    int64   `json:"duel_points"`
	CardDust      int64   `json:"card_dust"`
	CardFragments int64   `json:"card_fragments"`
	ShadowEssence int64   `json:"shadow_essence"`
	CardsDropped  []int64 `json:"cards_dropped"`
	HoursElapsed  float64 `json:"hours_elapsed"`
}

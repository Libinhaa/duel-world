package farming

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

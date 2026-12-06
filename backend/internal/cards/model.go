package cards

import "time"

type Card struct {
	ID             int64      `json:"id"              db:"id"`
	Name           string     `json:"name"            db:"name"`
	NamePT         string     `json:"name_pt,omitempty"`
	NameES         string     `json:"name_es,omitempty"`
	CardType       string     `json:"type"            db:"card_type"`
	Description    string     `json:"desc"            db:"description"`
	DescPT         string     `json:"desc_pt,omitempty"`
	DescES         string     `json:"desc_es,omitempty"`
	ATK         *int      `json:"atk"            db:"atk"`
	DEF         *int      `json:"def"            db:"def"`
	Level       *int      `json:"level"          db:"level"`
	Race        string    `json:"race"           db:"race"`
	Attribute   string    `json:"attribute"      db:"attribute"`
	Archetype   string    `json:"archetype"      db:"archetype"`
	BanStatus   string    `json:"ban_status"     db:"ban_status"`
	ImageURL    string    `json:"image_url"      db:"image_url"`
	ImageSmall  string    `json:"image_url_small" db:"image_url_small"`
	ImageArt    string    `json:"image_url_art"  db:"image_url_art"`
	IsInPool       bool       `json:"is_in_pool"     db:"is_in_pool"`
	SeasonAdded    *int       `json:"season_added"   db:"season_added"`
	SyncedAt       time.Time  `json:"synced_at"      db:"synced_at"`
	Rarity         RarityTier `json:"rarity,omitempty"`
	DisenchantDust int64      `json:"disenchant_dust,omitempty"`
	CraftCost      *CraftCost `json:"craft_cost,omitempty"`
}

// YGOProDeck API types
type ygoAPIResponse struct {
	Data []ygoCard `json:"data"`
	Meta ygoMeta  `json:"meta"`
}

type ygoCard struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Desc      string     `json:"desc"`
	ATK       *int       `json:"atk"`
	DEF       *int       `json:"def"`
	Level     *int       `json:"level"`
	Race      string     `json:"race"`
	Attribute string     `json:"attribute"`
	Archetype string     `json:"archetype"`
	Images    []ygoImage `json:"card_images"`
	Sets      []ygoSet   `json:"card_sets"`
}

type ygoImage struct {
	ID           int64  `json:"id"`
	ImageURL     string `json:"image_url"`
	ImageSmall   string `json:"image_url_small"`
	ImageCropped string `json:"image_url_cropped"`
}

type ygoSet struct {
	SetName   string `json:"set_name"`
	SetCode   string `json:"set_code"`
	SetRarity string `json:"set_rarity"`
}

type ygoMeta struct {
	CurrentRows int    `json:"current_rows"`
	TotalRows   int    `json:"total_rows"`
	PagesLeft   int    `json:"pages_remaining"`
	NextOffset  int    `json:"next_page_offset"`
}

type ygoDBVersion struct {
	DatabaseVersion string `json:"database_version"`
	LastUpdate      string `json:"last_update"`
}

type PlayerCard struct {
	ID           string             `json:"id"`
	AccountID    string             `json:"account_id"`
	CardID       int64              `json:"card_id"`
	Quantity     int                `json:"quantity"`
	FoilLevel    int                `json:"foil_level"`
	FoilTierName string             `json:"foil_tier_name,omitempty"`
	NextEvolve   *FoilEvolutionSpec `json:"next_evolve,omitempty"`
	Card         *Card              `json:"card,omitempty"`
	ObtainedAt   time.Time          `json:"obtained_at"`
}

type Deck struct {
	ID        string     `json:"id"`
	AccountID string     `json:"account_id"`
	Name      string     `json:"name"`
	Slot      int        `json:"slot"`
	Strategy  string     `json:"strategy"`
	IsActive  bool       `json:"is_active"`
	Cards     []DeckCard `json:"cards,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type DeckCard struct {
	CardID   int64  `json:"card_id"`
	Zone     string `json:"zone"`
	Quantity int    `json:"quantity"`
	Position int    `json:"position"`
	Card     *Card  `json:"card,omitempty"`
}

package battle

import "time"

type StartDuelRequest struct {
	ZoneID     int    `json:"zone_id"`
	SubZoneID  int    `json:"subzone_id"`
	DuelistID  string `json:"duelist_id,omitempty"` // Canonical anime duelist ID (1.0 unlocked only)
	StoryMode  bool   `json:"story_mode,omitempty"` // Visual Novel Story chapters bypass Arena level gate
	DeckID     string `json:"deck_id,omitempty"`
	Difficulty string `json:"difficulty,omitempty"` // "normal" | "hard" | "shadow"
	Speed      int    `json:"speed,omitempty"`      // 280 (1x) | 160 (2x) | 70 (4x)
}

type BoardCardSnap struct {
	Name     string `json:"name"`
	ImageURL string `json:"image_url_small,omitempty"`
	ATK      int    `json:"atk,omitempty"`
	DEF      int    `json:"def,omitempty"`
	CardType string `json:"type,omitempty"`
	FaceDown bool   `json:"face_down,omitempty"`
}

type BoardSnapshot struct {
	PlayerField      []BoardCardSnap `json:"player_field"`
	OpponentField    []BoardCardSnap `json:"opponent_field"`
	PlayerST         []BoardCardSnap `json:"player_st"`
	PlayerFieldSpell *BoardCardSnap  `json:"player_field_spell,omitempty"`
	PlayerGY         int             `json:"player_gy"`
	OpponentGY       int             `json:"opponent_gy"`
	DeckLeft         int             `json:"deck_left"`
	PlayerSlotIdx    int             `json:"player_slot_idx"`
	OppSlotIdx       int             `json:"opp_slot_idx"`
}

type DuelEvent struct {
	Turn         int            `json:"turn"`
	Actor        string         `json:"actor"`  // "player" | "opponent" | "system"
	Action       string         `json:"action"` // "synergy" | "summon" | "tribute_summon" | "attack" | "spell" | "trap_set" | "trap_chain" | "direct_attack"
	Card         string         `json:"card,omitempty"`
	CardImage    string         `json:"card_image,omitempty"`
	CardATK      int            `json:"card_atk,omitempty"`
	OppCard      string         `json:"opp_card,omitempty"`
	OppCardImage string         `json:"opp_card_image,omitempty"`
	OppCardATK   int            `json:"opp_card_atk,omitempty"`
	ChainLink    int            `json:"chain_link,omitempty"`
	Damage       int            `json:"damage,omitempty"`
	PlayerLP     int            `json:"player_lp"`
	OpponentLP   int            `json:"opponent_lp"`
	Details      string         `json:"details"`
	Board        *BoardSnapshot `json:"board,omitempty"`
}

type DroppedCard struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	CardType string `json:"type"`
	Rarity   string `json:"rarity,omitempty"`
	Image    string `json:"image_url_small"`
}

type DuelResult struct {
	DuelID          string       `json:"duel_id"`
	PlayerWon       bool         `json:"player_won"`
	OpponentName    string       `json:"opponent_name"`
	Difficulty      string       `json:"difficulty,omitempty"`
	StarsEarned     int          `json:"stars_earned,omitempty"`
	FirstClearBonus bool         `json:"first_clear_bonus,omitempty"`
	ShadowEssence   int64        `json:"shadow_essence,omitempty"`
	ArchetypeBonus  string       `json:"archetype_bonus,omitempty"`
	TurnsPlayed     int          `json:"turns_played"`
	PlayerLPLeft    int          `json:"player_lp_left"`
	OpponentLPLeft  int          `json:"opponent_lp_left"`
	XPAwarded       int64        `json:"xp_awarded"`
	DPAwarded       int64        `json:"dp_awarded"`
	NewLevel        int          `json:"new_duelist_level"`
	CardDropped     *DroppedCard `json:"card_dropped,omitempty"`
	Events          []DuelEvent  `json:"events"`
	CreatedAt       time.Time    `json:"created_at"`
}

type duelCard struct {
	ID        int64
	Name      string
	NamePT    string
	NameES    string
	CardType  string
	ATK       int
	DEF       int
	Level     int
	Archetype string
	Attribute string
	Race      string
	Desc      string
	DescPT    string
	DescES    string
	ImageURL  string
	ImageFull string
	FoilLevel int
}

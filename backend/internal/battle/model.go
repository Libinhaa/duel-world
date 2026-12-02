package battle

import "time"

type StartDuelRequest struct {
	ZoneID    int    `json:"zone_id"`
	SubZoneID int    `json:"subzone_id"`
	DeckID    string `json:"deck_id,omitempty"`
}

type DuelEvent struct {
	Turn    int    `json:"turn"`
	Actor   string `json:"actor"` // "player" | "opponent"
	Action  string `json:"action"`
	Card    string `json:"card,omitempty"`
	Damage  int    `json:"damage,omitempty"`
	Details string `json:"details"`
}

type DuelResult struct {
	DuelID         string      `json:"duel_id"`
	PlayerWon      bool        `json:"player_won"`
	OpponentName   string      `json:"opponent_name"`
	TurnsPlayed    int         `json:"turns_played"`
	PlayerLPLeft   int         `json:"player_lp_left"`
	OpponentLPLeft int         `json:"opponent_lp_left"`
	XPAwarded      int64       `json:"xp_awarded"`
	DPAwarded      int64       `json:"dp_awarded"`
	NewLevel       int         `json:"new_duelist_level"`
	Events         []DuelEvent `json:"events"`
	CreatedAt      time.Time   `json:"created_at"`
}

type duelCard struct {
	ID       int64
	Name     string
	CardType string
	ATK      int
	DEF      int
	Level    int
}

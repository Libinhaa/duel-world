package tournament

import "time"

type Tournament struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	CreatorID      string     `json:"creator_id"`
	MaxPlayers     int        `json:"max_players"`
	CurrentPlayers int        `json:"current_players"`
	EntryFeeDP     int64      `json:"entry_fee_dp"`
	PrizePoolDP    int64      `json:"prize_pool_dp"`
	Status         string     `json:"status"`
	WinnerID       string     `json:"winner_id,omitempty"`
	WinnerName     string     `json:"winner_name,omitempty"`
	Joined         bool       `json:"joined"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

type Participant struct {
	AccountID string `json:"account_id"`
	Username  string `json:"username"`
	DeckPower int    `json:"deck_power"`
}

type Match struct {
	ID          string `json:"id"`
	RoundNum    int    `json:"round_num"`
	MatchOrder  int    `json:"match_order"`
	PlayerAID   string `json:"player_a_id"`
	PlayerAName string `json:"player_a_name"`
	PlayerBID   string `json:"player_b_id"`
	PlayerBName string `json:"player_b_name"`
	WinnerID    string `json:"winner_id"`
	WinnerName  string `json:"winner_name"`
}

type TournamentDetail struct {
	Tournament   Tournament    `json:"tournament"`
	Participants []Participant `json:"participants"`
	Matches      []Match       `json:"matches"`
}

type CreateTournamentRequest struct {
	Name       string `json:"name"`
	MaxPlayers int    `json:"max_players"`
	EntryFeeDP int64  `json:"entry_fee_dp"`
}

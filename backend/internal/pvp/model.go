package pvp

import "time"

type MatchResult struct {
	DuelID           string    `json:"duel_id"`
	OpponentID       string    `json:"opponent_id,omitempty"`
	OpponentName     string    `json:"opponent_name"`
	PlayerWon        bool      `json:"player_won"`
	TurnsPlayed      int       `json:"turns_played"`
	PlayerLPLeft     int       `json:"player_lp_left"`
	OpponentLPLeft   int       `json:"opponent_lp_left"`
	RankPointsDelta  int       `json:"rank_points_delta"`
	NewRankPoints    int       `json:"new_rank_points"`
	NewRankTier      string    `json:"new_rank_tier"`
	NewRankDivision  int       `json:"new_rank_division"`
	DPAwarded        int64     `json:"dp_awarded"`
	CreatedAt        time.Time `json:"created_at"`
}

type LeaderboardEntry struct {
	Position   int    `json:"position"`
	AccountID  string `json:"account_id"`
	Username   string `json:"username"`
	RankTier   string `json:"rank_tier"`
	RankPoints int    `json:"rank_points"`
}

type RankInfo struct {
	RankTier     string `json:"rank_tier"`
	RankDivision int    `json:"rank_division"`
	RankPoints   int    `json:"rank_points"`
	PeakRankTier string `json:"peak_rank_tier"`
	TotalWins    int64  `json:"total_wins"`
	TotalLosses  int64  `json:"total_losses"`
}

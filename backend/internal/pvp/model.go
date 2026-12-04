package pvp

import "time"

type MatchResult struct {
	DuelID           string    `json:"duel_id"`
	Mode             string    `json:"mode"` // "ranked" | "casual"
	OpponentID       string    `json:"opponent_id,omitempty"`
	OpponentName     string    `json:"opponent_name"`
	PlayerWon        bool      `json:"player_won"`
	TurnsPlayed      int       `json:"turns_played"`
	PlayerLPLeft     int       `json:"player_lp_left"`
	OpponentLPLeft   int       `json:"opponent_lp_left"`
	RankPointsDelta  int       `json:"rank_points_delta"`
	StreakBonusRP    int       `json:"streak_bonus_rp,omitempty"`
	WinStreak        int       `json:"win_streak,omitempty"`
	PromotedTo       string    `json:"promoted_to,omitempty"`
	PromotionSC      int       `json:"promotion_sc,omitempty"`
	NewRankPoints    int       `json:"new_rank_points"`
	NewRankTier      string    `json:"new_rank_tier"`
	NewRankDivision  int       `json:"new_rank_division"`
	DPAwarded        int64     `json:"dp_awarded"`
	XPAwarded        int64     `json:"xp_awarded,omitempty"`
	PlayByPlay       []string  `json:"play_by_play"`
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
	RankTier      string `json:"rank_tier"`
	RankDivision  int    `json:"rank_division"`
	RankPoints    int    `json:"rank_points"`
	NextTierRP    int    `json:"next_tier_rp"`
	PeakRankTier  string `json:"peak_rank_tier"`
	WinStreak     int    `json:"win_streak"`
	BestWinStreak int    `json:"best_win_streak"`
	TotalWins     int64  `json:"total_wins"`
	TotalLosses   int64  `json:"total_losses"`
	CasualWins    int64  `json:"casual_wins"`
	CasualLosses  int64  `json:"casual_losses"`
}

type MatchHistoryItem struct {
	DuelID         string    `json:"duel_id"`
	Mode           string    `json:"mode"` // "ranked" | "casual"
	OpponentName   string    `json:"opponent_name"`
	PlayerWon      bool      `json:"player_won"`
	TurnsPlayed    int       `json:"turns_played"`
	PlayerLPLeft   int       `json:"player_lp_left"`
	OpponentLPLeft int       `json:"opponent_lp_left"`
	DPAwarded      int64     `json:"dp_awarded"`
	CreatedAt      time.Time `json:"created_at"`
}

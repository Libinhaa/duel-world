package social

import "time"

type PresenceStatus string

const (
	PresenceOnline  PresenceStatus = "online"
	PresenceRecent  PresenceStatus = "recent"
	PresenceOffline PresenceStatus = "offline"
)

type DuelistSummary struct {
	AccountID    string         `json:"account_id"`
	DuelistID    int64          `json:"duelist_id"`
	Username     string         `json:"username"`
	Level        int            `json:"level"`
	RankTier     string         `json:"rank_tier"`
	RankDivision int            `json:"rank_division"`
	RankPoints   int            `json:"rank_points"`
	GuildName    string         `json:"guild_name"`
	GuildTag     string         `json:"guild_tag"`
	Presence     PresenceStatus `json:"presence"`
	LastSeenAt   time.Time      `json:"last_seen_at"`
}

type PublicProfile struct {
	DuelistSummary
	PeakRankTier    string `json:"peak_rank_tier"`
	TotalWins       int    `json:"total_wins"`
	TotalLosses     int    `json:"total_losses"`
	WinRate         int    `json:"win_rate"`
	CompletedTrades int    `json:"completed_trades"`
	TradeReputation string `json:"trade_reputation"`
	UniqueCards     int    `json:"unique_cards"`
	ActiveDeckName  string `json:"active_deck_name"`
	AceCardName     string `json:"ace_card_name"`
	AceCardImage    string `json:"ace_card_image"`
	Relationship    string `json:"relationship"` // self, none, friends, incoming, outgoing
	FriendshipID    string `json:"friendship_id,omitempty"`
}

type FriendEntry struct {
	FriendshipID string         `json:"friendship_id"`
	Status       string         `json:"status"`
	Direction    string         `json:"direction"` // accepted, incoming, outgoing
	Duelist      DuelistSummary `json:"duelist"`
	CreatedAt    time.Time      `json:"created_at"`
}

type FriendsOverview struct {
	Friends  []FriendEntry `json:"friends"`
	Incoming []FriendEntry `json:"incoming"`
	Outgoing []FriendEntry `json:"outgoing"`
}

type FriendlyChallenge struct {
	ID           string         `json:"id"`
	ChallengerID string         `json:"challenger_id"`
	OpponentID   string         `json:"opponent_id"`
	Direction    string         `json:"direction"` // incoming, outgoing
	Status       string         `json:"status"`
	OtherDuelist DuelistSummary `json:"other_duelist"`
	CreatedAt    time.Time      `json:"created_at"`
	ExpiresAt    time.Time      `json:"expires_at"`
}

type FriendRequestPayload struct {
	TargetID string `json:"target_id"`
	Query    string `json:"query"`
}

type ChallengeCreatePayload struct {
	OpponentID string `json:"opponent_id"`
}

type ChallengeRespondPayload struct {
	Accept bool `json:"accept"`
}

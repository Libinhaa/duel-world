package guild

import "time"

type Guild struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Tag             string    `json:"tag"`
	LeaderID        string    `json:"leader_id"`
	GuildRankPoints int64     `json:"guild_rank_points"`
	VaultDP         int64     `json:"vault_dp"`
	MaxMembers      int       `json:"max_members"`
	MemberCount     int       `json:"member_count,omitempty"`
	Members         []Member  `json:"members,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type Member struct {
	AccountID string    `json:"account_id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}

type CreateGuildRequest struct {
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

type DonateRequest struct {
	AmountDP int64 `json:"amount_dp"`
}

type WarBattleResult struct {
	GuildID      string `json:"guild_id"`
	Won          bool   `json:"won"`
	PointsEarned int    `json:"points_earned"`
	VaultBonusDP int64  `json:"vault_bonus_dp"`
}

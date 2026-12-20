package social

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ActivityItem struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Username  string    `json:"username"`
	EventType string    `json:"event_type"`
	Summary   string    `json:"summary"`
	CardID    int64     `json:"card_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type GuildRaidMember struct {
	AccountID string `json:"account_id"`
	Username  string `json:"username"`
	Damage    int64  `json:"damage"`
}

type GuildRaidTier struct {
	DamageTarget int64  `json:"damage_target"`
	Label        string `json:"label"`
	RewardDP     int64  `json:"reward_dp"`
	RewardSC     int    `json:"reward_sc"`
	RewardESS    int64  `json:"reward_ess"`
	Unlocked     bool   `json:"unlocked"`
	Claimed      bool   `json:"claimed"`
}

type GuildRaidCoopStatus struct {
	InGuild      bool              `json:"in_guild"`
	GuildID      string            `json:"guild_id,omitempty"`
	GuildName    string            `json:"guild_name,omitempty"`
	GuildTag     string            `json:"guild_tag,omitempty"`
	RaidID       string            `json:"raid_id,omitempty"`
	BossName     string            `json:"boss_name,omitempty"`
	TotalDamage  int64             `json:"total_damage"`
	Members      []GuildRaidMember `json:"members"`
	Tiers        []GuildRaidTier   `json:"tiers"`
}

var guildRaidTierDefs = []GuildRaidTier{
	{DamageTarget: 15000, Label: "Bronze Guild Chest", RewardDP: 500, RewardSC: 20, RewardESS: 2},
	{DamageTarget: 40000, Label: "Silver Guild Chest", RewardDP: 1200, RewardSC: 45, RewardESS: 6},
	{DamageTarget: 80000, Label: "Millennium Guild Chest", RewardDP: 2500, RewardSC: 100, RewardESS: 15},
}

func tradeReputationLabel(completedTrades int) string {
	switch {
	case completedTrades >= 25:
		return "Grand Merchant"
	case completedTrades >= 5:
		return "Trusted Trader"
	case completedTrades >= 1:
		return "Verified Trader"
	default:
		return "New Trader"
	}
}

func normalizeFeedScope(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "friends":
		return "friends"
	case "guild":
		return "guild"
	default:
		return "global"
	}
}

// RecordActivity appends an entry to social_activity_feed (safe no-op if db is nil).
func (s *Service) RecordActivity(ctx context.Context, accountID, eventType, summary string, cardID int64) {
	if s.db == nil || accountID == "" || strings.TrimSpace(summary) == "" {
		return
	}
	var username string
	if err := s.db.QueryRow(ctx, `SELECT username FROM accounts WHERE id = $1::uuid`, accountID).Scan(&username); err != nil {
		return
	}
	guildID, _ := s.playerGuildInfo(ctx, accountID)
	var gArg interface{}
	if guildID != "" {
		gArg = guildID
	}
	var cArg interface{}
	if cardID > 0 {
		cArg = cardID
	}
	_, _ = s.db.Exec(ctx, `
		INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary, card_id)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)`,
		accountID, username, gArg, eventType, summary, cArg)
}

func (s *Service) ListActivityFeed(ctx context.Context, callerID, rawScope string) ([]ActivityItem, error) {
	scope := normalizeFeedScope(rawScope)
	var query string
	var args []interface{}

	switch scope {
	case "guild":
		guildID, _ := s.playerGuildInfo(ctx, callerID)
		if guildID == "" {
			return []ActivityItem{}, nil
		}
		query = `
			SELECT id::text, account_id::text, username, event_type, summary, COALESCE(card_id, 0), created_at
			FROM social_activity_feed
			WHERE guild_id = $1::uuid
			ORDER BY created_at DESC LIMIT 35`
		args = []interface{}{guildID}
	case "friends":
		query = `
			SELECT f.id::text, f.account_id::text, f.username, f.event_type, f.summary, COALESCE(f.card_id, 0), f.created_at
			FROM social_activity_feed f
			WHERE f.account_id = $1::uuid
			   OR f.account_id IN (
			       SELECT CASE WHEN fr.requester_id = $1::uuid THEN fr.addressee_id ELSE fr.requester_id END
			       FROM friendships fr
			       WHERE (fr.requester_id = $1::uuid OR fr.addressee_id = $1::uuid) AND fr.status = 'accepted'
			   )
			ORDER BY f.created_at DESC LIMIT 35`
		args = []interface{}{callerID}
	default:
		query = `
			SELECT id::text, account_id::text, username, event_type, summary, COALESCE(card_id, 0), created_at
			FROM social_activity_feed
			ORDER BY created_at DESC LIMIT 35`
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ActivityItem, 0)
	for rows.Next() {
		var it ActivityItem
		if err := rows.Scan(&it.ID, &it.AccountID, &it.Username, &it.EventType, &it.Summary, &it.CardID, &it.CreatedAt); err == nil {
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *Service) GetGuildRaidCoop(ctx context.Context, callerID string) (*GuildRaidCoopStatus, error) {
	var guildID, guildName, guildTag string
	err := s.db.QueryRow(ctx, `
		SELECT g.id::text, g.name, g.tag
		FROM guild_members gm
		JOIN guilds g ON g.id = gm.guild_id
		WHERE gm.account_id = $1::uuid`, callerID,
	).Scan(&guildID, &guildName, &guildTag)
	if err != nil {
		return &GuildRaidCoopStatus{
			InGuild: false,
			Members: []GuildRaidMember{},
			Tiers:   guildRaidTierDefs,
		}, nil
	}

	st := &GuildRaidCoopStatus{
		InGuild:   true,
		GuildID:   guildID,
		GuildName: guildName,
		GuildTag:  guildTag,
		Members:   []GuildRaidMember{},
		Tiers:     make([]GuildRaidTier, len(guildRaidTierDefs)),
	}
	copy(st.Tiers, guildRaidTierDefs)

	var raidID, bossName string
	if err := s.db.QueryRow(ctx, `
		SELECT id::text, name FROM pve_boss_raids ORDER BY active_until DESC LIMIT 1`,
	).Scan(&raidID, &bossName); err != nil {
		return st, nil
	}
	st.RaidID = raidID
	st.BossName = bossName

	// Aggregate weekly damage across every member of this guild
	rows, err := s.db.Query(ctx, `
		SELECT a.id::text, a.username, COALESCE(SUM(ba.damage_dealt), 0) AS dmg
		FROM guild_members gm
		JOIN accounts a ON a.id = gm.account_id
		LEFT JOIN pve_boss_attempts ba ON ba.account_id = a.id AND ba.raid_id = $2::uuid
		WHERE gm.guild_id = $1::uuid
		GROUP BY a.id, a.username
		ORDER BY dmg DESC, a.username ASC`, guildID, raidID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var m GuildRaidMember
			if rows.Scan(&m.AccountID, &m.Username, &m.Damage) == nil {
				st.TotalDamage += m.Damage
				st.Members = append(st.Members, m)
			}
		}
	}

	claimed := map[int64]bool{}
	cRows, err := s.db.Query(ctx, `
		SELECT tier_dmg FROM guild_raid_chest_claims
		WHERE raid_id = $1::uuid AND guild_id = $2::uuid AND account_id = $3::uuid`,
		raidID, guildID, callerID)
	if err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var tier int
			if cRows.Scan(&tier) == nil {
				claimed[int64(tier)] = true
			}
		}
	}

	for i := range st.Tiers {
		st.Tiers[i].Unlocked = st.TotalDamage >= st.Tiers[i].DamageTarget
		st.Tiers[i].Claimed = claimed[st.Tiers[i].DamageTarget]
	}
	return st, nil
}

func (s *Service) ClaimGuildRaidChest(ctx context.Context, callerID string, tierDMG int64) (*GuildRaidTier, error) {
	st, err := s.GetGuildRaidCoop(ctx, callerID)
	if err != nil {
		return nil, err
	}
	if !st.InGuild || st.RaidID == "" {
		return nil, fmt.Errorf("join a guild with an active Shadow Boss Raid first")
	}
	var chosen *GuildRaidTier
	for i := range st.Tiers {
		if st.Tiers[i].DamageTarget == tierDMG {
			chosen = &st.Tiers[i]
			break
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("invalid guild raid chest tier")
	}
	if !chosen.Unlocked {
		return nil, fmt.Errorf("guild has not reached %d total damage yet", tierDMG)
	}
	if chosen.Claimed {
		return nil, fmt.Errorf("chest already claimed")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO guild_raid_chest_claims (raid_id, guild_id, account_id, tier_dmg)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4)
		ON CONFLICT DO NOTHING`, st.RaidID, st.GuildID, callerID, tierDMG)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("chest already claimed")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1,
		    soul_crystals = soul_crystals + $2,
		    shadow_essence = shadow_essence + $3,
		    updated_at = NOW()
		WHERE account_id = $4::uuid`,
		chosen.RewardDP, chosen.RewardSC, chosen.RewardESS, callerID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	chosen.Claimed = true
	s.RecordActivity(ctx, callerID, "guild_raid_chest", fmt.Sprintf("claimed the %s (%d Guild DMG)!", chosen.Label, tierDMG), 0)
	return chosen, nil
}

func (h *Handler) GetFeed(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	items, err := h.svc.ListActivityFeed(c.Context(), callerID, c.Query("scope", "global"))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *Handler) GetGuildRaid(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	st, err := h.svc.GetGuildRaidCoop(c.Context(), callerID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"guild_raid": st})
}

func (h *Handler) ClaimGuildRaid(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	var req struct {
		TierDMG int64 `json:"tier_dmg"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	chest, err := h.svc.ClaimGuildRaidChest(c.Context(), callerID, req.TierDMG)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"chest": chest})
}

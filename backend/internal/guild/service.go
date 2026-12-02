package guild

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) ListGuilds(ctx context.Context, limit int) ([]Guild, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	rows, err := s.db.Query(ctx, `
		SELECT g.id, g.name, g.tag, g.leader_id, g.guild_rank_points, g.vault_dp, g.max_members,
		       COUNT(gm.account_id) AS member_count, g.created_at
		FROM guilds g
		LEFT JOIN guild_members gm ON gm.guild_id = g.id
		GROUP BY g.id
		ORDER BY g.guild_rank_points DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Guild
	for rows.Next() {
		var g Guild
		if err := rows.Scan(&g.ID, &g.Name, &g.Tag, &g.LeaderID, &g.GuildRankPoints, &g.VaultDP, &g.MaxMembers, &g.MemberCount, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

func (s *Service) CreateGuild(ctx context.Context, leaderID string, req CreateGuildRequest) (*Guild, error) {
	name := strings.TrimSpace(req.Name)
	tag := strings.ToUpper(strings.TrimSpace(req.Tag))
	if len(name) < 3 || len(name) > 64 {
		return nil, fmt.Errorf("guild name must be 3-64 characters")
	}
	if len(tag) < 2 || len(tag) > 8 {
		return nil, fmt.Errorf("guild tag must be 2-8 characters")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	guildID := uuid.New().String()
	var g Guild
	err = tx.QueryRow(ctx, `
		INSERT INTO guilds (id, name, tag, leader_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, tag, leader_id, guild_rank_points, vault_dp, max_members, created_at`,
		guildID, name, tag, leaderID,
	).Scan(&g.ID, &g.Name, &g.Tag, &g.LeaderID, &g.GuildRankPoints, &g.VaultDP, &g.MaxMembers, &g.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create guild failed: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO guild_members (guild_id, account_id, role) VALUES ($1, $2, 'leader')`,
		guildID, leaderID,
	); err != nil {
		return nil, fmt.Errorf("already in a guild or membership error: %w", err)
	}

	g.MemberCount = 1
	return &g, tx.Commit(ctx)
}

func (s *Service) GetMyGuild(ctx context.Context, accountID string) (*Guild, error) {
	var g Guild
	err := s.db.QueryRow(ctx, `
		SELECT g.id, g.name, g.tag, g.leader_id, g.guild_rank_points, g.vault_dp, g.max_members, g.created_at
		FROM guilds g
		JOIN guild_members gm ON gm.guild_id = g.id
		WHERE gm.account_id = $1`, accountID,
	).Scan(&g.ID, &g.Name, &g.Tag, &g.LeaderID, &g.GuildRankPoints, &g.VaultDP, &g.MaxMembers, &g.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("not in a guild")
	}

	rows, err := s.db.Query(ctx, `
		SELECT gm.account_id, a.username, gm.role, gm.joined_at
		FROM guild_members gm
		JOIN accounts a ON a.id = gm.account_id
		WHERE gm.guild_id = $1 ORDER BY gm.joined_at ASC`, g.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var m Member
			if rows.Scan(&m.AccountID, &m.Username, &m.Role, &m.JoinedAt) == nil {
				g.Members = append(g.Members, m)
			}
		}
		g.MemberCount = len(g.Members)
	}
	return &g, nil
}

func (s *Service) JoinGuild(ctx context.Context, accountID, guildID string) error {
	var count, maxMembers int
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(gm.account_id), g.max_members
		FROM guilds g LEFT JOIN guild_members gm ON gm.guild_id = g.id
		WHERE g.id = $1 GROUP BY g.max_members`, guildID,
	).Scan(&count, &maxMembers); err != nil {
		return fmt.Errorf("guild not found")
	}
	if count >= maxMembers {
		return fmt.Errorf("guild is full (%d/%d)", count, maxMembers)
	}
	_, err := s.db.Exec(ctx, `INSERT INTO guild_members (guild_id, account_id, role) VALUES ($1, $2, 'member')`, guildID, accountID)
	if err != nil {
		return fmt.Errorf("already in a guild")
	}
	return nil
}

func (s *Service) LeaveGuild(ctx context.Context, accountID string) error {
	var role string
	if err := s.db.QueryRow(ctx, `SELECT role FROM guild_members WHERE account_id = $1`, accountID).Scan(&role); err != nil {
		return fmt.Errorf("not in a guild")
	}
	if role == "leader" {
		return fmt.Errorf("guild leader must transfer leadership or disband before leaving")
	}
	_, err := s.db.Exec(ctx, `DELETE FROM guild_members WHERE account_id = $1`, accountID)
	return err
}

func (s *Service) DonateVault(ctx context.Context, accountID string, amountDP int64) error {
	if amountDP <= 0 {
		return fmt.Errorf("donation must be positive")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var guildID string
	if err := tx.QueryRow(ctx, `SELECT guild_id FROM guild_members WHERE account_id = $1`, accountID).Scan(&guildID); err != nil {
		return fmt.Errorf("not in a guild")
	}

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`, amountDP, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		return fmt.Errorf("insufficient Duel Points")
	}

	if _, err := tx.Exec(ctx, `UPDATE guilds SET vault_dp = vault_dp + $1 WHERE id = $2`, amountDP, guildID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) PlayWarBattle(ctx context.Context, accountID string) (*WarBattleResult, error) {
	var guildID string
	if err := s.db.QueryRow(ctx, `SELECT guild_id FROM guild_members WHERE account_id = $1`, accountID).Scan(&guildID); err != nil {
		return nil, fmt.Errorf("must belong to a guild to fight in Guild Wars")
	}

	won := rand.Float64() < 0.62
	pts := 10
	vaultBonus := int64(50)
	if won {
		pts = 50
		vaultBonus = 250
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO guild_war_battles (guild_id, account_id, won, points_earned) VALUES ($1, $2, $3, $4)`,
		guildID, accountID, won, pts,
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE guilds SET guild_rank_points = guild_rank_points + $1, vault_dp = vault_dp + $2 WHERE id = $3`,
		pts, vaultBonus, guildID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &WarBattleResult{
		GuildID:      guildID,
		Won:          won,
		PointsEarned: pts,
		VaultBonusDP: vaultBonus,
	}, nil
}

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

// ValidateCreateGuildRequest trims/normalizes and validates guild name & tag.
func ValidateCreateGuildRequest(req CreateGuildRequest) (string, string, error) {
	name := strings.TrimSpace(req.Name)
	tag := strings.ToUpper(strings.TrimSpace(req.Tag))
	if len(name) < 3 || len(name) > 64 {
		return "", "", fmt.Errorf("guild name must be 3-64 characters")
	}
	if len(tag) < 2 || len(tag) > 8 {
		return "", "", fmt.Errorf("guild tag must be 2-8 characters")
	}
	return name, tag, nil
}

func (s *Service) CreateGuild(ctx context.Context, leaderID string, req CreateGuildRequest) (*Guild, error) {
	name, tag, err := ValidateCreateGuildRequest(req)
	if err != nil {
		return nil, err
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
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var maxMembers int
	if err := tx.QueryRow(ctx, `SELECT max_members FROM guilds WHERE id = $1 FOR UPDATE`, guildID).Scan(&maxMembers); err != nil {
		return fmt.Errorf("guild not found")
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM guild_members WHERE guild_id = $1`, guildID).Scan(&count); err != nil {
		return err
	}
	if count >= maxMembers {
		return fmt.Errorf("guild is full (%d/%d)", count, maxMembers)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO guild_members (guild_id, account_id, role) VALUES ($1, $2, 'member')`, guildID, accountID); err != nil {
		return fmt.Errorf("already in a guild")
	}
	return tx.Commit(ctx)
}

func (s *Service) LeaveGuild(ctx context.Context, accountID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var guildID, role string
	if err := tx.QueryRow(ctx, `SELECT guild_id::text, role FROM guild_members WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&guildID, &role); err != nil {
		return fmt.Errorf("not in a guild")
	}
	if role == "leader" {
		var memberCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM guild_members WHERE guild_id = $1`, guildID).Scan(&memberCount); err != nil {
			return err
		}
		if memberCount > 1 {
			// Auto-promote the oldest remaining member so leaders are never trapped
			var nextLeader string
			if err := tx.QueryRow(ctx, `
				SELECT account_id::text FROM guild_members
				WHERE guild_id = $1 AND account_id != $2
				ORDER BY joined_at ASC LIMIT 1`, guildID, accountID).Scan(&nextLeader); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE guild_members SET role = 'leader' WHERE guild_id = $1 AND account_id = $2`, guildID, nextLeader); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE guilds SET leader_id = $1 WHERE id = $2`, nextLeader, guildID); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `DELETE FROM guild_members WHERE account_id = $1`, accountID)
			if err != nil {
				return err
			}
			return tx.Commit(ctx)
		}
		// Sole member: disband guild cleanly
		if _, err := tx.Exec(ctx, `DELETE FROM guilds WHERE id = $1`, guildID); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM guild_members WHERE account_id = $1`, accountID); err != nil {
		return err
	}
	return tx.Commit(ctx)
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
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("insufficient Duel Points")
	}

	if _, err := tx.Exec(ctx, `UPDATE guilds SET vault_dp = vault_dp + $1 WHERE id = $2`, amountDP, guildID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) PlayWarBattle(ctx context.Context, accountID string) (*WarBattleResult, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var guildID string
	if err := tx.QueryRow(ctx, `SELECT guild_id FROM guild_members WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&guildID); err != nil {
		return nil, fmt.Errorf("must belong to a guild to fight in Guild Wars")
	}

	// Enforce daily Guild War battle cap (5 battles per 24h)
	var todayBattles int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM guild_war_battles
		WHERE account_id = $1 AND fought_at >= NOW() - INTERVAL '24 hours'`, accountID,
	).Scan(&todayBattles); err != nil {
		return nil, err
	}
	if todayBattles >= 5 {
		return nil, fmt.Errorf("daily Guild War battle limit reached (5/5) — return tomorrow")
	}

	won := rand.Float64() < 0.62
	pts := 10
	vaultBonus := int64(50)
	if won {
		pts = 50
		vaultBonus = 250
	}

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

package account

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,24}$`)

type Service struct { db *pgxpool.Pool; rdb *redis.Client }
func NewService(db *pgxpool.Pool, rdb *redis.Client) *Service { return &Service{db:db,rdb:rdb} }

type Account struct {
	ID        string `json:"id"`
	DuelistID int64  `json:"duelist_id"`
	Username  string `json:"username"`
	IsAlt     bool   `json:"is_alt"`
	IsGuest   bool   `json:"is_guest"`
}

// ValidateUsername trims and validates a duelist display username (3-24 chars, alphanumeric/_/-).
func ValidateUsername(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	if !usernamePattern.MatchString(u) {
		return "", fmt.Errorf("username must be 3-24 characters (letters, numbers, _ or -)")
	}
	return u, nil
}

func (s *Service) GetMe(ctx context.Context, accountID string) (*Account, error) {
	var a Account
	err := s.db.QueryRow(ctx,
		`SELECT id,duelist_id,username,is_alt,(email LIKE '%@guest.duelworld.local') FROM accounts WHERE id=$1`, accountID,
	).Scan(&a.ID,&a.DuelistID,&a.Username,&a.IsAlt,&a.IsGuest)
	return &a, err
}

func (s *Service) UpdateUsername(ctx context.Context, accountID, rawUsername string) (*Account, error) {
	username, err := ValidateUsername(rawUsername)
	if err != nil {
		return nil, err
	}
	var a Account
	err = s.db.QueryRow(ctx, `
		UPDATE accounts SET username = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, duelist_id, username, is_alt`,
		username, accountID,
	).Scan(&a.ID, &a.DuelistID, &a.Username, &a.IsAlt)
	if err != nil {
		return nil, fmt.Errorf("could not update username (it may already be taken)")
	}
	return &a, nil
}

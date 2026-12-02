package account

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Service struct { db *pgxpool.Pool; rdb *redis.Client }
func NewService(db *pgxpool.Pool, rdb *redis.Client) *Service { return &Service{db:db,rdb:rdb} }

type Account struct {
	ID        string `json:"id"`
	DuelistID int64  `json:"duelist_id"`
	Username  string `json:"username"`
	IsAlt     bool   `json:"is_alt"`
}

func (s *Service) GetMe(ctx context.Context, accountID string) (*Account, error) {
	var a Account
	err := s.db.QueryRow(ctx,
		`SELECT id,duelist_id,username,is_alt FROM accounts WHERE id=$1`, accountID,
	).Scan(&a.ID,&a.DuelistID,&a.Username,&a.IsAlt)
	return &a, err
}

package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/duelworld/backend/pkg/config"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	cfg *config.Config
}
func NewService(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	return &Service{db: db, rdb: rdb, cfg: cfg}
}

type RegisterRequest struct {
	Username          string `json:"username"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	IsAlt             bool   `json:"is_alt"`
	DeviceFingerprint string `json:"device_fingerprint"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type AuthResponse struct {
	Token     string `json:"token"`
	AccountID string `json:"account_id"`
	DuelistID int64  `json:"duelist_id"`
	Username  string `json:"username"`
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	// 2-account restriction
	if req.DeviceFingerprint != "" {
		var count int
		s.db.QueryRow(ctx,
			`SELECT COUNT(*) FROM accounts WHERE device_fingerprint=$1`, req.DeviceFingerprint,
		).Scan(&count)
		if count >= 2 {
			return nil, fmt.Errorf("maximum of 2 accounts allowed per device")
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	acctID := uuid.New().String()
	var duelistID int64
	err = s.db.QueryRow(ctx, `
		INSERT INTO accounts (id,username,email,password_hash,device_fingerprint,is_alt)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING duelist_id`,
		acctID, req.Username, req.Email, string(hash), req.DeviceFingerprint, req.IsAlt,
	).Scan(&duelistID)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	s.db.Exec(ctx, `INSERT INTO account_wallets     (account_id, duel_points) VALUES ($1, 500)`, acctID)
	s.db.Exec(ctx, `INSERT INTO account_progression (account_id) VALUES ($1)`, acctID)
	s.db.Exec(ctx, `INSERT INTO player_stamina      (account_id) VALUES ($1)`, acctID)
	token, err := s.signJWT(acctID, duelistID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, AccountID: acctID, DuelistID: duelistID, Username: req.Username}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	var acctID, username, hash string
	var duelistID int64
	err := s.db.QueryRow(ctx,
		`SELECT id,duelist_id,username,password_hash FROM accounts WHERE email=$1 AND is_banned=FALSE`,
		req.Email,
	).Scan(&acctID, &duelistID, &username, &hash)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	token, err := s.signJWT(acctID, duelistID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, AccountID: acctID, DuelistID: duelistID, Username: username}, nil
}

func (s *Service) signJWT(accountID string, duelistID int64) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"account_id": accountID,
		"duelist_id": duelistID,
		"exp":        time.Now().Add(time.Duration(s.cfg.JWTExpiryHours) * time.Hour).Unix(),
		"iat":        time.Now().Unix(),
	}).SignedString([]byte(s.cfg.JWTSecret))
}

package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/duelworld/backend/pkg/config"
	"github.com/duelworld/backend/pkg/middleware"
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

func ValidateRegistrationInput(username, email, password string) error {
	u := strings.TrimSpace(username)
	if len(u) < 3 || len(u) > 32 {
		return fmt.Errorf("username must be between 3 and 32 characters")
	}
	for _, r := range u {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return fmt.Errorf("username may only contain letters, numbers, '_' and '-'")
		}
	}
	e := strings.TrimSpace(email)
	if _, err := mail.ParseAddress(e); err != nil || !strings.Contains(e, ".") {
		return fmt.Errorf("invalid email address")
	}
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("password must be between 8 and 72 characters")
	}
	return nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.DeviceFingerprint = strings.TrimSpace(req.DeviceFingerprint)
	if len(req.DeviceFingerprint) > 255 {
		req.DeviceFingerprint = req.DeviceFingerprint[:255]
	}
	if err := ValidateRegistrationInput(req.Username, req.Email, req.Password); err != nil {
		return nil, err
	}

	// 2-account restriction per device fingerprint
	if req.DeviceFingerprint != "" {
		var count int
		if err := s.db.QueryRow(ctx,
			`SELECT COUNT(*) FROM accounts WHERE device_fingerprint=$1`, req.DeviceFingerprint,
		).Scan(&count); err == nil && count >= 2 {
			return nil, fmt.Errorf("maximum of 2 accounts allowed per device")
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	acctID := uuid.New().String()
	var duelistID int64
	// Never trust client-supplied is_alt directly; default false unless linked server-side
	err = tx.QueryRow(ctx, `
		INSERT INTO accounts (id,username,email,password_hash,device_fingerprint,is_alt)
		VALUES ($1,$2,$3,$4,$5,FALSE) RETURNING duelist_id`,
		acctID, req.Username, req.Email, string(hash), req.DeviceFingerprint,
	).Scan(&duelistID)
	if err != nil {
		return nil, fmt.Errorf("username or email already in use")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO account_wallets (account_id, duel_points) VALUES ($1, 500)`, acctID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO account_progression (account_id) VALUES ($1)`, acctID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	sessionID := uuid.New().String()
	_, _ = s.db.Exec(ctx, `UPDATE accounts SET active_session_id = $1 WHERE id = $2`, sessionID, acctID)
	middleware.SetCachedSession(acctID, sessionID, false)

	token, err := s.signJWT(acctID, duelistID, sessionID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, AccountID: acctID, DuelistID: duelistID, Username: req.Username}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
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
	sessionID := uuid.New().String()
	if _, err := s.db.Exec(ctx, `UPDATE accounts SET active_session_id = $1 WHERE id = $2`, sessionID, acctID); err != nil {
		return nil, err
	}
	middleware.SetCachedSession(acctID, sessionID, false)

	token, err := s.signJWT(acctID, duelistID, sessionID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, AccountID: acctID, DuelistID: duelistID, Username: username}, nil
}

// GuestLogin creates an instant guest account using a cryptographically random
// username, non-routable email, and strong password, delegating to Register so
// device limits, wallets, progression, and single-session locks apply identically.
func (s *Service) GuestLogin(ctx context.Context, deviceFingerprint string) (*AuthResponse, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		raw := make([]byte, 4)
		if _, err := rand.Read(raw); err != nil {
			return nil, fmt.Errorf("failed to generate guest identity")
		}
		tag := strings.ToUpper(hex.EncodeToString(raw))
		pwRaw := make([]byte, 16)
		if _, err := rand.Read(pwRaw); err != nil {
			return nil, fmt.Errorf("failed to generate guest credentials")
		}
		res, err := s.Register(ctx, RegisterRequest{
			Username:          "Duelist_" + tag[:6],
			Email:             "guest_" + strings.ToLower(tag) + "@guest.duelworld.local",
			Password:          hex.EncodeToString(pwRaw),
			DeviceFingerprint: deviceFingerprint,
		})
		if err == nil {
			return res, nil
		}
		lastErr = err
		if !strings.Contains(err.Error(), "already in use") {
			return nil, err
		}
	}
	return nil, lastErr
}

type UpgradeGuestRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UpgradeGuest binds a real username, email, and password to an existing guest
// account without losing progress, cards, wallets, or the active session.
func (s *Service) UpgradeGuest(ctx context.Context, accountID string, req UpgradeGuestRequest) (*AuthResponse, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := ValidateRegistrationInput(req.Username, req.Email, req.Password); err != nil {
		return nil, err
	}
	if strings.HasSuffix(req.Email, "@guest.duelworld.local") {
		return nil, fmt.Errorf("please use a real email address")
	}

	var currentEmail, sessionID string
	var duelistID int64
	err := s.db.QueryRow(ctx,
		`SELECT email, duelist_id, COALESCE(active_session_id, '') FROM accounts WHERE id = $1 AND is_banned = FALSE`,
		accountID,
	).Scan(&currentEmail, &duelistID, &sessionID)
	if err != nil {
		return nil, fmt.Errorf("account not found")
	}
	if !strings.HasSuffix(currentEmail, "@guest.duelworld.local") {
		return nil, fmt.Errorf("account is already linked to an email")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(ctx, `
		UPDATE accounts
		SET username = $1, email = $2, password_hash = $3, updated_at = NOW()
		WHERE id = $4`,
		req.Username, req.Email, string(hash), accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("username or email already in use")
	}

	if sessionID == "" {
		sessionID = uuid.New().String()
		_, _ = s.db.Exec(ctx, `UPDATE accounts SET active_session_id = $1 WHERE id = $2`, sessionID, accountID)
	}
	middleware.SetCachedSession(accountID, sessionID, false)

	token, err := s.signJWT(accountID, duelistID, sessionID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, AccountID: accountID, DuelistID: duelistID, Username: req.Username}, nil
}

func (s *Service) Logout(ctx context.Context, accountID string) error {
	if accountID == "" {
		return nil
	}
	_, err := s.db.Exec(ctx, `UPDATE accounts SET active_session_id = '' WHERE id = $1`, accountID)
	middleware.InvalidateBanCache(accountID)
	return err
}

func (s *Service) signJWT(accountID string, duelistID int64, sessionID string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"account_id": accountID,
		"duelist_id": duelistID,
		"sid":        sessionID,
		"exp":        time.Now().Add(time.Duration(s.cfg.JWTExpiryHours) * time.Hour).Unix(),
		"iat":        time.Now().Unix(),
	}).SignedString([]byte(s.cfg.JWTSecret))
}

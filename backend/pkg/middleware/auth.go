package middleware

import (
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	banCacheTTL     = 30 * time.Second
	banCacheMaxSize = 4096
)

type banCacheEntry struct {
	isBanned  bool
	sessionID string
	expiresAt time.Time
}

var (
	banCacheMu sync.RWMutex
	banCache   = make(map[string]banCacheEntry)
)

// InvalidateBanCache immediately evicts a cached account ban/session entry.
func InvalidateBanCache(accountID string) {
	banCacheMu.Lock()
	delete(banCache, accountID)
	banCacheMu.Unlock()
}

func getCachedAccountAuth(accountID string) (isBanned bool, sessionID string, ok bool) {
	now := time.Now()
	banCacheMu.RLock()
	entry, exists := banCache[accountID]
	banCacheMu.RUnlock()
	if !exists || now.After(entry.expiresAt) {
		return false, "", false
	}
	return entry.isBanned, entry.sessionID, true
}

func SetCachedSession(accountID, sessionID string, isBanned bool) {
	now := time.Now()
	banCacheMu.Lock()
	if len(banCache) >= banCacheMaxSize {
		for k, v := range banCache {
			if now.After(v.expiresAt) {
				delete(banCache, k)
			}
		}
		if len(banCache) >= banCacheMaxSize {
			clear(banCache)
		}
	}
	banCache[accountID] = banCacheEntry{
		isBanned:  isBanned,
		sessionID: sessionID,
		expiresAt: now.Add(banCacheTTL),
	}
	banCacheMu.Unlock()
}

type Claims struct {
	AccountID string `json:"account_id"`
	DuelistID int64  `json:"duelist_id"`
	SessionID string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

func JWTAuth(secret string, db ...*pgxpool.Pool) fiber.Handler {
	var pool *pgxpool.Pool
	if len(db) > 0 {
		pool = db[0]
	}
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		var tokenStr string
		if strings.HasPrefix(header, "Bearer ") {
			tokenStr = strings.TrimPrefix(header, "Bearer ")
		} else if strings.EqualFold(c.Get("Upgrade"), "websocket") && c.Query("token") != "" {
			tokenStr = c.Query("token")
		} else {
			return fiber.ErrUnauthorized
		}
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid || claims.AccountID == "" {
			return fiber.ErrUnauthorized
		}
		if pool != nil {
			isBanned, activeSID, cached := getCachedAccountAuth(claims.AccountID)
			if !cached {
				if err := pool.QueryRow(c.Context(), `SELECT is_banned, COALESCE(active_session_id, '') FROM accounts WHERE id = $1`, claims.AccountID).Scan(&isBanned, &activeSID); err != nil {
					return fiber.ErrUnauthorized
				}
				SetCachedSession(claims.AccountID, activeSID, isBanned)
			}
			if isBanned {
				return fiber.ErrUnauthorized
			}
			if activeSID == "" || claims.SessionID == "" || claims.SessionID != activeSID {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   "session_replaced",
					"message": "Your session has expired or signed in on another device.",
				})
			}
		}
		c.Locals("account_id", claims.AccountID)
		c.Locals("duelist_id", claims.DuelistID)
		return c.Next()
	}
}

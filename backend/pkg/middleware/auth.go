package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Claims struct {
	AccountID string `json:"account_id"`
	DuelistID int64  `json:"duelist_id"`
	jwt.RegisteredClaims
}

func JWTAuth(secret string, db ...*pgxpool.Pool) fiber.Handler {
	var pool *pgxpool.Pool
	if len(db) > 0 {
		pool = db[0]
	}
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return fiber.ErrUnauthorized
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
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
			var isBanned bool
			if err := pool.QueryRow(c.Context(), `SELECT is_banned FROM accounts WHERE id = $1`, claims.AccountID).Scan(&isBanned); err != nil || isBanned {
				return fiber.ErrUnauthorized
			}
		}
		c.Locals("account_id", claims.AccountID)
		c.Locals("duelist_id", claims.DuelistID)
		return c.Next()
	}
}

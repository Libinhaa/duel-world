package db

import (
	"log"
	"strings"

	"github.com/redis/go-redis/v9"
)

// NewRedis returns a Redis client when url is provided, or nil when omitted
// (all services fall back cleanly to PostgreSQL when Redis is nil).
func NewRedis(url string) *redis.Client {
	u := strings.TrimSpace(url)
	if u == "" {
		log.Println("[redis] REDIS_URL not set — running in Postgres-only mode")
		return nil
	}
	opts, err := redis.ParseURL(u)
	if err != nil {
		log.Printf("[redis] invalid REDIS_URL (%v) — running in Postgres-only mode", err)
		return nil
	}
	return redis.NewClient(opts)
}

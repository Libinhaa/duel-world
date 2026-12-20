package admin

import (
	"context"
	"crypto/subtle"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/duelworld/backend/pkg/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditLogEntry struct {
	ID         int64     `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	Category   string    `json:"category"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	StatusCode int       `json:"status_code"`
	AccountID  string    `json:"account_id"`
	IPAddress  string    `json:"ip_address"`
	DurationMs int       `json:"duration_ms"`
	Summary    string    `json:"summary"`
}

type AdminOverview struct {
	TotalAccounts   int64 `json:"total_accounts"`
	BannedAccounts  int64 `json:"banned_accounts"`
	TotalDP         int64 `json:"total_dp"`
	TotalSC         int64 `json:"total_sc"`
	TotalDuels      int64 `json:"total_duels"`
	ActiveListings  int64 `json:"active_listings"`
	OpenTournaments int64 `json:"open_tournaments"`
	TotalLogs       int64 `json:"total_logs"`
}

type AdminAccountRow struct {
	ID            string     `json:"id"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	IsBanned      bool       `json:"is_banned"`
	DuelistLevel  int        `json:"duelist_level"`
	RankTier      string     `json:"rank_tier"`
	DuelPoints    int64      `json:"duel_points"`
	SoulCrystals  int        `json:"soul_crystals"`
	CardDust      int64      `json:"card_dust"`
	ShadowEssence int64      `json:"shadow_essence"`
	VIPLevel      int        `json:"vip_level"`
	VIPExpiresAt  *time.Time `json:"vip_expires_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Service struct {
	db    *pgxpool.Pool
	logCh chan AuditLogEntry
}

func NewService(db *pgxpool.Pool) *Service {
	s := &Service{
		db:    db,
		logCh: make(chan AuditLogEntry, 1024),
	}
	if db != nil {
		go s.runLogWriter()
	}
	return s
}

func (s *Service) runLogWriter() {
	for entry := range s.logCh {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, _ = s.db.Exec(ctx, `
			INSERT INTO admin_audit_logs (category, method, path, status_code, account_id, ip_address, duration_ms, summary)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			entry.Category, entry.Method, entry.Path, entry.StatusCode,
			entry.AccountID, entry.IPAddress, entry.DurationMs, entry.Summary)
		cancel()
	}
}

// LogAsync enqueues an audit event without blocking gameplay requests.
func (s *Service) LogAsync(entry AuditLogEntry) {
	if s == nil || s.db == nil {
		return
	}
	select {
	case s.logCh <- entry:
	default:
		// Drop silently if channel is saturated so API stays responsive
	}
}

func classifyPath(p string) string {
	switch {
	case strings.HasPrefix(p, "/api/v1/admin"):
		return "admin"
	case strings.HasPrefix(p, "/api/v1/auth"):
		return "auth"
	case strings.HasPrefix(p, "/api/v1/duels"), strings.HasPrefix(p, "/api/v1/pve"):
		return "battle"
	case strings.HasPrefix(p, "/api/v1/pvp"):
		return "pvp"
	case strings.HasPrefix(p, "/api/v1/market"), strings.HasPrefix(p, "/api/v1/trades"):
		return "economy"
	case strings.HasPrefix(p, "/api/v1/store"), strings.HasPrefix(p, "/api/v1/vip"), strings.HasPrefix(p, "/api/v1/stripe"), strings.HasPrefix(p, "/api/v1/pass"):
		return "shop"
	case strings.HasPrefix(p, "/api/v1/social"), strings.HasPrefix(p, "/api/v1/guilds"):
		return "social"
	case strings.HasPrefix(p, "/api/v1/tournaments"):
		return "tournament"
	case strings.HasPrefix(p, "/api/v1/farm"):
		return "farm"
	case strings.HasPrefix(p, "/api/v1/cards"), strings.HasPrefix(p, "/api/v1/me/decks"):
		return "cards"
	default:
		return "api"
	}
}

// AuditMiddleware logs all /api/v1/* calls asynchronously without storing passwords, tokens, or secrets.
func (s *Service) AuditMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		p := c.Path()
		if !strings.HasPrefix(p, "/api/v1/") || p == "/api/v1/version" || p == "/api/v1/admin/logs" {
			return c.Next()
		}
		start := time.Now()
		err := c.Next()
		dur := int(time.Since(start).Milliseconds())
		status := c.Response().StatusCode()
		if err != nil {
			if fe, ok := err.(*fiber.Error); ok {
				status = fe.Code
			} else {
				status = fiber.StatusInternalServerError
			}
		}
		acctID, _ := c.Locals("account_id").(string)
		s.LogAsync(AuditLogEntry{
			Category:   classifyPath(p),
			Method:     c.Method(),
			Path:       p,
			StatusCode: status,
			AccountID:  acctID,
			IPAddress:  c.IP(),
			DurationMs: dur,
			Summary:    fmt.Sprintf("%s %s -> %d (%dms)", c.Method(), p, status, dur),
		})
		return err
	}
}

// RequireAdminKey fails closed if ADMIN_SECRET_KEY is not configured and compares in constant time.
func RequireAdminKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		secret := os.Getenv("ADMIN_SECRET_KEY")
		if len(secret) < 12 {
			return fiber.NewError(fiber.StatusServiceUnavailable, "admin panel is not configured on this server")
		}
		provided := strings.TrimSpace(c.Get("X-Admin-Key"))
		if subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) != 1 {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid admin key")
		}
		return c.Next()
	}
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Overview(c *fiber.Ctx) error {
	ctx := c.Context()
	var o AdminOverview
	_ = h.svc.db.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_banned = TRUE) FROM accounts`).Scan(&o.TotalAccounts, &o.BannedAccounts)
	_ = h.svc.db.QueryRow(ctx, `SELECT COALESCE(SUM(duel_points), 0), COALESCE(SUM(soul_crystals), 0) FROM account_wallets`).Scan(&o.TotalDP, &o.TotalSC)
	_ = h.svc.db.QueryRow(ctx, `SELECT COUNT(*) FROM duel_logs`).Scan(&o.TotalDuels)
	_ = h.svc.db.QueryRow(ctx, `SELECT COUNT(*) FROM market_listings WHERE status = 'active'`).Scan(&o.ActiveListings)
	_ = h.svc.db.QueryRow(ctx, `SELECT COUNT(*) FROM tournaments WHERE status = 'open'`).Scan(&o.OpenTournaments)
	_ = h.svc.db.QueryRow(ctx, `SELECT COUNT(*) FROM admin_audit_logs`).Scan(&o.TotalLogs)
	return c.JSON(fiber.Map{"overview": o})
}

func (h *Handler) ListLogs(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "100"))
	if limit < 1 || limit > 300 {
		limit = 100
	}
	category := strings.TrimSpace(c.Query("category"))
	search := strings.TrimSpace(c.Query("q"))
	statusMin, _ := strconv.Atoi(c.Query("status_min", "0"))

	rows, err := h.svc.db.Query(c.Context(), `
		SELECT id, created_at, category, method, path, status_code, account_id, ip_address, duration_ms, summary
		FROM admin_audit_logs
		WHERE ($1 = '' OR category = $1)
		  AND ($2 = 0 OR status_code >= $2)
		  AND ($3 = '' OR path ILIKE '%' || $3 || '%' OR summary ILIKE '%' || $3 || '%' OR account_id ILIKE '%' || $3 || '%' OR ip_address ILIKE '%' || $3 || '%')
		ORDER BY id DESC
		LIMIT $4`, category, statusMin, search, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	logs := make([]AuditLogEntry, 0, limit)
	for rows.Next() {
		var e AuditLogEntry
		if rows.Scan(&e.ID, &e.CreatedAt, &e.Category, &e.Method, &e.Path, &e.StatusCode, &e.AccountID, &e.IPAddress, &e.DurationMs, &e.Summary) == nil {
			logs = append(logs, e)
		}
	}
	return c.JSON(fiber.Map{"logs": logs})
}

func (h *Handler) ListAccounts(c *fiber.Ctx) error {
	search := strings.TrimSpace(c.Query("q"))
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := h.svc.db.Query(c.Context(), `
		SELECT a.id::text, a.username, a.email, a.is_banned,
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
		       COALESCE(aw.duel_points, 0), COALESCE(aw.soul_crystals, 0),
		       COALESCE(aw.card_dust, 0), COALESCE(aw.shadow_essence, 0),
		       COALESCE(pv.vip_level, 0), pv.vip_expires_at, a.created_at
		FROM accounts a
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN account_wallets aw ON aw.account_id = a.id
		LEFT JOIN player_vip pv ON pv.account_id = a.id
		WHERE ($1 = '' OR a.username ILIKE '%' || $1 || '%' OR a.email ILIKE '%' || $1 || '%' OR a.id::text ILIKE '%' || $1 || '%')
		ORDER BY a.created_at DESC
		LIMIT $2`, search, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	out := make([]AdminAccountRow, 0, limit)
	for rows.Next() {
		var r AdminAccountRow
		if rows.Scan(&r.ID, &r.Username, &r.Email, &r.IsBanned,
			&r.DuelistLevel, &r.RankTier,
			&r.DuelPoints, &r.SoulCrystals, &r.CardDust, &r.ShadowEssence,
			&r.VIPLevel, &r.VIPExpiresAt, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"accounts": out})
}

func (h *Handler) SetBan(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Banned bool   `json:"banned"`
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	tag, err := h.svc.db.Exec(c.Context(), `UPDATE accounts SET is_banned = $1 WHERE id = $2::uuid`, req.Banned, id)
	if err != nil || tag.RowsAffected() == 0 {
		return fiber.NewError(fiber.StatusNotFound, "account not found")
	}
	middleware.InvalidateBanCache(id)
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN BAN=%v target=%s reason=%s", req.Banned, id, strings.TrimSpace(req.Reason)),
	})
	return c.JSON(fiber.Map{"ok": true, "account_id": id, "is_banned": req.Banned})
}

func (h *Handler) AdjustWallet(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		DuelPoints    int64  `json:"duel_points"`
		SoulCrystals  int    `json:"soul_crystals"`
		CardDust      int64  `json:"card_dust"`
		ShadowEssence int64  `json:"shadow_essence"`
		Reason        string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	tag, err := h.svc.db.Exec(c.Context(), `
		UPDATE account_wallets
		SET duel_points = GREATEST(0, duel_points + $1),
		    soul_crystals = GREATEST(0, soul_crystals + $2),
		    card_dust = GREATEST(0, card_dust + $3),
		    shadow_essence = GREATEST(0, shadow_essence + $4),
		    updated_at = NOW()
		WHERE account_id = $5::uuid`,
		req.DuelPoints, req.SoulCrystals, req.CardDust, req.ShadowEssence, id)
	if err != nil || tag.RowsAffected() == 0 {
		return fiber.NewError(fiber.StatusNotFound, "wallet not found")
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN WALLET target=%s DP=%+d SC=%+d Dust=%+d Ess=%+d reason=%s", id, req.DuelPoints, req.SoulCrystals, req.CardDust, req.ShadowEssence, strings.TrimSpace(req.Reason)),
	})
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) GrantVIP(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Days  int `json:"days"`
		Level int `json:"level"`
	}
	if err := c.BodyParser(&req); err != nil || req.Days < 0 || req.Days > 3650 {
		return fiber.NewError(fiber.StatusBadRequest, "days must be between 0 and 3650")
	}
	if req.Days == 0 {
		if _, err := h.svc.db.Exec(c.Context(), `
			UPDATE player_vip SET vip_level = 0, vip_expires_at = NOW() - INTERVAL '1 second', updated_at = NOW()
			WHERE account_id = $1::uuid`, id); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
	} else {
		lvl := req.Level
		if lvl < 1 || lvl > 5 {
			lvl = 3
		}
		if _, err := h.svc.db.Exec(c.Context(), `
			INSERT INTO player_vip (account_id, vip_level, vip_expires_at)
			VALUES ($1::uuid, $2, NOW() + make_interval(days => $3))
			ON CONFLICT (account_id) DO UPDATE SET
				vip_level = GREATEST(player_vip.vip_level, $2),
				vip_expires_at = GREATEST(NOW(), COALESCE(player_vip.vip_expires_at, NOW())) + make_interval(days => $3),
				updated_at = NOW()`, id, lvl, req.Days); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN VIP target=%s days=%d level=%d", id, req.Days, req.Level),
	})
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) Broadcast(c *fiber.Ctx) error {
	var req struct {
		Message string `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	msg := strings.TrimSpace(req.Message)
	if len(msg) < 3 || len(msg) > 280 {
		return fiber.NewError(fiber.StatusBadRequest, "message must be 3-280 characters")
	}
	if _, err := h.svc.db.Exec(c.Context(), `
		INSERT INTO social_activity_feed (account_id, username, event_type, summary)
		VALUES ((SELECT id FROM accounts ORDER BY created_at ASC LIMIT 1), 'ADMIN', 'announcement', $1)`, msg); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN BROADCAST: %s", msg),
	})
	return c.JSON(fiber.Map{"ok": true})
}

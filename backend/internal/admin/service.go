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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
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
	DuelistID     int64      `json:"duelist_id"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	EmailVerified bool       `json:"email_verified"`
	IsBanned      bool       `json:"is_banned"`
	BanReason     string     `json:"ban_reason"`
	IsAlt         bool       `json:"is_alt"`
	DuelistLevel  int        `json:"duelist_level"`
	DuelistXP     int64      `json:"duelist_xp"`
	RankTier      string     `json:"rank_tier"`
	RankDivision  int        `json:"rank_division"`
	RankPoints    int        `json:"rank_points"`
	TotalWins     int64      `json:"total_wins"`
	TotalLosses   int64      `json:"total_losses"`
	DuelPoints    int64      `json:"duel_points"`
	SoulCrystals  int64      `json:"soul_crystals"`
	CardDust      int64      `json:"card_dust"`
	CardFragments int64      `json:"card_fragments"`
	ShadowEssence int64      `json:"shadow_essence"`
	VIPLevel      int        `json:"vip_level"`
	VIPExpiresAt  *time.Time `json:"vip_expires_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type AdminPlayerCard struct {
	CardID      int64  `json:"card_id"`
	Name        string `json:"name"`
	CardType    string `json:"card_type"`
	Quantity    int    `json:"quantity"`
	FoilLevel   int    `json:"foil_level"`
	IsTradeable bool   `json:"is_tradeable"`
	ImageSmall  string `json:"image_url_small"`
}

type AdminPlayerDeck struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slot      int    `json:"slot"`
	Strategy  string `json:"strategy"`
	IsActive  bool   `json:"is_active"`
	CardCount int    `json:"card_count"`
}

type AdminAccountDetail struct {
	ID            string            `json:"id"`
	DuelistID     int64             `json:"duelist_id"`
	Username      string            `json:"username"`
	Email         string            `json:"email"`
	EmailVerified bool              `json:"email_verified"`
	IsBanned      bool              `json:"is_banned"`
	BanReason     string            `json:"ban_reason"`
	IsAlt         bool              `json:"is_alt"`
	IPAddress     string            `json:"ip_address"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	DuelPoints    int64             `json:"duel_points"`
	SoulCrystals  int64             `json:"soul_crystals"`
	CardDust      int64             `json:"card_dust"`
	CardFragments int64             `json:"card_fragments"`
	ShadowEssence int64             `json:"shadow_essence"`
	DuelistLevel  int               `json:"duelist_level"`
	DuelistXP     int64             `json:"duelist_xp"`
	RankTier      string            `json:"rank_tier"`
	RankDivision  int               `json:"rank_division"`
	RankPoints    int               `json:"rank_points"`
	PeakRankTier  string            `json:"peak_rank_tier"`
	TotalWins     int64             `json:"total_wins"`
	TotalLosses   int64             `json:"total_losses"`
	VIPLevel      int               `json:"vip_level"`
	VIPExpiresAt  *time.Time        `json:"vip_expires_at,omitempty"`
	Cards         []AdminPlayerCard `json:"cards"`
	Decks         []AdminPlayerDeck `json:"decks"`
	RecentLogs    []AuditLogEntry   `json:"recent_logs"`
}

type AdminCardSearchRow struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CardType   string `json:"card_type"`
	Attribute  string `json:"attribute"`
	Level      int    `json:"level"`
	ATK        int    `json:"atk"`
	DEF        int    `json:"def"`
	BanStatus  string `json:"ban_status"`
	ImageSmall string `json:"image_url_small"`
}

type AdminMarketRow struct {
	ID         string    `json:"id"`
	SellerID   string    `json:"seller_id"`
	SellerName string    `json:"seller_name"`
	CardID     int64     `json:"card_id"`
	CardName   string    `json:"card_name"`
	Quantity   int       `json:"quantity"`
	PriceDP    int64     `json:"price_dp"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type AdminTournamentRow struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	MaxPlayers   int       `json:"max_players"`
	PlayersCount int       `json:"players_count"`
	EntryFeeDP   int64     `json:"entry_fee_dp"`
	PrizePoolDP  int64     `json:"prize_pool_dp"`
	WinnerName   string    `json:"winner_name"`
	CreatedAt    time.Time `json:"created_at"`
}

type AdminAnnouncementRow struct {
	ID        int64     `json:"id"`
	Summary   string    `json:"summary"`
	CreatedAt time.Time `json:"created_at"`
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
		SELECT a.id::text, COALESCE(a.duelist_id, 0), a.username, a.email, COALESCE(a.email_verified, FALSE),
		       a.is_banned, COALESCE(a.ban_reason, ''), COALESCE(a.is_alt, FALSE),
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.duelist_xp, 0),
		       COALESCE(ap.rank_tier, 'Rookie'), COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
		       COALESCE(ap.total_wins, 0), COALESCE(ap.total_losses, 0),
		       COALESCE(aw.duel_points, 0), COALESCE(aw.soul_crystals, 0),
		       COALESCE(aw.card_dust, 0), COALESCE(aw.card_fragments, 0), COALESCE(aw.shadow_essence, 0),
		       COALESCE(pv.vip_level, 0), pv.vip_expires_at, a.created_at
		FROM accounts a
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN account_wallets aw ON aw.account_id = a.id
		LEFT JOIN player_vip pv ON pv.account_id = a.id
		WHERE ($1 = '' OR a.username ILIKE '%' || $1 || '%' OR a.email ILIKE '%' || $1 || '%' OR a.id::text ILIKE '%' || $1 || '%' OR a.duelist_id::text = $1)
		ORDER BY a.created_at DESC
		LIMIT $2`, search, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	out := make([]AdminAccountRow, 0, limit)
	for rows.Next() {
		var r AdminAccountRow
		if rows.Scan(&r.ID, &r.DuelistID, &r.Username, &r.Email, &r.EmailVerified,
			&r.IsBanned, &r.BanReason, &r.IsAlt,
			&r.DuelistLevel, &r.DuelistXP,
			&r.RankTier, &r.RankDivision, &r.RankPoints,
			&r.TotalWins, &r.TotalLosses,
			&r.DuelPoints, &r.SoulCrystals, &r.CardDust, &r.CardFragments, &r.ShadowEssence,
			&r.VIPLevel, &r.VIPExpiresAt, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"accounts": out})
}

func (h *Handler) GetAccountDetail(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := c.Context()
	var d AdminAccountDetail
	err := h.svc.db.QueryRow(ctx, `
		SELECT a.id::text, COALESCE(a.duelist_id, 0), a.username, a.email, COALESCE(a.email_verified, FALSE),
		       a.is_banned, COALESCE(a.ban_reason, ''), COALESCE(a.is_alt, FALSE),
		       COALESCE(host(a.ip_address), ''), a.created_at, a.updated_at,
		       COALESCE(aw.duel_points, 0), COALESCE(aw.soul_crystals, 0),
		       COALESCE(aw.card_dust, 0), COALESCE(aw.card_fragments, 0), COALESCE(aw.shadow_essence, 0),
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.duelist_xp, 0),
		       COALESCE(ap.rank_tier, 'Rookie'), COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
		       COALESCE(ap.peak_rank_tier, 'Rookie'), COALESCE(ap.total_wins, 0), COALESCE(ap.total_losses, 0),
		       COALESCE(pv.vip_level, 0), pv.vip_expires_at
		FROM accounts a
		LEFT JOIN account_wallets aw ON aw.account_id = a.id
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN player_vip pv ON pv.account_id = a.id
		WHERE a.id = $1::uuid`, id).Scan(
		&d.ID, &d.DuelistID, &d.Username, &d.Email, &d.EmailVerified,
		&d.IsBanned, &d.BanReason, &d.IsAlt,
		&d.IPAddress, &d.CreatedAt, &d.UpdatedAt,
		&d.DuelPoints, &d.SoulCrystals, &d.CardDust, &d.CardFragments, &d.ShadowEssence,
		&d.DuelistLevel, &d.DuelistXP, &d.RankTier, &d.RankDivision, &d.RankPoints,
		&d.PeakRankTier, &d.TotalWins, &d.TotalLosses,
		&d.VIPLevel, &d.VIPExpiresAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fiber.NewError(fiber.StatusNotFound, "account not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	d.Cards = make([]AdminPlayerCard, 0)
	if rows, err := h.svc.db.Query(ctx, `
		SELECT pc.card_id, COALESCE(c.name, ''), COALESCE(c.card_type, ''), pc.quantity,
		       COALESCE(pc.foil_level, 0), COALESCE(pc.is_tradeable, TRUE), COALESCE(c.image_url_small, '')
		FROM player_cards pc
		LEFT JOIN cards c ON c.id = pc.card_id
		WHERE pc.account_id = $1::uuid
		ORDER BY pc.quantity DESC, c.name ASC
		LIMIT 300`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var pc AdminPlayerCard
			if rows.Scan(&pc.CardID, &pc.Name, &pc.CardType, &pc.Quantity, &pc.FoilLevel, &pc.IsTradeable, &pc.ImageSmall) == nil {
				d.Cards = append(d.Cards, pc)
			}
		}
	}

	d.Decks = make([]AdminPlayerDeck, 0)
	if rows, err := h.svc.db.Query(ctx, `
		SELECT pd.id::text, pd.name, pd.slot, pd.strategy, pd.is_active,
		       COALESCE((SELECT SUM(dc.quantity) FROM deck_cards dc WHERE dc.deck_id = pd.id), 0)
		FROM player_decks pd
		WHERE pd.account_id = $1::uuid
		ORDER BY pd.slot ASC`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var dk AdminPlayerDeck
			if rows.Scan(&dk.ID, &dk.Name, &dk.Slot, &dk.Strategy, &dk.IsActive, &dk.CardCount) == nil {
				d.Decks = append(d.Decks, dk)
			}
		}
	}

	d.RecentLogs = make([]AuditLogEntry, 0)
	if rows, err := h.svc.db.Query(ctx, `
		SELECT id, created_at, category, method, path, status_code, account_id, ip_address, duration_ms, summary
		FROM admin_audit_logs
		WHERE account_id = $1
		ORDER BY id DESC
		LIMIT 25`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var e AuditLogEntry
			if rows.Scan(&e.ID, &e.CreatedAt, &e.Category, &e.Method, &e.Path, &e.StatusCode, &e.AccountID, &e.IPAddress, &e.DurationMs, &e.Summary) == nil {
				d.RecentLogs = append(d.RecentLogs, e)
			}
		}
	}

	return c.JSON(fiber.Map{"account": d})
}

func (h *Handler) UpdateAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Username      string `json:"username"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		IsBanned      bool   `json:"is_banned"`
		BanReason     string `json:"ban_reason"`
		IsAlt         bool   `json:"is_alt"`
		NewPassword   string `json:"new_password"`
		DuelPoints    int64  `json:"duel_points"`
		SoulCrystals  int64  `json:"soul_crystals"`
		CardDust      int64  `json:"card_dust"`
		CardFragments int64  `json:"card_fragments"`
		ShadowEssence int64  `json:"shadow_essence"`
		DuelistLevel  int    `json:"duelist_level"`
		DuelistXP     int64  `json:"duelist_xp"`
		RankTier      string `json:"rank_tier"`
		RankDivision  int    `json:"rank_division"`
		RankPoints    int    `json:"rank_points"`
		PeakRankTier  string `json:"peak_rank_tier"`
		TotalWins     int64  `json:"total_wins"`
		TotalLosses   int64  `json:"total_losses"`
		UpdateVIP     bool   `json:"update_vip"`
		VIPLevel      int    `json:"vip_level"`
		VIPDays       int    `json:"vip_days"`
		VIPExpiresAt  string `json:"vip_expires_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if len(username) < 2 || len(username) > 32 {
		return fiber.NewError(fiber.StatusBadRequest, "username must be 2-32 characters")
	}
	if !strings.Contains(email, "@") || len(email) > 255 {
		return fiber.NewError(fiber.StatusBadRequest, "invalid email")
	}
	if req.DuelPoints < 0 {
		req.DuelPoints = 0
	}
	if req.SoulCrystals < 0 {
		req.SoulCrystals = 0
	}
	if req.CardDust < 0 {
		req.CardDust = 0
	}
	if req.CardFragments < 0 {
		req.CardFragments = 0
	}
	if req.ShadowEssence < 0 {
		req.ShadowEssence = 0
	}
	if req.DuelistLevel < 1 {
		req.DuelistLevel = 1
	}
	if req.RankDivision < 1 || req.RankDivision > 5 {
		req.RankDivision = 5
	}
	if strings.TrimSpace(req.RankTier) == "" {
		req.RankTier = "Rookie"
	}
	if strings.TrimSpace(req.PeakRankTier) == "" {
		req.PeakRankTier = req.RankTier
	}

	ctx := c.Context()
	tx, err := h.svc.db.Begin(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var tagRows int64
	if strings.TrimSpace(req.NewPassword) != "" {
		if len(req.NewPassword) < 6 {
			return fiber.NewError(fiber.StatusBadRequest, "new_password must be at least 6 characters")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to hash password")
		}
		tag, err := tx.Exec(ctx, `
			UPDATE accounts
			SET username = $1, email = $2, email_verified = $3,
			    is_banned = $4, ban_reason = $5, is_alt = $6,
			    password_hash = $7, updated_at = NOW()
			WHERE id = $8::uuid`,
			username, email, req.EmailVerified,
			req.IsBanned, strings.TrimSpace(req.BanReason), req.IsAlt,
			string(hash), id)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		tagRows = tag.RowsAffected()
	} else {
		tag, err := tx.Exec(ctx, `
			UPDATE accounts
			SET username = $1, email = $2, email_verified = $3,
			    is_banned = $4, ban_reason = $5, is_alt = $6,
			    updated_at = NOW()
			WHERE id = $7::uuid`,
			username, email, req.EmailVerified,
			req.IsBanned, strings.TrimSpace(req.BanReason), req.IsAlt, id)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		tagRows = tag.RowsAffected()
	}
	if tagRows == 0 {
		return fiber.NewError(fiber.StatusNotFound, "account not found")
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO account_wallets (account_id, duel_points, soul_crystals, card_dust, card_fragments, shadow_essence, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (account_id) DO UPDATE SET
			duel_points = EXCLUDED.duel_points,
			soul_crystals = EXCLUDED.soul_crystals,
			card_dust = EXCLUDED.card_dust,
			card_fragments = EXCLUDED.card_fragments,
			shadow_essence = EXCLUDED.shadow_essence,
			updated_at = NOW()`,
		id, req.DuelPoints, req.SoulCrystals, req.CardDust, req.CardFragments, req.ShadowEssence); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO account_progression (account_id, duelist_level, duelist_xp, rank_tier, rank_division, rank_points, peak_rank_tier, total_wins, total_losses, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		ON CONFLICT (account_id) DO UPDATE SET
			duelist_level = EXCLUDED.duelist_level,
			duelist_xp = EXCLUDED.duelist_xp,
			rank_tier = EXCLUDED.rank_tier,
			rank_division = EXCLUDED.rank_division,
			rank_points = EXCLUDED.rank_points,
			peak_rank_tier = EXCLUDED.peak_rank_tier,
			total_wins = EXCLUDED.total_wins,
			total_losses = EXCLUDED.total_losses,
			updated_at = NOW()`,
		id, req.DuelistLevel, req.DuelistXP, req.RankTier, req.RankDivision, req.RankPoints, req.PeakRankTier, req.TotalWins, req.TotalLosses); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if req.UpdateVIP {
		if req.VIPLevel <= 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_vip (account_id, vip_level, vip_expires_at, updated_at)
				VALUES ($1::uuid, 0, NOW() - INTERVAL '1 second', NOW())
				ON CONFLICT (account_id) DO UPDATE SET
					vip_level = 0, vip_expires_at = NOW() - INTERVAL '1 second', updated_at = NOW()`, id); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		} else {
			lvl := req.VIPLevel
			if lvl > 5 {
				lvl = 5
			}
			var exp *time.Time
			if s := strings.TrimSpace(req.VIPExpiresAt); s != "" {
				if parsed, err := time.Parse("2006-01-02", s); err == nil {
					t := parsed.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
					exp = &t
				} else if parsed, err := time.Parse(time.RFC3339, s); err == nil {
					exp = &parsed
				}
			}
			if exp == nil && req.VIPDays > 0 {
				t := time.Now().Add(time.Duration(req.VIPDays) * 24 * time.Hour)
				exp = &t
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_vip (account_id, vip_level, vip_expires_at, updated_at)
				VALUES ($1::uuid, $2, $3, NOW())
				ON CONFLICT (account_id) DO UPDATE SET
					vip_level = EXCLUDED.vip_level,
					vip_expires_at = EXCLUDED.vip_expires_at,
					updated_at = NOW()`, id, lvl, exp); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	middleware.InvalidateBanCache(id)
	pwChanged := strings.TrimSpace(req.NewPassword) != ""
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "PUT",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN FULL EDIT target=%s user=%s lv=%d rank=%s/%d DP=%d SC=%d banned=%v pw_reset=%v", id, username, req.DuelistLevel, req.RankTier, req.RankDivision, req.DuelPoints, req.SoulCrystals, req.IsBanned, pwChanged),
	})
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) DeleteAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		ConfirmUsername string `json:"confirm_username"`
	}
	_ = c.BodyParser(&req)

	ctx := c.Context()
	tx, err := h.svc.db.Begin(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var currentUser string
	err = tx.QueryRow(ctx, `SELECT username FROM accounts WHERE id = $1::uuid`, id).Scan(&currentUser)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "account not found")
	}
	if strings.TrimSpace(req.ConfirmUsername) != currentUser {
		return fiber.NewError(fiber.StatusBadRequest, "confirm_username does not match account username")
	}

	// Refund any escrowed top auction bids placed by OTHER players on active auctions owned by this account
	aucRows, aErr := tx.Query(ctx, `
		SELECT ml.id::text, COALESCE(ml.currency, 'dp')
		FROM market_listings ml
		WHERE ml.seller_id = $1::uuid AND ml.status = 'active' AND ml.mode = 'auction'`, id)
	if aErr == nil {
		type aucItem struct{ id, cur string }
		var aucs []aucItem
		for aucRows.Next() {
			var a aucItem
			if aucRows.Scan(&a.id, &a.cur) == nil {
				aucs = append(aucs, a)
			}
		}
		aucRows.Close()
		for _, a := range aucs {
			var topBidder string
			var topBid int64
			if tx.QueryRow(ctx, `SELECT bidder_id::text, bid_dp FROM market_auction_bids WHERE listing_id = $1::uuid ORDER BY bid_dp DESC LIMIT 1`, a.id).Scan(&topBidder, &topBid) == nil && topBidder != "" && topBidder != id && topBid > 0 {
				col := "duel_points"
				switch strings.ToLower(a.cur) {
				case "sc":
					col = "soul_crystals"
				case "dust":
					col = "card_dust"
				case "essence":
					col = "shadow_essence"
				}
				_, _ = tx.Exec(ctx, fmt.Sprintf(`UPDATE account_wallets SET %s = %s + $1, updated_at = NOW() WHERE account_id = $2::uuid`, col, col), topBid, topBidder)
			}
		}
	}

	// Clean up dependent rows on tables whose FKs do not specify ON DELETE CASCADE
	cleanupStmts := []string{
		`UPDATE accounts SET main_account_id = NULL WHERE main_account_id = $1::uuid`,
		`DELETE FROM market_auction_bids WHERE bidder_id = $1::uuid OR listing_id IN (SELECT id FROM market_listings WHERE seller_id = $1::uuid)`,
		`DELETE FROM market_watchlist WHERE listing_id IN (SELECT id FROM market_listings WHERE seller_id = $1::uuid)`,
		`UPDATE market_listings SET buyer_id = NULL WHERE buyer_id = $1::uuid`,
		`DELETE FROM market_listings WHERE seller_id = $1::uuid`,
		`DELETE FROM trade_items WHERE owner_id = $1::uuid OR trade_id IN (SELECT id FROM trades WHERE initiator_id = $1::uuid OR receiver_id = $1::uuid)`,
		`DELETE FROM trade_log WHERE trade_id IN (SELECT id FROM trades WHERE initiator_id = $1::uuid OR receiver_id = $1::uuid)`,
		`DELETE FROM trades WHERE initiator_id = $1::uuid OR receiver_id = $1::uuid`,
		`DELETE FROM soul_crystal_transactions WHERE account_id = $1::uuid`,
		`DELETE FROM rmt_orders WHERE seller_id = $1::uuid OR buyer_id = $1::uuid`,
		`DELETE FROM rmt_payouts WHERE account_id = $1::uuid`,
		`DELETE FROM guilds WHERE leader_id = $1::uuid`,
		`DELETE FROM accounts WHERE id = $1::uuid`,
	}
	for _, stmt := range cleanupStmts {
		if _, err := tx.Exec(ctx, stmt, id); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	middleware.InvalidateBanCache(id)
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "DELETE",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN DELETE ACCOUNT target=%s username=%s", id, currentUser),
	})
	return c.JSON(fiber.Map{"ok": true})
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
	tag, err := h.svc.db.Exec(c.Context(), `UPDATE accounts SET is_banned = $1, ban_reason = $2, updated_at = NOW() WHERE id = $3::uuid`, req.Banned, strings.TrimSpace(req.Reason), id)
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
		SoulCrystals  int64  `json:"soul_crystals"`
		CardDust      int64  `json:"card_dust"`
		CardFragments int64  `json:"card_fragments"`
		ShadowEssence int64  `json:"shadow_essence"`
		Mode          string `json:"mode"`
		Reason        string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	var err error
	var affected int64
	if req.Mode == "set" {
		tag, e := h.svc.db.Exec(c.Context(), `
			UPDATE account_wallets
			SET duel_points = GREATEST(0, $1),
			    soul_crystals = GREATEST(0, $2),
			    card_dust = GREATEST(0, $3),
			    card_fragments = GREATEST(0, $4),
			    shadow_essence = GREATEST(0, $5),
			    updated_at = NOW()
			WHERE account_id = $6::uuid`,
			req.DuelPoints, req.SoulCrystals, req.CardDust, req.CardFragments, req.ShadowEssence, id)
		err = e
		if e == nil {
			affected = tag.RowsAffected()
		}
	} else {
		tag, e := h.svc.db.Exec(c.Context(), `
			UPDATE account_wallets
			SET duel_points = GREATEST(0, duel_points + $1),
			    soul_crystals = GREATEST(0, soul_crystals + $2),
			    card_dust = GREATEST(0, card_dust + $3),
			    card_fragments = GREATEST(0, card_fragments + $4),
			    shadow_essence = GREATEST(0, shadow_essence + $5),
			    updated_at = NOW()
			WHERE account_id = $6::uuid`,
			req.DuelPoints, req.SoulCrystals, req.CardDust, req.CardFragments, req.ShadowEssence, id)
		err = e
		if e == nil {
			affected = tag.RowsAffected()
		}
	}
	if err != nil || affected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "wallet not found")
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN WALLET(%s) target=%s DP=%+d SC=%+d Dust=%+d Frag=%+d Ess=%+d reason=%s", req.Mode, id, req.DuelPoints, req.SoulCrystals, req.CardDust, req.CardFragments, req.ShadowEssence, strings.TrimSpace(req.Reason)),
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

func (h *Handler) ListAnnouncements(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "30"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, err := h.svc.db.Query(c.Context(), `
		SELECT id, summary, created_at
		FROM social_activity_feed
		WHERE event_type = 'announcement'
		ORDER BY id DESC
		LIMIT $1`, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()
	out := make([]AdminAnnouncementRow, 0, limit)
	for rows.Next() {
		var r AdminAnnouncementRow
		if rows.Scan(&r.ID, &r.Summary, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"announcements": out})
}

func (h *Handler) SearchCards(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		return c.JSON(fiber.Map{"cards": []AdminCardSearchRow{}})
	}
	cardID, isNum := int64(0), false
	if parsed, err := strconv.ParseInt(q, 10, 64); err == nil {
		cardID = parsed
		isNum = true
	}
	rows, err := h.svc.db.Query(c.Context(), `
		SELECT id, name, COALESCE(card_type, ''), COALESCE(attribute, ''),
		       COALESCE(level, 0), COALESCE(atk, 0), COALESCE(def, 0),
		       COALESCE(ban_status, 'Unlimited'), COALESCE(image_url_small, '')
		FROM cards
		WHERE ($1 = TRUE AND id = $2) OR name ILIKE '%' || $3 || '%'
		ORDER BY CASE WHEN id = $2 THEN 0 ELSE 1 END, name ASC
		LIMIT 30`, isNum, cardID, q)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()
	out := make([]AdminCardSearchRow, 0, 30)
	for rows.Next() {
		var r AdminCardSearchRow
		if rows.Scan(&r.ID, &r.Name, &r.CardType, &r.Attribute, &r.Level, &r.ATK, &r.DEF, &r.BanStatus, &r.ImageSmall) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"cards": out})
}

func (h *Handler) ManageCard(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		CardID      int64  `json:"card_id"`
		Quantity    int    `json:"quantity"`
		Mode        string `json:"mode"` // "add" or "set"
		FoilLevel   int    `json:"foil_level"`
		IsTradeable *bool  `json:"is_tradeable"`
	}
	if err := c.BodyParser(&req); err != nil || req.CardID <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "valid card_id required")
	}
	if req.FoilLevel < 0 || req.FoilLevel > 3 {
		req.FoilLevel = 0
	}
	tradeable := true
	if req.IsTradeable != nil {
		tradeable = *req.IsTradeable
	}
	ctx := c.Context()
	tx, err := h.svc.db.Begin(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var exists int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM cards WHERE id = $1`, req.CardID).Scan(&exists); err != nil {
		return fiber.NewError(fiber.StatusNotFound, "card not found in catalog")
	}

	var existingID string
	var existingQty int
	err = tx.QueryRow(ctx, `
		SELECT id::text, quantity FROM player_cards
		WHERE account_id = $1::uuid AND card_id = $2
		ORDER BY obtained_at ASC LIMIT 1 FOR UPDATE`, id, req.CardID).Scan(&existingID, &existingQty)

	var finalQty int
	if err == pgx.ErrNoRows {
		finalQty = req.Quantity
		if finalQty > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
				VALUES ($1::uuid, $2, $3, $4, $5)`, id, req.CardID, finalQty, req.FoilLevel, tradeable); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		}
	} else if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	} else {
		if req.Mode == "set" {
			finalQty = req.Quantity
		} else {
			finalQty = existingQty + req.Quantity
		}
		if finalQty <= 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM player_cards WHERE account_id = $1::uuid AND card_id = $2`, id, req.CardID); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
			finalQty = 0
		} else {
			if _, err := tx.Exec(ctx, `
				UPDATE player_cards SET quantity = $1, foil_level = $2, is_tradeable = $3
				WHERE id = $4::uuid`, finalQty, req.FoilLevel, tradeable, existingID); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN CARD(%s) target=%s card_id=%d qty=%d -> %d foil=%d", req.Mode, id, req.CardID, req.Quantity, finalQty, req.FoilLevel),
	})
	return c.JSON(fiber.Map{"ok": true, "quantity": finalQty})
}

func (h *Handler) RemoveCard(c *fiber.Ctx) error {
	id := c.Params("id")
	cardID, err := strconv.ParseInt(c.Params("cardId"), 10, 64)
	if err != nil || cardID <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "invalid cardId")
	}
	if _, err := h.svc.db.Exec(c.Context(), `DELETE FROM player_cards WHERE account_id = $1::uuid AND card_id = $2`, id, cardID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "DELETE",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  id,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN REMOVE CARD target=%s card_id=%d", id, cardID),
	})
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) PurgeLogs(c *fiber.Ctx) error {
	days, err := strconv.Atoi(c.Query("older_than_days", "30"))
	if err != nil || days < 0 || days > 3650 {
		return fiber.NewError(fiber.StatusBadRequest, "older_than_days must be 0-3650")
	}
	var deleted int64
	if days == 0 {
		tag, e := h.svc.db.Exec(c.Context(), `DELETE FROM admin_audit_logs`)
		if e != nil {
			return fiber.NewError(fiber.StatusInternalServerError, e.Error())
		}
		deleted = tag.RowsAffected()
	} else {
		tag, e := h.svc.db.Exec(c.Context(), `DELETE FROM admin_audit_logs WHERE created_at < NOW() - make_interval(days => $1)`, days)
		if e != nil {
			return fiber.NewError(fiber.StatusInternalServerError, e.Error())
		}
		deleted = tag.RowsAffected()
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "DELETE",
		Path:       c.Path(),
		StatusCode: 200,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN PURGE LOGS older_than_days=%d deleted=%d", days, deleted),
	})
	return c.JSON(fiber.Map{"ok": true, "deleted": deleted})
}

func (h *Handler) ListMarket(c *fiber.Ctx) error {
	status := strings.TrimSpace(c.Query("status", "active"))
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := h.svc.db.Query(c.Context(), `
		SELECT ml.id::text, ml.seller_id::text, COALESCE(a.username, ''),
		       ml.card_id, COALESCE(c.name, ''), ml.quantity, ml.price_dp,
		       ml.status::text, ml.created_at
		FROM market_listings ml
		LEFT JOIN accounts a ON a.id = ml.seller_id
		LEFT JOIN cards c ON c.id = ml.card_id
		WHERE ($1 = 'all' OR ml.status::text = $1)
		ORDER BY ml.created_at DESC
		LIMIT $2`, status, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()
	out := make([]AdminMarketRow, 0, limit)
	for rows.Next() {
		var r AdminMarketRow
		if rows.Scan(&r.ID, &r.SellerID, &r.SellerName, &r.CardID, &r.CardName, &r.Quantity, &r.PriceDP, &r.Status, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"listings": out})
}

func (h *Handler) CancelMarketListing(c *fiber.Ctx) error {
	listingID := c.Params("id")
	ctx := c.Context()
	tx, err := h.svc.db.Begin(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var sellerID string
	var cardID int64
	var qty int
	var status, mode, cur string
	err = tx.QueryRow(ctx, `
		SELECT seller_id::text, card_id, quantity, status::text, mode::text, COALESCE(currency, 'dp')
		FROM market_listings WHERE id = $1::uuid FOR UPDATE`, listingID).Scan(&sellerID, &cardID, &qty, &status, &mode, &cur)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "listing not found")
	}
	if status != "active" {
		return fiber.NewError(fiber.StatusBadRequest, "listing is not active")
	}
	if _, err := tx.Exec(ctx, `UPDATE market_listings SET status = 'cancelled' WHERE id = $1::uuid`, listingID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	// Refund highest bidder's escrowed currency if this was an active auction
	if mode == "auction" {
		var topBidder string
		var topBid int64
		if tx.QueryRow(ctx, `SELECT bidder_id::text, bid_dp FROM market_auction_bids WHERE listing_id = $1::uuid ORDER BY bid_dp DESC LIMIT 1`, listingID).Scan(&topBidder, &topBid) == nil && topBidder != "" && topBid > 0 {
			col := "duel_points"
			switch strings.ToLower(cur) {
			case "sc":
				col = "soul_crystals"
			case "dust":
				col = "card_dust"
			case "essence":
				col = "shadow_essence"
			}
			if _, err := tx.Exec(ctx, fmt.Sprintf(`UPDATE account_wallets SET %s = %s + $1, updated_at = NOW() WHERE account_id = $2::uuid`, col, col), topBid, topBidder); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		}
	}
	// Refund card to seller (normal non-foil tradeable bucket)
	var existingID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM player_cards WHERE account_id = $1::uuid AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE LIMIT 1 FOR UPDATE`, sellerID, cardID).Scan(&existingID)
	if err == pgx.ErrNoRows {
		_, err = tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable) VALUES ($1::uuid, $2, $3, 0, TRUE)`, sellerID, cardID, qty)
	} else if err == nil {
		_, err = tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + $1 WHERE id = $2::uuid`, qty, existingID)
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Commit(ctx); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		AccountID:  sellerID,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN CANCEL LISTING=%s refunded card_id=%d qty=%d to seller=%s", listingID, cardID, qty, sellerID),
	})
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListTournaments(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := h.svc.db.Query(c.Context(), `
		SELECT t.id::text, t.name, t.status, t.max_players,
		       (SELECT COUNT(*) FROM tournament_participants tp WHERE tp.tournament_id = t.id),
		       t.entry_fee_dp, t.prize_pool_dp, COALESCE(t.winner_name, ''), t.created_at
		FROM tournaments t
		ORDER BY t.created_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()
	out := make([]AdminTournamentRow, 0, limit)
	for rows.Next() {
		var r AdminTournamentRow
		if rows.Scan(&r.ID, &r.Name, &r.Status, &r.MaxPlayers, &r.PlayersCount, &r.EntryFeeDP, &r.PrizePoolDP, &r.WinnerName, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return c.JSON(fiber.Map{"tournaments": out})
}

func (h *Handler) CancelTournament(c *fiber.Ctx) error {
	tid := c.Params("id")
	ctx := c.Context()
	tx, err := h.svc.db.Begin(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var status string
	var entryFee int64
	err = tx.QueryRow(ctx, `SELECT status, entry_fee_dp FROM tournaments WHERE id = $1::uuid FOR UPDATE`, tid).Scan(&status, &entryFee)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "tournament not found")
	}
	if status != "open" {
		return fiber.NewError(fiber.StatusBadRequest, "only open tournaments can be cancelled")
	}
	if _, err := tx.Exec(ctx, `UPDATE tournaments SET status = 'cancelled', completed_at = NOW() WHERE id = $1::uuid`, tid); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	refunded := 0
	if entryFee > 0 {
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets aw
			SET duel_points = duel_points + $1, updated_at = NOW()
			FROM tournament_participants tp
			WHERE tp.tournament_id = $2::uuid AND aw.account_id = tp.account_id`, entryFee, tid)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		refunded = int(tag.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	h.svc.LogAsync(AuditLogEntry{
		Category:   "admin",
		Method:     "POST",
		Path:       c.Path(),
		StatusCode: 200,
		IPAddress:  c.IP(),
		Summary:    fmt.Sprintf("ADMIN CANCEL TOURNAMENT=%s refunded_players=%d fee_dp=%d", tid, refunded, entryFee),
	})
	return c.JSON(fiber.Map{"ok": true, "refunded_players": refunded})
}

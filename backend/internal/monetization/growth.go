package monetization

import (
	"context"
	"crypto/subtle"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	voteRewardDP       int64 = 150
	voteComboBonusDP   int64 = 250
	voteComboBonusSC   int   = 25
	topIdleCooldownHrs       = 12
	idleHubCooldownHrs       = 24
)

func votePlatformSecret(platform string) string {
	switch platform {
	case "topidle":
		return strings.TrimSpace(os.Getenv("TOPIDLE_WEBHOOK_SECRET"))
	case "idlehub":
		return strings.TrimSpace(os.Getenv("IDLEHUB_WEBHOOK_SECRET"))
	default:
		return ""
	}
}

func voteURLFor(platform, accountID string) string {
	var raw string
	switch platform {
	case "topidle":
		raw = strings.TrimSpace(os.Getenv("TOPIDLE_VOTE_URL"))
		if raw == "" {
			raw = "https://topidle.com"
		}
	case "idlehub":
		raw = strings.TrimSpace(os.Getenv("IDLEHUB_VOTE_URL"))
		if raw == "" {
			raw = "https://idlehub.io"
		}
	}
	if strings.Contains(raw, "?") {
		return raw + "&user=" + accountID
	}
	return raw + "?user=" + accountID
}

type VotePlatformStatus struct {
	Platform        string     `json:"platform"`
	Label           string     `json:"label"`
	VoteURL         string     `json:"vote_url"`
	CooldownHours   int        `json:"cooldown_hours"`
	LastVotedAt     *time.Time `json:"last_voted_at,omitempty"`
	NextVoteAt      *time.Time `json:"next_vote_at,omitempty"`
	VotedToday      bool       `json:"voted_today"`
	CanVote         bool       `json:"can_vote"`
	RewardDP        int64      `json:"reward_dp"`
	BuffHours       int        `json:"buff_hours"`
}

type VoteStatusResponse struct {
	Platforms         []VotePlatformStatus `json:"platforms"`
	ComboClaimedToday bool                 `json:"combo_claimed_today"`
	ComboBonusDP      int64                `json:"combo_bonus_dp"`
	ComboBonusSC      int                  `json:"combo_bonus_sc"`
	XPBoostExpiresAt  *time.Time           `json:"xp_boost_expires_at,omitempty"`
	XPBoostActive     bool                 `json:"xp_boost_active"`
}

// RecordVote atomically validates cooldown + idempotency, credits DP, extends XP boost,
// and grants the daily combo bonus if both TopIdle and IdleHub were voted on today.
func (s *Service) RecordVote(ctx context.Context, accountID, platform, externalVoteID string) (bool, error) {
	if platform != "topidle" && platform != "idlehub" {
		return false, fmt.Errorf("invalid vote platform")
	}
	if externalVoteID == "" {
		externalVoteID = fmt.Sprintf("%s_%s_%s", platform, accountID, time.Now().UTC().Format("2006010215"))
	}
	cooldownHrs := idleHubCooldownHrs
	if platform == "topidle" {
		cooldownHrs = topIdleCooldownHrs
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var existsAcct bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE id = $1::uuid)`, accountID).Scan(&existsAcct); err != nil || !existsAcct {
		return false, fmt.Errorf("account not found")
	}

	// Serialize concurrent vote webhooks per account so cooldown & daily combo checks cannot race
	var walletLock int
	_ = tx.QueryRow(ctx, `SELECT 1 FROM account_wallets WHERE account_id = $1::uuid FOR UPDATE`, accountID).Scan(&walletLock)

	// Enforce per-platform cooldown
	var recentCount int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM vote_logs
		WHERE account_id = $1::uuid AND platform = $2
		  AND created_at > NOW() - ($3::int * INTERVAL '1 hour')`,
		accountID, platform, cooldownHrs).Scan(&recentCount)
	if recentCount > 0 {
		return false, fmt.Errorf("vote already registered within cooldown window")
	}

	// Check if the OTHER platform was already voted on today (UTC) for Combo Bonus
	otherPlat := "idlehub"
	if platform == "idlehub" {
		otherPlat = "topidle"
	}
	var otherToday int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM vote_logs
		WHERE account_id = $1::uuid AND platform = $2
		  AND created_at >= date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`,
		accountID, otherPlat).Scan(&otherToday)
	var comboToday int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM vote_logs
		WHERE account_id = $1::uuid AND combo_bonus = TRUE
		  AND created_at >= date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`,
		accountID).Scan(&comboToday)

	giveCombo := otherToday > 0 && comboToday == 0

	tag, err := tx.Exec(ctx, `
		INSERT INTO vote_logs (account_id, platform, external_vote_id, reward_dp, buff_hours, combo_bonus)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		ON CONFLICT (platform, external_vote_id) DO NOTHING`,
		accountID, platform, externalVoteID, voteRewardDP, cooldownHrs, giveCombo)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil // idempotent duplicate
	}

	dpTotal := voteRewardDP
	scTotal := 0
	if giveCombo {
		dpTotal += voteComboBonusDP
		scTotal += voteComboBonusSC
	}

	var scBal int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, updated_at = NOW()
		WHERE account_id = $3::uuid
		RETURNING soul_crystals`, dpTotal, scTotal, accountID).Scan(&scBal); err != nil {
		return false, err
	}
	if scTotal > 0 {
		_, _ = tx.Exec(ctx, `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
			VALUES ($1::uuid, $2, $3, $4)`, accountID, scTotal, scBal, "vote_combo_"+platform)
	}

	// Extend XP Boost on account_progression
	_, _ = tx.Exec(ctx, `
		UPDATE account_progression
		SET xp_boost_expires_at = GREATEST(COALESCE(xp_boost_expires_at, NOW()), NOW()) + ($1::int * INTERVAL '1 hour'),
		    updated_at = NOW()
		WHERE account_id = $2::uuid`, cooldownHrs, accountID)

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return giveCombo, nil
}

func (s *Service) GetVoteStatus(ctx context.Context, accountID string) (*VoteStatusResponse, error) {
	resp := &VoteStatusResponse{
		ComboBonusDP: voteComboBonusDP,
		ComboBonusSC: voteComboBonusSC,
	}
	specs := []struct {
		id, label string
		hrs       int
	}{
		{"topidle", "TopIdle", topIdleCooldownHrs},
		{"idlehub", "IdleHub", idleHubCooldownHrs},
	}

	for _, sp := range specs {
		st := VotePlatformStatus{
			Platform:      sp.id,
			Label:         sp.label,
			VoteURL:       voteURLFor(sp.id, accountID),
			CooldownHours: sp.hrs,
			CanVote:       true,
			RewardDP:      voteRewardDP,
			BuffHours:     sp.hrs,
		}
		var lastAt time.Time
		if err := s.db.QueryRow(ctx, `
			SELECT created_at FROM vote_logs
			WHERE account_id = $1::uuid AND platform = $2
			ORDER BY created_at DESC LIMIT 1`, accountID, sp.id).Scan(&lastAt); err == nil {
			tCopy := lastAt
			st.LastVotedAt = &tCopy
			next := lastAt.Add(time.Duration(sp.hrs) * time.Hour)
			st.NextVoteAt = &next
			if time.Now().Before(next) {
				st.CanVote = false
			}
			nowUTC := time.Now().UTC()
			lUTC := lastAt.UTC()
			if lUTC.Year() == nowUTC.Year() && lUTC.YearDay() == nowUTC.YearDay() {
				st.VotedToday = true
			}
		}
		resp.Platforms = append(resp.Platforms, st)
	}

	var comboCnt int
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM vote_logs
		WHERE account_id = $1::uuid AND combo_bonus = TRUE
		  AND created_at >= date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, accountID).Scan(&comboCnt)
	resp.ComboClaimedToday = comboCnt > 0

	var exp *time.Time
	_ = s.db.QueryRow(ctx, `SELECT xp_boost_expires_at FROM account_progression WHERE account_id = $1::uuid`, accountID).Scan(&exp)
	if exp != nil {
		resp.XPBoostExpiresAt = exp
		resp.XPBoostActive = exp.After(time.Now())
	}
	return resp, nil
}

// AttachReferral saves a creator ?ref= tag on accounts.referred_by once (first-touch attribution).
func (s *Service) AttachReferral(ctx context.Context, accountID, refCode string) (bool, error) {
	ref := strings.ToLower(strings.TrimSpace(refCode))
	if ref == "" || len(ref) > 64 {
		return false, nil
	}
	// Prevent self-referral
	var uname string
	_ = s.db.QueryRow(ctx, `SELECT LOWER(username) FROM accounts WHERE id = $1::uuid`, accountID).Scan(&uname)
	if uname != "" && uname == ref {
		return false, nil
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE accounts SET referred_by = $1
		WHERE id = $2::uuid AND (referred_by IS NULL OR referred_by = '')`, ref, accountID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Service) RedeemCode(ctx context.Context, accountID, rawCode string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if code == "" || len(code) > 48 {
		return "", fmt.Errorf("invalid coupon code")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var creatorRef *string
	var rDP, rDust int64
	var rSC, maxUses, usesCount int
	var exp *time.Time
	var active bool
	err = tx.QueryRow(ctx, `
		SELECT creator_ref, reward_dp, reward_sc, reward_dust, max_uses, uses_count, expires_at, is_active
		FROM redeem_codes WHERE UPPER(code) = $1 FOR UPDATE`, code).Scan(
		&creatorRef, &rDP, &rSC, &rDust, &maxUses, &usesCount, &exp, &active)
	if err != nil {
		return "", fmt.Errorf("coupon code not found")
	}
	if !active {
		return "", fmt.Errorf("this coupon is no longer active")
	}
	if exp != nil && time.Now().After(*exp) {
		return "", fmt.Errorf("this coupon has expired")
	}
	if maxUses > 0 && usesCount >= maxUses {
		return "", fmt.Errorf("this coupon has reached its usage limit")
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO redeem_code_claims (code, account_id) VALUES ($1, $2::uuid)
		ON CONFLICT (code, account_id) DO NOTHING`, code, accountID)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "", fmt.Errorf("you have already redeemed this coupon")
	}

	if _, err := tx.Exec(ctx, `UPDATE redeem_codes SET uses_count = uses_count + 1 WHERE UPPER(code) = $1`, code); err != nil {
		return "", err
	}

	var scBal int
	if err := tx.QueryRow(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, card_dust = card_dust + $3, updated_at = NOW()
		WHERE account_id = $4::uuid
		RETURNING soul_crystals`, rDP, rSC, rDust, accountID).Scan(&scBal); err != nil {
		return "", err
	}
	if rSC > 0 {
		_, _ = tx.Exec(ctx, `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
			VALUES ($1::uuid, $2, $3, $4)`, accountID, rSC, scBal, "coupon_"+code)
	}
	if creatorRef != nil && strings.TrimSpace(*creatorRef) != "" {
		_, _ = tx.Exec(ctx, `
			UPDATE accounts SET referred_by = $1
			WHERE id = $2::uuid AND (referred_by IS NULL OR referred_by = '')`,
			strings.ToLower(strings.TrimSpace(*creatorRef)), accountID)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	parts := []string{}
	if rDP > 0 {
		parts = append(parts, fmt.Sprintf("+%d DP", rDP))
	}
	if rSC > 0 {
		parts = append(parts, fmt.Sprintf("+%d SC", rSC))
	}
	if rDust > 0 {
		parts = append(parts, fmt.Sprintf("+%d Dust", rDust))
	}
	return strings.Join(parts, " • "), nil
}

// ==================== HTTP HANDLERS ====================

func (h *Handler) GetVoteStatus(c *fiber.Ctx) error {
	acctID := c.Locals("account_id").(string)
	st, err := h.svc.GetVoteStatus(c.Context(), acctID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(st)
}

func (h *Handler) handleVoteWebhook(c *fiber.Ctx, platform string) error {
	secret := strings.TrimSpace(votePlatformSecret(platform))
	if secret == "" {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "vote webhook secret not configured"})
	}
	provided := strings.TrimSpace(c.Get("X-Webhook-Secret", c.Query("secret", c.Get("Authorization"))))
	provided = strings.TrimPrefix(provided, "Bearer ")
	if subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) != 1 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid webhook secret"})
	}
	var body struct {
		UserID         string `json:"user_id"`
		AccountID      string `json:"account_id"`
		ExternalVoteID string `json:"vote_id"`
	}
	_ = c.BodyParser(&body)
	acctID := strings.TrimSpace(body.AccountID)
	if acctID == "" {
		acctID = strings.TrimSpace(body.UserID)
	}
	if acctID == "" {
		acctID = strings.TrimSpace(c.Query("user", c.Query("user_id", c.Query("account_id"))))
	}
	extID := strings.TrimSpace(body.ExternalVoteID)
	if extID == "" {
		extID = strings.TrimSpace(c.Query("vote_id", c.Query("id")))
	}
	if acctID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "missing user_id"})
	}
	combo, err := h.svc.RecordVote(c.Context(), acctID, platform, extID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true, "platform": platform, "combo_bonus": combo})
}

func (h *Handler) TopIdleWebhook(c *fiber.Ctx) error { return h.handleVoteWebhook(c, "topidle") }
func (h *Handler) IdleHubWebhook(c *fiber.Ctx) error { return h.handleVoteWebhook(c, "idlehub") }

func (h *Handler) RedeemCoupon(c *fiber.Ctx) error {
	acctID := c.Locals("account_id").(string)
	var body struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	summary, err := h.svc.RedeemCode(c.Context(), acctID, body.Code)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true, "summary": summary})
}

func (h *Handler) AttachReferral(c *fiber.Ctx) error {
	acctID := c.Locals("account_id").(string)
	var body struct {
		Ref string `json:"ref"`
	}
	_ = c.BodyParser(&body)
	attached, err := h.svc.AttachReferral(c.Context(), acctID, body.Ref)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true, "attached": attached})
}

func (h *Handler) GetReferralStats(c *fiber.Ctx) error {
	acctID := c.Locals("account_id").(string)
	var username string
	_ = h.svc.db.QueryRow(c.Context(), `SELECT username FROM accounts WHERE id = $1::uuid`, acctID).Scan(&username)
	var invited int
	_ = h.svc.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM accounts WHERE LOWER(referred_by) = LOWER($1)`, username).Scan(&invited)
	return c.JSON(fiber.Map{
		"username":      username,
		"invited_count": invited,
		"invite_url":    fmt.Sprintf("https://duelworld-api.onrender.com/?ref=%s", username),
	})
}

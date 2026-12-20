package social

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func computePresence(lastSeen time.Time) PresenceStatus {
	age := time.Since(lastSeen)
	if age <= 3*time.Minute {
		return PresenceOnline
	}
	if age <= 30*time.Minute {
		return PresenceRecent
	}
	return PresenceOffline
}

func computeWinRate(wins, losses int) int {
	total := wins + losses
	if total <= 0 {
		return 0
	}
	return (wins * 100) / total
}

func parseDuelistSearchQuery(raw string) (isID bool, duelistID int64, clean string) {
	clean = strings.TrimSpace(raw)
	if clean == "" {
		return false, 0, ""
	}
	numStr := strings.TrimPrefix(clean, "#")
	if n, err := strconv.ParseInt(numStr, 10, 64); err == nil && n > 0 {
		return true, n, clean
	}
	return false, 0, clean
}

// TouchPresence updates accounts.last_seen_at for real online/offline status.
func (s *Service) TouchPresence(ctx context.Context, accountID string) {
	if s.db == nil || accountID == "" {
		return
	}
	_, _ = s.db.Exec(ctx, `UPDATE accounts SET last_seen_at = NOW() WHERE id = $1`, accountID)
}

func (s *Service) SearchDuelists(ctx context.Context, callerID, rawQuery string) ([]DuelistSummary, error) {
	isID, dID, clean := parseDuelistSearchQuery(rawQuery)
	if clean == "" {
		return []DuelistSummary{}, nil
	}

	var rowsQuery string
	var arg interface{}
	if isID {
		rowsQuery = `
			SELECT a.id::text, a.duelist_id, a.username,
			       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
			       COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
			       COALESCE(g.name, ''), COALESCE(g.tag, ''), COALESCE(a.last_seen_at, a.created_at)
			FROM accounts a
			LEFT JOIN account_progression ap ON ap.account_id = a.id
			LEFT JOIN guild_members gm ON gm.account_id = a.id
			LEFT JOIN guilds g ON g.id = gm.guild_id
			WHERE a.is_banned = FALSE AND a.id <> $1 AND a.duelist_id = $2
			LIMIT 12`
		arg = dID
	} else {
		rowsQuery = `
			SELECT a.id::text, a.duelist_id, a.username,
			       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
			       COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
			       COALESCE(g.name, ''), COALESCE(g.tag, ''), COALESCE(a.last_seen_at, a.created_at)
			FROM accounts a
			LEFT JOIN account_progression ap ON ap.account_id = a.id
			LEFT JOIN guild_members gm ON gm.account_id = a.id
			LEFT JOIN guilds g ON g.id = gm.guild_id
			WHERE a.is_banned = FALSE AND a.id <> $1 AND LOWER(a.username) LIKE LOWER($2)
			ORDER BY COALESCE(a.last_seen_at, a.created_at) DESC
			LIMIT 12`
		arg = "%" + clean + "%"
	}

	rows, err := s.db.Query(ctx, rowsQuery, callerID, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]DuelistSummary, 0)
	for rows.Next() {
		var d DuelistSummary
		if err := rows.Scan(&d.AccountID, &d.DuelistID, &d.Username,
			&d.Level, &d.RankTier, &d.RankDivision, &d.RankPoints,
			&d.GuildName, &d.GuildTag, &d.LastSeenAt); err == nil {
			d.Presence = computePresence(d.LastSeenAt)
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *Service) GetPublicProfile(ctx context.Context, callerID, targetID string) (*PublicProfile, error) {
	if strings.TrimSpace(targetID) == "" {
		return nil, fmt.Errorf("missing duelist id")
	}
	var p PublicProfile
	err := s.db.QueryRow(ctx, `
		SELECT a.id::text, a.duelist_id, a.username,
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
		       COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
		       COALESCE(ap.peak_rank_tier, 'Rookie'), COALESCE(ap.total_wins, 0), COALESCE(ap.total_losses, 0),
		       COALESCE(g.name, ''), COALESCE(g.tag, ''), COALESCE(a.last_seen_at, a.created_at)
		FROM accounts a
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN guild_members gm ON gm.account_id = a.id
		LEFT JOIN guilds g ON g.id = gm.guild_id
		WHERE a.id::text = $1 AND a.is_banned = FALSE`, targetID,
	).Scan(&p.AccountID, &p.DuelistID, &p.Username,
		&p.Level, &p.RankTier, &p.RankDivision, &p.RankPoints,
		&p.PeakRankTier, &p.TotalWins, &p.TotalLosses,
		&p.GuildName, &p.GuildTag, &p.LastSeenAt)
	if err != nil {
		return nil, fmt.Errorf("duelist not found")
	}

	p.Presence = computePresence(p.LastSeenAt)
	p.WinRate = computeWinRate(p.TotalWins, p.TotalLosses)

	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM trades
		WHERE status = 'completed' AND (initiator_id = $1 OR receiver_id = $1)`, p.AccountID,
	).Scan(&p.CompletedTrades)
	p.TradeReputation = tradeReputationLabel(p.CompletedTrades)

	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT card_id) FROM player_cards WHERE account_id = $1 AND quantity > 0`, p.AccountID,
	).Scan(&p.UniqueCards)

	_ = s.db.QueryRow(ctx, `
		SELECT pd.name, COALESCE(c.name, ''), COALESCE(c.image_url_small, '')
		FROM player_decks pd
		LEFT JOIN LATERAL (
			SELECT c2.name, c2.image_url_small
			FROM deck_cards dc
			JOIN cards c2 ON c2.id = dc.card_id
			WHERE dc.deck_id = pd.id AND dc.zone = 'main'
			ORDER BY COALESCE(c2.atk, 0) DESC, c2.level DESC NULLS LAST
			LIMIT 1
		) c ON TRUE
		WHERE pd.account_id = $1 AND pd.is_active = TRUE
		LIMIT 1`, p.AccountID,
	).Scan(&p.ActiveDeckName, &p.AceCardName, &p.AceCardImage)

	if callerID == p.AccountID {
		p.Relationship = "self"
	} else {
		p.Relationship = "none"
		var fid, reqID, st string
		if err := s.db.QueryRow(ctx, `
			SELECT id::text, requester_id::text, status
			FROM friendships
			WHERE LEAST(requester_id, addressee_id) = LEAST($1::uuid, $2::uuid)
			  AND GREATEST(requester_id, addressee_id) = GREATEST($1::uuid, $2::uuid)
			LIMIT 1`, callerID, p.AccountID,
		).Scan(&fid, &reqID, &st); err == nil {
			p.FriendshipID = fid
			if st == "accepted" {
				p.Relationship = "friends"
			} else if st == "pending" {
				if reqID == callerID {
					p.Relationship = "outgoing"
				} else {
					p.Relationship = "incoming"
				}
			}
		}
	}
	return &p, nil
}

func (s *Service) resolveTargetAccountID(ctx context.Context, callerID, targetID, query string) (string, error) {
	if strings.TrimSpace(targetID) != "" {
		return strings.TrimSpace(targetID), nil
	}
	matches, err := s.SearchDuelists(ctx, callerID, query)
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no duelist found matching %q", strings.TrimSpace(query))
	}
	// Prefer exact match on username or DuelistID
	qLower := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(query), "#"))
	for _, m := range matches {
		if strings.ToLower(m.Username) == qLower || strconv.FormatInt(m.DuelistID, 10) == qLower {
			return m.AccountID, nil
		}
	}
	return matches[0].AccountID, nil
}

func (s *Service) SendFriendRequest(ctx context.Context, callerID, targetID, query string) (*FriendEntry, error) {
	resolvedID, err := s.resolveTargetAccountID(ctx, callerID, targetID, query)
	if err != nil {
		return nil, err
	}
	if resolvedID == callerID {
		return nil, fmt.Errorf("cannot add yourself as a friend")
	}

	// Ensure target exists
	var exists bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE id::text = $1 AND is_banned = FALSE)`, resolvedID).Scan(&exists); err != nil || !exists {
		return nil, fmt.Errorf("duelist not found")
	}

	// Check existing pair
	var existingID, existingStatus, existingReq string
	err = s.db.QueryRow(ctx, `
		SELECT id::text, status, requester_id::text FROM friendships
		WHERE LEAST(requester_id, addressee_id) = LEAST($1::uuid, $2::uuid)
		  AND GREATEST(requester_id, addressee_id) = GREATEST($1::uuid, $2::uuid)`,
		callerID, resolvedID,
	).Scan(&existingID, &existingStatus, &existingReq)
	if err == nil {
		if existingStatus == "accepted" {
			return nil, fmt.Errorf("you are already friends with this duelist")
		}
		if existingStatus == "pending" {
			if existingReq != callerID {
				// Mutual request — auto-accept!
				_, _ = s.db.Exec(ctx, `UPDATE friendships SET status = 'accepted', updated_at = NOW() WHERE id = $1::uuid`, existingID)
				return &FriendEntry{FriendshipID: existingID, Status: "accepted", Direction: "accepted", CreatedAt: time.Now()}, nil
			}
			return nil, fmt.Errorf("friend request already sent")
		}
		return nil, fmt.Errorf("cannot send friend request")
	}

	var fid string
	var created time.Time
	if err := s.db.QueryRow(ctx, `
		INSERT INTO friendships (requester_id, addressee_id, status)
		VALUES ($1::uuid, $2::uuid, 'pending')
		RETURNING id::text, created_at`, callerID, resolvedID,
	).Scan(&fid, &created); err != nil {
		return nil, err
	}
	return &FriendEntry{FriendshipID: fid, Status: "pending", Direction: "outgoing", CreatedAt: created}, nil
}

func (s *Service) ListFriends(ctx context.Context, callerID string) (*FriendsOverview, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.id::text, f.status, f.requester_id::text, f.created_at,
		       a.id::text, a.duelist_id, a.username,
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
		       COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
		       COALESCE(g.name, ''), COALESCE(g.tag, ''), COALESCE(a.last_seen_at, a.created_at)
		FROM friendships f
		JOIN accounts a ON a.id = CASE WHEN f.requester_id = $1::uuid THEN f.addressee_id ELSE f.requester_id END
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN guild_members gm ON gm.account_id = a.id
		LEFT JOIN guilds g ON g.id = gm.guild_id
		WHERE (f.requester_id = $1::uuid OR f.addressee_id = $1::uuid)
		  AND f.status IN ('accepted', 'pending')
		ORDER BY f.updated_at DESC`, callerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ov := &FriendsOverview{
		Friends:  []FriendEntry{},
		Incoming: []FriendEntry{},
		Outgoing: []FriendEntry{},
	}
	for rows.Next() {
		var fe FriendEntry
		var reqID string
		var d DuelistSummary
		if err := rows.Scan(&fe.FriendshipID, &fe.Status, &reqID, &fe.CreatedAt,
			&d.AccountID, &d.DuelistID, &d.Username,
			&d.Level, &d.RankTier, &d.RankDivision, &d.RankPoints,
			&d.GuildName, &d.GuildTag, &d.LastSeenAt); err != nil {
			continue
		}
		d.Presence = computePresence(d.LastSeenAt)
		fe.Duelist = d
		if fe.Status == "accepted" {
			fe.Direction = "accepted"
			ov.Friends = append(ov.Friends, fe)
		} else if reqID == callerID {
			fe.Direction = "outgoing"
			ov.Outgoing = append(ov.Outgoing, fe)
		} else {
			fe.Direction = "incoming"
			ov.Incoming = append(ov.Incoming, fe)
		}
	}
	return ov, nil
}

func (s *Service) AcceptFriendRequest(ctx context.Context, callerID, friendshipID string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE friendships SET status = 'accepted', updated_at = NOW()
		WHERE id::text = $1 AND addressee_id = $2::uuid AND status = 'pending'`,
		friendshipID, callerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("pending friend request not found")
	}
	return nil
}

func (s *Service) RemoveFriendship(ctx context.Context, callerID, friendshipID string) error {
	tag, err := s.db.Exec(ctx, `
		DELETE FROM friendships
		WHERE id::text = $1 AND (requester_id = $2::uuid OR addressee_id = $2::uuid)`,
		friendshipID, callerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("friendship not found")
	}
	return nil
}

func (s *Service) CreateChallenge(ctx context.Context, callerID, opponentID string) (*FriendlyChallenge, error) {
	if strings.TrimSpace(opponentID) == "" || opponentID == callerID {
		return nil, fmt.Errorf("invalid opponent")
	}
	// Expire old challenges silently
	_, _ = s.db.Exec(ctx, `UPDATE friendly_challenges SET status = 'expired' WHERE status = 'pending' AND expires_at < NOW()`)

	var ch FriendlyChallenge
	err := s.db.QueryRow(ctx, `
		INSERT INTO friendly_challenges (challenger_id, opponent_id, status)
		VALUES ($1::uuid, $2::uuid, 'pending')
		RETURNING id::text, challenger_id::text, opponent_id::text, status, created_at, expires_at`,
		callerID, opponentID,
	).Scan(&ch.ID, &ch.ChallengerID, &ch.OpponentID, &ch.Status, &ch.CreatedAt, &ch.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("could not create challenge")
	}
	ch.Direction = "outgoing"
	return &ch, nil
}

func (s *Service) ListChallenges(ctx context.Context, callerID string) ([]FriendlyChallenge, error) {
	_, _ = s.db.Exec(ctx, `UPDATE friendly_challenges SET status = 'expired' WHERE status = 'pending' AND expires_at < NOW()`)
	rows, err := s.db.Query(ctx, `
		SELECT fc.id::text, fc.challenger_id::text, fc.opponent_id::text, fc.status, fc.created_at, fc.expires_at,
		       a.id::text, a.duelist_id, a.username,
		       COALESCE(ap.duelist_level, 1), COALESCE(ap.rank_tier, 'Rookie'),
		       COALESCE(ap.rank_division, 5), COALESCE(ap.rank_points, 0),
		       COALESCE(g.name, ''), COALESCE(g.tag, ''), COALESCE(a.last_seen_at, a.created_at)
		FROM friendly_challenges fc
		JOIN accounts a ON a.id = CASE WHEN fc.challenger_id = $1::uuid THEN fc.opponent_id ELSE fc.challenger_id END
		LEFT JOIN account_progression ap ON ap.account_id = a.id
		LEFT JOIN guild_members gm ON gm.account_id = a.id
		LEFT JOIN guilds g ON g.id = gm.guild_id
		WHERE (fc.challenger_id = $1::uuid OR fc.opponent_id = $1::uuid)
		  AND fc.status IN ('pending', 'accepted') AND fc.expires_at > NOW()
		ORDER BY fc.created_at DESC`, callerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FriendlyChallenge, 0)
	for rows.Next() {
		var ch FriendlyChallenge
		var d DuelistSummary
		if err := rows.Scan(&ch.ID, &ch.ChallengerID, &ch.OpponentID, &ch.Status, &ch.CreatedAt, &ch.ExpiresAt,
			&d.AccountID, &d.DuelistID, &d.Username,
			&d.Level, &d.RankTier, &d.RankDivision, &d.RankPoints,
			&d.GuildName, &d.GuildTag, &d.LastSeenAt); err != nil {
			continue
		}
		d.Presence = computePresence(d.LastSeenAt)
		ch.OtherDuelist = d
		if ch.ChallengerID == callerID {
			ch.Direction = "outgoing"
		} else {
			ch.Direction = "incoming"
		}
		out = append(out, ch)
	}
	return out, nil
}

func (s *Service) RespondChallenge(ctx context.Context, callerID, challengeID string, accept bool) error {
	status := "declined"
	if accept {
		status = "accepted"
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE friendly_challenges SET status = $1
		WHERE id::text = $2 AND opponent_id = $3::uuid AND status = 'pending' AND expires_at > NOW()`,
		status, challengeID, callerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("challenge not found or expired")
	}
	return nil
}

package tournament

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func validateCreateRequest(req CreateTournamentRequest) (string, int, int64, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 3 || len(name) > 48 {
		return "", 0, 0, fmt.Errorf("tournament name must be 3-48 characters")
	}
	if req.MaxPlayers != 4 && req.MaxPlayers != 8 {
		return "", 0, 0, fmt.Errorf("max_players must be 4 or 8")
	}
	if req.EntryFeeDP < 0 || req.EntryFeeDP > 5000 {
		return "", 0, 0, fmt.Errorf("entry_fee_dp must be between 0 and 5000")
	}
	return name, req.MaxPlayers, req.EntryFeeDP, nil
}

func calculatePrizes(poolDP int64) (championDP, runnerUpDP int64) {
	if poolDP <= 0 {
		return 0, 0
	}
	championDP = (poolDP * 70) / 100
	runnerUpDP = poolDP - championDP
	return championDP, runnerUpDP
}

func (s *Service) playerDeckPower(ctx context.Context, accountID string) int {
	var avgATK float64
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(AVG(c.atk), 1500)
		FROM player_decks pd
		JOIN deck_cards dc ON dc.deck_id = pd.id
		JOIN cards c ON c.id = dc.card_id
		WHERE pd.account_id = $1::uuid AND pd.is_active = TRUE AND c.atk IS NOT NULL`,
		accountID,
	).Scan(&avgATK)
	if avgATK < 800 {
		return 1500
	}
	return int(avgATK)
}

func (s *Service) ListTournaments(ctx context.Context, callerID string) ([]Tournament, error) {
	rows, err := s.db.Query(ctx, `
		SELECT t.id::text, t.name, t.creator_id::text, t.max_players,
		       (SELECT COUNT(*) FROM tournament_participants tp WHERE tp.tournament_id = t.id),
		       t.entry_fee_dp, t.prize_pool_dp, t.status,
		       COALESCE(t.winner_id::text, ''), COALESCE(t.winner_name, ''),
		       EXISTS(SELECT 1 FROM tournament_participants tp2 WHERE tp2.tournament_id = t.id AND tp2.account_id = $1::uuid),
		       t.created_at, t.completed_at
		FROM tournaments t
		ORDER BY (CASE WHEN t.status = 'open' THEN 0 ELSE 1 END), t.created_at DESC
		LIMIT 25`, callerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Tournament, 0)
	for rows.Next() {
		var t Tournament
		if rows.Scan(&t.ID, &t.Name, &t.CreatorID, &t.MaxPlayers, &t.CurrentPlayers,
			&t.EntryFeeDP, &t.PrizePoolDP, &t.Status, &t.WinnerID, &t.WinnerName,
			&t.Joined, &t.CreatedAt, &t.CompletedAt) == nil {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *Service) GetDetail(ctx context.Context, callerID, id string) (*TournamentDetail, error) {
	var t Tournament
	err := s.db.QueryRow(ctx, `
		SELECT t.id::text, t.name, t.creator_id::text, t.max_players,
		       (SELECT COUNT(*) FROM tournament_participants tp WHERE tp.tournament_id = t.id),
		       t.entry_fee_dp, t.prize_pool_dp, t.status,
		       COALESCE(t.winner_id::text, ''), COALESCE(t.winner_name, ''),
		       EXISTS(SELECT 1 FROM tournament_participants tp2 WHERE tp2.tournament_id = t.id AND tp2.account_id = $1::uuid),
		       t.created_at, t.completed_at
		FROM tournaments t WHERE t.id::text = $2`, callerID, id,
	).Scan(&t.ID, &t.Name, &t.CreatorID, &t.MaxPlayers, &t.CurrentPlayers,
		&t.EntryFeeDP, &t.PrizePoolDP, &t.Status, &t.WinnerID, &t.WinnerName,
		&t.Joined, &t.CreatedAt, &t.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("tournament not found")
	}

	parts := make([]Participant, 0)
	pRows, err := s.db.Query(ctx, `
		SELECT account_id::text, username, deck_power
		FROM tournament_participants WHERE tournament_id = $1::uuid
		ORDER BY joined_at ASC`, t.ID)
	if err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var p Participant
			if pRows.Scan(&p.AccountID, &p.Username, &p.DeckPower) == nil {
				parts = append(parts, p)
			}
		}
	}

	matches := make([]Match, 0)
	mRows, err := s.db.Query(ctx, `
		SELECT id::text, round_num, match_order,
		       player_a_id::text, player_a_name, player_b_id::text, player_b_name,
		       winner_id::text, winner_name
		FROM tournament_matches WHERE tournament_id = $1::uuid
		ORDER BY round_num ASC, match_order ASC`, t.ID)
	if err == nil {
		defer mRows.Close()
		for mRows.Next() {
			var m Match
			if mRows.Scan(&m.ID, &m.RoundNum, &m.MatchOrder,
				&m.PlayerAID, &m.PlayerAName, &m.PlayerBID, &m.PlayerBName,
				&m.WinnerID, &m.WinnerName) == nil {
				matches = append(matches, m)
			}
		}
	}
	return &TournamentDetail{Tournament: t, Participants: parts, Matches: matches}, nil
}

func (s *Service) Create(ctx context.Context, creatorID string, req CreateTournamentRequest) (*TournamentDetail, error) {
	name, maxP, fee, err := validateCreateRequest(req)
	if err != nil {
		return nil, err
	}
	var username string
	if err := s.db.QueryRow(ctx, `SELECT username FROM accounts WHERE id = $1::uuid`, creatorID).Scan(&username); err != nil {
		return nil, fmt.Errorf("account not found")
	}
	power := s.playerDeckPower(ctx, creatorID)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if fee > 0 {
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
			WHERE account_id = $2::uuid AND duel_points >= $1`, fee, creatorID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient DP for entry fee (%d DP)", fee)
		}
	}

	var tid string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tournaments (name, creator_id, max_players, entry_fee_dp, prize_pool_dp, status)
		VALUES ($1, $2::uuid, $3, $4, $4, 'open')
		RETURNING id::text`, name, creatorID, maxP, fee,
	).Scan(&tid); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO tournament_participants (tournament_id, account_id, username, deck_power)
		VALUES ($1::uuid, $2::uuid, $3, $4)`, tid, creatorID, username, power); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetDetail(ctx, creatorID, tid)
}

func (s *Service) Join(ctx context.Context, accountID, tournamentID string) (*TournamentDetail, error) {
	var username string
	if err := s.db.QueryRow(ctx, `SELECT username FROM accounts WHERE id = $1::uuid`, accountID).Scan(&username); err != nil {
		return nil, fmt.Errorf("account not found")
	}
	power := s.playerDeckPower(ctx, accountID)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var name, status string
	var maxP int
	var fee, pool int64
	if err := tx.QueryRow(ctx, `
		SELECT name, status, max_players, entry_fee_dp, prize_pool_dp
		FROM tournaments WHERE id::text = $1 FOR UPDATE`, tournamentID,
	).Scan(&name, &status, &maxP, &fee, &pool); err != nil {
		return nil, fmt.Errorf("tournament not found")
	}
	if status != "open" {
		return nil, fmt.Errorf("tournament is already %s", status)
	}

	var curCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM tournament_participants WHERE tournament_id = $1::uuid`, tournamentID).Scan(&curCount); err != nil {
		return nil, err
	}
	if curCount >= maxP {
		return nil, fmt.Errorf("tournament is full")
	}
	var already bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tournament_participants WHERE tournament_id = $1::uuid AND account_id = $2::uuid)`, tournamentID, accountID).Scan(&already); err != nil {
		return nil, err
	}
	if already {
		return nil, fmt.Errorf("already joined this tournament")
	}

	if fee > 0 {
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
			WHERE account_id = $2::uuid AND duel_points >= $1`, fee, accountID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient DP for entry fee (%d DP)", fee)
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO tournament_participants (tournament_id, account_id, username, deck_power)
		VALUES ($1::uuid, $2::uuid, $3, $4)`, tournamentID, accountID, username, power); err != nil {
		return nil, err
	}
	pool += fee
	curCount++
	if _, err := tx.Exec(ctx, `UPDATE tournaments SET prize_pool_dp = $1 WHERE id = $2::uuid`, pool, tournamentID); err != nil {
		return nil, err
	}

	var champ *Participant
	if curCount == maxP {
		champ, err = runBracketTx(ctx, tx, tournamentID, name, pool)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if champ != nil {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
			SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
			       'tournament_win', $2
			FROM accounts a WHERE a.id = $1::uuid`,
			champ.AccountID, fmt.Sprintf("won the '%s' community tournament (+%d DP)!", name, (pool*70)/100))
	}
	return s.GetDetail(ctx, accountID, tournamentID)
}

func runBracketTx(ctx context.Context, tx pgx.Tx, tid, tName string, poolDP int64) (*Participant, error) {
	rows, err := tx.Query(ctx, `
		SELECT account_id::text, username, deck_power
		FROM tournament_participants WHERE tournament_id = $1::uuid`, tid)
	if err != nil {
		return nil, err
	}
	var entrants []Participant
	for rows.Next() {
		var p Participant
		if rows.Scan(&p.AccountID, &p.Username, &p.DeckPower) == nil {
			entrants = append(entrants, p)
		}
	}
	rows.Close()
	if len(entrants) < 2 {
		return nil, fmt.Errorf("not enough players to run bracket")
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(entrants), func(i, j int) { entrants[i], entrants[j] = entrants[j], entrants[i] })

	round := 1
	var runnerUp Participant
	for len(entrants) > 1 {
		next := make([]Participant, 0, len(entrants)/2)
		order := 1
		for i := 0; i+1 < len(entrants); i += 2 {
			a, b := entrants[i], entrants[i+1]
			scoreA := a.DeckPower + rng.Intn(900)
			scoreB := b.DeckPower + rng.Intn(900)
			winner, loser := a, b
			if scoreB > scoreA {
				winner, loser = b, a
			}
			if len(entrants) == 2 {
				runnerUp = loser
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO tournament_matches (tournament_id, round_num, match_order, player_a_id, player_a_name, player_b_id, player_b_name, winner_id, winner_name)
				VALUES ($1::uuid, $2, $3, $4::uuid, $5, $6::uuid, $7, $8::uuid, $9)`,
				tid, round, order, a.AccountID, a.Username, b.AccountID, b.Username, winner.AccountID, winner.Username); err != nil {
				return nil, err
			}
			next = append(next, winner)
			order++
		}
		entrants = next
		round++
	}

	champ := entrants[0]
	champDP, runnerDP := calculatePrizes(poolDP)
	if champDP > 0 {
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2::uuid`, champDP, champ.AccountID); err != nil {
			return nil, err
		}
	}
	if runnerDP > 0 && runnerUp.AccountID != "" {
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2::uuid`, runnerDP, runnerUp.AccountID); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE tournaments SET status = 'completed', winner_id = $1::uuid, winner_name = $2, completed_at = NOW()
		WHERE id = $3::uuid`, champ.AccountID, champ.Username, tid); err != nil {
		return nil, err
	}
	return &champ, nil
}

// Leave lets a joined player exit an open tournament and receive a full DP refund.
func (s *Service) Leave(ctx context.Context, accountID, tournamentID string) (*TournamentDetail, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status, creatorID string
	var fee, pool int64
	if err := tx.QueryRow(ctx, `
		SELECT status, creator_id::text, entry_fee_dp, prize_pool_dp
		FROM tournaments WHERE id = $1::uuid FOR UPDATE`, tournamentID).Scan(&status, &creatorID, &fee, &pool); err != nil {
		return nil, fmt.Errorf("tournament not found")
	}
	if status != "open" {
		return nil, fmt.Errorf("cannot leave a %s tournament", status)
	}
	if creatorID == accountID {
		return nil, fmt.Errorf("creators must cancel the tournament instead of leaving")
	}
	tag, err := tx.Exec(ctx, `
		DELETE FROM tournament_participants WHERE tournament_id = $1::uuid AND account_id = $2::uuid`, tournamentID, accountID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("you are not registered in this tournament")
	}
	if fee > 0 {
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2::uuid`, fee, accountID); err != nil {
			return nil, err
		}
		newPool := pool - fee
		if newPool < 0 {
			newPool = 0
		}
		if _, err := tx.Exec(ctx, `UPDATE tournaments SET prize_pool_dp = $1 WHERE id = $2::uuid`, newPool, tournamentID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetDetail(ctx, accountID, tournamentID)
}

// Cancel lets the creator cancel an open tournament and atomically refunds all entrants.
func (s *Service) Cancel(ctx context.Context, accountID, tournamentID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status, creatorID string
	var fee int64
	if err := tx.QueryRow(ctx, `
		SELECT status, creator_id::text, entry_fee_dp
		FROM tournaments WHERE id = $1::uuid FOR UPDATE`, tournamentID).Scan(&status, &creatorID, &fee); err != nil {
		return fmt.Errorf("tournament not found")
	}
	if status != "open" {
		return fmt.Errorf("cannot cancel a %s tournament", status)
	}
	if creatorID != accountID {
		return fmt.Errorf("only the tournament creator can cancel it")
	}
	if fee > 0 {
		rows, err := tx.Query(ctx, `SELECT account_id::text FROM tournament_participants WHERE tournament_id = $1::uuid`, tournamentID)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2::uuid`, fee, id); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE tournaments SET status = 'cancelled', prize_pool_dp = 0, completed_at = NOW() WHERE id = $1::uuid`, tournamentID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

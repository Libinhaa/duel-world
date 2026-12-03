package pvp

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	leaderboardKey = "leaderboard:season:1"
	winRP          = 30
	lossRP         = -15
	winDP          = 300
	lossDP         = 75
)

var tierOrder = map[string]int{
	"Rookie":        0,
	"Bronze":        1,
	"Silver":        2,
	"Gold":          3,
	"Platinum":      4,
	"Diamond":       5,
	"King of Games": 6,
}

type Service struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func NewService(db *pgxpool.Pool, rdb *redis.Client) *Service {
	return &Service{db: db, rdb: rdb}
}

// ComputeRank converts cumulative rank points into (tier, division 5..1).
func ComputeRank(rp int) (string, int) {
	if rp < 0 {
		rp = 0
	}
	switch {
	case rp >= 2500:
		return "King of Games", 1
	case rp >= 2000:
		return "Diamond", divisionFromOffset(rp - 2000, 100)
	case rp >= 1500:
		return "Platinum", divisionFromOffset(rp - 1500, 100)
	case rp >= 1000:
		return "Gold", divisionFromOffset(rp - 1000, 100)
	case rp >= 500:
		return "Silver", divisionFromOffset(rp - 500, 100)
	case rp >= 100:
		return "Bronze", divisionFromOffset(rp - 100, 80)
	default:
		return "Rookie", 5
	}
}

func divisionFromOffset(offset, step int) int {
	div := 5 - (offset / step)
	if div < 1 {
		return 1
	}
	return div
}

func (s *Service) GetRank(ctx context.Context, accountID string) (*RankInfo, error) {
	var r RankInfo
	err := s.db.QueryRow(ctx, `
		SELECT rank_tier, rank_division, rank_points, peak_rank_tier, total_wins, total_losses
		FROM account_progression WHERE account_id = $1`, accountID,
	).Scan(&r.RankTier, &r.RankDivision, &r.RankPoints, &r.PeakRankTier, &r.TotalWins, &r.TotalLosses)
	return &r, err
}

// PlayMatch finds a rank-matched opponent and runs an automatic server-side PvP duel.
func (s *Service) PlayMatch(ctx context.Context, accountID string) (*MatchResult, error) {
	// Anti-spam cooldown: max 1 PvP match every 5 seconds per account
	var recentCount int
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM duel_logs
		WHERE account_id = $1 AND mode = 'pvp_arena' AND created_at > NOW() - INTERVAL '5 seconds'`,
		accountID,
	).Scan(&recentCount); err == nil && recentCount > 0 {
		return nil, fmt.Errorf("PvP matchmaking cooldown — please wait a few seconds between matches")
	}

	var myRP int
	var myPeak string
	if err := s.db.QueryRow(ctx, `
		SELECT rank_points, peak_rank_tier FROM account_progression WHERE account_id = $1`,
		accountID,
	).Scan(&myRP, &myPeak); err != nil {
		return nil, fmt.Errorf("progression not found")
	}

	// Matchmake nearest player by rank_points
	var oppID, oppName string
	var oppRP int
	err := s.db.QueryRow(ctx, `
		SELECT a.id, a.username, ap.rank_points
		FROM accounts a
		JOIN account_progression ap ON ap.account_id = a.id
		WHERE a.id != $1 AND a.is_banned = FALSE
		ORDER BY ABS(ap.rank_points - $2) ASC, RANDOM()
		LIMIT 1`, accountID, myRP,
	).Scan(&oppID, &oppName, &oppRP)
	if err != nil {
		oppName = "Ranked Phantom Duelist"
		oppRP = myRP
	}

	myPower := s.deckPowerScore(ctx, accountID)
	oppPower := 1800
	if oppID != "" {
		oppPower = s.deckPowerScore(ctx, oppID)
	}

	// Auto-duel resolution
	pLP, oLP := 8000, 8000
	turns := 0
	for pLP > 0 && oLP > 0 && turns < 18 {
		turns++
		pRoll := myPower + rand.Intn(900)
		oRoll := oppPower + rand.Intn(900)
		if pRoll >= oRoll {
			dmg := 400 + (pRoll - oRoll)
			oLP -= dmg
			if oLP < 0 {
				oLP = 0
			}
		} else {
			dmg := 400 + (oRoll - pRoll)
			pLP -= dmg
			if pLP < 0 {
				pLP = 0
			}
		}
	}

	playerWon := oLP == 0 || pLP >= oLP
	delta := lossRP
	dp := int64(lossDP)
	winInc, lossInc := 0, 1
	if playerWon {
		delta = winRP
		dp = int64(winDP)
		winInc, lossInc = 1, 0
	}

	newRP := myRP + delta
	if newRP < 0 {
		newRP = 0
	}
	newTier, newDiv := ComputeRank(newRP)
	newPeak := myPeak
	if tierOrder[newTier] > tierOrder[myPeak] {
		newPeak = newTier
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Re-read rank_points & peak_rank_tier under FOR UPDATE to prevent lost-update race
	if err := tx.QueryRow(ctx, `
		SELECT rank_points, peak_rank_tier FROM account_progression WHERE account_id = $1 FOR UPDATE`,
		accountID,
	).Scan(&myRP, &myPeak); err != nil {
		return nil, err
	}
	newRP = myRP + delta
	if newRP < 0 {
		newRP = 0
	}
	newTier, newDiv = ComputeRank(newRP)
	newPeak = myPeak
	if tierOrder[newTier] > tierOrder[myPeak] {
		newPeak = newTier
	}

	if _, err := tx.Exec(ctx, `
		UPDATE account_progression
		SET rank_points = $1, rank_tier = $2, rank_division = $3, peak_rank_tier = $4,
		    total_wins = total_wins + $5, total_losses = total_losses + $6, updated_at = NOW()
		WHERE account_id = $7`,
		newRP, newTier, newDiv, newPeak, winInc, lossInc, accountID,
	); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
		WHERE account_id = $2`, dp, accountID,
	); err != nil {
		return nil, err
	}

	duelID := uuid.New().String()
	summary, _ := json.Marshal([]map[string]interface{}{
		{"mode": "pvp_arena", "opponent": oppName, "turns": turns, "delta_rp": delta},
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, mode, player_won, turns_played, player_lp_left, opponent_lp_left, dp_awarded, replay_events)
		VALUES ($1, $2, $3, 'pvp_arena', $4, $5, $6, $7, $8, $9)`,
		duelID, accountID, oppName, playerWon, turns, pLP, oLP, dp, summary,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Update Redis sorted set leaderboard
	s.rdb.ZAdd(ctx, leaderboardKey, redis.Z{Score: float64(newRP), Member: accountID})

	return &MatchResult{
		DuelID:          duelID,
		OpponentID:      oppID,
		OpponentName:    oppName,
		PlayerWon:       playerWon,
		TurnsPlayed:     turns,
		PlayerLPLeft:    pLP,
		OpponentLPLeft:  oLP,
		RankPointsDelta: delta,
		NewRankPoints:   newRP,
		NewRankTier:     newTier,
		NewRankDivision: newDiv,
		DPAwarded:       dp,
		CreatedAt:       time.Now(),
	}, nil
}

func (s *Service) GetLeaderboard(ctx context.Context, limit int64) ([]LeaderboardEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	// Query Redis first; fall back to PostgreSQL if cold
	zs, err := s.rdb.ZRevRangeWithScores(ctx, leaderboardKey, 0, limit-1).Result()
	if err == nil && len(zs) > 0 {
		var entries []LeaderboardEntry
		pos := 0
		for _, z := range zs {
			acctID := z.Member.(string)
			var username, tier string
			if err := s.db.QueryRow(ctx, `
				SELECT a.username, ap.rank_tier
				FROM accounts a JOIN account_progression ap ON ap.account_id = a.id
				WHERE a.id = $1 AND a.is_banned = FALSE`, acctID,
			).Scan(&username, &tier); err != nil {
				continue
			}
			pos++
			entries = append(entries, LeaderboardEntry{
				Position:   pos,
				AccountID:  acctID,
				Username:   username,
				RankTier:   tier,
				RankPoints: int(z.Score),
			})
		}
		return entries, nil
	}

	rows, err := s.db.Query(ctx, `
		SELECT a.id, a.username, ap.rank_tier, ap.rank_points
		FROM accounts a JOIN account_progression ap ON ap.account_id = a.id
		WHERE a.is_banned = FALSE
		ORDER BY ap.rank_points DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	pos := 1
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.AccountID, &e.Username, &e.RankTier, &e.RankPoints); err == nil {
			e.Position = pos
			entries = append(entries, e)
			pos++
		}
	}
	return entries, nil
}

func (s *Service) deckPowerScore(ctx context.Context, accountID string) int {
	var avgATK float64
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE(AVG(c.atk), 1800)
		FROM player_decks pd
		JOIN deck_cards dc ON dc.deck_id = pd.id
		JOIN cards c ON c.id = dc.card_id
		WHERE pd.account_id = $1 AND pd.is_active = TRUE AND c.atk IS NOT NULL`,
		accountID,
	).Scan(&avgATK)
	if err != nil || avgATK == 0 {
		return 1800
	}
	return int(avgATK)
}

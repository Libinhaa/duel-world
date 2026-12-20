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
	streakBonusRP  = 10
	lossRP         = -15
	winDP          = 300
	lossDP         = 75
	casualWinDP    = 150
	casualLossDP   = 60
	casualWinXP    = 50
	casualLossXP   = 20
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

var casualBotNames = []string{
	"Casual Duelist — Toon World",
	"Casual Duelist — Red-Eyes Rush",
	"Casual Duelist — Spellcaster Control",
	"Casual Duelist — Blue-Eyes Beatdown",
	"Casual Duelist — Harpie Wind",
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
		return "Diamond", divisionFromOffset(rp-2000, 100)
	case rp >= 1500:
		return "Platinum", divisionFromOffset(rp-1500, 100)
	case rp >= 1000:
		return "Gold", divisionFromOffset(rp-1000, 100)
	case rp >= 500:
		return "Silver", divisionFromOffset(rp-500, 100)
	case rp >= 100:
		return "Bronze", divisionFromOffset(rp-100, 80)
	default:
		return "Rookie", 5
	}
}

// NextTierRP returns the RP threshold for the next major tier above the current RP.
func NextTierRP(rp int) int {
	switch {
	case rp < 100:
		return 100
	case rp < 500:
		return 500
	case rp < 1000:
		return 1000
	case rp < 1500:
		return 1500
	case rp < 2000:
		return 2000
	case rp < 2500:
		return 2500
	default:
		return 2500
	}
}

// PromotionSCBonus returns the first-time Soul Crystal reward for promoting into a new peak tier.
func PromotionSCBonus(tier string) int {
	switch tier {
	case "Bronze":
		return 25
	case "Silver":
		return 40
	case "Gold":
		return 60
	case "Platinum":
		return 80
	case "Diamond":
		return 100
	case "King of Games":
		return 150
	default:
		return 0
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
		SELECT rank_tier, rank_division, rank_points, peak_rank_tier,
		       COALESCE(pvp_win_streak, 0), COALESCE(pvp_best_streak, 0),
		       total_wins, total_losses
		FROM account_progression WHERE account_id = $1`, accountID,
	).Scan(&r.RankTier, &r.RankDivision, &r.RankPoints, &r.PeakRankTier,
		&r.WinStreak, &r.BestWinStreak, &r.TotalWins, &r.TotalLosses)
	if err != nil {
		return nil, err
	}
	r.NextTierRP = NextTierRP(r.RankPoints)
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN player_won THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN NOT player_won THEN 1 ELSE 0 END), 0)
		FROM duel_logs WHERE account_id = $1 AND mode = 'pvp_casual'`, accountID,
	).Scan(&r.CasualWins, &r.CasualLosses)
	return &r, nil
}

// PlayRankedMatch finds a rank-matched opponent and resolves a competitive Ranked PvP match
// with win-streak RP bonuses, first-time tier promotion Soul Crystals, and turn-by-turn highlights.
func (s *Service) PlayRankedMatch(ctx context.Context, accountID string) (*MatchResult, error) {
	return s.playPvP(ctx, accountID, true)
}

// PlayCasualMatch runs an unranked zero-RP-risk Casual Match against another duelist or themed bot.
func (s *Service) PlayCasualMatch(ctx context.Context, accountID string) (*MatchResult, error) {
	return s.playPvP(ctx, accountID, false)
}

// PlayMatch kept as alias for backwards compatibility.
func (s *Service) PlayMatch(ctx context.Context, accountID string) (*MatchResult, error) {
	return s.PlayRankedMatch(ctx, accountID)
}

func (s *Service) playPvP(ctx context.Context, accountID string, ranked bool) (*MatchResult, error) {
	dbMode := "pvp_arena"
	modeLabel := "ranked"
	if !ranked {
		dbMode = "pvp_casual"
		modeLabel = "casual"
	}

	// Anti-spam cooldown: max 1 PvP match every 4 seconds per account
	var recentCount int
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM duel_logs
		WHERE account_id = $1 AND mode IN ('pvp_arena', 'pvp_casual') AND created_at > NOW() - INTERVAL '4 seconds'`,
		accountID,
	).Scan(&recentCount); err == nil && recentCount > 0 {
		return nil, fmt.Errorf("PvP matchmaking cooldown — please wait a few seconds between matches")
	}

	var myRP, myStreak, myBestStreak int
	var myPeak string
	if err := s.db.QueryRow(ctx, `
		SELECT rank_points, peak_rank_tier, COALESCE(pvp_win_streak, 0), COALESCE(pvp_best_streak, 0)
		FROM account_progression WHERE account_id = $1`, accountID,
	).Scan(&myRP, &myPeak, &myStreak, &myBestStreak); err != nil {
		return nil, fmt.Errorf("progression not found")
	}

	// Matchmake opponent: nearest by RP for Ranked, random for Casual
	var oppID, oppName string
	var oppRP int
	var err error
	if ranked {
		err = s.db.QueryRow(ctx, `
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
	} else {
		err = s.db.QueryRow(ctx, `
			SELECT a.id, a.username, ap.rank_points
			FROM accounts a
			JOIN account_progression ap ON ap.account_id = a.id
			WHERE a.id != $1 AND a.is_banned = FALSE
			ORDER BY RANDOM()
			LIMIT 1`, accountID,
		).Scan(&oppID, &oppName, &oppRP)
		if err != nil {
			oppName = casualBotNames[rand.Intn(len(casualBotNames))]
			oppRP = myRP
		}
	}

	myPower, myAces := s.deckPowerAndAces(ctx, accountID)
	oppPower, oppAces := 1800, []string{"Dark Magician", "Summoned Skull", "La Jinn", "Blue-Eyes White Dragon"}
	if oppID != "" {
		oppPower, oppAces = s.deckPowerAndAces(ctx, oppID)
	}

	// Server-authoritative PvP turn-by-turn resolution (no Auto-Duel switch in PvP)
	pLP, oLP := 8000, 8000
	turns := 0
	playByPlay := make([]string, 0, 14)
	for pLP > 0 && oLP > 0 && turns < 18 {
		turns++
		pCard := myAces[rand.Intn(len(myAces))]
		oCard := oppAces[rand.Intn(len(oppAces))]
		pRoll := myPower + rand.Intn(900)
		oRoll := oppPower + rand.Intn(900)
		if pRoll >= oRoll {
			dmg := 400 + (pRoll - oRoll)
			oLP -= dmg
			if oLP < 0 {
				oLP = 0
			}
			playByPlay = append(playByPlay, fmt.Sprintf("[T%d] ⚔️ Your %s overpowered %s for %d dmg (Opp LP: %d)", turns, pCard, oCard, dmg, oLP))
		} else {
			dmg := 400 + (oRoll - pRoll)
			pLP -= dmg
			if pLP < 0 {
				pLP = 0
			}
			playByPlay = append(playByPlay, fmt.Sprintf("[T%d] 🔴 %s's %s broke through %s for %d dmg (Your LP: %d)", turns, oppName, oCard, pCard, dmg, pLP))
		}
	}

	playerWon := oLP == 0 || pLP >= oLP
	var delta, streakBonus, promoSC int
	var promotedTo string
	var dp, xp int64
	var newRP, newDiv int
	var newTier, newPeak string

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if err := tx.QueryRow(ctx, `
		SELECT rank_points, peak_rank_tier, COALESCE(pvp_win_streak, 0), COALESCE(pvp_best_streak, 0)
		FROM account_progression WHERE account_id = $1 FOR UPDATE`, accountID,
	).Scan(&myRP, &myPeak, &myStreak, &myBestStreak); err != nil {
		return nil, err
	}

	if ranked {
		winInc, lossInc := 0, 1
		if playerWon {
			myStreak++
			if myStreak > myBestStreak {
				myBestStreak = myStreak
			}
			delta = winRP
			if myStreak >= 3 {
				streakBonus = streakBonusRP
				delta += streakBonus
			}
			dp = int64(winDP)
			winInc, lossInc = 1, 0
		} else {
			myStreak = 0
			delta = lossRP
			dp = int64(lossDP)
		}

		newRP = myRP + delta
		if newRP < 0 {
			newRP = 0
		}
		newTier, newDiv = ComputeRank(newRP)
		newPeak = myPeak
		if tierOrder[newTier] > tierOrder[myPeak] {
			newPeak = newTier
			promotedTo = newTier
			promoSC = PromotionSCBonus(newTier)
		}

		if _, err := tx.Exec(ctx, `
			UPDATE account_progression
			SET rank_points = $1, rank_tier = $2, rank_division = $3, peak_rank_tier = $4,
			    pvp_win_streak = $5, pvp_best_streak = $6,
			    total_wins = total_wins + $7, total_losses = total_losses + $8, updated_at = NOW()
			WHERE account_id = $9`,
			newRP, newTier, newDiv, newPeak, myStreak, myBestStreak, winInc, lossInc, accountID,
		); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, updated_at = NOW()
			WHERE account_id = $3`, dp, promoSC, accountID,
		); err != nil {
			return nil, err
		}
	} else {
		// Casual Match: 0 RP risk, does not alter rank_points, rank_tier, or win streak
		newRP = myRP
		newTier, newDiv = ComputeRank(myRP)
		if playerWon {
			dp = casualWinDP
			xp = casualWinXP
		} else {
			dp = casualLossDP
			xp = casualLossXP
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
			WHERE account_id = $2`, dp, accountID,
		); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_progression SET duelist_xp = duelist_xp + $1, updated_at = NOW()
			WHERE account_id = $2`, xp, accountID,
		); err != nil {
			return nil, err
		}
	}

	duelID := uuid.New().String()
	summary, _ := json.Marshal([]map[string]interface{}{
		{"mode": dbMode, "opponent": oppName, "turns": turns, "delta_rp": delta, "play_by_play": playByPlay},
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		duelID, accountID, oppName, dbMode, playerWon, turns, pLP, oLP, xp, dp, summary,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if ranked && s.rdb != nil {
		s.rdb.ZAdd(ctx, leaderboardKey, redis.Z{Score: float64(newRP), Member: accountID})
	}
	if promotedTo != "" {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
			SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
			       'rank_promotion', $2
			FROM accounts a WHERE a.id = $1::uuid`,
			accountID, fmt.Sprintf("was promoted to %s in Ranked PvP!", promotedTo))
	}

	return &MatchResult{
		DuelID:          duelID,
		Mode:            modeLabel,
		OpponentID:      oppID,
		OpponentName:    oppName,
		PlayerWon:       playerWon,
		TurnsPlayed:     turns,
		PlayerLPLeft:    pLP,
		OpponentLPLeft:  oLP,
		RankPointsDelta: delta,
		StreakBonusRP:   streakBonus,
		WinStreak:       myStreak,
		PromotedTo:      promotedTo,
		PromotionSC:     promoSC,
		NewRankPoints:   newRP,
		NewRankTier:     newTier,
		NewRankDivision: newDiv,
		DPAwarded:       dp,
		XPAwarded:       xp,
		PlayByPlay:      playByPlay,
		CreatedAt:       time.Now(),
	}, nil
}

func (s *Service) GetMatchHistory(ctx context.Context, accountID string, limit int) ([]MatchHistoryItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 15
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, mode, opponent_name, player_won, turns_played, player_lp_left, opponent_lp_left, dp_awarded, created_at
		FROM duel_logs
		WHERE account_id = $1 AND mode IN ('pvp_arena', 'pvp_casual')
		ORDER BY created_at DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MatchHistoryItem
	for rows.Next() {
		var m MatchHistoryItem
		var rawMode string
		if err := rows.Scan(&m.DuelID, &rawMode, &m.OpponentName, &m.PlayerWon, &m.TurnsPlayed, &m.PlayerLPLeft, &m.OpponentLPLeft, &m.DPAwarded, &m.CreatedAt); err == nil {
			if rawMode == "pvp_casual" {
				m.Mode = "casual"
			} else {
				m.Mode = "ranked"
			}
			items = append(items, m)
		}
	}
	return items, nil
}

func (s *Service) GetLeaderboard(ctx context.Context, limit int64) ([]LeaderboardEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	if s.rdb != nil {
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

func (s *Service) deckPowerAndAces(ctx context.Context, accountID string) (int, []string) {
	var avgATK float64
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(AVG(c.atk), 1800)
		FROM player_decks pd
		JOIN deck_cards dc ON dc.deck_id = pd.id
		JOIN cards c ON c.id = dc.card_id
		WHERE pd.account_id = $1 AND pd.is_active = TRUE AND c.atk IS NOT NULL`,
		accountID,
	).Scan(&avgATK)
	if avgATK == 0 {
		avgATK = 1800
	}

	rows, err := s.db.Query(ctx, `
		SELECT c.name
		FROM player_decks pd
		JOIN deck_cards dc ON dc.deck_id = pd.id
		JOIN cards c ON c.id = dc.card_id
		WHERE pd.account_id = $1 AND pd.is_active = TRUE AND c.atk IS NOT NULL
		ORDER BY c.atk DESC LIMIT 6`, accountID)
	var aces []string
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var n string
			if rows.Scan(&n) == nil && n != "" {
				aces = append(aces, n)
			}
		}
	}
	if len(aces) == 0 {
		aces = []string{"Dark Magician", "Summoned Skull", "Celtic Guardian", "Blue-Eyes White Dragon"}
	}
	return int(avgATK), aces
}

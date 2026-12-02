package battle

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const startingLP = 8000

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// RunPvEDuel resolves an automatic Yu-Gi-Oh! duel server-side against a farm zone NPC.
func (s *Service) RunPvEDuel(ctx context.Context, accountID string, req StartDuelRequest) (*DuelResult, error) {
	// 1. Load NPC & zone difficulty
	var npcName, archetypeFocus string
	var zoneTier int
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE(fs.npc_name, 'Shadow Duelist'), COALESCE(fs.archetype_focus, ''), fz.tier
		FROM farm_zones fz
		LEFT JOIN farm_subzones fs ON fs.id = $2 AND fs.zone_id = fz.id
		WHERE fz.id = $1`, req.ZoneID, req.SubZoneID,
	).Scan(&npcName, &archetypeFocus, &zoneTier)
	if err != nil {
		return nil, fmt.Errorf("invalid farm zone")
	}

	// 2. Load player's active (or requested) deck
	deckCards, strategy, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
		return nil, err
	}

	// 3. Build NPC deck from zone archetype or fallback
	npcDeck := s.loadNPCDeck(ctx, archetypeFocus, zoneTier)

	// 4. Simulate server-side auto-duel
	playerLP, npcLP := startingLP, startingLP
	var events []DuelEvent
	turn := 0
	maxTurns := 20

	for playerLP > 0 && npcLP > 0 && turn < maxTurns {
		turn++
		pCard := deckCards[rand.Intn(len(deckCards))]
		nCard := npcDeck[rand.Intn(len(npcDeck))]

		pPower := effectivePower(pCard, strategy, true)
		nPower := effectivePower(nCard, "Balanced", false) + (zoneTier-1)*250

		if strings.Contains(pCard.CardType, "Spell") || strings.Contains(pCard.CardType, "Trap") {
			bonus := 400 + rand.Intn(400)
			npcLP = maxInt(0, npcLP-bonus)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "activate", Card: pCard.Name, Damage: bonus,
				Details: fmt.Sprintf("Activated %s dealing %d effect damage", pCard.Name, bonus),
			})
			continue
		}

		if pPower >= nPower {
			dmg := maxInt(200, pPower-nPower)
			npcLP = maxInt(0, npcLP-dmg)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "attack", Card: pCard.Name, Damage: dmg,
				Details: fmt.Sprintf("%s (%d ATK) destroyed %s (%d ATK) for %d damage", pCard.Name, pPower, nCard.Name, nPower, dmg),
			})
		} else {
			dmg := maxInt(200, nPower-pPower)
			playerLP = maxInt(0, playerLP-dmg)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "opponent", Action: "attack", Card: nCard.Name, Damage: dmg,
				Details: fmt.Sprintf("%s (%d ATK) overpowered %s (%d ATK) for %d damage", nCard.Name, nPower, pCard.Name, pPower, dmg),
			})
		}
	}

	playerWon := npcLP == 0 || (playerLP >= npcLP && npcLP > 0)
	var xpAwarded, dpAwarded int64
	if playerWon {
		xpAwarded = int64(100 * zoneTier)
		dpAwarded = int64(250 * zoneTier)
	} else {
		xpAwarded = int64(25 * zoneTier)
		dpAwarded = int64(50 * zoneTier)
	}

	// 5. Persist rewards, progression level-up, and duel log
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
		WHERE account_id = $2`, dpAwarded, accountID); err != nil {
		return nil, err
	}

	var curLevel int
	var curXP int64
	if err := tx.QueryRow(ctx, `
		SELECT duelist_level, duelist_xp FROM account_progression WHERE account_id = $1 FOR UPDATE`,
		accountID,
	).Scan(&curLevel, &curXP); err != nil {
		return nil, err
	}

	curXP += xpAwarded
	for curXP >= xpForNextLevel(curLevel) {
		curXP -= xpForNextLevel(curLevel)
		curLevel++
	}

	winInc, lossInc := 0, 1
	if playerWon {
		winInc, lossInc = 1, 0
	}
	if _, err := tx.Exec(ctx, `
		UPDATE account_progression
		SET duelist_level = $1, duelist_xp = $2, total_wins = total_wins + $3, total_losses = total_losses + $4, updated_at = NOW()
		WHERE account_id = $5`,
		curLevel, curXP, winInc, lossInc, accountID,
	); err != nil {
		return nil, err
	}

	duelID := uuid.New().String()
	eventsJSON, _ := json.Marshal(events)
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, zone_id, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, 'pve_farm', $5, $6, $7, $8, $9, $10, $11)`,
		duelID, accountID, npcName, req.ZoneID, playerWon, turn, playerLP, npcLP, xpAwarded, dpAwarded, eventsJSON,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &DuelResult{
		DuelID:         duelID,
		PlayerWon:      playerWon,
		OpponentName:   npcName,
		TurnsPlayed:    turn,
		PlayerLPLeft:   playerLP,
		OpponentLPLeft: npcLP,
		XPAwarded:      xpAwarded,
		DPAwarded:      dpAwarded,
		NewLevel:       curLevel,
		Events:         events,
		CreatedAt:      time.Now(),
	}, nil
}

func (s *Service) ListDuelLogs(ctx context.Context, accountID string) ([]DuelResult, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, player_won, opponent_name, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, created_at
		FROM duel_logs WHERE account_id = $1 ORDER BY created_at DESC LIMIT 20`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []DuelResult
	for rows.Next() {
		var r DuelResult
		if err := rows.Scan(&r.DuelID, &r.PlayerWon, &r.OpponentName, &r.TurnsPlayed, &r.PlayerLPLeft, &r.OpponentLPLeft, &r.XPAwarded, &r.DPAwarded, &r.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, r)
	}
	return logs, nil
}

func (s *Service) loadPlayerDeck(ctx context.Context, accountID, deckID string) ([]duelCard, string, error) {
	var resolvedID, strategy string
	var err error
	if deckID != "" {
		err = s.db.QueryRow(ctx, `SELECT id, strategy FROM player_decks WHERE id = $1 AND account_id = $2`, deckID, accountID).Scan(&resolvedID, &strategy)
	} else {
		err = s.db.QueryRow(ctx, `SELECT id, strategy FROM player_decks WHERE account_id = $1 ORDER BY is_active DESC, slot ASC LIMIT 1`, accountID).Scan(&resolvedID, &strategy)
	}
	if err != nil {
		// Fallback starter virtual deck if player hasn't built a saved deck yet
		return []duelCard{
			{Name: "Dark Magician", CardType: "Normal Monster", ATK: 2500, DEF: 2100, Level: 7},
			{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Level: 4},
			{Name: "Mystical Elf", CardType: "Normal Monster", ATK: 800, DEF: 2000, Level: 4},
			{Name: "Dark Hole", CardType: "Spell Card", ATK: 0, DEF: 0, Level: 0},
		}, "Balanced", nil
	}

	rows, err := s.db.Query(ctx, `
		SELECT c.id, c.name, c.card_type, COALESCE(c.atk, 0), COALESCE(c.def, 0), COALESCE(c.level, 0)
		FROM deck_cards dc
		JOIN cards c ON c.id = dc.card_id
		WHERE dc.deck_id = $1 AND dc.zone = 'main'`, resolvedID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var cards []duelCard
	for rows.Next() {
		var c duelCard
		if err := rows.Scan(&c.ID, &c.Name, &c.CardType, &c.ATK, &c.DEF, &c.Level); err == nil {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return nil, "", fmt.Errorf("deck has no cards")
	}
	return cards, strategy, nil
}

func (s *Service) loadNPCDeck(ctx context.Context, archetype string, tier int) []duelCard {
	if archetype != "" {
		rows, err := s.db.Query(ctx, `
			SELECT id, name, card_type, COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0)
			FROM cards WHERE archetype ILIKE $1 AND atk IS NOT NULL LIMIT 15`, "%"+archetype+"%")
		if err == nil {
			defer rows.Close()
			var cards []duelCard
			for rows.Next() {
				var c duelCard
				if rows.Scan(&c.ID, &c.Name, &c.CardType, &c.ATK, &c.DEF, &c.Level) == nil {
					cards = append(cards, c)
				}
			}
			if len(cards) > 0 {
				return cards
			}
		}
	}
	baseATK := 1200 + tier*300
	return []duelCard{
		{Name: "Shadow Soldier", CardType: "Normal Monster", ATK: baseATK, DEF: baseATK - 200, Level: 4},
		{Name: "Shadow Dragon", CardType: "Effect Monster", ATK: baseATK + 500, DEF: baseATK, Level: 6},
	}
}

func effectivePower(c duelCard, strategy string, isPlayer bool) int {
	p := c.ATK
	if isPlayer && strategy == "Aggressive" {
		p = int(float64(p) * 1.1)
	} else if isPlayer && strategy == "Control" {
		p = (c.ATK + c.DEF) / 2
	}
	return p
}

func xpForNextLevel(level int) int64 {
	if level >= 100 {
		return int64(level) * 500
	}
	return int64(level) * 200
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

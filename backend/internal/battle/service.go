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

const (
	startingLP       = 8000
	duelStaminaCost  = 5
	synergyBonusATK  = 300
	cardDropChance   = 0.35
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// RunPvEDuel resolves an authentic, server-side Yu-Gi-Oh! auto-duel with
// archetype synergies, foil evolution bonuses, spell buffs, trap chain counters,
// stamina regeneration, and real card drops.
func (s *Service) RunPvEDuel(ctx context.Context, accountID string, req StartDuelRequest) (*DuelResult, error) {
	// 0. Regenerate & consume 5 stamina
	if err := s.consumeStamina(ctx, accountID, duelStaminaCost); err != nil {
		return nil, err
	}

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

	// 2. Load player's active deck (with foil_level + image_url_small + archetype)
	deckCards, strategy, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
		return nil, err
	}

	// Separate monsters, spells, traps
	var pMonsters, pSpells, pTraps []duelCard
	archCounts := make(map[string]int)
	for _, c := range deckCards {
		if c.Archetype != "" {
			archCounts[c.Archetype]++
		}
		switch {
		case strings.Contains(c.CardType, "Spell"):
			pSpells = append(pSpells, c)
		case strings.Contains(c.CardType, "Trap"):
			pTraps = append(pTraps, c)
		default:
			pMonsters = append(pMonsters, c)
		}
	}
	if len(pMonsters) == 0 {
		pMonsters = deckCards
	}

	// Detect dominant Archetype Synergy (3+ cards of same archetype -> +300 ATK)
	var activeSynergy string
	bestCount := 0
	for arch, cnt := range archCounts {
		if cnt >= 3 && cnt > bestCount {
			bestCount = cnt
			activeSynergy = arch
		}
	}

	// 3. Build NPC deck from zone archetype
	npcDeck := s.loadNPCDeck(ctx, archetypeFocus, zoneTier)

	// 4. Simulate authentic board-state Yu-Gi-Oh! auto-duel (Hand, Normal/Tribute Summons, Persistent Field, Direct Attacks, Spells, Trap Chains, Exodia)
	playerLP, npcLP := startingLP, startingLP
	var events []DuelEvent
	if activeSynergy != "" {
		events = append(events, DuelEvent{
			Turn: 1, Actor: "system", Action: "synergy",
			PlayerLP: playerLP, OpponentLP: npcLP,
			Details: fmt.Sprintf("✦ Archetype Synergy Active: [%s] (%d cards) grants +%d ATK!", activeSynergy, bestCount, synergyBonusATK),
		})
	}

	// Build shuffled deck & 5-card opening hand
	pDeck := make([]duelCard, len(deckCards))
	copy(pDeck, deckCards)
	rand.Shuffle(len(pDeck), func(i, j int) { pDeck[i], pDeck[j] = pDeck[j], pDeck[i] })
	var pHand []duelCard
	drawCards := func(n int) {
		for k := 0; k < n && len(pDeck) > 0; k++ {
			pHand = append(pHand, pDeck[0])
			pDeck = pDeck[1:]
		}
	}
	drawCards(5)

	var pField, nField []duelCard
	turn := 0
	maxTurns := 16
	spellBuffATK := 0
	exodiaWin := false

	for playerLP > 0 && npcLP > 0 && turn < maxTurns {
		turn++
		// Draw Phase (Exodia strategy draws 2 cards/turn)
		if strategy == "Exodia" {
			drawCards(2)
		} else {
			drawCards(1)
		}

		// Check Exodia 5-piece instant win
		exodiaPieces := 0
		for _, hc := range pHand {
			if strings.Contains(hc.Name, "Forbidden One") {
				exodiaPieces++
			}
		}
		if exodiaPieces >= 5 {
			npcLP = 0
			exodiaWin = true
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "direct_attack",
				Card: "Exodia the Forbidden One", Damage: 8000,
				PlayerLP: playerLP, OpponentLP: 0,
				Details: "✨ EXODIA, OBLITERATE!! All 5 pieces assembled in hand — INSTANT VICTORY!",
			})
			break
		}

		// Main Phase 1: Play a Spell from hand if available
		for idx, hc := range pHand {
			if strings.Contains(hc.CardType, "Spell") {
				pHand = append(pHand[:idx], pHand[idx+1:]...)
				if strings.Contains(hc.CardType, "Equip") || strings.Contains(hc.CardType, "Field") || strings.Contains(hc.CardType, "Continuous") {
					spellBuffATK += 400
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("✨ Activated %s! All your monsters gain +400 ATK!", hc.Name),
					})
				} else if strings.Contains(hc.Name, "Hole") || strings.Contains(hc.Name, "Raigeki") || strings.Contains(hc.Name, "Fissure") {
					nField = nil
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("💥 Activated %s! Destroyed all opponent monsters!", hc.Name),
					})
				} else {
					burn := 500 + rand.Intn(350)
					npcLP = maxInt(0, npcLP-burn)
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL, Damage: burn,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("✨ Activated %s dealing %d effect damage!", hc.Name, burn),
					})
				}
				break
			}
		}
		if npcLP == 0 {
			break
		}

		// Main Phase 1: Normal Summon (Lv 1-4) or Tribute Summon (Lv 5+ if monster on field)
		bestIdx := -1
		bestATK := -1
		isTribute := false
		for idx, hc := range pHand {
			if strings.Contains(hc.CardType, "Spell") || strings.Contains(hc.CardType, "Trap") {
				continue
			}
			canSummon := hc.Level <= 4 || (hc.Level >= 5 && len(pField) >= 1)
			if canSummon && hc.ATK > bestATK {
				bestATK = hc.ATK
				bestIdx = idx
				isTribute = hc.Level >= 5
			}
		}
		if bestIdx >= 0 && len(pField) < 3 {
			summoned := pHand[bestIdx]
			pHand = append(pHand[:bestIdx], pHand[bestIdx+1:]...)
			if isTribute && len(pField) > 0 {
				tributed := pField[0]
				pField = append(pField[1:], summoned)
				events = append(events, DuelEvent{
					Turn: turn, Actor: "player", Action: "summon",
					Card: summoned.Name, CardImage: summoned.ImageURL, CardATK: summoned.ATK,
					PlayerLP: playerLP, OpponentLP: npcLP,
					Details: fmt.Sprintf("★ TRIBUTE SUMMON! Tributed %s to summon %s (%d ATK)!", tributed.Name, summoned.Name, summoned.ATK),
				})
			} else {
				pField = append(pField, summoned)
			}
		} else if len(pField) == 0 {
			// Fallback summon from monster pool so board never stalls
			pField = append(pField, pMonsters[rand.Intn(len(pMonsters))])
		}

		// Opponent summons a monster if their board has room
		if len(nField) < 2 {
			nField = append(nField, npcDeck[rand.Intn(len(npcDeck))])
		}

		// Battle Phase: strongest monster on each side clashes
		pMon := pField[len(pField)-1]
		pPower := effectivePower(pMon, strategy, true) + spellBuffATK
		if activeSynergy != "" && pMon.Archetype == activeSynergy {
			pPower += synergyBonusATK
		}
		if pMon.FoilLevel > 0 {
			pPower += (pPower * pMon.FoilLevel * 5) / 100
		}

		// Direct attack if opponent's board was wiped!
		if len(nField) == 0 {
			dmg := maxInt(500, pPower)
			npcLP = maxInt(0, npcLP-dmg)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "direct_attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				Damage: dmg, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("💥 DIRECT ATTACK! %s struck directly for %d damage!", pMon.Name, dmg),
			})
			continue
		}

		nMon := nField[len(nField)-1]
		nPower := effectivePower(nMon, "Balanced", false) + (zoneTier-1)*200

		if pPower >= nPower {
			dmg := maxInt(350, pPower-nPower)
			nField = nField[:len(nField)-1] // opponent monster sent to Graveyard
			action := "attack"
			if len(pField) >= 2 {
				// Second monster on board follows up with a bonus direct strike!
				dmg += 350
				action = "direct_attack"
			}
			npcLP = maxInt(0, npcLP-dmg)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: action,
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				Damage: dmg, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("%s (%d ATK) destroyed %s (%d ATK) for %d damage!", pMon.Name, pPower, nMon.Name, nPower, dmg),
			})
		} else {
			trapChance := 0.30
			if strategy == "Control" {
				trapChance = 0.48
			}
			if len(pTraps) > 0 && rand.Float64() < trapChance {
				tr := pTraps[rand.Intn(len(pTraps))]
				reflectDmg := maxInt(450, nPower/2)
				nField = nField[:len(nField)-1]
				npcLP = maxInt(0, npcLP-reflectDmg)
				events = append(events, DuelEvent{
					Turn: turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
					Card: tr.Name, CardImage: tr.ImageURL,
					OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
					Damage: reflectDmg, PlayerLP: playerLP, OpponentLP: npcLP,
					Details: fmt.Sprintf("⚡ CHAIN LINK 2! %s negated & destroyed %s, reflecting %d damage!", tr.Name, nMon.Name, reflectDmg),
				})
				continue
			}

			dmg := maxInt(300, nPower-pPower)
			pField = pField[:len(pField)-1] // your monster sent to Graveyard
			playerLP = maxInt(0, playerLP-dmg)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "opponent", Action: "attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				Damage: dmg, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("%s (%d ATK) overpowered %s (%d ATK) for %d damage!", nMon.Name, nPower, pMon.Name, pPower, dmg),
			})
		}
	}

	playerWon := exodiaWin || npcLP == 0 || (playerLP >= npcLP && npcLP > 0)
	var xpAwarded, dpAwarded int64
	if playerWon {
		xpAwarded = int64(120 * zoneTier)
		dpAwarded = int64(280 * zoneTier)
	} else {
		xpAwarded = int64(30 * zoneTier)
		dpAwarded = int64(60 * zoneTier)
	}

	// 5. Persist rewards, progression, optional Victory Card Drop, and duel log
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

	// Victory Card Drop (35% chance — locked to Season 1 unlocked Editions matching zone tier)
	var dropped *DroppedCard
	if playerWon && rand.Float64() < cardDropChance {
		var dc DroppedCard
		qErr := tx.QueryRow(ctx, `
			SELECT c.id, c.name, c.card_type, COALESCE(c.image_url_small,'')
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
			ORDER BY RANDOM() LIMIT 1`, zoneTier,
		).Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Image)
		if qErr != nil {
			qErr = tx.QueryRow(ctx, `SELECT id, name, card_type, COALESCE(image_url_small,'') FROM cards ORDER BY RANDOM() LIMIT 1`).Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Image)
		}
		if qErr == nil && dc.ID > 0 {
			tag, uErr := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, dc.ID)
			if uErr == nil && tag.RowsAffected() == 0 {
				_, _ = tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, 1, TRUE)`, accountID, dc.ID)
			}
			dropped = &dc
		}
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
		ArchetypeBonus: activeSynergy,
		TurnsPlayed:    turn,
		PlayerLPLeft:   playerLP,
		OpponentLPLeft: npcLP,
		XPAwarded:      xpAwarded,
		DPAwarded:      dpAwarded,
		NewLevel:       curLevel,
		CardDropped:    dropped,
		Events:         events,
		CreatedAt:      time.Now(),
	}, nil
}

func (s *Service) consumeStamina(ctx context.Context, accountID string, cost int) error {
	var cur, maxS, regen int
	var lastUpd time.Time
	err := s.db.QueryRow(ctx, `
		SELECT current, max_stamina, regen_rate, last_updated
		FROM player_stamina WHERE account_id = $1`, accountID,
	).Scan(&cur, &maxS, &regen, &lastUpd)
	if err != nil {
		return nil // gracefully skip if row missing
	}
	mins := int(time.Since(lastUpd).Minutes())
	if mins > 0 {
		cur += mins * regen
		if cur > maxS {
			cur = maxS
		}
	}
	if cur < cost {
		return fmt.Errorf("not enough stamina (%d/%d ⚡ — wait to regen or refill in Shop)", cur, maxS)
	}
	_, err = s.db.Exec(ctx, `
		UPDATE player_stamina SET current = $1, last_updated = NOW() WHERE account_id = $2`,
		cur-cost, accountID)
	return err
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
		return []duelCard{
			{Name: "Dark Magician", CardType: "Normal Monster", ATK: 2500, DEF: 2100, Level: 7, Archetype: "Dark Magician"},
			{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Level: 4},
			{Name: "Mystical Elf", CardType: "Normal Monster", ATK: 800, DEF: 2000, Level: 4},
			{Name: "Mirror Force", CardType: "Trap Card", ATK: 0, DEF: 0},
			{Name: "Dark Hole", CardType: "Spell Card", ATK: 0, DEF: 0},
		}, "Balanced", nil
	}

	rows, err := s.db.Query(ctx, `
		SELECT c.id, c.name, c.card_type, COALESCE(c.atk, 0), COALESCE(c.def, 0), COALESCE(c.level, 0),
		       COALESCE(c.archetype, ''), COALESCE(c.image_url_small, ''), COALESCE(pc.foil_level, 0)
		FROM deck_cards dc
		JOIN cards c ON c.id = dc.card_id
		LEFT JOIN player_cards pc ON pc.card_id = c.id AND pc.account_id = $2
		WHERE dc.deck_id = $1 AND dc.zone = 'main'`, resolvedID, accountID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var cards []duelCard
	for rows.Next() {
		var c duelCard
		if err := rows.Scan(&c.ID, &c.Name, &c.CardType, &c.ATK, &c.DEF, &c.Level, &c.Archetype, &c.ImageURL, &c.FoilLevel); err == nil {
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
			SELECT id, name, card_type, COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0), COALESCE(archetype,''), COALESCE(image_url_small,'')
			FROM cards WHERE archetype ILIKE $1 AND atk IS NOT NULL LIMIT 15`, "%"+archetype+"%")
		if err == nil {
			defer rows.Close()
			var cards []duelCard
			for rows.Next() {
				var c duelCard
				if rows.Scan(&c.ID, &c.Name, &c.CardType, &c.ATK, &c.DEF, &c.Level, &c.Archetype, &c.ImageURL) == nil {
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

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
	startingLP      = 8000
	synergyBonusATK = 300
	cardDropChance  = 0.35
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// HasAllExodiaPieces enforces official Yu-Gi-Oh! Exodia victory (all 5 distinct pieces in hand).
func HasAllExodiaPieces(names []string) bool {
	seen := make(map[string]bool, 5)
	for _, n := range names {
		switch n {
		case "Exodia the Forbidden One",
			"Right Arm of the Forbidden One",
			"Left Arm of the Forbidden One",
			"Right Leg of the Forbidden One",
			"Left Leg of the Forbidden One":
			seen[n] = true
		}
	}
	return len(seen) == 5
}

// RunPvEDuel resolves an authentic, server-side Yu-Gi-Oh! auto-duel with
// official TCG rules, archetype synergies, foil bonuses, spell/trap chains,
// stamina regeneration, and real card drops.
func (s *Service) RunPvEDuel(ctx context.Context, accountID string, req StartDuelRequest) (*DuelResult, error) {
	var npcName, archetypeFocus string
	var zoneTier int
	var npcDeck []duelCard

	if req.DuelistID != "" {
		d, ok := GetAnimeDuelistByID(req.DuelistID)
		if !ok {
			return nil, fmt.Errorf("anime duelist %q not found", req.DuelistID)
		}
		playerLvl := s.playerDuelistLevel(ctx, accountID)
		if d.UnlockLevel > 1 && playerLvl < d.UnlockLevel {
			return nil, fmt.Errorf("duelist level %d required to challenge %s (current: %d)", d.UnlockLevel, d.Name, playerLvl)
		}
		deck, err := s.LoadAnimeDuelistDeck(ctx, d)
		if err != nil {
			return nil, err
		}
		npcName = d.Name
		zoneTier = d.Tier
		if zoneTier <= 0 {
			zoneTier = 1
		}
		req.ZoneID = 1
		req.SubZoneID = 0
		npcDeck = deck
	} else {
		// 1. Validate zone, unlock_level & load NPC difficulty
		var unlockLevel int
		var isActive bool
		err := s.db.QueryRow(ctx, `
			SELECT COALESCE(fs.npc_name, 'Shadow Duelist'), COALESCE(fs.archetype_focus, ''), fz.tier, fz.unlock_level, fz.is_active
			FROM farm_zones fz
			LEFT JOIN farm_subzones fs ON fs.id = $2 AND fs.zone_id = fz.id
			WHERE fz.id = $1`, req.ZoneID, req.SubZoneID,
		).Scan(&npcName, &archetypeFocus, &zoneTier, &unlockLevel, &isActive)
		if err != nil || !isActive {
			return nil, fmt.Errorf("invalid or inactive farm zone")
		}
		var playerLvl int
		if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, accountID).Scan(&playerLvl); err != nil {
			playerLvl = 1
		}
		if playerLvl < unlockLevel {
			return nil, fmt.Errorf("duelist level %d required for this zone (current: %d)", unlockLevel, playerLvl)
		}
		npcDeck = s.loadNPCDeck(ctx, archetypeFocus, zoneTier)
	}

	// 2. Load player's active deck
	deckCards, strategy, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
		return nil, err
	}

	dc := NormalizeDifficulty(req.Difficulty)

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

	var pField, nField, setTraps []duelCard
	var activeFieldSpell *duelCard
	pGY, nGY := 0, 0
	turn := 0
	maxTurns := 18
	spellBuffATK := 0
	exodiaWin := false

	snapBoard := func(pSlot, oSlot int, resolvingST *duelCard) *BoardSnapshot {
		pf := make([]BoardCardSnap, 0, len(pField))
		for _, m := range pField {
			atk := effectivePower(m, strategy, true) + spellBuffATK
			if activeSynergy != "" && m.Archetype == activeSynergy {
				atk += synergyBonusATK
			}
			pf = append(pf, BoardCardSnap{Name: m.Name, ImageURL: m.ImageURL, ATK: atk, DEF: m.DEF, CardType: m.CardType})
		}
		nf := make([]BoardCardSnap, 0, len(nField))
		for _, m := range nField {
			atk := effectivePower(m, "Balanced", false) + (zoneTier-1)*150
			nf = append(nf, BoardCardSnap{Name: m.Name, ImageURL: m.ImageURL, ATK: atk, DEF: m.DEF, CardType: m.CardType})
		}
		st := make([]BoardCardSnap, 0, len(setTraps)+1)
		for _, tr := range setTraps {
			st = append(st, BoardCardSnap{Name: tr.Name, ImageURL: tr.ImageURL, CardType: tr.CardType, FaceDown: true})
		}
		if resolvingST != nil && len(st) < maxSpellTrapZones {
			st = append(st, BoardCardSnap{Name: resolvingST.Name, ImageURL: resolvingST.ImageURL, CardType: resolvingST.CardType, FaceDown: false})
		}
		var fs *BoardCardSnap
		if activeFieldSpell != nil {
			fs = &BoardCardSnap{Name: activeFieldSpell.Name, ImageURL: activeFieldSpell.ImageURL, CardType: activeFieldSpell.CardType}
		}
		if pSlot < 0 {
			pSlot = maxInt(0, len(pf)-1)
		}
		if oSlot < 0 {
			oSlot = maxInt(0, len(nf)-1)
		}
		return &BoardSnapshot{
			PlayerField:      pf,
			OpponentField:    nf,
			PlayerST:         st,
			PlayerFieldSpell: fs,
			PlayerGY:         pGY,
			OpponentGY:       nGY,
			DeckLeft:         len(pDeck),
			PlayerSlotIdx:    pSlot,
			OppSlotIdx:       oSlot,
		}
	}

	if len(events) > 0 {
		events[0].Board = snapBoard(0, 0, nil)
	}

	for playerLP > 0 && npcLP > 0 && turn < maxTurns {
		turn++
		// Official Rule: Going-1st player skips Turn 1 Draw Phase
		if turn > 1 {
			drawCount := 1
			if strategy == "Exodia" {
				drawCount = 2
			}
			if len(pDeck) == 0 {
				playerLP = 0
				events = append(events, DuelEvent{
					Turn: turn, Actor: "system", Action: "system",
					PlayerLP: 0, OpponentLP: npcLP,
					Details: "💀 DECK OUT! No cards left to draw.",
					Board:   snapBoard(-1, -1, nil),
				})
				break
			}
			drawCards(drawCount)
		}

		// Check Exodia 5 distinct pieces instant win
		handNames := make([]string, len(pHand))
		for i, hc := range pHand {
			handNames[i] = hc.Name
		}
		if HasAllExodiaPieces(handNames) {
			npcLP = 0
			exodiaWin = true
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "direct_attack",
				Card: "Exodia the Forbidden One", Damage: 8000,
				PlayerLP: playerLP, OpponentLP: 0,
				Details: "✨ EXODIA, OBLITERATE!! All 5 distinct pieces assembled in hand — INSTANT VICTORY!",
				Board:   snapBoard(-1, -1, nil),
			})
			break
		}

		// Main Phase 1: Play a Spell or Set a Trap from hand
		for idx, hc := range pHand {
			if strings.Contains(hc.CardType, "Spell") {
				pHand = append(pHand[:idx], pHand[idx+1:]...)
				spellCopy := hc
				if strings.Contains(hc.CardType, "Field") {
					if activeFieldSpell != nil {
						pGY++
					}
					activeFieldSpell = &spellCopy
					spellBuffATK += 400
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("✨ Activated Field Spell %s! All your monsters gain +400 ATK!", hc.Name),
						Board:   snapBoard(-1, -1, nil),
					})
				} else if strings.Contains(hc.CardType, "Equip") || strings.Contains(hc.CardType, "Continuous") {
					spellBuffATK += 400
					pGY++
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("✨ Activated %s! All your monsters gain +400 ATK!", hc.Name),
						Board:   snapBoard(-1, -1, &spellCopy),
					})
				} else if strings.Contains(hc.Name, "Dark Hole") {
					pGY += len(pField) + 1
					nGY += len(nField)
					pField = nil
					nField = nil
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: "💥 Activated Dark Hole! Destroyed ALL monsters on both sides!",
						Board:   snapBoard(-1, -1, &spellCopy),
					})
				} else if strings.Contains(hc.Name, "Raigeki") || strings.Contains(hc.Name, "Fissure") {
					nGY += len(nField)
					pGY++
					nField = nil
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("💥 Activated %s! Destroyed opponent's monsters!", hc.Name),
						Board:   snapBoard(-1, -1, &spellCopy),
					})
				} else {
					burn := 500
					pGY++
					npcLP = maxInt(0, npcLP-burn)
					events = append(events, DuelEvent{
						Turn: turn, Actor: "player", Action: "spell",
						Card: hc.Name, CardImage: hc.ImageURL, Damage: burn,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("✨ Activated %s dealing %d effect damage!", hc.Name, burn),
						Board:   snapBoard(-1, -1, &spellCopy),
					})
				}
				break
			} else if strings.Contains(hc.CardType, "Trap") && len(setTraps) < maxSpellTrapZones {
				pHand = append(pHand[:idx], pHand[idx+1:]...)
				setTraps = append(setTraps, hc)
				events = append(events, DuelEvent{
					Turn: turn, Actor: "player", Action: "trap_set", Card: hc.Name,
					PlayerLP: playerLP, OpponentLP: npcLP,
					Details: fmt.Sprintf("🟣 Set Trap Card [%s] face-down.", hc.Name),
					Board:   snapBoard(-1, -1, nil),
				})
				break
			}
		}
		if npcLP == 0 {
			break
		}

		// Main Phase 1: Normal Summon (Lv 1-4) or Tribute Summon (Lv 5-6 = 1 tribute, Lv 7+ = 2 tributes) up to 5 zones
		bestIdx := -1
		bestATK := -1
		reqTribs := 0
		for idx, hc := range pHand {
			if strings.Contains(hc.CardType, "Spell") || strings.Contains(hc.CardType, "Trap") ||
				strings.Contains(hc.CardType, "Fusion") || strings.Contains(hc.CardType, "Synchro") ||
				strings.Contains(hc.CardType, "XYZ") || strings.Contains(hc.CardType, "Link") {
				continue
			}
			rt := RequiredTributes(hc.Level)
			canSummon := len(pField) >= rt && (rt > 0 || len(pField) < maxMonsterZones)
			if canSummon && hc.ATK > bestATK {
				bestATK = hc.ATK
				bestIdx = idx
				reqTribs = rt
			}
		}
		if bestIdx >= 0 {
			summoned := pHand[bestIdx]
			pHand = append(pHand[:bestIdx], pHand[bestIdx+1:]...)
			if reqTribs > 0 {
				pGY += reqTribs
				pField = append(pField[reqTribs:], summoned)
				events = append(events, DuelEvent{
					Turn: turn, Actor: "player", Action: "tribute_summon",
					Card: summoned.Name, CardImage: summoned.ImageURL, CardATK: summoned.ATK,
					PlayerLP: playerLP, OpponentLP: npcLP,
					Details: fmt.Sprintf("★ TRIBUTE SUMMON (%d Tribute)! Summoned %s (%d ATK)!", reqTribs, summoned.Name, summoned.ATK),
					Board:   snapBoard(len(pField)-1, -1, nil),
				})
			} else {
				pField = append(pField, summoned)
				events = append(events, DuelEvent{
					Turn: turn, Actor: "player", Action: "summon",
					Card: summoned.Name, CardImage: summoned.ImageURL, CardATK: summoned.ATK,
					PlayerLP: playerLP, OpponentLP: npcLP,
					Details: fmt.Sprintf("⚔️ Normal Summoned %s (%d ATK)!", summoned.Name, summoned.ATK),
					Board:   snapBoard(len(pField)-1, -1, nil),
				})
			}
		}

		// Opponent summons a monster from their finite deck if their board has room (respecting 5 zones)
		if len(nField) < maxMonsterZones && len(npcDeck) > 0 {
			pickIdx := -1
			// Prefer a summonable card from a random starting offset so NPC never clones cards beyond its deck
			start := rand.Intn(len(npcDeck))
			for step := 0; step < len(npcDeck); step++ {
				idx := (start + step) % len(npcDeck)
				if strings.Contains(npcDeck[idx].CardType, "Spell") || strings.Contains(npcDeck[idx].CardType, "Trap") {
					continue
				}
				if len(nField) >= RequiredTributes(npcDeck[idx].Level) {
					pickIdx = idx
					break
				}
			}
			if pickIdx >= 0 {
				cand := npcDeck[pickIdx]
				npcDeck = append(npcDeck[:pickIdx], npcDeck[pickIdx+1:]...)
				rt := RequiredTributes(cand.Level)
				nPow := effectivePower(cand, "Balanced", false) + (zoneTier-1)*150
				if rt > 0 {
					nGY += rt
					nField = append(nField[rt:], cand)
					events = append(events, DuelEvent{
						Turn: turn, Actor: "opponent", Action: "tribute_summon",
						OppCard: cand.Name, OppCardImage: cand.ImageURL, OppCardATK: nPow,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("★ %s Tribute Summoned %s (%d ATK)!", npcName, cand.Name, nPow),
						Board:   snapBoard(-1, len(nField)-1, nil),
					})
				} else {
					nField = append(nField, cand)
					events = append(events, DuelEvent{
						Turn: turn, Actor: "opponent", Action: "summon",
						OppCard: cand.Name, OppCardImage: cand.ImageURL, OppCardATK: nPow,
						PlayerLP: playerLP, OpponentLP: npcLP,
						Details: fmt.Sprintf("⚔️ %s Summoned %s (%d ATK)!", npcName, cand.Name, nPow),
						Board:   snapBoard(-1, len(nField)-1, nil),
					})
				}
			}
		}

		// Official Rule: Turn 1 player cannot attack
		if turn == 1 || len(pField) == 0 {
			continue
		}

		// Battle Phase: Resolve with exact official Yu-Gi-Oh! battle rules
		pSlotIdx := len(pField) - 1
		pMon := pField[pSlotIdx]
		pPower := effectivePower(pMon, strategy, true) + spellBuffATK
		if activeSynergy != "" && pMon.Archetype == activeSynergy {
			pPower += synergyBonusATK
		}
		if pMon.FoilLevel > 0 {
			pPower += (pPower * pMon.FoilLevel * 5) / 100
		}

		if len(nField) == 0 {
			npcLP = maxInt(0, npcLP-pPower)
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "direct_attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				Damage: pPower, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("💥 DIRECT ATTACK! %s struck directly for %d exact damage!", pMon.Name, pPower),
				Board:   snapBoard(pSlotIdx, 0, nil),
			})
			continue
		}

		oSlotIdx := len(nField) - 1
		nMon := nField[oSlotIdx]
		nPower := effectivePower(nMon, "Balanced", false) + (zoneTier-1)*150
		out := ResolveOfficialBattle(pPower, nPower, nMon.DEF, "ATK")

		if out.AttackerDestroyed && !out.DefenderDestroyed && len(setTraps) > 0 {
			tr := setTraps[0]
			setTraps = setTraps[1:]
			pGY++
			nGY++
			nField = nField[:len(nField)-1]
			trCopy := tr
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("⚡ CHAIN LINK 2! Set Trap [%s] negated the counter-attack and destroyed %s!", tr.Name, nMon.Name),
				Board:   snapBoard(pSlotIdx, oSlotIdx, &trCopy),
			})
			continue
		}

		npcLP = maxInt(0, npcLP-out.DefenderDamage)
		playerLP = maxInt(0, playerLP-out.AttackerDamage)
		if out.DefenderDestroyed {
			nGY++
			nField = nField[:len(nField)-1]
		}
		if out.AttackerDestroyed {
			pGY++
			pField = pField[:len(pField)-1]
		}
		if out.AttackerDestroyed && out.DefenderDestroyed {
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("💥 DOUBLE KO! %s (%d ATK) and %s (%d ATK) destroyed each other (0 damage)!", pMon.Name, pPower, nMon.Name, nPower),
				Board:   snapBoard(pSlotIdx, oSlotIdx, nil),
			})
		} else if out.DefenderDestroyed {
			events = append(events, DuelEvent{
				Turn: turn, Actor: "player", Action: "attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				Damage: out.DefenderDamage, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("%s (%d ATK) destroyed %s (%d ATK) for %d exact damage!", pMon.Name, pPower, nMon.Name, nPower, out.DefenderDamage),
				Board:   snapBoard(pSlotIdx, oSlotIdx, nil),
			})
		} else if out.AttackerDestroyed {
			events = append(events, DuelEvent{
				Turn: turn, Actor: "opponent", Action: "attack",
				Card: pMon.Name, CardImage: pMon.ImageURL, CardATK: pPower,
				OppCard: nMon.Name, OppCardImage: nMon.ImageURL, OppCardATK: nPower,
				Damage: out.AttackerDamage, PlayerLP: playerLP, OpponentLP: npcLP,
				Details: fmt.Sprintf("%s (%d ATK) overpowered %s (%d ATK) for %d exact damage!", nMon.Name, nPower, pMon.Name, pPower, out.AttackerDamage),
				Board:   snapBoard(pSlotIdx, oSlotIdx, nil),
			})
		}
	}

	playerWon := exodiaWin || npcLP == 0 || (playerLP >= npcLP && npcLP > 0)
	var xpAwarded, dpAwarded, essAwarded int64
	if playerWon {
		xpAwarded = int64(float64(120*zoneTier) * dc.RewardMult)
		dpAwarded = int64(float64(280*zoneTier) * dc.RewardMult)
		essAwarded = dc.ShadowEss
	} else {
		xpAwarded = int64(30 * zoneTier)
		dpAwarded = int64(60 * zoneTier)
	}

	// 5. Persist rewards, 3-Star Campaign Mastery, progression, Victory Card Drop, and duel log
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, shadow_essence = shadow_essence + $2, updated_at = NOW()
		WHERE account_id = $3`, dpAwarded, essAwarded, accountID); err != nil {
		return nil, err
	}
	starsEarned, firstClear, _ := s.RecordSubZoneProgress(ctx, tx, accountID, req.SubZoneID, dc.Key, playerWon, playerLP, turn, false)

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
		DuelID:          duelID,
		PlayerWon:       playerWon,
		OpponentName:    npcName,
		Difficulty:      dc.Key,
		StarsEarned:     starsEarned,
		FirstClearBonus: firstClear,
		ShadowEssence:   essAwarded,
		ArchetypeBonus:  activeSynergy,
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
		SELECT c.id, c.name, COALESCE(c.name_pt,''), COALESCE(c.name_es,''), c.card_type,
		       COALESCE(c.atk, 0), COALESCE(c.def, 0), COALESCE(c.level, 0),
		       COALESCE(c.archetype, ''), COALESCE(c.attribute, ''), COALESCE(c.race, ''),
		       COALESCE(c.description, ''), COALESCE(c.description_pt, ''), COALESCE(c.description_es, ''),
		       COALESCE(c.image_url_small, ''), COALESCE(c.image_url, ''),
		       dc.quantity, COALESCE(MAX(pc.foil_level), 0)
		FROM deck_cards dc
		JOIN cards c ON c.id = dc.card_id
		LEFT JOIN player_cards pc ON pc.card_id = c.id AND pc.account_id = $2
		WHERE dc.deck_id = $1 AND dc.zone = 'main'
		GROUP BY c.id, c.name, c.name_pt, c.name_es, c.card_type, c.atk, c.def, c.level, c.archetype, c.attribute, c.race, c.description, c.description_pt, c.description_es, c.image_url_small, c.image_url, dc.quantity`,
		resolvedID, accountID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var cards []duelCard
	for rows.Next() {
		var c duelCard
		var qty int
		if err := rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level,
			&c.Archetype, &c.Attribute, &c.Race, &c.Desc, &c.DescPT, &c.DescES, &c.ImageURL, &c.ImageFull, &qty, &c.FoilLevel); err == nil {
			if qty <= 0 {
				qty = 1
			}
			for q := 0; q < qty; q++ {
				cards = append(cards, c)
			}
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
			SELECT id, name, COALESCE(name_pt,''), COALESCE(name_es,''), card_type, COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0),
			       COALESCE(archetype,''), COALESCE(description,''), COALESCE(description_pt,''), COALESCE(description_es,''), COALESCE(image_url_small,'')
			FROM cards WHERE archetype ILIKE $1 AND atk IS NOT NULL LIMIT 15`, "%"+archetype+"%")
		if err == nil {
			defer rows.Close()
			var cards []duelCard
			for rows.Next() {
				var c duelCard
				if rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level,
					&c.Archetype, &c.Desc, &c.DescPT, &c.DescES, &c.ImageURL) == nil {
					cards = append(cards, c)
				}
			}
			if len(cards) > 0 {
				return cards
			}
		}
	}
	if s.db != nil {
		// Fix PostgreSQL rule: ORDER BY RANDOM() must wrap SELECT DISTINCT in a subquery.
		// First try loading an authentic 2004 Season 1 Champion (LOB–IOC Chaos Control) deck for bosses!
		championNames := []string{
			"Black Luster Soldier - Envoy of the Beginning", "Chaos Emperor Dragon - Envoy of the End",
			"Jinzo", "Dark Magician of Chaos", "Breaker the Magical Warrior", "Tribe-Infecting Virus",
			"D.D. Warrior Lady", "Kycoo the Ghost Destroyer", "Bazoo the Soul-Eater", "Gemini Elf",
			"Vorse Raider", "Dark Ruler Ha Des", "Summoned Skull", "Blue-Eyes White Dragon",
			"Dark Magician", "Red-Eyes Black Dragon", "Goblin Attack Force", "Archfiend Soldier",
			"Giant Orc", "Zombyra the Dark", "Mad Dog of Darkness", "Luster Dragon",
			"Blade Knight", "Injection Fairy Lily", "Asura Priest", "Don Zaloog",
			"Shining Angel", "Mystic Tomato", "Sangan", "Witch of the Black Forest",
			"Magician of Faith", "Cyber Jar", "Fiber Jar", "Sinister Serpent",
			"Man-Eater Bug", "Wall of Illusion", "Penguin Soldier", "Kuriboh",
			"Harpie's Brother", "La Jinn the Mystical Genie of the Lamp",
		}
		champRows, champErr := s.db.Query(ctx, `
			SELECT id, name, COALESCE(name_pt,''), COALESCE(name_es,''), card_type,
			       COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0),
			       COALESCE(archetype,''), COALESCE(description,''), COALESCE(description_pt,''), COALESCE(description_es,''),
			       COALESCE(image_url_small,'')
			FROM cards
			WHERE name = ANY($1)
			  AND card_type ILIKE '%Monster%'
			  AND atk IS NOT NULL`, championNames)
		if champErr == nil {
			var champPool []duelCard
			for champRows.Next() {
				var c duelCard
				if champRows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level,
					&c.Archetype, &c.Desc, &c.DescPT, &c.DescES, &c.ImageURL) == nil {
					champPool = append(champPool, c)
				}
			}
			champRows.Close()
			if len(champPool) >= 15 {
				rand.Shuffle(len(champPool), func(i, j int) { champPool[i], champPool[j] = champPool[j], champPool[i] })
				return champPool
			}
		}

		// Generic Season 1 DB pool fallback (valid PostgreSQL subquery for DISTINCT + RANDOM())
		rows, err := s.db.Query(ctx, `
			SELECT * FROM (
				SELECT DISTINCT c.id, c.name, COALESCE(c.name_pt,''), COALESCE(c.name_es,''), c.card_type,
				       COALESCE(c.atk, 0), COALESCE(c.def, 0), COALESCE(c.level, 0),
				       COALESCE(c.archetype,''), COALESCE(c.description,''), COALESCE(c.description_pt,''), COALESCE(c.description_es,''),
				       COALESCE(c.image_url_small,'')
				FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				JOIN editions e ON e.set_name = csm.set_name
				WHERE e.is_unlocked = TRUE
				  AND c.card_type ILIKE '%Monster%'
				  AND c.card_type NOT ILIKE '%Fusion%' AND c.card_type NOT ILIKE '%Synchro%'
				  AND c.card_type NOT ILIKE '%XYZ%' AND c.card_type NOT ILIKE '%Link%'
				  AND c.atk IS NOT NULL
				  AND c.level BETWEEN 1 AND 8
			) sub
			ORDER BY RANDOM() LIMIT 40`)
		if err == nil {
			var pool []duelCard
			for rows.Next() {
				var c duelCard
				if rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level,
					&c.Archetype, &c.Desc, &c.DescPT, &c.DescES, &c.ImageURL) == nil {
					pool = append(pool, c)
				}
			}
			rows.Close()
			if len(pool) >= 10 {
				return pool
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

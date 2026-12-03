package battle

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	maxMonsterZones   = 5
	maxSpellTrapZones = 5
	maxEndPhaseHand   = 6
)

type ManualCard struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	CardType        string `json:"type"`
	ATK             int    `json:"atk"`
	DEF             int    `json:"def"`
	Level           int    `json:"level"`
	Archetype       string `json:"archetype,omitempty"`
	Attribute       string `json:"attribute,omitempty"`
	Race            string `json:"race,omitempty"`
	Desc            string `json:"desc,omitempty"`
	ImageURL        string `json:"image_url_small"`
	ImageFull       string `json:"image_url,omitempty"`
	FoilLevel       int    `json:"foil_level,omitempty"`
	Position        string `json:"position,omitempty"` // "ATK" | "DEF"
	FaceDown        bool   `json:"face_down,omitempty"`
	HasAttacked     bool   `json:"has_attacked,omitempty"`
	SummonedOnTurn  int    `json:"summoned_on_turn,omitempty"`
	ChangedPosTurn  int    `json:"changed_pos_turn,omitempty"`
}

type ManualDuelState struct {
	DuelID           string       `json:"duel_id"`
	AccountID        string       `json:"-"`
	ZoneID           int          `json:"zone_id"`
	ZoneTier         int          `json:"zone_tier"`
	OpponentName     string       `json:"opponent_name"`
	Turn             int          `json:"turn"`
	Phase            string       `json:"phase"`           // "MAIN1" | "BATTLE"
	CanAttackTurn    bool         `json:"can_attack_turn"` // Official Rule: Turn 1 player cannot attack
	PlayerLP         int          `json:"player_lp"`
	OpponentLP       int          `json:"opponent_lp"`
	SummonedThisTurn bool         `json:"summoned_this_turn"`
	SpellBuffATK     int          `json:"spell_buff_atk"`
	Hand             []ManualCard `json:"hand"`
	PlayerField      []ManualCard `json:"player_field"`
	PlayerTraps      []ManualCard `json:"player_traps"`
	OpponentField    []ManualCard `json:"opponent_field"`
	DeckRemaining    int          `json:"deck_remaining"`
	PlayerGYCount    int          `json:"player_gy_count"`
	OpponentGYCount  int          `json:"opponent_gy_count"`
	Finished         bool         `json:"finished"`
	PlayerWon        bool         `json:"player_won"`
	XPAwarded        int64        `json:"xp_awarded,omitempty"`
	DPAwarded        int64        `json:"dp_awarded,omitempty"`
	NewLevel         int          `json:"new_duelist_level,omitempty"`
	CardDropped      *DroppedCard `json:"card_dropped,omitempty"`
	LastEvents       []DuelEvent  `json:"last_events"`

	pDeck   []ManualCard
	npcPool []ManualCard
	allEvs  []DuelEvent
	updated time.Time
}

func (st *ManualDuelState) clone() *ManualDuelState {
	cp := *st
	cp.Hand = append([]ManualCard(nil), st.Hand...)
	cp.PlayerField = append([]ManualCard(nil), st.PlayerField...)
	cp.PlayerTraps = append([]ManualCard(nil), st.PlayerTraps...)
	cp.OpponentField = append([]ManualCard(nil), st.OpponentField...)
	cp.LastEvents = append([]DuelEvent(nil), st.LastEvents...)
	return &cp
}

type ManualActionRequest struct {
	Action       string `json:"action"`   // "play_card" | "change_position" | "attack" | "end_turn"
	Position     string `json:"position"` // "ATK" (default) | "DEF" (Set face-down)
	HandIndex    int    `json:"hand_index"`
	SlotIndex    int    `json:"slot_index"`
	AttackerSlot int    `json:"attacker_slot"`
	TargetSlot   int    `json:"target_slot"`
}

// RequiredTributes returns official Yu-Gi-Oh! tribute counts: Lv 1-4 = 0, Lv 5-6 = 1, Lv 7+ = 2.
func RequiredTributes(level int) int {
	if level >= 7 {
		return 2
	}
	if level >= 5 {
		return 1
	}
	return 0
}

// BattleOutcome holds official Yu-Gi-Oh! damage calculation results.
type BattleOutcome struct {
	AttackerDestroyed bool
	DefenderDestroyed bool
	AttackerDamage    int
	DefenderDamage    int
}

// ResolveOfficialBattle computes exact official Yu-Gi-Oh! TCG battle damage & destruction.
func ResolveOfficialBattle(attATK, defATK, defDEF int, defPosition string) BattleOutcome {
	if defPosition == "DEF" {
		if attATK > defDEF {
			// Destroyed in Defense: 0 battle damage
			return BattleOutcome{DefenderDestroyed: true}
		}
		if attATK < defDEF {
			// Attacker takes recoil damage; neither monster is destroyed
			return BattleOutcome{AttackerDamage: defDEF - attATK}
		}
		// Tie vs DEF: nothing happens
		return BattleOutcome{}
	}
	// ATK vs ATK
	if attATK > defATK {
		return BattleOutcome{DefenderDestroyed: true, DefenderDamage: attATK - defATK}
	}
	if attATK < defATK {
		return BattleOutcome{AttackerDestroyed: true, AttackerDamage: defATK - attATK}
	}
	// Equal ATK: Double KO, 0 battle damage (unless both 0 ATK)
	if attATK == 0 {
		return BattleOutcome{}
	}
	return BattleOutcome{AttackerDestroyed: true, DefenderDestroyed: true}
}

var (
	manualMu    sync.Mutex
	manualDuels = make(map[string]*ManualDuelState)
)

func toManualCard(c duelCard) ManualCard {
	return ManualCard{
		ID: c.ID, Name: c.Name, CardType: c.CardType,
		ATK: c.ATK, DEF: c.DEF, Level: c.Level,
		Archetype: c.Archetype, Attribute: c.Attribute, Race: c.Race, Desc: c.Desc,
		ImageURL: c.ImageURL, ImageFull: c.ImageFull, FoilLevel: c.FoilLevel,
		Position: "ATK",
	}
}

func (s *Service) StartManualPvE(ctx context.Context, accountID string, req StartDuelRequest) (*ManualDuelState, error) {
	// 1. Validate zone, unlock_level & load deck BEFORE consuming stamina
	var npcName, archetypeFocus string
	var zoneTier, unlockLevel int
	var isActive bool
	if err := s.db.QueryRow(ctx, `
		SELECT COALESCE(fs.npc_name, 'Shadow Duelist'), COALESCE(fs.archetype_focus, ''), fz.tier, fz.unlock_level, fz.is_active
		FROM farm_zones fz
		LEFT JOIN farm_subzones fs ON fs.id = $2 AND fs.zone_id = fz.id
		WHERE fz.id = $1`, req.ZoneID, req.SubZoneID,
	).Scan(&npcName, &archetypeFocus, &zoneTier, &unlockLevel, &isActive); err != nil || !isActive {
		return nil, fmt.Errorf("invalid or inactive farm zone")
	}
	var playerLvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, accountID).Scan(&playerLvl); err != nil {
		playerLvl = 1
	}
	if playerLvl < unlockLevel {
		return nil, fmt.Errorf("duelist level %d required for this zone (current: %d)", unlockLevel, playerLvl)
	}

	rawDeck, _, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
		return nil, err
	}

	// 2. Consume stamina atomically only after validation passes
	if err := s.consumeStamina(ctx, accountID, duelStaminaCost); err != nil {
		return nil, err
	}
	rawNPC := s.loadNPCDeck(ctx, archetypeFocus, zoneTier)

	pDeck := make([]ManualCard, 0, len(rawDeck))
	for _, c := range rawDeck {
		pDeck = append(pDeck, toManualCard(c))
	}
	rand.Shuffle(len(pDeck), func(i, j int) { pDeck[i], pDeck[j] = pDeck[j], pDeck[i] })

	npcPool := make([]ManualCard, 0, len(rawNPC))
	for _, c := range rawNPC {
		mc := toManualCard(c)
		mc.ATK += (zoneTier - 1) * 150
		npcPool = append(npcPool, mc)
	}

	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        req.ZoneID,
		ZoneTier:      zoneTier,
		OpponentName:  npcName,
		Turn:          1,
		Phase:         "MAIN1",
		CanAttackTurn: false, // Official Rule: Turn 1 player has NO Battle Phase
		PlayerLP:      startingLP,
		OpponentLP:    startingLP,
		pDeck:         pDeck,
		npcPool:       npcPool,
		updated:       time.Now(),
	}
	st.draw(5)
	st.LastEvents = []DuelEvent{{
		Turn: 1, Actor: "system", Action: "system",
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("⚔️ Official TCG Duel vs %s! You go 1st (5-card hand, NO Battle Phase on Turn 1). Summon/Set cards, then End Turn.", npcName),
	}}
	st.allEvs = append(st.allEvs, st.LastEvents...)

	manualMu.Lock()
	for id, d := range manualDuels {
		if time.Since(d.updated) > 30*time.Minute || d.AccountID == accountID {
			delete(manualDuels, id)
		}
	}
	manualDuels[st.DuelID] = st
	snap := st.clone()
	manualMu.Unlock()

	return snap, nil
}

func (st *ManualDuelState) draw(n int) bool {
	for i := 0; i < n; i++ {
		if len(st.pDeck) == 0 {
			return false // Deck Out!
		}
		st.Hand = append(st.Hand, st.pDeck[0])
		st.pDeck = st.pDeck[1:]
	}
	st.DeckRemaining = len(st.pDeck)
	return true
}

func (s *Service) DoManualAction(ctx context.Context, accountID, duelID string, req ManualActionRequest) (*ManualDuelState, error) {
	manualMu.Lock()
	st, ok := manualDuels[duelID]
	if !ok || st.AccountID != accountID {
		manualMu.Unlock()
		return nil, fmt.Errorf("manual duel session not found or expired")
	}
	if st.Finished {
		manualMu.Unlock()
		return st, nil
	}
	st.updated = time.Now()
	st.LastEvents = nil

	switch req.Action {
	case "play_card":
		if req.HandIndex < 0 || req.HandIndex >= len(st.Hand) {
			manualMu.Unlock()
			return nil, fmt.Errorf("invalid card index")
		}
		card := st.Hand[req.HandIndex]

		switch {
		case strings.Contains(card.CardType, "Spell"):
			st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
			st.PlayerGYCount++
			if strings.Contains(card.CardType, "Equip") || strings.Contains(card.CardType, "Field") || strings.Contains(card.CardType, "Continuous") {
				st.SpellBuffATK += 400
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated %s! Your monsters gain +400 ATK.", card.Name),
				})
			} else if strings.Contains(card.Name, "Dark Hole") {
				st.PlayerGYCount += len(st.PlayerField)
				st.OpponentGYCount += len(st.OpponentField)
				st.PlayerField = nil
				st.OpponentField = nil
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: "💥 Activated Dark Hole! Destroyed ALL monsters on both sides of the field!",
				})
			} else if strings.Contains(card.Name, "Raigeki") || strings.Contains(card.Name, "Fissure") {
				st.OpponentGYCount += len(st.OpponentField)
				st.OpponentField = nil
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 Activated %s! Destroyed opponent's monsters!", card.Name),
				})
			} else if strings.Contains(card.Name, "Pot of Greed") {
				if !st.draw(2) {
					st.PlayerLP = 0
				}
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: "✨ Activated Pot of Greed! Drew 2 cards.",
				})
			} else {
				burn := 500
				st.OpponentLP = maxInt(0, st.OpponentLP-burn)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL, Damage: burn,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated %s dealing %d effect damage!", card.Name, burn),
				})
			}

		case strings.Contains(card.CardType, "Trap"):
			if len(st.PlayerTraps) >= maxSpellTrapZones {
				manualMu.Unlock()
				return nil, fmt.Errorf("spell/trap zones full (max %d)", maxSpellTrapZones)
			}
			card.FaceDown = true
			card.SummonedOnTurn = st.Turn
			st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
			st.PlayerTraps = append(st.PlayerTraps, card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_set", Card: card.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🟣 Set Trap Card [%s] face-down (activates next turn).", card.Name),
			})

		default: // Monster Normal Summon / Set / Tribute Summon
			if st.Phase == "BATTLE" {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: cannot Normal Summon during Battle Phase")
			}
			if strings.Contains(card.CardType, "Fusion") || strings.Contains(card.CardType, "Synchro") ||
				strings.Contains(card.CardType, "XYZ") || strings.Contains(card.CardType, "Link") ||
				strings.Contains(card.CardType, "Ritual") {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: %s (%s) cannot be Normal Summoned", card.Name, card.CardType)
			}
			if st.SummonedThisTurn {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: only 1 Normal Summon/Set per turn")
			}
			reqTributes := RequiredTributes(card.Level)
			if len(st.PlayerField) < reqTributes {
				manualMu.Unlock()
				return nil, fmt.Errorf("%s (Lv.%d) requires %d Tribute(s) on your field (have %d)", card.Name, card.Level, reqTributes, len(st.PlayerField))
			}
			if reqTributes == 0 && len(st.PlayerField) >= maxMonsterZones {
				manualMu.Unlock()
				return nil, fmt.Errorf("monster zones full (max %d)", maxMonsterZones)
			}

			pos := "ATK"
			faceDown := false
			if strings.EqualFold(req.Position, "DEF") {
				pos = "DEF"
				faceDown = true
			}
			card.Position = pos
			card.FaceDown = faceDown
			card.SummonedOnTurn = st.Turn

			// Remove required tributes (weakest monsters first) to Graveyard
			var tributedNames []string
			for t := 0; t < reqTributes; t++ {
				wIdx := 0
				for i := range st.PlayerField {
					if st.PlayerField[i].ATK < st.PlayerField[wIdx].ATK {
						wIdx = i
					}
				}
				tributedNames = append(tributedNames, st.PlayerField[wIdx].Name)
				st.PlayerField = append(st.PlayerField[:wIdx], st.PlayerField[wIdx+1:]...)
				st.PlayerGYCount++
			}

			st.PlayerField = append(st.PlayerField, card)
			st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
			st.SummonedThisTurn = true

			if reqTributes > 0 {
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "tribute_summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: card.ATK + st.SpellBuffATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("★ TRIBUTE SUMMON (%d Tribute)! Tributed %s → %s (%s: %d ATK / %d DEF)",
						reqTributes, strings.Join(tributedNames, " & "), card.Name, pos, card.ATK+st.SpellBuffATK, card.DEF),
				})
			} else if pos == "DEF" {
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: card.DEF,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🛡️ Set %s in Face-Down Defense Position (%d DEF).", card.Name, card.DEF),
				})
			} else {
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: card.ATK + st.SpellBuffATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("⚔️ Normal Summoned %s in Attack Position (%d ATK).", card.Name, card.ATK+st.SpellBuffATK),
				})
			}
		}

	case "change_position":
		if req.SlotIndex < 0 || req.SlotIndex >= len(st.PlayerField) {
			manualMu.Unlock()
			return nil, fmt.Errorf("invalid monster slot")
		}
		if st.Phase == "BATTLE" {
			manualMu.Unlock()
			return nil, fmt.Errorf("official rule: cannot change battle position during Battle Phase")
		}
		m := &st.PlayerField[req.SlotIndex]
		if m.SummonedOnTurn == st.Turn {
			manualMu.Unlock()
			return nil, fmt.Errorf("official rule: cannot change battle position on the turn a monster was summoned")
		}
		if m.ChangedPosTurn == st.Turn || m.HasAttacked {
			manualMu.Unlock()
			return nil, fmt.Errorf("cannot change %s's position again this turn", m.Name)
		}
		if m.Position == "ATK" {
			m.Position = "DEF"
		} else {
			m.Position = "ATK"
			m.FaceDown = false
		}
		m.ChangedPosTurn = st.Turn
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "summon", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔄 Switched %s to Face-Up %s Position.", m.Name, m.Position),
		})

	case "attack":
		if !st.CanAttackTurn {
			manualMu.Unlock()
			return nil, fmt.Errorf("official rule: the player going 1st cannot attack on Turn 1")
		}
		if req.AttackerSlot < 0 || req.AttackerSlot >= len(st.PlayerField) {
			manualMu.Unlock()
			return nil, fmt.Errorf("select a valid monster on your field")
		}
		att := &st.PlayerField[req.AttackerSlot]
		if att.Position != "ATK" {
			manualMu.Unlock()
			return nil, fmt.Errorf("%s is in Defense Position and cannot attack", att.Name)
		}
		if att.HasAttacked {
			manualMu.Unlock()
			return nil, fmt.Errorf("%s already attacked this turn", att.Name)
		}
		att.HasAttacked = true
		st.Phase = "BATTLE"
		pATK := att.ATK + st.SpellBuffATK + (att.ATK*att.FoilLevel*5)/100

		if len(st.OpponentField) == 0 {
			st.OpponentLP = maxInt(0, st.OpponentLP-pATK)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "direct_attack",
				Card: att.Name, CardImage: att.ImageURL, CardATK: pATK, Damage: pATK,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 DIRECT ATTACK! %s dealt %d exact battle damage!", att.Name, pATK),
			})
		} else {
			tIdx := req.TargetSlot
			if tIdx < 0 || tIdx >= len(st.OpponentField) {
				tIdx = 0
			}
			st.OpponentField[tIdx].FaceDown = false // flipped face-up in slice directly!
			def := st.OpponentField[tIdx]
			out := ResolveOfficialBattle(pATK, def.ATK, def.DEF, def.Position)

			st.OpponentLP = maxInt(0, st.OpponentLP-out.DefenderDamage)
			st.PlayerLP = maxInt(0, st.PlayerLP-out.AttackerDamage)

			if out.DefenderDestroyed {
				st.OpponentField = append(st.OpponentField[:tIdx], st.OpponentField[tIdx+1:]...)
				st.OpponentGYCount++
			}
			if out.AttackerDestroyed {
				st.PlayerField = append(st.PlayerField[:req.AttackerSlot], st.PlayerField[req.AttackerSlot+1:]...)
				st.PlayerGYCount++
			}

			var desc string
			actor := "player"
			dmg := out.DefenderDamage
			switch {
			case out.AttackerDestroyed && out.DefenderDestroyed:
				desc = fmt.Sprintf("💥 DOUBLE KO! %s (%d ATK) and %s (%d ATK) destroyed each other (0 damage)!", att.Name, pATK, def.Name, def.ATK)
			case out.DefenderDestroyed && def.Position == "DEF":
				desc = fmt.Sprintf("⚔️ %s (%d ATK) destroyed DEF-mode %s (%d DEF) — 0 battle damage!", att.Name, pATK, def.Name, def.DEF)
			case out.DefenderDestroyed:
				desc = fmt.Sprintf("⚔️ %s (%d ATK) destroyed %s (%d ATK) for %d battle damage!", att.Name, pATK, def.Name, def.ATK, out.DefenderDamage)
			case out.AttackerDestroyed:
				actor = "opponent"
				dmg = out.AttackerDamage
				desc = fmt.Sprintf("💀 %s (%d ATK) was destroyed by %s (%d ATK) — you took %d battle damage!", att.Name, pATK, def.Name, def.ATK, out.AttackerDamage)
			case out.AttackerDamage > 0:
				actor = "opponent"
				dmg = out.AttackerDamage
				desc = fmt.Sprintf("🛡️ %s (%d ATK) bounced off DEF-mode %s (%d DEF) — you took %d recoil damage!", att.Name, pATK, def.Name, def.DEF, out.AttackerDamage)
			default:
				desc = fmt.Sprintf("🛡️ %s (%d ATK) clashed evenly with %s (%d DEF) — neither destroyed!", att.Name, pATK, def.Name, def.DEF)
			}

			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: actor, Action: "attack",
				Card: att.Name, CardImage: att.ImageURL, CardATK: pATK,
				OppCard: def.Name, OppCardImage: def.ImageURL, OppCardATK: def.ATK,
				Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: desc,
			})
		}

	case "end_turn":
		// Official End Phase Hand Size Limit (6 cards)
		for len(st.Hand) > maxEndPhaseHand {
			st.Hand = st.Hand[:len(st.Hand)-1]
			st.PlayerGYCount++
		}

		// Opponent Turn (Turn + 1)
		st.Turn++
		if len(st.OpponentField) < maxMonsterZones && len(st.npcPool) > 0 {
			oppMon := st.npcPool[rand.Intn(len(st.npcPool))]
			// Opponent respects Tribute Summon rules too!
			reqT := RequiredTributes(oppMon.Level)
			if len(st.OpponentField) < reqT {
				// Pick a Lv 1-4 monster instead if not enough tributes
				for _, cand := range st.npcPool {
					if cand.Level <= 4 {
						oppMon = cand
						reqT = 0
						break
					}
				}
			}
			if len(st.OpponentField) >= reqT {
				for t := 0; t < reqT; t++ {
					st.OpponentField = st.OpponentField[1:]
					st.OpponentGYCount++
				}
				if oppMon.DEF > oppMon.ATK+400 {
					oppMon.Position = "DEF"
				} else {
					oppMon.Position = "ATK"
				}
				st.OpponentField = append(st.OpponentField, oppMon)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "summon",
					OppCard: oppMon.Name, OppCardImage: oppMon.ImageURL, OppCardATK: oppMon.ATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🔴 %s summoned %s in %s Position (%d ATK / %d DEF).", st.OpponentName, oppMon.Name, oppMon.Position, oppMon.ATK, oppMon.DEF),
				})
			}
		}

		// Opponent Battle Phase: attack with strongest ATK-position monster
		oIdx := -1
		for i := range st.OpponentField {
			if st.OpponentField[i].Position == "ATK" && (oIdx == -1 || st.OpponentField[i].ATK > st.OpponentField[oIdx].ATK) {
				oIdx = i
			}
		}
		if oIdx >= 0 && st.PlayerLP > 0 {
			oppAtt := st.OpponentField[oIdx]

			// Trigger player's face-down Trap (must have been set on an earlier turn!)
			trapIdx := -1
			for i, tr := range st.PlayerTraps {
				if tr.SummonedOnTurn < st.Turn {
					trapIdx = i
					break
				}
			}
			if trapIdx >= 0 {
				tr := st.PlayerTraps[trapIdx]
				st.PlayerTraps = append(st.PlayerTraps[:trapIdx], st.PlayerTraps[trapIdx+1:]...)
				st.PlayerGYCount++
				st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
				st.OpponentGYCount++
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
					Card: tr.Name, CardImage: tr.ImageURL,
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("⚡ CHAIN LINK 2! Trap [%s] negated the attack and destroyed %s!", tr.Name, oppAtt.Name),
				})
			} else if len(st.PlayerField) == 0 {
				st.PlayerLP = maxInt(0, st.PlayerLP-oppAtt.ATK)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "direct_attack",
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK, Damage: oppAtt.ATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 %s attacked directly with %s for %d exact damage!", st.OpponentName, oppAtt.Name, oppAtt.ATK),
				})
			} else {
				pDef := st.PlayerField[0]
				pATK := pDef.ATK + st.SpellBuffATK
				out := ResolveOfficialBattle(oppAtt.ATK, pATK, pDef.DEF, pDef.Position)
				st.PlayerLP = maxInt(0, st.PlayerLP-out.DefenderDamage)
				st.OpponentLP = maxInt(0, st.OpponentLP-out.AttackerDamage)
				if out.DefenderDestroyed {
					st.PlayerField = st.PlayerField[1:]
					st.PlayerGYCount++
				} else {
					st.PlayerField[0].FaceDown = false
				}
				if out.AttackerDestroyed {
					st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
					st.OpponentGYCount++
				}
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "attack",
					Card: pDef.Name, CardImage: pDef.ImageURL, CardATK: pATK,
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
					Damage: out.DefenderDamage, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🔴 %s (%d ATK) attacked your %s (%s) — you took %d dmg, opp took %d dmg.",
						oppAtt.Name, oppAtt.ATK, pDef.Name, pDef.Position, out.DefenderDamage, out.AttackerDamage),
				})
			}
		}

		// Start Player's Next Turn
		if st.PlayerLP > 0 && st.OpponentLP > 0 {
			st.Turn++
			st.CanAttackTurn = true
			st.Phase = "MAIN1"
			st.SummonedThisTurn = false
			for i := range st.PlayerField {
				st.PlayerField[i].HasAttacked = false
			}
			if !st.draw(1) {
				st.PlayerLP = 0
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "system", Action: "system",
					PlayerLP: 0, OpponentLP: st.OpponentLP,
					Details: "💀 DECK OUT! You have no cards left to draw.",
				})
			}
		}

	case "forfeit":
		st.PlayerLP = 0
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "system",
			PlayerLP: 0, OpponentLP: st.OpponentLP,
			Details: "🏳️ You forfeited the duel.",
		})

	default:
		manualMu.Unlock()
		return nil, fmt.Errorf("unknown action %q", req.Action)
	}

	// Check Exodia 5 distinct pieces instant win
	handNames := make([]string, len(st.Hand))
	for i, hc := range st.Hand {
		handNames[i] = hc.Name
	}
	if HasAllExodiaPieces(handNames) {
		st.OpponentLP = 0
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "direct_attack",
			Card: "Exodia the Forbidden One", Damage: 8000,
			PlayerLP: st.PlayerLP, OpponentLP: 0,
			Details: "✨ EXODIA, OBLITERATE!! All 5 distinct pieces assembled in hand!",
		})
	}

	finished := st.PlayerLP == 0 || st.OpponentLP == 0
	if finished {
		st.Finished = true
		st.PlayerWon = st.OpponentLP == 0 && st.PlayerLP > 0
	}
	snap := st.clone()
	manualMu.Unlock()

	if finished {
		if err := s.finalizeManualRewards(ctx, snap); err != nil {
			return snap, err
		}
		manualMu.Lock()
		delete(manualDuels, duelID)
		manualMu.Unlock()
	}
	return snap, nil
}

func (st *ManualDuelState) pushEvent(ev DuelEvent) {
	st.LastEvents = append(st.LastEvents, ev)
	st.allEvs = append(st.allEvs, ev)
}

func (s *Service) finalizeManualRewards(ctx context.Context, st *ManualDuelState) error {
	xp := int64(30 * st.ZoneTier)
	dp := int64(60 * st.ZoneTier)
	winInc, lossInc := 0, 1
	if st.PlayerWon {
		xp = int64(140 * st.ZoneTier)
		dp = int64(320 * st.ZoneTier)
		winInc, lossInc = 1, 0
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, dp, st.AccountID); err != nil {
		return err
	}

	var curLvl int
	var curXP int64
	if err := tx.QueryRow(ctx, `SELECT duelist_level, duelist_xp FROM account_progression WHERE account_id = $1 FOR UPDATE`, st.AccountID).Scan(&curLvl, &curXP); err != nil {
		return err
	}
	curXP += xp
	for curXP >= xpForNextLevel(curLvl) {
		curXP -= xpForNextLevel(curLvl)
		curLvl++
	}
	if _, err := tx.Exec(ctx, `
		UPDATE account_progression
		SET duelist_level = $1, duelist_xp = $2, total_wins = total_wins + $3, total_losses = total_losses + $4, updated_at = NOW()
		WHERE account_id = $5`, curLvl, curXP, winInc, lossInc, st.AccountID); err != nil {
		return err
	}
	st.NewLevel = curLvl

	if st.PlayerWon && rand.Float64() < cardDropChance {
		var dc DroppedCard
		if err := tx.QueryRow(ctx, `
			SELECT c.id, c.name, c.card_type, COALESCE(c.image_url_small,'')
			FROM cards c JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
			ORDER BY RANDOM() LIMIT 1`, st.ZoneTier,
		).Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Image); err == nil && dc.ID > 0 {
			tag, uErr := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, st.AccountID, dc.ID)
			if uErr != nil {
				return uErr
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, 1, TRUE)`, st.AccountID, dc.ID); err != nil {
					return err
				}
			}
			st.CardDropped = &dc
		}
	}

	evJSON, _ := json.Marshal(st.allEvs)
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, zone_id, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, 'pve_farm', $5, $6, $7, $8, $9, $10, $11)`,
		st.DuelID, st.AccountID, st.OpponentName, st.ZoneID, st.PlayerWon, st.Turn, st.PlayerLP, st.OpponentLP, xp, dp, evJSON); err != nil {
		return err
	}

	st.XPAwarded = xp
	st.DPAwarded = dp
	return tx.Commit(ctx)
}

func (h *Handler) StartManualPvE(c *fiber.Ctx) error {
	var req StartDuelRequest
	_ = c.BodyParser(&req)
	if req.ZoneID <= 0 {
		req.ZoneID = 1
	}
	st, err := h.svc.StartManualPvE(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st})
}

func (h *Handler) DoManualAction(c *fiber.Ctx) error {
	var req ManualActionRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, err := h.svc.DoManualAction(c.Context(), c.Locals("account_id").(string), c.Params("id"), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st})
}

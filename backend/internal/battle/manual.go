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
	NamePT          string `json:"name_pt,omitempty"`
	NameES          string `json:"name_es,omitempty"`
	CardType        string `json:"type"`
	ATK             int    `json:"atk"`
	DEF             int    `json:"def"`
	Level           int    `json:"level"`
	Archetype       string `json:"archetype,omitempty"`
	Attribute       string `json:"attribute,omitempty"`
	Race            string `json:"race,omitempty"`
	Desc            string `json:"desc,omitempty"`
	DescPT          string `json:"desc_pt,omitempty"`
	DescES          string `json:"desc_es,omitempty"`
	ImageURL        string `json:"image_url_small"`
	ImageFull       string `json:"image_url,omitempty"`
	FoilLevel       int    `json:"foil_level,omitempty"`
	Position        string `json:"position,omitempty"` // "ATK" | "DEF"
	FaceDown        bool   `json:"face_down,omitempty"`
	HasAttacked     bool   `json:"has_attacked,omitempty"`
	SummonedOnTurn  int    `json:"summoned_on_turn,omitempty"`
	ChangedPosTurn  int    `json:"changed_pos_turn,omitempty"`
	TempATKBonus    int    `json:"temp_atk_bonus,omitempty"`
	AttacksThisTurn int    `json:"attacks_this_turn,omitempty"`
	UsedEffectTurn  int    `json:"used_effect_turn,omitempty"`
	EffectiveATK    int    `json:"effective_atk,omitempty"`
	HasIgnition     bool   `json:"has_ignition,omitempty"`
}

type ManualDuelState struct {
	DuelID           string       `json:"duel_id"`
	AccountID        string       `json:"-"`
	ZoneID           int          `json:"zone_id"`
	SubZoneID        int          `json:"subzone_id,omitempty"`
	ZoneTier         int          `json:"zone_tier"`
	Difficulty       string       `json:"difficulty,omitempty"`
	Slot             string       `json:"slot,omitempty"`
	DuelistID        string       `json:"duelist_id,omitempty"`
	StoryMode        bool         `json:"story_mode,omitempty"`
	PuzzleID         string       `json:"puzzle_id,omitempty"`
	TowerFloor       int          `json:"tower_floor,omitempty"`
	TowerModifier    string       `json:"tower_modifier,omitempty"`
	RaidID           string       `json:"raid_id,omitempty"`
	RaidStartLP      int          `json:"raid_start_lp,omitempty"`
	StarsEarned      int          `json:"stars_earned,omitempty"`
	FirstClearBonus  bool         `json:"first_clear_bonus,omitempty"`
	ShadowEssence    int64        `json:"shadow_essence,omitempty"`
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
	PlayerContinuous []ManualCard `json:"player_continuous,omitempty"`
	PlayerFieldSpell *ManualCard  `json:"player_field_spell,omitempty"`
	ExtraDeck        []ManualCard `json:"extra_deck,omitempty"`
	OpponentField    []ManualCard `json:"opponent_field"`
	DeckRemaining    int          `json:"deck_remaining"`
	PlayerGYCount    int          `json:"player_gy_count"`
	OpponentGYCount  int          `json:"opponent_gy_count"`
	PlayerBanished   int          `json:"player_banished,omitempty"`
	OpponentBanished int          `json:"opponent_banished,omitempty"`
	SwordsTurnsLeft  int          `json:"swords_turns_left,omitempty"`
	JinzoActive      bool         `json:"jinzo_active,omitempty"`
	Finished         bool         `json:"finished"`
	PlayerWon        bool         `json:"player_won"`
	XPAwarded        int64        `json:"xp_awarded,omitempty"`
	DPAwarded        int64        `json:"dp_awarded,omitempty"`
	NewLevel         int          `json:"new_duelist_level,omitempty"`
	CardDropped      *DroppedCard `json:"card_dropped,omitempty"`
	LastEvents       []DuelEvent  `json:"last_events"`

	PlayerGY   []ManualCard `json:"-"`
	OpponentGY []ManualCard `json:"-"`
	pDeck      []ManualCard
	npcPool    []ManualCard
	allEvs     []DuelEvent
	updated    time.Time
}

func hasIgnitionEffect(m ManualCard) bool {
	if m.FaceDown {
		return false
	}
	switch m.Name {
	case "Black Luster Soldier - Envoy of the Beginning", "Chaos Emperor Dragon - Envoy of the End",
		"Chaos Sorcerer", "Barrel Dragon", "Time Wizard", "Cannon Soldier", "Catapult Turtle",
		"Stealth Bird", "Bazoo the Soul-Eater", "Levia-Dragon - Daedalus":
		return true
	}
	return strings.Contains(m.CardType, "Effect") && !strings.Contains(m.CardType, "Flip") &&
		(reInflictDmg.MatchString(m.Desc) || reGainLP.MatchString(m.Desc))
}

func (st *ManualDuelState) clone() *ManualDuelState {
	cp := *st
	cp.JinzoActive = st.isJinzoActive()
	cp.Hand = append([]ManualCard(nil), st.Hand...)
	cp.PlayerField = append([]ManualCard(nil), st.PlayerField...)
	for i := range cp.PlayerField {
		cp.PlayerField[i].EffectiveATK = st.computeMonsterEffectiveATK(cp.PlayerField[i], true)
		cp.PlayerField[i].HasIgnition = hasIgnitionEffect(cp.PlayerField[i]) && cp.PlayerField[i].UsedEffectTurn != st.Turn
	}
	cp.PlayerTraps = append([]ManualCard(nil), st.PlayerTraps...)
	cp.PlayerContinuous = append([]ManualCard(nil), st.PlayerContinuous...)
	cp.ExtraDeck = append([]ManualCard(nil), st.ExtraDeck...)
	if st.PlayerFieldSpell != nil {
		fs := *st.PlayerFieldSpell
		cp.PlayerFieldSpell = &fs
	}
	cp.OpponentField = append([]ManualCard(nil), st.OpponentField...)
	for i := range cp.OpponentField {
		cp.OpponentField[i].EffectiveATK = st.computeMonsterEffectiveATK(cp.OpponentField[i], false)
	}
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
		ID: c.ID, Name: c.Name, NamePT: c.NamePT, NameES: c.NameES, CardType: c.CardType,
		ATK: c.ATK, DEF: c.DEF, Level: c.Level,
		Archetype: c.Archetype, Attribute: c.Attribute, Race: c.Race,
		Desc: c.Desc, DescPT: c.DescPT, DescES: c.DescES,
		ImageURL: c.ImageURL, ImageFull: c.ImageFull, FoilLevel: c.FoilLevel,
		Position: "ATK",
	}
}

func (s *Service) StartManualPvE(ctx context.Context, accountID string, req StartDuelRequest) (*ManualDuelState, error) {
	return s.startManualPvEWithSlot(ctx, accountID, req, "interactive", false)
}

func (s *Service) startManualPvEWithSlot(ctx context.Context, accountID string, req StartDuelRequest, slot string, autoMode bool) (*ManualDuelState, error) {
	var npcName, archetypeFocus string
	var zoneTier int
	var rawNPC []duelCard
	dc := NormalizeDifficulty(req.Difficulty)

	if req.DuelistID != "" {
		d, ok := GetAnimeDuelistByID(req.DuelistID)
		if !ok {
			return nil, fmt.Errorf("anime duelist %q not found", req.DuelistID)
		}
		playerLvl := s.playerDuelistLevel(ctx, accountID)
		if !req.StoryMode && d.UnlockLevel > 1 && playerLvl < d.UnlockLevel {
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
		rawNPC = deck
	} else {
		// 1. Validate zone, unlock_level & load deck
		var unlockLevel int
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
		rawNPC = s.loadNPCDeck(ctx, archetypeFocus, zoneTier)
	}

	rawDeck, _, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
		return nil, err
	}
	rawExtra := s.loadPlayerExtraDeck(ctx, accountID, req.DeckID)
	extraDeck := make([]ManualCard, 0, len(rawExtra))
	for _, ec := range rawExtra {
		extraDeck = append(extraDeck, toManualCard(ec))
	}

	pDeck := make([]ManualCard, 0, len(rawDeck))
	for _, c := range rawDeck {
		pDeck = append(pDeck, toManualCard(c))
	}
	rand.Shuffle(len(pDeck), func(i, j int) { pDeck[i], pDeck[j] = pDeck[j], pDeck[i] })

	npcPool := make([]ManualCard, 0, len(rawNPC))
	for _, c := range rawNPC {
		mc := toManualCard(c)
		mc.ATK += (zoneTier-1)*150 + dc.NPCATKBonus
		npcPool = append(npcPool, mc)
	}
	rand.Shuffle(len(npcPool), func(i, j int) { npcPool[i], npcPool[j] = npcPool[j], npcPool[i] })

	if slot == "" {
		slot = "interactive"
	}
	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        req.ZoneID,
		SubZoneID:     req.SubZoneID,
		ZoneTier:      zoneTier,
		Difficulty:    dc.Key,
		Slot:          slot,
		DuelistID:     req.DuelistID,
		StoryMode:     req.StoryMode,
		OpponentName:  npcName,
		Turn:          1,
		Phase:         "MAIN1",
		CanAttackTurn: false, // Official Rule: Turn 1 player has NO Battle Phase
		PlayerLP:      startingLP,
		OpponentLP:    startingLP,
		ExtraDeck:     extraDeck,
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
		if time.Since(d.updated) > 30*time.Minute {
			delete(manualDuels, id)
			continue
		}
		dSlot := d.Slot
		if dSlot == "" {
			dSlot = "interactive"
		}
		// Evict only older duels belonging to the SAME slot so interactive & arena_auto never collide!
		if d.AccountID == accountID && dSlot == slot {
			delete(manualDuels, id)
		}
	}
	manualDuels[st.DuelID] = st
	snap := st.clone()
	manualMu.Unlock()

	if autoMode {
		s.setDuelAutoModeLocal(snap.DuelID, true)
	}
	// Replace only older duels in the same slot so Arena AUTO & other modes run in parallel!
	s.deleteAccountActiveDuelsBySlot(ctx, accountID, slot)
	s.saveActiveDuelWithSlot(ctx, snap, autoMode || s.isDuelAutoMode(snap.DuelID), slot)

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
	manualMu.Unlock()
	if !ok {
		_, _, _ = s.loadActiveDuelByID(ctx, duelID)
	}
	manualMu.Lock()
	st, ok = manualDuels[duelID]
	if !ok || st.AccountID != accountID {
		manualMu.Unlock()
		return nil, fmt.Errorf("manual duel session not found or expired")
	}
	if st.Finished {
		snap := st.clone()
		manualMu.Unlock()
		return snap, nil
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
			if st.Phase == "BATTLE" && !strings.Contains(card.CardType, "Quick-Play") {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: only Quick-Play Spells can be activated during Battle Phase")
			}
			st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
			st.ResolveSpellEffect(card)

		case strings.Contains(card.CardType, "Trap"):
			if st.Phase == "BATTLE" {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: cannot Set Traps during Battle Phase")
			}
			if strings.Contains(st.TowerModifier, "Jinzo Aura") {
				manualMu.Unlock()
				return nil, fmt.Errorf("Tower Modifier [Jinzo Aura]: Traps are forbidden on this floor!")
			}
			if len(st.PlayerTraps)+len(st.PlayerContinuous) >= maxSpellTrapZones {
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

		default: // Monster Special Summon (Chaos/IOC) or Normal/Tribute Summon
			if st.Phase == "BATTLE" {
				manualMu.Unlock()
				return nil, fmt.Errorf("official rule: cannot Summon during Battle Phase")
			}
			// Check Special Summon from hand first (BLS-Envoy, Chaos Emperor Dragon, Chaos Sorcerer, Dark Necrofear, Cyber Dragon)
			if okSS, ssMsg := st.TrySpecialSummonFromHand(card); okSS {
				card.Position = "ATK"
				card.FaceDown = false
				card.SummonedOnTurn = st.Turn
				st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
				st.PlayerField = append(st.PlayerField, card)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "tribute_summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: st.computeMonsterEffectiveATK(card, true),
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: ssMsg,
				})
				st.TriggerOnSummonEffect(card)
				break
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

			// Remove required tributes (weakest monsters first) to real PlayerGY
			var tributedNames []string
			for t := 0; t < reqTributes; t++ {
				wIdx := 0
				for i := range st.PlayerField {
					if st.PlayerField[i].ATK < st.PlayerField[wIdx].ATK {
						wIdx = i
					}
				}
				trib := st.PlayerField[wIdx]
				tributedNames = append(tributedNames, trib.Name)
				st.PlayerField = append(st.PlayerField[:wIdx], st.PlayerField[wIdx+1:]...)
				st.PlayerGY = append(st.PlayerGY, trib)
				st.PlayerGYCount = len(st.PlayerGY)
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
				if pos == "ATK" {
					st.TriggerOnSummonEffect(card)
				}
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
				st.TriggerOnSummonEffect(card)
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
		wasFaceDown := m.FaceDown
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
			Details: fmt.Sprintf("🔄 %s %s to Face-Up %s Position.", map[bool]string{true: "Flip Summoned", false: "Switched"}[wasFaceDown], m.Name, m.Position),
		})
		if wasFaceDown {
			st.TriggerFlipEffect(*m)
		}

	case "activate_effect", "activate_monster":
		if err := st.ActivateMonsterIgnitionEffect(req.SlotIndex); err != nil {
			manualMu.Unlock()
			return nil, err
		}

	case "activate_trap":
		if err := st.ActivateSetTrapManually(req.SlotIndex); err != nil {
			manualMu.Unlock()
			return nil, err
		}

	case "fusion_summon":
		if err := st.FusionSummon(req.SlotIndex); err != nil {
			manualMu.Unlock()
			return nil, err
		}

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
		maxAtt := st.MaxAttacksPerTurn(*att)
		if att.AttacksThisTurn >= maxAtt || (maxAtt == 1 && att.HasAttacked) {
			manualMu.Unlock()
			return nil, fmt.Errorf("%s already attacked this turn", att.Name)
		}
		att.AttacksThisTurn++
		if att.AttacksThisTurn >= maxAtt {
			att.HasAttacked = true
		}
		st.Phase = "BATTLE"
		pATK := st.computeMonsterEffectiveATK(*att, true)

		if len(st.OpponentField) == 0 || CanDirectAttack(*att) {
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
			defATK := st.computeMonsterEffectiveATK(def, false)
			out := ResolveOfficialBattle(pATK, defATK, def.DEF, def.Position)

			// Piercing battle damage vs Defense Position (Enraged Battle Ox, Fairy Meteor Crush, etc.)
			if out.DefenderDestroyed && def.Position == "DEF" && st.HasPiercing(*att) && pATK > def.DEF {
				out.DefenderDamage = pATK - def.DEF
			}

			st.OpponentLP = maxInt(0, st.OpponentLP-out.DefenderDamage)
			st.PlayerLP = maxInt(0, st.PlayerLP-out.AttackerDamage)

			attSnapshot := *att
			if out.DefenderDestroyed {
				st.OpponentField = append(st.OpponentField[:tIdx], st.OpponentField[tIdx+1:]...)
				st.OpponentGY = append(st.OpponentGY, def)
				st.OpponentGYCount = len(st.OpponentGY)
			}
			if out.AttackerDestroyed {
				st.PlayerField = append(st.PlayerField[:req.AttackerSlot], st.PlayerField[req.AttackerSlot+1:]...)
				st.PlayerGY = append(st.PlayerGY, attSnapshot)
				st.PlayerGYCount = len(st.PlayerGY)
			}

			var desc string
			actor := "player"
			dmg := out.DefenderDamage
			switch {
			case out.AttackerDestroyed && out.DefenderDestroyed:
				desc = fmt.Sprintf("💥 DOUBLE KO! %s (%d ATK) and %s (%d ATK) destroyed each other (0 damage)!", attSnapshot.Name, pATK, def.Name, defATK)
			case out.DefenderDestroyed && def.Position == "DEF" && out.DefenderDamage > 0:
				desc = fmt.Sprintf("⚡ PIERCING! %s (%d ATK) crushed DEF-mode %s (%d DEF) for %d piercing damage!", attSnapshot.Name, pATK, def.Name, def.DEF, out.DefenderDamage)
			case out.DefenderDestroyed && def.Position == "DEF":
				desc = fmt.Sprintf("⚔️ %s (%d ATK) destroyed DEF-mode %s (%d DEF) — 0 battle damage!", attSnapshot.Name, pATK, def.Name, def.DEF)
			case out.DefenderDestroyed:
				desc = fmt.Sprintf("⚔️ %s (%d ATK) destroyed %s (%d ATK) for %d battle damage!", attSnapshot.Name, pATK, def.Name, defATK, out.DefenderDamage)
			case out.AttackerDestroyed:
				actor = "opponent"
				dmg = out.AttackerDamage
				desc = fmt.Sprintf("💀 %s (%d ATK) was destroyed by %s (%d ATK) — you took %d battle damage!", attSnapshot.Name, pATK, def.Name, defATK, out.AttackerDamage)
			case out.AttackerDamage > 0:
				actor = "opponent"
				dmg = out.AttackerDamage
				desc = fmt.Sprintf("🛡️ %s (%d ATK) bounced off DEF-mode %s (%d DEF) — you took %d recoil damage!", attSnapshot.Name, pATK, def.Name, def.DEF, out.AttackerDamage)
			default:
				desc = fmt.Sprintf("🛡️ %s (%d ATK) clashed evenly with %s (%d DEF) — neither destroyed!", attSnapshot.Name, pATK, def.Name, def.DEF)
			}

			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: actor, Action: "attack",
				Card: attSnapshot.Name, CardImage: attSnapshot.ImageURL, CardATK: pATK,
				OppCard: def.Name, OppCardImage: def.ImageURL, OppCardATK: defATK,
				Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: desc,
			})
			if out.AttackerDestroyed {
				st.TriggerMonsterDestroyed(attSnapshot)
			}
		}

	case "end_turn":
		// Reset end-of-turn temporary ATK bonuses (Limiter Removal, Rush Recklessly)
		for i := range st.PlayerField {
			st.PlayerField[i].TempATKBonus = 0
		}
		// Official End Phase Hand Size Limit (6 cards)
		for len(st.Hand) > maxEndPhaseHand {
			disc := st.Hand[len(st.Hand)-1]
			st.Hand = st.Hand[:len(st.Hand)-1]
			st.PlayerGY = append(st.PlayerGY, disc)
			st.PlayerGYCount = len(st.PlayerGY)
		}

		// In a 1-Turn Lethal Puzzle, ending the turn means failing the 1-turn challenge
		if st.PuzzleID != "" {
			st.PlayerLP = 0
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "system", Action: "system",
				PlayerLP: 0, OpponentLP: st.OpponentLP,
				Details: "🧩 PUZZLE FAILED: You ended the turn without winning in 1 turn! Try again.",
			})
			break
		}

		// Tactical, difficulty-aware Opponent Turn AI (Summons, Tributes, DEF Walls, Multi-Attack Lethal)
		RunOpponentTurnAI(st)

		// Start Player's Next Turn
		if st.PlayerLP > 0 && st.OpponentLP > 0 {
			st.Turn++
			st.CanAttackTurn = true
			st.Phase = "MAIN1"
			st.SummonedThisTurn = false
			for i := range st.PlayerField {
				st.PlayerField[i].HasAttacked = false
				st.PlayerField[i].AttacksThisTurn = 0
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
			// Revert Finished flag so the player can retry finalizing rewards safely
			manualMu.Lock()
			if cur, ok := manualDuels[duelID]; ok {
				cur.Finished = false
			}
			manualMu.Unlock()
			return snap, err
		}
		manualMu.Lock()
		delete(manualDuels, duelID)
		manualMu.Unlock()
		s.deleteActiveDuel(ctx, duelID)
	} else {
		saveSlot := snap.Slot
		if saveSlot == "" {
			saveSlot = "interactive"
		}
		s.saveActiveDuelWithSlot(ctx, snap, s.isDuelAutoMode(duelID), saveSlot)
	}
	return snap, nil
}

func (st *ManualDuelState) pushEvent(ev DuelEvent) {
	st.LastEvents = append(st.LastEvents, ev)
	st.allEvs = append(st.allEvs, ev)
}

func (s *Service) finalizeManualRewards(ctx context.Context, st *ManualDuelState) error {
	dc := NormalizeDifficulty(st.Difficulty)
	xp := int64(30 * st.ZoneTier)
	dp := int64(20 * st.ZoneTier)
	var ess int64
	winInc, lossInc := 0, 1
	if st.PlayerWon {
		xp = int64(float64(140*st.ZoneTier) * dc.RewardMult)
		dp = int64(float64(75*st.ZoneTier) * dc.RewardMult)
		ess = dc.ShadowEss
		winInc, lossInc = 1, 0
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// If this was a 1-Turn Lethal Puzzle, award one-time +50 SC & +100 Card Dust!
	if st.PuzzleID != "" {
		if st.PlayerWon {
			tag, err := tx.Exec(ctx, `
				INSERT INTO player_puzzle_clears (account_id, puzzle_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
				st.AccountID, st.PuzzleID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() > 0 {
				if _, err := tx.Exec(ctx, `
					UPDATE account_wallets SET soul_crystals = soul_crystals + 50, card_dust = card_dust + 100, updated_at = NOW()
					WHERE account_id = $1`, st.AccountID); err != nil {
					return err
				}
				st.FirstClearBonus = true
			}
		}
		st.XPAwarded = 0
		st.DPAwarded = 0
		return tx.Commit(ctx)
	}

	// If this was a real Millennium Tower duel, update floor progression & carry-over LP!
	if st.TowerFloor > 0 {
		var curFloor, bestFloor, blessLeft int
		var blessing string
		var pendingSanc bool
		if err := tx.QueryRow(ctx, `
			SELECT current_floor, best_floor, active_blessing, blessing_floors_left, pending_sanctuary
			FROM pve_tower_runs WHERE account_id = $1 AND season = 1 FOR UPDATE`, st.AccountID,
		).Scan(&curFloor, &bestFloor, &blessing, &blessLeft, &pendingSanc); err == nil && curFloor == st.TowerFloor {
			var tDP, tEss int64
			var tSC int
			nextFloor := curFloor
			nextLP := st.PlayerLP
			if nextLP < 1 {
				nextLP = 1
			}
			if st.PlayerWon {
				tDP = int64(250 + st.TowerFloor*35)
				if st.TowerFloor%5 == 0 {
					tSC = 20
					tEss = 2
					pendingSanc = true
				}
				if st.TowerFloor > bestFloor {
					bestFloor = st.TowerFloor
				}
				nextFloor = st.TowerFloor + 1
				if blessLeft > 0 {
					blessLeft--
					if blessLeft == 0 {
						blessing = ""
					}
				}
				if _, err := tx.Exec(ctx, `
					UPDATE account_wallets SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, shadow_essence = shadow_essence + $3, updated_at = NOW()
					WHERE account_id = $4`, tDP, tSC, tEss, st.AccountID); err != nil {
					return err
				}
			} else {
				tDP = 80
				nextFloor = 1
				nextLP = 8000
				blessing = ""
				blessLeft = 0
				pendingSanc = false
				if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, tDP, st.AccountID); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `
				UPDATE pve_tower_runs
				SET current_floor = $1, best_floor = $2, current_lp = $3, active_blessing = $4, blessing_floors_left = $5, pending_sanctuary = $6, updated_at = NOW()
				WHERE account_id = $7 AND season = 1`,
				nextFloor, bestFloor, nextLP, blessing, blessLeft, pendingSanc, st.AccountID); err != nil {
				return err
			}
			st.DPAwarded = tDP
			st.ShadowEssence = tEss
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		if st.PlayerWon && st.TowerFloor%5 == 0 {
			_, _ = s.db.Exec(ctx, `
				INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
				SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
				       'tower_boss', $2
				FROM accounts a WHERE a.id = $1::uuid`,
				st.AccountID, fmt.Sprintf("conquered Millennium Tower Boss Floor %d (%s)!", st.TowerFloor, st.OpponentName))
		}
		return nil
	}

	// If this was a real Shadow Boss Raid duel, record exact card damage dealt!
	if st.RaidID != "" {
		// Serialize daily 3-key check per account inside the transaction
		if _, err := tx.Exec(ctx, `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, st.AccountID); err != nil {
			return err
		}
		var todayAttempts int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM pve_boss_attempts
			WHERE raid_id = $1 AND account_id = $2 AND created_at >= CURRENT_DATE`,
			st.RaidID, st.AccountID).Scan(&todayAttempts); err != nil {
			return err
		}
		if todayAttempts >= 3 {
			return fmt.Errorf("all 3 daily Raid Keys already used")
		}
		startLP := st.RaidStartLP
		if startLP <= 0 {
			startLP = 50000
		}
		dmgDealt := startLP - st.OpponentLP
		if dmgDealt < 0 {
			dmgDealt = 0
		}
		if dmgDealt == 0 && st.Turn > 1 {
			dmgDealt = 250
		}
		rDP := int64(80 + dmgDealt/40)
		if _, err := tx.Exec(ctx, `
			INSERT INTO pve_boss_attempts (raid_id, account_id, damage_dealt, turns_survived, dp_awarded)
			VALUES ($1, $2, $3, $4, $5)`, st.RaidID, st.AccountID, dmgDealt, st.Turn, rDP); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, rDP, st.AccountID); err != nil {
			return err
		}
		var newTotal int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(SUM(damage_dealt), 0) FROM pve_boss_attempts WHERE raid_id = $1 AND account_id = $2`,
			st.RaidID, st.AccountID).Scan(&newTotal); err != nil {
			return err
		}
		milestones := []struct {
			tier int
			dmg  int
			sc   int
			ess  int64
		}{
			{1, 5000, 25, 2},
			{2, 15000, 50, 5},
			{3, 25000, 100, 10},
		}
		for _, m := range milestones {
			if newTotal >= m.dmg {
				tag, err := tx.Exec(ctx, `
					INSERT INTO pve_boss_chest_claims (raid_id, account_id, tier)
					VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, st.RaidID, st.AccountID, m.tier)
				if err != nil {
					return err
				}
				if tag.RowsAffected() > 0 {
					if _, err := tx.Exec(ctx, `
						UPDATE account_wallets SET soul_crystals = soul_crystals + $1, shadow_essence = shadow_essence + $2, updated_at = NOW()
						WHERE account_id = $3`, m.sc, m.ess, st.AccountID); err != nil {
						return err
					}
					st.ShadowEssence += m.ess
				}
			}
		}
		st.DPAwarded = rDP
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		if dmgDealt >= 2500 {
			_, _ = s.db.Exec(ctx, `
				INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
				SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
				       'raid_attack', $2
				FROM accounts a WHERE a.id = $1::uuid`,
				st.AccountID, fmt.Sprintf("dealt %d real duel damage to %s!", dmgDealt, st.OpponentName))
		}
		return nil
	}

	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, shadow_essence = shadow_essence + $2, updated_at = NOW()
		WHERE account_id = $3`, dp, ess, st.AccountID); err != nil {
		return err
	}
	st.ShadowEssence = ess

	// Record 3-Star Campaign Mastery, First-Clear Bonus (+500 DP, +25 SC), and Drop Pity
	stars, firstClear, pityTriggered := s.RecordSubZoneProgress(ctx, tx, st.AccountID, st.SubZoneID, dc.Key, st.PlayerWon, st.PlayerLP, st.Turn, true)
	st.StarsEarned = stars
	st.FirstClearBonus = firstClear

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
		SET duelist_level = $1, duelist_xp = $2, pve_wins = pve_wins + $3, pve_losses = pve_losses + $4, updated_at = NOW()
		WHERE account_id = $5`, curLvl, curXP, winInc, lossInc, st.AccountID); err != nil {
		return err
	}
	st.NewLevel = curLvl

	if st.PlayerWon && (pityTriggered || rand.Float64() < cardDropChance) {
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
	logTag, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, zone_id, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, 'pve_farm', $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO NOTHING`,
		st.DuelID, st.AccountID, st.OpponentName, st.ZoneID, st.PlayerWon, st.Turn, st.PlayerLP, st.OpponentLP, xp, dp, evJSON)
	if err != nil {
		return err
	}
	if logTag.RowsAffected() == 0 {
		// Already finalized by another request or background auto-resume; rollback duplicate reward credits cleanly.
		_ = tx.Rollback(ctx)
		st.XPAwarded = xp
		st.DPAwarded = dp
		return nil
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

func (h *Handler) DoAutoDuelStep(c *fiber.Ctx) error {
	st, dec, err := h.svc.RunAutoDuelStep(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st, "ai_decision": dec})
}

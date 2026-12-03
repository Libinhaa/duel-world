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

type ManualCard struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CardType   string `json:"type"`
	ATK        int    `json:"atk"`
	DEF        int    `json:"def"`
	Level      int    `json:"level"`
	Archetype  string `json:"archetype,omitempty"`
	ImageURL   string `json:"image_url_small"`
	FoilLevel  int    `json:"foil_level,omitempty"`
	HasAttacked bool  `json:"has_attacked,omitempty"`
}

type ManualDuelState struct {
	DuelID           string       `json:"duel_id"`
	AccountID        string       `json:"-"`
	ZoneID           int          `json:"zone_id"`
	ZoneTier         int          `json:"zone_tier"`
	OpponentName     string       `json:"opponent_name"`
	Turn             int          `json:"turn"`
	PlayerLP         int          `json:"player_lp"`
	OpponentLP       int          `json:"opponent_lp"`
	SummonedThisTurn bool         `json:"summoned_this_turn"`
	SpellBuffATK     int          `json:"spell_buff_atk"`
	Hand             []ManualCard `json:"hand"`
	PlayerField      []ManualCard `json:"player_field"`
	PlayerTraps      []ManualCard `json:"player_traps"`
	OpponentField    []ManualCard `json:"opponent_field"`
	DeckRemaining    int          `json:"deck_remaining"`
	Finished         bool         `json:"finished"`
	PlayerWon        bool         `json:"player_won"`
	XPAwarded        int64        `json:"xp_awarded,omitempty"`
	DPAwarded        int64        `json:"dp_awarded,omitempty"`
	NewLevel         int          `json:"new_duelist_level,omitempty"`
	CardDropped      *DroppedCard `json:"card_dropped,omitempty"`
	LastEvents       []DuelEvent  `json:"last_events"`

	// Internal server-only state
	pDeck   []ManualCard
	npcPool []ManualCard
	allEvs  []DuelEvent
	updated time.Time
}

type ManualActionRequest struct {
	Action       string `json:"action"` // "play_card" | "attack" | "end_turn"
	HandIndex    int    `json:"hand_index"`
	AttackerSlot int    `json:"attacker_slot"`
	TargetSlot   int    `json:"target_slot"`
}

var (
	manualMu    sync.Mutex
	manualDuels = make(map[string]*ManualDuelState)
)

func toManualCard(c duelCard) ManualCard {
	return ManualCard{
		ID: c.ID, Name: c.Name, CardType: c.CardType,
		ATK: c.ATK, DEF: c.DEF, Level: c.Level,
		Archetype: c.Archetype, ImageURL: c.ImageURL, FoilLevel: c.FoilLevel,
	}
}

func (s *Service) StartManualPvE(ctx context.Context, accountID string, req StartDuelRequest) (*ManualDuelState, error) {
	if err := s.consumeStamina(ctx, accountID, duelStaminaCost); err != nil {
		return nil, err
	}

	var npcName, archetypeFocus string
	var zoneTier int
	if err := s.db.QueryRow(ctx, `
		SELECT COALESCE(fs.npc_name, 'Shadow Duelist'), COALESCE(fs.archetype_focus, ''), fz.tier
		FROM farm_zones fz
		LEFT JOIN farm_subzones fs ON fs.id = $2 AND fs.zone_id = fz.id
		WHERE fz.id = $1`, req.ZoneID, req.SubZoneID,
	).Scan(&npcName, &archetypeFocus, &zoneTier); err != nil {
		return nil, fmt.Errorf("invalid farm zone")
	}

	rawDeck, _, err := s.loadPlayerDeck(ctx, accountID, req.DeckID)
	if err != nil {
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
		mc.ATK += (zoneTier - 1) * 180
		npcPool = append(npcPool, mc)
	}

	st := &ManualDuelState{
		DuelID:        uuid.New().String(),
		AccountID:     accountID,
		ZoneID:        req.ZoneID,
		ZoneTier:      zoneTier,
		OpponentName:  npcName,
		Turn:          1,
		PlayerLP:      startingLP,
		OpponentLP:    startingLP,
		pDeck:         pDeck,
		npcPool:       npcPool,
		OpponentField: []ManualCard{npcPool[rand.Intn(len(npcPool))]},
		updated:       time.Now(),
	}
	st.draw(5)
	st.LastEvents = []DuelEvent{{
		Turn: 1, Actor: "system", Action: "summon",
		OppCard: st.OpponentField[0].Name, OppCardImage: st.OpponentField[0].ImageURL, OppCardATK: st.OpponentField[0].ATK,
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("⚔️ Manual Duel started vs %s! %s summoned %s (%d ATK).", npcName, npcName, st.OpponentField[0].Name, st.OpponentField[0].ATK),
	}}
	st.allEvs = append(st.allEvs, st.LastEvents...)

	manualMu.Lock()
	// Prune stale sessions older than 30 min
	for id, d := range manualDuels {
		if time.Since(d.updated) > 30*time.Minute {
			delete(manualDuels, id)
		}
	}
	manualDuels[st.DuelID] = st
	manualMu.Unlock()

	return st, nil
}

func (st *ManualDuelState) draw(n int) {
	for i := 0; i < n && len(st.pDeck) > 0; i++ {
		if len(st.Hand) < 7 {
			st.Hand = append(st.Hand, st.pDeck[0])
		}
		st.pDeck = st.pDeck[1:]
	}
	st.DeckRemaining = len(st.pDeck)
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
			if strings.Contains(card.CardType, "Equip") || strings.Contains(card.CardType, "Field") || strings.Contains(card.CardType, "Continuous") {
				st.SpellBuffATK += 400
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated %s! Your monsters gain +400 ATK!", card.Name),
				})
			} else if strings.Contains(card.Name, "Hole") || strings.Contains(card.Name, "Raigeki") || strings.Contains(card.Name, "Fissure") {
				st.OpponentField = nil
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 Activated %s! Destroyed all opponent monsters!", card.Name),
				})
			} else {
				burn := 600
				st.OpponentLP = maxInt(0, st.OpponentLP-burn)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL, Damage: burn,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated %s dealing %d effect damage!", card.Name, burn),
				})
			}

		case strings.Contains(card.CardType, "Trap"):
			if len(st.PlayerTraps) >= 3 {
				manualMu.Unlock()
				return nil, fmt.Errorf("spell/trap zone is full (max 3 set traps)")
			}
			st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
			st.PlayerTraps = append(st.PlayerTraps, card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_set", Card: card.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🟣 Set Trap Card [%s] face-down!", card.Name),
			})

		default: // Monster
			if st.SummonedThisTurn {
				manualMu.Unlock()
				return nil, fmt.Errorf("you already Normal/Tribute Summoned this turn")
			}
			if card.Level >= 5 {
				if len(st.PlayerField) == 0 {
					manualMu.Unlock()
					return nil, fmt.Errorf("%s (Lv.%d) requires 1 monster on your field to Tribute Summon", card.Name, card.Level)
				}
				tributed := st.PlayerField[0]
				st.PlayerField = append(st.PlayerField[1:], card)
				st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
				st.SummonedThisTurn = true
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "tribute_summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: card.ATK + st.SpellBuffATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("★ TRIBUTE SUMMON! Tributed %s to summon %s (%d ATK)!", tributed.Name, card.Name, card.ATK+st.SpellBuffATK),
				})
			} else {
				if len(st.PlayerField) >= 3 {
					manualMu.Unlock()
					return nil, fmt.Errorf("monster zones full (max 3)")
				}
				st.PlayerField = append(st.PlayerField, card)
				st.Hand = append(st.Hand[:req.HandIndex], st.Hand[req.HandIndex+1:]...)
				st.SummonedThisTurn = true
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "summon",
					Card: card.Name, CardImage: card.ImageURL, CardATK: card.ATK + st.SpellBuffATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("⚔️ Normal Summoned %s (%d ATK)!", card.Name, card.ATK+st.SpellBuffATK),
				})
			}
		}

	case "attack":
		if req.AttackerSlot < 0 || req.AttackerSlot >= len(st.PlayerField) {
			manualMu.Unlock()
			return nil, fmt.Errorf("select a valid monster on your field")
		}
		att := &st.PlayerField[req.AttackerSlot]
		if att.HasAttacked {
			manualMu.Unlock()
			return nil, fmt.Errorf("%s already attacked this turn", att.Name)
		}
		att.HasAttacked = true
		pATK := att.ATK + st.SpellBuffATK + (att.ATK*att.FoilLevel*5)/100

		if len(st.OpponentField) == 0 {
			dmg := maxInt(500, pATK)
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "direct_attack",
				Card: att.Name, CardImage: att.ImageURL, CardATK: pATK, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 DIRECT ATTACK! %s struck for %d damage!", att.Name, dmg),
			})
		} else {
			tIdx := req.TargetSlot
			if tIdx < 0 || tIdx >= len(st.OpponentField) {
				tIdx = 0
			}
			def := st.OpponentField[tIdx]
			if pATK >= def.ATK {
				dmg := maxInt(300, pATK-def.ATK)
				st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
				st.OpponentField = append(st.OpponentField[:tIdx], st.OpponentField[tIdx+1:]...)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "attack",
					Card: att.Name, CardImage: att.ImageURL, CardATK: pATK,
					OppCard: def.Name, OppCardImage: def.ImageURL, OppCardATK: def.ATK,
					Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("⚔️ %s (%d ATK) destroyed %s (%d ATK) for %d damage!", att.Name, pATK, def.Name, def.ATK, dmg),
				})
			} else {
				dmg := maxInt(250, def.ATK-pATK)
				st.PlayerLP = maxInt(0, st.PlayerLP-dmg)
				st.PlayerField = append(st.PlayerField[:req.AttackerSlot], st.PlayerField[req.AttackerSlot+1:]...)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "attack",
					Card: att.Name, CardImage: att.ImageURL, CardATK: pATK,
					OppCard: def.Name, OppCardImage: def.ImageURL, OppCardATK: def.ATK,
					Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 %s (%d ATK) repelled %s (%d ATK) for %d counter damage!", def.Name, def.ATK, att.Name, pATK, dmg),
				})
			}
		}

	case "end_turn":
		// Opponent AI Turn
		if len(st.OpponentField) < 3 && len(st.npcPool) > 0 {
			oppMon := st.npcPool[rand.Intn(len(st.npcPool))]
			st.OpponentField = append(st.OpponentField, oppMon)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "opponent", Action: "summon",
				OppCard: oppMon.Name, OppCardImage: oppMon.ImageURL, OppCardATK: oppMon.ATK,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔴 %s summoned %s (%d ATK)!", st.OpponentName, oppMon.Name, oppMon.ATK),
			})
		}
		// Opponent attacks with strongest monster
		if len(st.OpponentField) > 0 && st.PlayerLP > 0 {
			oIdx := 0
			for i := range st.OpponentField {
				if st.OpponentField[i].ATK > st.OpponentField[oIdx].ATK {
					oIdx = i
				}
			}
			oppAtt := st.OpponentField[oIdx]

			// Trigger player's face-down Trap if set!
			if len(st.PlayerTraps) > 0 {
				tr := st.PlayerTraps[0]
				st.PlayerTraps = st.PlayerTraps[1:]
				reflectDmg := maxInt(450, oppAtt.ATK/2)
				st.OpponentLP = maxInt(0, st.OpponentLP-reflectDmg)
				st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
					Card: tr.Name, CardImage: tr.ImageURL,
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
					Damage: reflectDmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("⚡ CHAIN LINK 2! Your Trap [%s] destroyed %s & reflected %d damage!", tr.Name, oppAtt.Name, reflectDmg),
				})
			} else if len(st.PlayerField) == 0 {
				dmg := maxInt(400, oppAtt.ATK)
				st.PlayerLP = maxInt(0, st.PlayerLP-dmg)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "direct_attack",
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
					Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 %s attacked you directly with %s for %d damage!", st.OpponentName, oppAtt.Name, dmg),
				})
			} else {
				pDef := st.PlayerField[0]
				pATK := pDef.ATK + st.SpellBuffATK
				if oppAtt.ATK > pATK {
					dmg := maxInt(250, oppAtt.ATK-pATK)
					st.PlayerLP = maxInt(0, st.PlayerLP-dmg)
					st.PlayerField = st.PlayerField[1:]
					st.pushEvent(DuelEvent{
						Turn: st.Turn, Actor: "opponent", Action: "attack",
						Card: pDef.Name, CardImage: pDef.ImageURL, CardATK: pATK,
						OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
						Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
						Details: fmt.Sprintf("🔴 %s (%d ATK) destroyed your %s (%d ATK) for %d damage!", oppAtt.Name, oppAtt.ATK, pDef.Name, pATK, dmg),
					})
				} else {
					dmg := maxInt(200, pATK-oppAtt.ATK)
					st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
					st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
					st.pushEvent(DuelEvent{
						Turn: st.Turn, Actor: "player", Action: "attack",
						Card: pDef.Name, CardImage: pDef.ImageURL, CardATK: pATK,
						OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppAtt.ATK,
						Damage: dmg, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
						Details: fmt.Sprintf("🛡️ Your %s (%d ATK) blocked & destroyed %s (%d ATK) for %d damage!", pDef.Name, pATK, oppAtt.Name, oppAtt.ATK, dmg),
					})
				}
			}
		}

		// Start Player's Next Turn
		if st.PlayerLP > 0 && st.OpponentLP > 0 {
			st.Turn++
			st.SummonedThisTurn = false
			for i := range st.PlayerField {
				st.PlayerField[i].HasAttacked = false
			}
			st.draw(1)
		}

	default:
		manualMu.Unlock()
		return nil, fmt.Errorf("unknown action %q", req.Action)
	}

	// Check win/loss condition
	finished := st.PlayerLP == 0 || st.OpponentLP == 0
	if finished {
		st.Finished = true
		st.PlayerWon = st.OpponentLP == 0
		delete(manualDuels, duelID)
	}
	manualMu.Unlock()

	if finished {
		if err := s.finalizeManualRewards(ctx, st); err != nil {
			return st, err
		}
	}
	return st, nil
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
		xp = int64(140 * st.ZoneTier) // slight bonus for manual skill play!
		dp = int64(320 * st.ZoneTier)
		winInc, lossInc = 1, 0
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, dp, st.AccountID)

	var curLvl int
	var curXP int64
	if err := tx.QueryRow(ctx, `SELECT duelist_level, duelist_xp FROM account_progression WHERE account_id = $1 FOR UPDATE`, st.AccountID).Scan(&curLvl, &curXP); err == nil {
		curXP += xp
		for curXP >= xpForNextLevel(curLvl) {
			curXP -= xpForNextLevel(curLvl)
			curLvl++
		}
		_, _ = tx.Exec(ctx, `
			UPDATE account_progression
			SET duelist_level = $1, duelist_xp = $2, total_wins = total_wins + $3, total_losses = total_losses + $4, updated_at = NOW()
			WHERE account_id = $5`, curLvl, curXP, winInc, lossInc, st.AccountID)
		st.NewLevel = curLvl
	}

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
			if uErr == nil && tag.RowsAffected() == 0 {
				_, _ = tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, 1, TRUE)`, st.AccountID, dc.ID)
			}
			st.CardDropped = &dc
		}
	}

	evJSON, _ := json.Marshal(st.allEvs)
	_, _ = tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, zone_id, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, 'pve_farm', $5, $6, $7, $8, $9, $10, $11)`,
		st.DuelID, st.AccountID, st.OpponentName, st.ZoneID, st.PlayerWon, st.Turn, st.PlayerLP, st.OpponentLP, xp, dp, evJSON)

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

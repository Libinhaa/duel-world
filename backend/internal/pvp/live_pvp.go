package pvp

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	pvpMaxMonsters = 5
	pvpMaxST       = 5
	pvpStartLP     = 8000
	aiFallbackSecs = 15
)

type LiveCard struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	NamePT         string `json:"name_pt,omitempty"`
	NameES         string `json:"name_es,omitempty"`
	CardType       string `json:"type"`
	ATK            int    `json:"atk"`
	DEF            int    `json:"def"`
	Level          int    `json:"level"`
	ImageURL       string `json:"image_url_small"`
	Desc           string `json:"desc,omitempty"`
	DescPT         string `json:"desc_pt,omitempty"`
	DescES         string `json:"desc_es,omitempty"`
	Position       string `json:"position,omitempty"` // "ATK" | "DEF"
	FaceDown       bool   `json:"face_down,omitempty"`
	HasAttacked    bool   `json:"has_attacked,omitempty"`
	SummonedOnTurn int    `json:"summoned_on_turn,omitempty"`
	ChangedPosTurn int    `json:"changed_pos_turn,omitempty"`
	EffectiveATK   int    `json:"effective_atk,omitempty"`
}

type LivePlayer struct {
	AccountID    string
	Username     string
	RankTier     string
	RankPoints   int
	IsAI         bool
	Conn         *websocket.Conn
	WriteMu      sync.Mutex
	LP           int
	Deck         []LiveCard
	Hand         []LiveCard
	Field        []LiveCard
	Traps        []LiveCard
	GY           []LiveCard
	SpellBuffATK int
	SwordsTurns  int
}

func (p *LivePlayer) sendJSON(v interface{}) {
	if p == nil || p.IsAI || p.Conn == nil {
		return
	}
	p.WriteMu.Lock()
	defer p.WriteMu.Unlock()
	_ = p.Conn.WriteJSON(v)
}

type LiveMatch struct {
	ID               string
	Mode             string // "ranked" | "casual"
	Players          [2]*LivePlayer
	ActiveSeat       int // 0 or 1
	Turn             int
	Phase            string // "MAIN1" | "BATTLE"
	SummonedThisTurn bool
	Finished         bool
	WinnerSeat       int
	TurnDeadlineUnix int64
	LastEvents       []string
	Mu               sync.Mutex
}

type LiveStateView struct {
	MatchID            string     `json:"match_id"`
	Mode               string     `json:"mode"`
	IsHumanOpponent    bool       `json:"is_human_opponent"`
	IsMyTurn           bool       `json:"is_my_turn"`
	ActivePlayerName   string     `json:"active_player_name"`
	OpponentName       string     `json:"opponent_name"`
	OpponentRankTier   string     `json:"opponent_rank_tier"`
	Turn               int        `json:"turn"`
	Phase              string     `json:"phase"`
	CanAttackTurn      bool       `json:"can_attack_turn"`
	SummonedThisTurn   bool       `json:"summoned_this_turn"`
	PlayerLP           int        `json:"player_lp"`
	OpponentLP         int        `json:"opponent_lp"`
	Hand               []LiveCard `json:"hand"`
	OpponentHandCount  int        `json:"opponent_hand_count"`
	PlayerField        []LiveCard `json:"player_field"`
	OpponentField      []LiveCard `json:"opponent_field"`
	PlayerTraps        []LiveCard `json:"player_traps"`
	OpponentTrapsCount int        `json:"opponent_traps_count"`
	DeckRemaining      int        `json:"deck_remaining"`
	OpponentDeckLeft   int        `json:"opponent_deck_left"`
	PlayerGYCount      int        `json:"player_gy_count"`
	OpponentGYCount    int        `json:"opponent_gy_count"`
	SpellBuffATK       int        `json:"spell_buff_atk"`
	LastEvents         []string   `json:"last_events"`
	Finished           bool       `json:"finished"`
	PlayerWon          bool       `json:"player_won"`
	TurnDeadlineUnix   int64      `json:"turn_deadline_unix,omitempty"`
	RankPointsDelta    int        `json:"rank_points_delta,omitempty"`
	StreakBonusRP      int        `json:"streak_bonus_rp,omitempty"`
	PromotedTo         string     `json:"promoted_to,omitempty"`
	PromotionSC        int        `json:"promotion_sc,omitempty"`
	DPAwarded          int64      `json:"dp_awarded,omitempty"`
	XPAwarded          int64      `json:"xp_awarded,omitempty"`
}

type LiveActionMsg struct {
	Action       string `json:"action"` // "play_card" | "change_position" | "attack" | "end_turn" | "forfeit" | "match_ai_now" | "cancel_queue"
	HandIndex    int    `json:"hand_index"`
	Position     string `json:"position"`
	SlotIndex    int    `json:"slot_index"`
	AttackerSlot int    `json:"attacker_slot"`
	TargetSlot   int    `json:"target_slot"`
}

type queuedEntry struct {
	Player   *LivePlayer
	Mode     string
	JoinedAt time.Time
	CancelCh chan struct{}
	Matched  bool
}

type LiveHub struct {
	svc     *Service
	mu      sync.Mutex
	queues  map[string][]*queuedEntry // "ranked" | "casual"
	matches map[string]*LiveMatch
}

func NewLiveHub(svc *Service) *LiveHub {
	return &LiveHub{
		svc:     svc,
		queues:  map[string][]*queuedEntry{"ranked": {}, "casual": {}},
		matches: make(map[string]*LiveMatch),
	}
}

func pvpReqTributes(level int) int {
	if level >= 7 {
		return 2
	}
	if level >= 5 {
		return 1
	}
	return 0
}

func (m *LiveMatch) drawFor(seat, n int) bool {
	p := m.Players[seat]
	for i := 0; i < n; i++ {
		if len(p.Deck) == 0 {
			return false
		}
		p.Hand = append(p.Hand, p.Deck[0])
		p.Deck = p.Deck[1:]
	}
	return true
}

func (m *LiveMatch) effATK(seat int, c LiveCard) int {
	return c.ATK + m.Players[seat].SpellBuffATK
}

func (m *LiveMatch) viewFor(seat int) LiveStateView {
	me := m.Players[seat]
	opp := m.Players[1-seat]

	myField := make([]LiveCard, len(me.Field))
	for i, c := range me.Field {
		c.EffectiveATK = m.effATK(seat, c)
		myField[i] = c
	}
	oppField := make([]LiveCard, len(opp.Field))
	for i, c := range opp.Field {
		if c.FaceDown {
			oppField[i] = LiveCard{Name: "Face-Down Monster", Position: "DEF", FaceDown: true}
		} else {
			c.EffectiveATK = m.effATK(1-seat, c)
			oppField[i] = c
		}
	}

	return LiveStateView{
		MatchID:            m.ID,
		Mode:               m.Mode,
		IsHumanOpponent:    !opp.IsAI,
		IsMyTurn:           !m.Finished && m.ActiveSeat == seat,
		ActivePlayerName:   m.Players[m.ActiveSeat].Username,
		OpponentName:       opp.Username,
		OpponentRankTier:   opp.RankTier,
		Turn:               m.Turn,
		Phase:              m.Phase,
		CanAttackTurn:      m.Turn > 1,
		SummonedThisTurn:   m.SummonedThisTurn,
		PlayerLP:           me.LP,
		OpponentLP:         opp.LP,
		Hand:               append([]LiveCard(nil), me.Hand...),
		OpponentHandCount:  len(opp.Hand),
		PlayerField:        myField,
		OpponentField:      oppField,
		PlayerTraps:        append([]LiveCard(nil), me.Traps...),
		OpponentTrapsCount: len(opp.Traps),
		DeckRemaining:      len(me.Deck),
		OpponentDeckLeft:   len(opp.Deck),
		PlayerGYCount:      len(me.GY),
		OpponentGYCount:    len(opp.GY),
		SpellBuffATK:       me.SpellBuffATK,
		LastEvents:         append([]string(nil), m.LastEvents...),
		Finished:           m.Finished,
		PlayerWon:          m.Finished && m.WinnerSeat == seat,
		TurnDeadlineUnix:   m.TurnDeadlineUnix,
	}
}

func (h *LiveHub) broadcastState(m *LiveMatch, msgType string, rewards [2]*MatchResult) {
	for seat := 0; seat < 2; seat++ {
		if m.Players[seat].IsAI {
			continue
		}
		v := m.viewFor(seat)
		if rewards[seat] != nil {
			v.RankPointsDelta = rewards[seat].RankPointsDelta
			v.StreakBonusRP = rewards[seat].StreakBonusRP
			v.PromotedTo = rewards[seat].PromotedTo
			v.PromotionSC = rewards[seat].PromotionSC
			v.DPAwarded = rewards[seat].DPAwarded
			v.XPAwarded = rewards[seat].XPAwarded
		}
		m.Players[seat].sendJSON(map[string]interface{}{
			"type":  msgType,
			"state": v,
		})
	}
}

func (h *LiveHub) createMatch(mode string, p0, p1 *LivePlayer) *LiveMatch {
	p0.LP, p1.LP = pvpStartLP, pvpStartLP
	rand.Shuffle(len(p0.Deck), func(i, j int) { p0.Deck[i], p0.Deck[j] = p0.Deck[j], p0.Deck[i] })
	rand.Shuffle(len(p1.Deck), func(i, j int) { p1.Deck[i], p1.Deck[j] = p1.Deck[j], p1.Deck[i] })

	m := &LiveMatch{
		ID:         uuid.New().String(),
		Mode:       mode,
		Players:    [2]*LivePlayer{p0, p1},
		ActiveSeat: 0,
		Turn:       1,
		Phase:            "MAIN1",
		WinnerSeat:       -1,
		TurnDeadlineUnix: time.Now().Add(60 * time.Second).Unix(),
	}
	m.drawFor(0, 5)
	m.drawFor(1, 5)
	oppLbl := p1.Username
	if !p1.IsAI {
		oppLbl += " (LIVE PLAYER)"
	}
	m.LastEvents = []string{fmt.Sprintf("⚔️ LIVE %s DUEL START: %s vs %s! Turn 1 — %s goes first (no Battle Phase on Turn 1).", strings.ToUpper(mode), p0.Username, oppLbl, p0.Username)}

	h.mu.Lock()
	h.matches[m.ID] = m
	h.mu.Unlock()
	return m
}

// ApplyAction processes a validated turn-by-turn player action inside a live PvP match.
func (h *LiveHub) ApplyAction(ctx context.Context, m *LiveMatch, seat int, act LiveActionMsg) {
	m.Mu.Lock()
	defer m.Mu.Unlock()

	if m.Finished {
		return
	}
	if act.Action == "forfeit" {
		m.LastEvents = []string{fmt.Sprintf("🏳️ %s forfeited the duel!", m.Players[seat].Username)}
		h.finishMatchLocked(ctx, m, 1-seat)
		return
	}
	if m.ActiveSeat != seat {
		m.Players[seat].sendJSON(map[string]interface{}{"type": "error", "error": "Wait for your opponent's turn!"})
		return
	}

	me := m.Players[seat]
	opp := m.Players[1-seat]
	m.LastEvents = nil

	switch act.Action {
	case "play_card":
		if m.Phase == "BATTLE" {
			me.sendJSON(map[string]interface{}{"type": "error", "error": "Cannot play cards during Battle Phase"})
			return
		}
		if act.HandIndex < 0 || act.HandIndex >= len(me.Hand) {
			return
		}
		c := me.Hand[act.HandIndex]
		switch {
		case strings.Contains(c.CardType, "Spell"):
			me.Hand = append(me.Hand[:act.HandIndex], me.Hand[act.HandIndex+1:]...)
			me.GY = append(me.GY, c)
			nl := strings.ToLower(c.Name)
			descL := strings.ToLower(c.Desc)
			switch {
			case strings.Contains(nl, "pot of greed"):
				m.drawFor(seat, 2)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated Pot of Greed — drew 2 cards!", me.Username))
			case strings.Contains(nl, "graceful charity"):
				m.drawFor(seat, 3)
				for d := 0; d < 2 && len(me.Hand) > 0; d++ {
					me.GY = append(me.GY, me.Hand[len(me.Hand)-1])
					me.Hand = me.Hand[:len(me.Hand)-1]
				}
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated Graceful Charity — drew 3, discarded 2!", me.Username))
			case strings.Contains(nl, "card destruction"):
				cnt := len(me.Hand)
				me.GY = append(me.GY, me.Hand...)
				me.Hand = nil
				m.drawFor(seat, cnt)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🌀 %s activated Card Destruction — discarded & drew %d card(s)!", me.Username, cnt))
			case strings.Contains(nl, "dark hole"):
				me.GY = append(me.GY, me.Field...)
				opp.GY = append(opp.GY, opp.Field...)
				me.Field, opp.Field = nil, nil
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("💥 %s activated Dark Hole — destroyed ALL monsters!", me.Username))
			case strings.Contains(nl, "raigeki"):
				opp.GY = append(opp.GY, opp.Field...)
				opp.Field = nil
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated Raigeki — destroyed all opposing monsters!", me.Username))
			case strings.Contains(nl, "fissure") || strings.Contains(nl, "smashing ground"):
				if len(opp.Field) > 0 {
					low := 0
					for i := 1; i < len(opp.Field); i++ {
						if opp.Field[i].ATK < opp.Field[low].ATK {
							low = i
						}
					}
					v := opp.Field[low]
					opp.GY = append(opp.GY, v)
					opp.Field = append(opp.Field[:low], opp.Field[low+1:]...)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("💥 %s activated %s — destroyed %s!", me.Username, c.Name, v.Name))
				} else {
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated %s (no opposing monsters).", me.Username, c.Name))
				}
			case strings.Contains(nl, "change of heart") || strings.Contains(nl, "snatch steal"):
				if len(opp.Field) > 0 && len(me.Field) < pvpMaxMonsters {
					stMon := opp.Field[len(opp.Field)-1]
					opp.Field = opp.Field[:len(opp.Field)-1]
					stMon.Position, stMon.FaceDown, stMon.HasAttacked = "ATK", false, false
					me.Field = append(me.Field, stMon)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("💜 %s activated %s — took control of %s!", me.Username, c.Name, stMon.Name))
				} else {
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated %s (no valid target).", me.Username, c.Name))
				}
			case strings.Contains(nl, "scapegoat"):
				sp := 0
				for sp < 4 && len(me.Field) < pvpMaxMonsters {
					me.Field = append(me.Field, LiveCard{Name: "Sheep Token", CardType: "Token Monster", ATK: 0, DEF: 0, Level: 1, Position: "DEF"})
					sp++
				}
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🐑 %s activated Scapegoat — summoned %d Sheep Token(s)!", me.Username, sp))
			case strings.Contains(nl, "shield & sword"):
				for i := range me.Field {
					me.Field[i].ATK, me.Field[i].DEF = me.Field[i].DEF, me.Field[i].ATK
				}
				for i := range opp.Field {
					opp.Field[i].ATK, opp.Field[i].DEF = opp.Field[i].DEF, opp.Field[i].ATK
				}
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⇄ %s activated Shield & Sword — swapped all monsters' ATK & DEF!", me.Username))
			case strings.Contains(nl, "block attack") && len(opp.Field) > 0:
				opp.Field[0].Position = "DEF"
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🛡️ %s activated Block Attack — switched %s to DEF!", me.Username, opp.Field[0].Name))
			case strings.Contains(nl, "stop defense") && len(opp.Field) > 0:
				opp.Field[0].Position, opp.Field[0].FaceDown = "ATK", false
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚔️ %s activated Stop Defense — switched %s to ATK!", me.Username, opp.Field[0].Name))
			case strings.Contains(nl, "dian keto"):
				me.LP += 1000
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("💚 %s activated Dian Keto — +1000 LP!", me.Username))
			case strings.Contains(nl, "ookazi"):
				opp.LP = maxLiveInt(0, opp.LP-800)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🔥 %s activated Ookazi — 800 effect damage!", me.Username))
			case strings.Contains(nl, "hinotama"):
				opp.LP = maxLiveInt(0, opp.LP-500)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🔥 %s activated Hinotama — 500 effect damage!", me.Username))
			case strings.Contains(nl, "de-spell") || strings.Contains(nl, "remove trap") || strings.Contains(nl, "mystical space typhoon") || strings.Contains(nl, "heavy storm") || strings.Contains(nl, "harpie's feather duster"):
				if len(opp.Traps) > 0 {
					tr := opp.Traps[0]
					opp.Traps = opp.Traps[1:]
					opp.GY = append(opp.GY, tr)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("🌪️ %s activated %s — destroyed opponent's backrow card!", me.Username, c.Name))
				} else {
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated %s (no backrow targets).", me.Username, c.Name))
				}
			case strings.Contains(nl, "monster reborn") && len(me.Field) < pvpMaxMonsters && (len(me.GY) > 1 || len(opp.GY) > 0):
				var revived *LiveCard
				for i := len(me.GY) - 1; i >= 0; i-- {
					if !strings.Contains(me.GY[i].CardType, "Spell") && !strings.Contains(me.GY[i].CardType, "Trap") {
						cp := me.GY[i]
						me.GY = append(me.GY[:i], me.GY[i+1:]...)
						revived = &cp
						break
					}
				}
				if revived != nil {
					revived.Position, revived.FaceDown, revived.HasAttacked = "ATK", false, false
					me.Field = append(me.Field, *revived)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated Monster Reborn — revived %s (%d ATK)!", me.Username, revived.Name, revived.ATK))
				} else {
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated Monster Reborn (no monster in GY).", me.Username))
				}
			case strings.Contains(c.CardType, "Field") || strings.Contains(c.CardType, "Equip"):
				if len(me.Field) > 0 {
					me.Field[len(me.Field)-1].ATK += 300
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚔️ %s activated %s (+300 ATK)!", me.Username, c.Name))
				} else {
					me.SpellBuffATK += 200
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("🌍 %s activated %s (+200 field ATK)!", me.Username, c.Name))
				}
			case strings.Contains(descL, "inflict") && strings.Contains(descL, "damage"):
				opp.LP = maxLiveInt(0, opp.LP-500)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🔥 %s activated %s (500 effect damage)!", me.Username, c.Name))
			default:
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("✨ %s activated %s (no valid target / condition unmet).", me.Username, c.Name))
			}

		case strings.Contains(c.CardType, "Trap"):
			if len(me.Traps) >= pvpMaxST {
				me.sendJSON(map[string]interface{}{"type": "error", "error": "Spell/Trap Zones full (5/5)"})
				return
			}
			me.Hand = append(me.Hand[:act.HandIndex], me.Hand[act.HandIndex+1:]...)
			c.FaceDown = true
			me.Traps = append(me.Traps, c)
			m.LastEvents = append(m.LastEvents, fmt.Sprintf("🟣 %s Set a Trap Card face-down.", me.Username))

		default:
			if m.SummonedThisTurn {
				me.sendJSON(map[string]interface{}{"type": "error", "error": "Already Normal Summoned this turn"})
				return
			}
			rt := pvpReqTributes(c.Level)
			if len(me.Field) < rt || (rt == 0 && len(me.Field) >= pvpMaxMonsters) {
				me.sendJSON(map[string]interface{}{"type": "error", "error": fmt.Sprintf("Need %d Tribute(s) / open Monster Zone", rt)})
				return
			}
			for t := 0; t < rt; t++ {
				me.GY = append(me.GY, me.Field[0])
				me.Field = me.Field[1:]
			}
			me.Hand = append(me.Hand[:act.HandIndex], me.Hand[act.HandIndex+1:]...)
			pos := "ATK"
			if strings.ToUpper(act.Position) == "DEF" {
				pos = "DEF"
				c.FaceDown = true
			} else {
				c.FaceDown = false
			}
			c.Position = pos
			c.SummonedOnTurn = m.Turn
			c.HasAttacked = false
			me.Field = append(me.Field, c)
			m.SummonedThisTurn = true
			if c.FaceDown {
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🛡️ %s Set a monster in face-down DEF Position.", me.Username))
			} else {
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚔️ %s summoned %s (%d ATK)!", me.Username, c.Name, m.effATK(seat, c)))
			}
		}

	case "change_position":
		if m.Phase == "BATTLE" || act.SlotIndex < 0 || act.SlotIndex >= len(me.Field) {
			return
		}
		mon := &me.Field[act.SlotIndex]
		if mon.SummonedOnTurn == m.Turn || mon.ChangedPosTurn == m.Turn {
			me.sendJSON(map[string]interface{}{"type": "error", "error": "Cannot change position on summon turn or twice"})
			return
		}
		if mon.Position == "ATK" {
			mon.Position = "DEF"
		} else {
			mon.Position = "ATK"
			mon.FaceDown = false
		}
		mon.ChangedPosTurn = m.Turn
		m.LastEvents = append(m.LastEvents, fmt.Sprintf("⇄ %s switched %s to %s Position.", me.Username, mon.Name, mon.Position))

	case "attack":
		if m.Turn == 1 {
			me.sendJSON(map[string]interface{}{"type": "error", "error": "Official Rule: No Battle Phase on Turn 1"})
			return
		}
		if act.AttackerSlot < 0 || act.AttackerSlot >= len(me.Field) {
			return
		}
		att := &me.Field[act.AttackerSlot]
		if att.HasAttacked || att.Position == "DEF" {
			return
		}
		m.Phase = "BATTLE"
		att.HasAttacked = true
		pATK := m.effATK(seat, *att)

		// Check opponent Set Trap trigger (authentic per-trap effects!)
		trapNegatedAttack := false
		if len(opp.Traps) > 0 {
			tr := opp.Traps[0]
			nl := strings.ToLower(tr.Name)
			switch {
			case strings.Contains(nl, "magic cylinder"):
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				me.LP = maxLiveInt(0, me.LP-pATK)
				trapNegatedAttack = true
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated Magic Cylinder — negated %s and reflected %d damage!", opp.Username, att.Name, pATK))
			case strings.Contains(nl, "mirror force"):
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				me.GY = append(me.GY, me.Field...)
				me.Field = nil
				trapNegatedAttack = true
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated Mirror Force — wiped all Attack Position monsters!", opp.Username))
			case strings.Contains(nl, "waboku") || strings.Contains(nl, "negate attack"):
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				trapNegatedAttack = true
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated %s — attack negated!", opp.Username, tr.Name))
			case strings.Contains(nl, "sakuretsu") || strings.Contains(nl, "widespread ruin") || strings.Contains(nl, "trap hole"):
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				me.GY = append(me.GY, me.Field[act.AttackerSlot])
				me.Field = append(me.Field[:act.AttackerSlot], me.Field[act.AttackerSlot+1:]...)
				trapNegatedAttack = true
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated %s — destroyed %s!", opp.Username, tr.Name, att.Name))
			case strings.Contains(nl, "reinforcements") && len(opp.Field) > 0:
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				opp.Field[0].ATK += 500
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated Reinforcements — %s gained +500 ATK!", opp.Username, opp.Field[0].Name))
			case strings.Contains(nl, "castle walls") && len(opp.Field) > 0:
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				opp.Field[0].DEF += 500
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚡ %s activated Castle Walls — %s gained +500 DEF!", opp.Username, opp.Field[0].Name))
			case strings.Contains(nl, "just desserts"):
				opp.Traps = opp.Traps[1:]
				opp.GY = append(opp.GY, tr)
				burn := len(me.Field) * 500
				me.LP = maxLiveInt(0, me.LP-burn)
				m.LastEvents = append(m.LastEvents, fmt.Sprintf("🔥 %s activated Just Desserts — inflicted %d burn damage!", opp.Username, burn))
			}
		}
		if trapNegatedAttack {
			// Attack was stopped by Trap
		} else if len(opp.Field) == 0 {
			opp.LP = maxLiveInt(0, opp.LP-pATK)
			m.LastEvents = append(m.LastEvents, fmt.Sprintf("💥 %s's %s attacked directly for %d damage!", me.Username, att.Name, pATK))
		} else {
			tIdx := act.TargetSlot
			if tIdx < 0 || tIdx >= len(opp.Field) {
				tIdx = 0
			}
			def := opp.Field[tIdx]
			opp.Field[tIdx].FaceDown = false
			oATK := m.effATK(1-seat, def)
			if def.Position == "DEF" {
				if pATK > def.DEF {
					opp.GY = append(opp.GY, def)
					opp.Field = append(opp.Field[:tIdx], opp.Field[tIdx+1:]...)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚔️ %s's %s (%d ATK) destroyed DEF %s (%d DEF)!", me.Username, att.Name, pATK, def.Name, def.DEF))
				} else if pATK < def.DEF {
					rec := def.DEF - pATK
					me.LP = maxLiveInt(0, me.LP-rec)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("🛡️ %s's %s bounced off %s (%d DEF) for %d recoil!", me.Username, att.Name, def.Name, def.DEF, rec))
				} else {
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("🛡️ %s clashed evenly with DEF %s!", att.Name, def.Name))
				}
			} else {
				if pATK > oATK {
					dmg := pATK - oATK
					opp.LP = maxLiveInt(0, opp.LP-dmg)
					opp.GY = append(opp.GY, def)
					opp.Field = append(opp.Field[:tIdx], opp.Field[tIdx+1:]...)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("⚔️ %s's %s (%d ATK) destroyed %s (%d ATK) for %d damage!", me.Username, att.Name, pATK, def.Name, oATK, dmg))
				} else if pATK < oATK {
					dmg := oATK - pATK
					me.LP = maxLiveInt(0, me.LP-dmg)
					me.GY = append(me.GY, *att)
					me.Field = append(me.Field[:act.AttackerSlot], me.Field[act.AttackerSlot+1:]...)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("💀 %s's %s was destroyed by %s (%d ATK) for %d damage!", me.Username, att.Name, def.Name, oATK, dmg))
				} else {
					me.GY = append(me.GY, *att)
					me.Field = append(me.Field[:act.AttackerSlot], me.Field[act.AttackerSlot+1:]...)
					opp.GY = append(opp.GY, def)
					opp.Field = append(opp.Field[:tIdx], opp.Field[tIdx+1:]...)
					m.LastEvents = append(m.LastEvents, fmt.Sprintf("💥 Double KO: %s and %s destroyed each other!", att.Name, def.Name))
				}
			}
		}

	case "end_turn":
		m.ActiveSeat = 1 - seat
		m.Turn++
		m.Phase = "MAIN1"
		m.SummonedThisTurn = false
		m.TurnDeadlineUnix = time.Now().Add(60 * time.Second).Unix()
		nextP := m.Players[m.ActiveSeat]
		for i := range nextP.Field {
			nextP.Field[i].HasAttacked = false
		}
		if !m.drawFor(m.ActiveSeat, 1) {
			nextP.LP = 0
			m.LastEvents = append(m.LastEvents, fmt.Sprintf("💀 %s decked out!", nextP.Username))
		} else {
			m.LastEvents = append(m.LastEvents, fmt.Sprintf("⏭️ %s ended turn. Turn %d — %s's Turn!", me.Username, m.Turn, nextP.Username))
		}
	}

	// Check win condition
	if opp.LP <= 0 {
		h.finishMatchLocked(ctx, m, seat)
		return
	}
	if me.LP <= 0 {
		h.finishMatchLocked(ctx, m, 1-seat)
		return
	}

	h.broadcastState(m, "state", [2]*MatchResult{})

	// If next active player is Tactical AI fallback, run its turn asynchronously
	if !m.Finished && m.Players[m.ActiveSeat].IsAI {
		go h.runAIOpponentTurn(m)
	}
}

func (h *LiveHub) runAIOpponentTurn(m *LiveMatch) {
	time.Sleep(550 * time.Millisecond)
	ctx := context.Background()
	for step := 0; step < 12; step++ {
		m.Mu.Lock()
		if m.Finished || !m.Players[m.ActiveSeat].IsAI {
			m.Mu.Unlock()
			return
		}
		aiSeat := m.ActiveSeat
		ai := m.Players[aiSeat]
		opp := m.Players[1-aiSeat]

		// Choose tactical AI action
		act := LiveActionMsg{Action: "end_turn"}
		if m.Phase != "BATTLE" {
			// 1. Play useful Spell
			played := false
			for i, c := range ai.Hand {
				if strings.Contains(c.CardType, "Spell") {
					nl := strings.ToLower(c.Name)
					if (strings.Contains(nl, "dark hole") || strings.Contains(nl, "raigeki") || strings.Contains(nl, "fissure")) && len(opp.Field) == 0 {
						continue
					}
					act = LiveActionMsg{Action: "play_card", HandIndex: i}
					played = true
					break
				}
			}
			// 2. Summon best monster (DEF if outmatched)
			if !played && !m.SummonedThisTurn {
				maxOpp := 0
				for _, om := range opp.Field {
					if !om.FaceDown && om.Position == "ATK" && om.ATK > maxOpp {
						maxOpp = om.ATK
					}
				}
				bestIdx, bestATK := -1, -1
				for i, c := range ai.Hand {
					if strings.Contains(c.CardType, "Spell") || strings.Contains(c.CardType, "Trap") {
						continue
					}
					rt := pvpReqTributes(c.Level)
					if len(ai.Field) >= rt && (rt > 0 || len(ai.Field) < pvpMaxMonsters) && c.ATK > bestATK {
						bestATK = c.ATK
						bestIdx = i
					}
				}
				if bestIdx >= 0 {
					pos := "ATK"
					if len(opp.Field) > 0 && maxOpp > ai.Hand[bestIdx].ATK && ai.Hand[bestIdx].DEF >= 1400 {
						pos = "DEF"
					}
					act = LiveActionMsg{Action: "play_card", HandIndex: bestIdx, Position: pos}
					played = true
				}
			}
			// 3. Set Trap
			if !played && len(ai.Traps) < pvpMaxST {
				for i, c := range ai.Hand {
					if strings.Contains(c.CardType, "Trap") {
						act = LiveActionMsg{Action: "play_card", HandIndex: i}
						played = true
						break
					}
				}
			}
			if played {
				m.Mu.Unlock()
				h.ApplyAction(ctx, m, aiSeat, act)
				time.Sleep(500 * time.Millisecond)
				continue
			}
		}

		// 4. Battle Phase: favorable attacks only
		if m.Turn > 1 {
			attIdx, tgtIdx := -1, 0
			for i, mon := range ai.Field {
				if mon.Position == "DEF" || mon.HasAttacked {
					continue
				}
				aATK := m.effATK(aiSeat, mon)
				if len(opp.Field) == 0 {
					attIdx = i
					break
				}
				for j, om := range opp.Field {
					if om.FaceDown || (om.Position == "DEF" && aATK > om.DEF) || (om.Position == "ATK" && aATK >= m.effATK(1-aiSeat, om)) {
						attIdx, tgtIdx = i, j
						break
					}
				}
				if attIdx >= 0 {
					break
				}
			}
			if attIdx >= 0 {
				m.Mu.Unlock()
				h.ApplyAction(ctx, m, aiSeat, LiveActionMsg{Action: "attack", AttackerSlot: attIdx, TargetSlot: tgtIdx})
				time.Sleep(600 * time.Millisecond)
				continue
			}
		}

		m.Mu.Unlock()
		h.ApplyAction(ctx, m, aiSeat, LiveActionMsg{Action: "end_turn"})
		return
	}
}

func (h *LiveHub) finishMatchLocked(ctx context.Context, m *LiveMatch, winnerSeat int) {
	if m.Finished {
		return
	}
	m.Finished = true
	m.WinnerSeat = winnerSeat
	m.LastEvents = append(m.LastEvents, fmt.Sprintf("🏆 %s WINS THE %s DUEL!", m.Players[winnerSeat].Username, strings.ToUpper(m.Mode)))

	var rewards [2]*MatchResult
	for seat := 0; seat < 2; seat++ {
		if m.Players[seat].IsAI {
			continue
		}
		res, _ := h.svc.recordLivePvPResult(ctx, m.Players[seat].AccountID, m.Players[1-seat].Username, m.Mode == "ranked", seat == winnerSeat, m.Turn, m.Players[seat].LP, m.Players[1-seat].LP)
		rewards[seat] = res
	}
	h.broadcastState(m, "match_end", rewards)

	h.mu.Lock()
	delete(h.matches, m.ID)
	h.mu.Unlock()
}

func (s *Service) recordLivePvPResult(ctx context.Context, accountID, oppName string, ranked, playerWon bool, turns, pLP, oLP int) (*MatchResult, error) {
	dbMode := "pvp_arena"
	modeLbl := "ranked"
	if !ranked {
		dbMode = "pvp_casual"
		modeLbl = "casual"
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var myRP, myStreak, myBest int
	var myPeak string
	if err := tx.QueryRow(ctx, `
		SELECT rank_points, peak_rank_tier, COALESCE(pvp_win_streak, 0), COALESCE(pvp_best_streak, 0)
		FROM account_progression WHERE account_id = $1 FOR UPDATE`, accountID,
	).Scan(&myRP, &myPeak, &myStreak, &myBest); err != nil {
		return nil, err
	}

	var delta, streakBonus, promoSC int
	var promotedTo string
	var dp, xp int64
	newRP := myRP
	newTier, newDiv := ComputeRank(myRP)

	if ranked {
		wInc, lInc := 0, 1
		if playerWon {
			myStreak++
			if myStreak > myBest {
				myBest = myStreak
			}
			delta = winRP
			if myStreak >= 3 {
				streakBonus = streakBonusRP
				delta += streakBonus
			}
			dp = winDP
			wInc, lInc = 1, 0
		} else {
			myStreak = 0
			delta = lossRP
			dp = lossDP
		}
		newRP = maxLiveInt(0, myRP+delta)
		newTier, newDiv = ComputeRank(newRP)
		newPeak := myPeak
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
			newRP, newTier, newDiv, newPeak, myStreak, myBest, wInc, lInc, accountID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, soul_crystals = soul_crystals + $2, updated_at = NOW()
			WHERE account_id = $3`, dp, promoSC, accountID); err != nil {
			return nil, err
		}
	} else {
		if playerWon {
			dp, xp = casualWinDP, casualWinXP
		} else {
			dp, xp = casualLossDP, casualLossXP
		}
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, dp, accountID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE account_progression SET duelist_xp = duelist_xp + $1, updated_at = NOW() WHERE account_id = $2`, xp, accountID); err != nil {
			return nil, err
		}
	}

	duelID := uuid.New().String()
	summary, _ := json.Marshal([]map[string]interface{}{{"mode": dbMode, "live_pvp": true, "opponent": oppName}})
	if _, err := tx.Exec(ctx, `
		INSERT INTO duel_logs (id, account_id, opponent_name, mode, player_won, turns_played, player_lp_left, opponent_lp_left, xp_awarded, dp_awarded, replay_events)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		duelID, accountID, oppName, dbMode, playerWon, turns, pLP, oLP, xp, dp, summary); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if ranked && s.rdb != nil {
		s.rdb.ZAdd(ctx, leaderboardKey, redis.Z{Score: float64(newRP), Member: accountID})
	}

	return &MatchResult{
		DuelID: duelID, Mode: modeLbl, OpponentName: oppName, PlayerWon: playerWon,
		TurnsPlayed: turns, PlayerLPLeft: pLP, OpponentLPLeft: oLP,
		RankPointsDelta: delta, StreakBonusRP: streakBonus, WinStreak: myStreak,
		PromotedTo: promotedTo, PromotionSC: promoSC,
		NewRankPoints: newRP, NewRankTier: newTier, NewRankDivision: newDiv,
		DPAwarded: dp, XPAwarded: xp, CreatedAt: time.Now(),
	}, nil
}

func (s *Service) loadLiveDeck(ctx context.Context, accountID string) []LiveCard {
	rows, err := s.db.Query(ctx, `
		SELECT c.id, c.name, COALESCE(c.name_pt,''), COALESCE(c.name_es,''), c.card_type,
		       COALESCE(c.atk, 0), COALESCE(c.def, 0), COALESCE(c.level, 0),
		       COALESCE(c.image_url_small, ''), COALESCE(c.description, ''), COALESCE(c.description_pt, ''), COALESCE(c.description_es, ''), dc.quantity
		FROM player_decks pd
		JOIN deck_cards dc ON dc.deck_id = pd.id
		JOIN cards c ON c.id = dc.card_id
		WHERE pd.account_id = $1 AND pd.is_active = TRUE AND dc.zone = 'main'`, accountID)
	var deck []LiveCard
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var c LiveCard
			var qty int
			if rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level, &c.ImageURL, &c.Desc, &c.DescPT, &c.DescES, &qty) == nil {
				if qty <= 0 {
					qty = 1
				}
				for q := 0; q < qty; q++ {
					deck = append(deck, c)
				}
			}
		}
	}
	if len(deck) < 20 {
		deck = s.loadFallbackAIDeck(ctx)
	}
	return deck
}

func (s *Service) loadFallbackAIDeck(ctx context.Context) []LiveCard {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, COALESCE(name_pt,''), COALESCE(name_es,''), card_type, COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0),
		       COALESCE(image_url_small, ''), COALESCE(description, ''), COALESCE(description_pt, ''), COALESCE(description_es, '')
		FROM cards
		WHERE card_type NOT ILIKE '%Fusion%' AND card_type NOT ILIKE '%Synchro%'
		  AND card_type NOT ILIKE '%XYZ%' AND card_type NOT ILIKE '%Link%'
		  AND (atk IS NOT NULL OR card_type ILIKE '%Spell%' OR card_type ILIKE '%Trap%')
		ORDER BY RANDOM() LIMIT 40`)
	var deck []LiveCard
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var c LiveCard
			if rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level, &c.ImageURL, &c.Desc, &c.DescPT, &c.DescES) == nil {
				deck = append(deck, c)
			}
		}
	}
	for len(deck) < 20 {
		deck = append(deck, LiveCard{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Level: 4})
	}
	return deck
}

func resolveLiveQueueKey(mode, room string) (matchMode, queueKey string, isPrivateRoom bool) {
	cleanRoom := strings.TrimSpace(room)
	if mode == "friendly" && len(cleanRoom) > 0 && len(cleanRoom) <= 64 {
		return "casual", "friendly:" + cleanRoom, true
	}
	if mode == "casual" {
		return "casual", "casual", false
	}
	return "ranked", "ranked", false
}

// HandleWS runs the live WebSocket matchmaking + real-time PvP match loop for a connected player.
func (h *LiveHub) HandleWS(c *websocket.Conn, accountID, mode, room string) {
	matchMode, queueKey, isPrivateRoom := resolveLiveQueueKey(mode, room)
	ctx := context.Background()

	// Prevent private 1v1 room sniping: if room matches a friendly_challenges UUID, verify caller is a participant
	if isPrivateRoom {
		cleanRoom := strings.TrimSpace(room)
		if _, parseErr := uuid.Parse(cleanRoom); parseErr == nil {
			var challengerID, opponentID string
			if err := h.svc.db.QueryRow(ctx, `
				SELECT challenger_id::text, opponent_id::text
				FROM friendly_challenges WHERE id = $1::uuid`, cleanRoom,
			).Scan(&challengerID, &opponentID); err == nil {
				if accountID != challengerID && accountID != opponentID {
					_ = c.WriteJSON(map[string]interface{}{"type": "error", "error": "you are not invited to this private 1v1 room"})
					return
				}
			}
		}
	}

	var username, rankTier string
	var rp int
	if err := h.svc.db.QueryRow(ctx, `
		SELECT a.username, ap.rank_tier, ap.rank_points
		FROM accounts a JOIN account_progression ap ON ap.account_id = a.id
		WHERE a.id = $1`, accountID,
	).Scan(&username, &rankTier, &rp); err != nil {
		_ = c.WriteJSON(map[string]interface{}{"type": "error", "error": "account not found"})
		return
	}

	me := &LivePlayer{
		AccountID:  accountID,
		Username:   username,
		RankTier:   rankTier,
		RankPoints: rp,
		Conn:       c,
		Deck:       h.svc.loadLiveDeck(ctx, accountID),
	}

	var activeMatch *LiveMatch
	var mySeat int
	var myEntry *queuedEntry

	// Try to match immediately with another queued human player
	h.mu.Lock()
	q := h.queues[queueKey]
	matchIdx := -1
	for i, qe := range q {
		if !qe.Matched && qe.Player.AccountID != accountID {
			matchIdx = i
			break
		}
	}
	if matchIdx >= 0 {
		oppEntry := q[matchIdx]
		oppEntry.Matched = true
		close(oppEntry.CancelCh)
		rem := append(q[:matchIdx], q[matchIdx+1:]...)
		if len(rem) == 0 && isPrivateRoom {
			delete(h.queues, queueKey)
		} else {
			h.queues[queueKey] = rem
		}
		h.mu.Unlock()

		activeMatch = h.createMatch(matchMode, oppEntry.Player, me)
		mySeat = 1
		h.broadcastState(activeMatch, "match_found", [2]*MatchResult{})
	} else {
		myEntry = &queuedEntry{Player: me, Mode: queueKey, JoinedAt: time.Now(), CancelCh: make(chan struct{})}
		h.queues[queueKey] = append(h.queues[queueKey], myEntry)
		qLen := len(h.queues[queueKey])
		h.mu.Unlock()

		me.sendJSON(map[string]interface{}{
			"type":             "queued",
			"mode":             mode,
			"room":             room,
			"players_in_queue": qLen,
			"ai_fallback_sec":  map[bool]int{true: 0, false: aiFallbackSecs}[isPrivateRoom],
		})

		// Start 15-second Tactical AI fallback timer ONLY for public queues (never private 1v1 rooms!)
		if !isPrivateRoom {
			go func(entry *queuedEntry) {
				timer := time.NewTimer(aiFallbackSecs * time.Second)
				defer timer.Stop()
				select {
				case <-entry.CancelCh:
					return
				case <-timer.C:
					h.pairWithAI(entry)
				}
			}(myEntry)
		}
	}

	// Read loop for client messages
	for {
		_, raw, err := c.ReadMessage()
		if err != nil {
			break
		}
		var msg LiveActionMsg
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		if msg.Action == "cancel_queue" {
			break
		}
		if msg.Action == "match_ai_now" && myEntry != nil && !isPrivateRoom {
			h.pairWithAI(myEntry)
			continue
		}

		// Locate active match if paired asynchronously
		if activeMatch == nil {
			h.mu.Lock()
			for _, m := range h.matches {
				if m.Players[0].AccountID == accountID {
					activeMatch, mySeat = m, 0
					break
				}
				if m.Players[1].AccountID == accountID {
					activeMatch, mySeat = m, 1
					break
				}
			}
			h.mu.Unlock()
		}
		if activeMatch != nil {
			h.ApplyAction(ctx, activeMatch, mySeat, msg)
		}
	}

	// Cleanup on disconnect
	if myEntry != nil {
		h.mu.Lock()
		if !myEntry.Matched {
			myEntry.Matched = true
			close(myEntry.CancelCh)
			q := h.queues[queueKey]
			for i, qe := range q {
				if qe == myEntry {
					rem := append(q[:i], q[i+1:]...)
					if len(rem) == 0 && isPrivateRoom {
						delete(h.queues, queueKey)
					} else {
						h.queues[queueKey] = rem
					}
					break
				}
			}
		}
		h.mu.Unlock()
	}

	if activeMatch == nil {
		h.mu.Lock()
		for _, m := range h.matches {
			if m.Players[0].AccountID == accountID {
				activeMatch, mySeat = m, 0
				break
			}
			if m.Players[1].AccountID == accountID {
				activeMatch, mySeat = m, 1
				break
			}
		}
		h.mu.Unlock()
	}
	if activeMatch != nil {
		activeMatch.Mu.Lock()
		if !activeMatch.Finished {
			activeMatch.LastEvents = []string{fmt.Sprintf("🔌 %s disconnected — match forfeited.", me.Username)}
			h.finishMatchLocked(ctx, activeMatch, 1-mySeat)
		}
		activeMatch.Mu.Unlock()
	}
}

func (h *LiveHub) pairWithAI(entry *queuedEntry) {
	h.mu.Lock()
	if entry.Matched {
		h.mu.Unlock()
		return
	}
	entry.Matched = true
	close(entry.CancelCh)
	q := h.queues[entry.Mode]
	for i, qe := range q {
		if qe == entry {
			h.queues[entry.Mode] = append(q[:i], q[i+1:]...)
			break
		}
	}
	h.mu.Unlock()

	aiName := "Ranked Rival AI"
	if entry.Mode == "casual" {
		aiName = casualBotNames[rand.Intn(len(casualBotNames))]
	}
	aiPlayer := &LivePlayer{
		AccountID: "ai-" + uuid.New().String(),
		Username:  aiName,
		RankTier:  entry.Player.RankTier,
		IsAI:      true,
		Deck:      h.svc.loadFallbackAIDeck(context.Background()),
	}
	m := h.createMatch(entry.Mode, entry.Player, aiPlayer)
	h.broadcastState(m, "match_found", [2]*MatchResult{})
}

func maxLiveInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

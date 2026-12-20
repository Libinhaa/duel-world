package battle

import (
	"context"
	"fmt"
	"strings"
)

// AIDecision represents a single tactical move chosen by the Yu-Gi-Oh! Duel AI,
// along with a concise human-readable rationale for the Duel Log / UI.
type AIDecision struct {
	Action ManualActionRequest `json:"action"`
	Reason string              `json:"reason"`
}

// ChoosePlayerAIMove evaluates the live ManualDuelState and picks the highest-utility
// legal move (Lethal detection, smart Spell timing, Tribute math, DEF-wall logic,
// Ignition effects, optimal Battle Phase target pairing, and Trap setting).
func ChoosePlayerAIMove(st *ManualDuelState) AIDecision {
	if st == nil || st.Finished {
		return AIDecision{Action: ManualActionRequest{Action: "end_turn"}, Reason: "Duel already concluded."}
	}

	// Highest opposing ATK on the opponent's field
	maxOppATK := 0
	totalOppThreat := 0
	for _, om := range st.OpponentField {
		eff := st.computeMonsterEffectiveATK(om, false)
		if om.Position == "ATK" && eff > maxOppATK {
			maxOppATK = eff
		}
		if om.Position == "ATK" {
			totalOppThreat += eff
		} else {
			totalOppThreat += om.DEF / 2
		}
	}

	totalPlayerThreat := 0
	maxPlayerATK := 0
	for _, pm := range st.PlayerField {
		eff := st.computeMonsterEffectiveATK(pm, true)
		if pm.Position == "ATK" && eff > maxPlayerATK {
			maxPlayerATK = eff
		}
		if pm.Position == "ATK" {
			totalPlayerThreat += eff
		} else {
			totalPlayerThreat += pm.DEF / 2
		}
	}

	// ==================== PHASE 1: MAIN PHASE 1 TACTICS ====================
	if st.Phase != "BATTLE" {
		// 1A. High-value Spells with context-aware timing (never waste Dark Hole on our own winning board!)
		for idx, c := range st.Hand {
			if !strings.Contains(c.CardType, "Spell") {
				continue
			}
			nl := strings.ToLower(c.Name)

			// Always play pure draw / economy / revival (when GY has monsters) / control steal (when opp has monsters)
			if strings.Contains(nl, "pot of greed") || strings.Contains(nl, "graceful charity") ||
				strings.Contains(nl, "delinquent duo") || strings.Contains(nl, "confiscation") ||
				strings.Contains(nl, "the forceful sentry") || strings.Contains(nl, "upstart goblin") {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Economy: Activating %s for card advantage", c.Name),
				}
			}
			if (strings.Contains(nl, "monster reborn") || strings.Contains(nl, "premature burial") || strings.Contains(nl, "call of the haunted")) &&
				len(st.PlayerField) < maxMonsterZones && (len(st.PlayerGY) > 0 || len(st.OpponentGY) > 0) {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Revival: Activating %s to summon from Graveyard", c.Name),
				}
			}
			if (strings.Contains(nl, "change of heart") || strings.Contains(nl, "snatch steal")) &&
				len(st.OpponentField) > 0 && len(st.PlayerField) < maxMonsterZones {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Control: Activating %s to seize opponent's monster", c.Name),
				}
			}
			// Opponent-only removal (Raigeki, Fissure, Smashing Ground, Nobleman) — only if opponent has a monster
			if strings.Contains(nl, "raigeki") || strings.Contains(nl, "fissure") ||
				strings.Contains(nl, "smashing ground") || strings.Contains(nl, "tribute to the doomed") {
				if len(st.OpponentField) > 0 {
					return AIDecision{
						Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
						Reason: fmt.Sprintf("🧠 AI Removal: Activating %s to clear opponent's board", c.Name),
					}
				}
				continue
			}
			// Dark Hole — ONLY when opponent's board is strictly stronger than ours!
			if strings.Contains(nl, "dark hole") {
				if len(st.OpponentField) > 0 && (len(st.PlayerField) == 0 || totalOppThreat > totalPlayerThreat+200) {
					return AIDecision{
						Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
						Reason: "🧠 AI Board Reset: Activating Dark Hole to neutralize stronger opposing board",
					}
				}
				continue
			}
			// Swords of Revealing Light — only if not active and opponent threatens us
			if strings.Contains(nl, "swords of revealing light") {
				if st.SwordsTurnsLeft == 0 && len(st.OpponentField) > 0 && maxOppATK >= maxPlayerATK {
					return AIDecision{
						Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
						Reason: "🧠 AI Defense: Activating Swords of Revealing Light to lock opponent attacks",
					}
				}
				continue
			}
			// Field Spells / Buff / Equip / Burn Spells
			if strings.Contains(c.CardType, "Field") && st.PlayerFieldSpell == nil {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Field: Activating Field Spell %s", c.Name),
				}
			}
			if (strings.Contains(c.CardType, "Equip") || strings.Contains(c.CardType, "Continuous")) && len(st.PlayerField) > 0 {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Buff: Powering up field with %s", c.Name),
				}
			}
			if !strings.Contains(c.CardType, "Field") && !strings.Contains(c.CardType, "Equip") &&
				!strings.Contains(nl, "dark hole") && !strings.Contains(nl, "raigeki") &&
				!strings.Contains(nl, "fissure") && !strings.Contains(nl, "swords of revealing") &&
				!strings.Contains(nl, "monster reborn") && !strings.Contains(nl, "change of heart") &&
				!strings.Contains(nl, "mystical space typhoon") && !strings.Contains(nl, "heavy storm") &&
				!strings.Contains(nl, "de-spell") && !strings.Contains(nl, "remove trap") {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
					Reason: fmt.Sprintf("🧠 AI Spell: Activating %s", c.Name),
				}
			}
		}

		// 1B. Monster Ignition Effects (if a monster on field has a ready ignition effect and valid prerequisites)
		for i, pm := range st.PlayerField {
			if hasIgnitionEffect(pm) && pm.UsedEffectTurn != st.Turn && !pm.FaceDown {
				nl := strings.ToLower(pm.Name)
				// Avoid tributing our own monster for Cannon Soldier / Catapult Turtle unless we have 2+ monsters and it secures lethal!
				if strings.Contains(nl, "cannon soldier") || strings.Contains(nl, "catapult turtle") {
					if len(st.PlayerField) >= 2 && st.OpponentLP <= 1000 {
						return AIDecision{
							Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
							Reason: fmt.Sprintf("🎯 AI Lethal Burn: Activating %s for game!", pm.Name),
						}
					}
					continue
				}
				if strings.Contains(nl, "chaos emperor dragon") {
					if st.PlayerLP > 1000 && (len(st.PlayerField)+len(st.OpponentField)+len(st.Hand)+len(st.PlayerTraps))*300 >= st.OpponentLP {
						return AIDecision{
							Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
							Reason: fmt.Sprintf("💥 AI Lethal Wipe: Activating %s!", pm.Name),
						}
					}
					continue
				}
				if strings.Contains(nl, "daedalus") {
					if st.PlayerFieldSpell != nil && (st.PlayerFieldSpell.Name == "Umi" || st.PlayerFieldSpell.Name == "A Legendary Ocean") && len(st.OpponentField) > 0 {
						return AIDecision{
							Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
							Reason: "🌊 AI Field Wipe: Activating Levia-Dragon - Daedalus!",
						}
					}
					continue
				}
				if strings.Contains(nl, "bazoo") {
					hasGYMon := false
					for _, g := range st.PlayerGY {
						if !strings.Contains(g.CardType, "Spell") && !strings.Contains(g.CardType, "Trap") {
							hasGYMon = true
							break
						}
					}
					if hasGYMon {
						return AIDecision{
							Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
							Reason: "⚡ AI Buff: Activating Bazoo the Soul-Eater!",
						}
					}
					continue
				}
				if strings.Contains(nl, "black luster") || strings.Contains(nl, "chaos sorcerer") {
					if len(st.OpponentField) > 0 {
						return AIDecision{
							Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
							Reason: fmt.Sprintf("⚡ AI Effect: Activating %s to banish opponent's threat", pm.Name),
						}
					}
					continue
				}
				if strings.Contains(nl, "stealth bird") || len(st.OpponentField) > 0 {
					return AIDecision{
						Action: ManualActionRequest{Action: "activate_effect", SlotIndex: i},
						Reason: fmt.Sprintf("⚡ AI Effect: Activating %s ignition effect", pm.Name),
					}
				}
			}
		}

		// 1C. Tactical Normal Summon or Tribute Summon (maximize net board ATK; avoid downgrading via Tribute!)
		if !st.SummonedThisTurn {
			bestIdx := -1
			bestScore := -999999
			bestPos := "ATK"
			bestReason := ""

			// Compute total ATK of the weakest N monsters we'd actually tribute
			weakestSum := func(n int) int {
				if n <= 0 || len(st.PlayerField) < n {
					return 0
				}
				atks := make([]int, len(st.PlayerField))
				for k, m := range st.PlayerField {
					atks[k] = st.computeMonsterEffectiveATK(m, true)
				}
				for a := 0; a < len(atks); a++ {
					for b := a + 1; b < len(atks); b++ {
						if atks[b] < atks[a] {
							atks[a], atks[b] = atks[b], atks[a]
						}
					}
				}
				sum := 0
				for k := 0; k < n; k++ {
					sum += atks[k]
				}
				return sum
			}

			for idx, c := range st.Hand {
				if strings.Contains(c.CardType, "Spell") || strings.Contains(c.CardType, "Trap") ||
					strings.Contains(c.CardType, "Fusion") || strings.Contains(c.CardType, "Synchro") ||
					strings.Contains(c.CardType, "XYZ") || strings.Contains(c.CardType, "Link") ||
					strings.Contains(c.CardType, "Ritual") {
					continue
				}
				rt := RequiredTributes(c.Level)
				canSummon := len(st.PlayerField) >= rt && (rt > 0 || len(st.PlayerField) < maxMonsterZones)
				if !canSummon {
					continue
				}
				tributeCost := weakestSum(rt)
				netGain := c.ATK - tributeCost
				// Don't tribute away a stronger board for a weaker monster!
				if rt > 0 && netGain <= 100 {
					continue
				}

				pos := "ATK"
				score := netGain
				reason := fmt.Sprintf("⚔️ AI Summon: %s (%d ATK)", c.Name, c.ATK)
				if rt > 0 {
					reason = fmt.Sprintf("★ AI Tribute Summon: %s (%d ATK, +%d net)", c.Name, c.ATK, netGain)
					score += 250 // Reward upgrading board with a boss monster
				}

				// DEF Wall decision: if opponent threatens with stronger ATK and this monster has strong DEF
				if len(st.OpponentField) > 0 && maxOppATK > c.ATK && (c.DEF >= 1400 || c.DEF > c.ATK+250) {
					pos = "DEF"
					score = c.DEF - tributeCost
					reason = fmt.Sprintf("🛡️ AI Defense Wall: Setting %s (%d DEF) to protect LP", c.Name, c.DEF)
				}

				if score > bestScore {
					bestScore = score
					bestIdx = idx
					bestPos = pos
					bestReason = reason
				}
			}

			if bestIdx >= 0 {
				return AIDecision{
					Action: ManualActionRequest{Action: "play_card", HandIndex: bestIdx, Position: bestPos},
					Reason: bestReason,
				}
			}
		}

		// 1D. Set Traps into open S/T zones (skipping on Millennium Tower Jinzo Aura floors!)
		if !strings.Contains(st.TowerModifier, "Jinzo Aura") && len(st.PlayerTraps)+len(st.PlayerContinuous) < maxSpellTrapZones {
			for idx, c := range st.Hand {
				if strings.Contains(c.CardType, "Trap") {
					return AIDecision{
						Action: ManualActionRequest{Action: "play_card", HandIndex: idx},
						Reason: fmt.Sprintf("🟣 AI Trap: Setting %s face-down for backrow protection", c.Name),
					}
				}
			}
		}

		// 1E. Tactical Position Switching (only legal monsters NOT summoned or switched this turn!)
		if st.CanAttackTurn {
			for i, pm := range st.PlayerField {
				if pm.Position == "DEF" && !pm.HasAttacked && pm.SummonedOnTurn != st.Turn && pm.ChangedPosTurn != st.Turn {
					eff := st.computeMonsterEffectiveATK(pm, true)
					if (len(st.OpponentField) == 0 && eff >= 800) || (len(st.OpponentField) > 0 && eff > maxOppATK) {
						return AIDecision{
							Action: ManualActionRequest{Action: "change_position", SlotIndex: i},
							Reason: fmt.Sprintf("⇄ AI Stance: Switching %s to ATK (%d ATK) to press advantage", pm.Name, eff),
						}
					}
				}
			}
		}
	}

	// ==================== PHASE 2: OPTIMAL BATTLE PHASE ====================
	if st.CanAttackTurn {
		// Direct attacks when opponent's field is empty
		if len(st.OpponentField) == 0 {
			for i, pm := range st.PlayerField {
				if pm.Position != "DEF" && !pm.HasAttacked {
					eff := st.computeMonsterEffectiveATK(pm, true)
					lbl := fmt.Sprintf("💥 AI Direct Attack: %s strikes for %d damage", pm.Name, eff)
					if eff >= st.OpponentLP {
						lbl = fmt.Sprintf("🎯 AI LETHAL: %s attacks directly for %d exact game!", pm.Name, eff)
					}
					return AIDecision{
						Action: ManualActionRequest{Action: "attack", AttackerSlot: i, TargetSlot: 0},
						Reason: lbl,
					}
				}
			}
		} else {
			// Evaluate every legal (attacker, target) pair using exact ResolveOfficialBattle math
			bestAtt := -1
			bestTgt := -1
			bestScore := -999999
			bestReason := ""

			for i, pm := range st.PlayerField {
				if pm.Position == "DEF" || pm.HasAttacked {
					continue
				}
				pATK := st.computeMonsterEffectiveATK(pm, true)
				for j, om := range st.OpponentField {
					oATK := st.computeMonsterEffectiveATK(om, false)
					out := ResolveOfficialBattle(pATK, oATK, om.DEF, om.Position)

					// Never suicide into a strictly stronger monster!
					if out.AttackerDestroyed && !out.DefenderDestroyed {
						continue
					}
					// Never bounce off a higher-DEF wall and take recoil damage!
					if !out.DefenderDestroyed && out.AttackerDamage > 0 {
						continue
					}
					// Double KO: only take if it clears a major threat we can't otherwise beat
					if out.AttackerDestroyed && out.DefenderDestroyed {
						if oATK >= 2000 && len(st.PlayerField) >= len(st.OpponentField) {
							sc := oATK - 500
							if sc > bestScore {
								bestScore = sc
								bestAtt = i
								bestTgt = j
								bestReason = fmt.Sprintf("💥 AI Trade: %s trades with high-threat %s (%d ATK)", pm.Name, om.Name, oATK)
							}
						}
						continue
					}
					if out.DefenderDestroyed {
						sc := 1000 + out.DefenderDamage + oATK/2
						// When clearing a DEF monster (0 battle dmg), prefer the weakest attacker that can still break it, saving stronger beaters for direct attacks!
						if om.Position == "DEF" && out.DefenderDamage == 0 {
							sc = 1000 + om.DEF - pATK/4
						}
						reason := fmt.Sprintf("⚔️ AI Battle: %s (%d ATK) destroys %s for %d damage", pm.Name, pATK, om.Name, out.DefenderDamage)
						if out.DefenderDamage >= st.OpponentLP {
							sc += 100000
							reason = fmt.Sprintf("🎯 AI LETHAL: %s destroys %s for %d lethal damage!", pm.Name, om.Name, out.DefenderDamage)
						}
						if sc > bestScore {
							bestScore = sc
							bestAtt = i
							bestTgt = j
							bestReason = reason
						}
					}
				}
			}

			if bestAtt >= 0 {
				return AIDecision{
					Action: ManualActionRequest{Action: "attack", AttackerSlot: bestAtt, TargetSlot: bestTgt},
					Reason: bestReason,
				}
			}
		}
	}

	// ==================== PHASE 3: END TURN ====================
	return AIDecision{
		Action: ManualActionRequest{Action: "end_turn"},
		Reason: "⏭️ AI End Turn: Passing turn with optimal board position",
	}
}

// RunAutoDuelStep computes the best tactical AI move for the player and executes it
// on the authoritative ManualDuelState.
func (s *Service) RunAutoDuelStep(ctx context.Context, accountID, duelID string) (*ManualDuelState, AIDecision, error) {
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
		return nil, AIDecision{}, fmt.Errorf("active duel not found")
	}
	decision := ChoosePlayerAIMove(st)
	manualMu.Unlock()

	updated, err := s.DoManualAction(ctx, accountID, duelID, decision.Action)
	return updated, decision, err
}

// RunOpponentTurnAI executes a tactical, difficulty-aware Opponent Turn (Summoning,
// Tribute optimization, DEF positioning, and multi-monster Battle Phase pairing)
// while honoring every official Trap, Kuriboh, Flip, and Swords of Revealing Light rule.
func RunOpponentTurnAI(st *ManualDuelState) {
	st.Turn++

	// Evaluate player's strongest threat
	maxPlayerATK := 0
	for _, pm := range st.PlayerField {
		eff := st.computeMonsterEffectiveATK(pm, true)
		if pm.Position == "ATK" && eff > maxPlayerATK {
			maxPlayerATK = eff
		}
	}

	// 1. Tactical Summon / Tribute Summon from opponent's finite deck pool (consuming each card on summon
	//    so an NPC can NEVER clone more copies of any monster than exist in their legal deck!)
	if len(st.npcPool) > 0 {
		// Opponent draws up to a realistic visible hand window from their shuffled finite pool
		handWindow := 5 + st.Turn/2
		if handWindow > len(st.npcPool) {
			handWindow = len(st.npcPool)
		}
		bestIdx := -1
		bestScore := -999999
		bestPos := "ATK"
		bestReqT := 0

		for idx := 0; idx < handWindow; idx++ {
			cand := st.npcPool[idx]
			if strings.Contains(cand.CardType, "Spell") || strings.Contains(cand.CardType, "Trap") {
				continue
			}
			rt := RequiredTributes(cand.Level)
			canSummon := len(st.OpponentField) >= rt && (rt > 0 || len(st.OpponentField) < maxMonsterZones)
			if !canSummon {
				continue
			}
			// Compute weakest N opponent monsters we'd actually tribute
			tribLoss := 0
			if rt > 0 {
				oppATKs := make([]int, len(st.OpponentField))
				for k, om := range st.OpponentField {
					oppATKs[k] = om.ATK
				}
				for a := 0; a < len(oppATKs); a++ {
					for b := a + 1; b < len(oppATKs); b++ {
						if oppATKs[b] < oppATKs[a] {
							oppATKs[a], oppATKs[b] = oppATKs[b], oppATKs[a]
						}
					}
				}
				for t := 0; t < rt; t++ {
					tribLoss += oppATKs[t]
				}
			}
			netATK := cand.ATK - tribLoss
			if rt > 0 && netATK <= 100 {
				continue
			}
			pos := "ATK"
			score := netATK
			if rt > 0 {
				score += 200
			}
			if len(st.PlayerField) > 0 && maxPlayerATK > cand.ATK && (cand.DEF >= 1400 || cand.DEF > cand.ATK+300) {
				pos = "DEF"
				score = cand.DEF - tribLoss
			}
			if score > bestScore {
				bestScore = score
				bestIdx = idx
				bestPos = pos
				bestReqT = rt
			}
		}

		if bestIdx >= 0 {
			oppMon := st.npcPool[bestIdx]
			// Remove the summoned copy from opponent's finite deck pool!
			st.npcPool = append(st.npcPool[:bestIdx], st.npcPool[bestIdx+1:]...)
			for t := 0; t < bestReqT; t++ {
				// Tribute weakest opponent monster first
				wIdx := 0
				for k := 1; k < len(st.OpponentField); k++ {
					if st.OpponentField[k].ATK < st.OpponentField[wIdx].ATK {
						wIdx = k
					}
				}
				st.OpponentGY = append(st.OpponentGY, st.OpponentField[wIdx])
				st.OpponentField = append(st.OpponentField[:wIdx], st.OpponentField[wIdx+1:]...)
				st.OpponentGYCount = len(st.OpponentGY)
			}
			oppMon.Position = bestPos
			oppMon.HasAttacked = false
			st.OpponentField = append(st.OpponentField, oppMon)
			act := "summon"
			if bestReqT > 0 {
				act = "tribute_summon"
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "opponent", Action: act,
				OppCard: oppMon.Name, OppCardImage: oppMon.ImageURL, OppCardATK: oppMon.ATK,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔴 %s %s %s in %s Position (%d ATK / %d DEF).",
					st.OpponentName, map[bool]string{true: "Tribute Summoned", false: "summoned"}[bestReqT > 0],
					oppMon.Name, oppMon.Position, oppMon.ATK, oppMon.DEF),
			})
			st.ResolveTrapOnOpponentSummon(len(st.OpponentField) - 1)
		}
	}

	// 2. Swords of Revealing Light stalls opponent Battle Phase
	if st.SwordsTurnsLeft > 0 {
		st.SwordsTurnsLeft--
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "system", Action: "system",
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("✨ Swords of Revealing Light blocked %s's Battle Phase (%d turn(s) remaining)!", st.OpponentName, st.SwordsTurnsLeft),
		})
		return
	}

	// 3. Tactical Multi-Monster Battle Phase (Difficulty scales max attacks & smart targeting)
	maxAttacks := 2
	if st.Difficulty == "hard" {
		maxAttacks = 3
	} else if st.Difficulty == "shadow" {
		maxAttacks = 5
	}

	for i := range st.OpponentField {
		st.OpponentField[i].HasAttacked = false
	}

	for atkCount := 0; atkCount < maxAttacks && st.PlayerLP > 0 && st.OpponentLP > 0; atkCount++ {
		// Pick best favorable (opponent attacker, player target) pair — never suicide!
		oIdx := -1
		pIdx := -1
		bestVal := -999999

		if len(st.PlayerField) == 0 {
			for i, om := range st.OpponentField {
				if om.Position == "ATK" && !om.HasAttacked {
					eff := st.computeMonsterEffectiveATK(om, false)
					if eff > bestVal {
						bestVal = eff
						oIdx = i
					}
				}
			}
		} else {
			for i, om := range st.OpponentField {
				if om.Position != "ATK" || om.HasAttacked {
					continue
				}
				oATK := st.computeMonsterEffectiveATK(om, false)
				for j, pm := range st.PlayerField {
					pATK := st.computeMonsterEffectiveATK(pm, true)
					out := ResolveOfficialBattle(oATK, pATK, pm.DEF, pm.Position)
					if out.AttackerDestroyed && !out.DefenderDestroyed {
						continue
					}
					if !out.DefenderDestroyed && out.AttackerDamage > 0 {
						continue
					}
					if out.DefenderDestroyed {
						val := 1000 + out.DefenderDamage + pATK/2
						if out.DefenderDamage >= st.PlayerLP {
							val += 100000
						}
						if val > bestVal {
							bestVal = val
							oIdx = i
							pIdx = j
						}
					}
				}
			}
		}

		if oIdx < 0 {
			break // No favorable attacks left
		}

		st.OpponentField[oIdx].HasAttacked = true
		oppAtt := st.OpponentField[oIdx]
		oppATK := st.computeMonsterEffectiveATK(oppAtt, false)

		// Trigger authentic Player Set Trap on opponent attack
		if st.ResolveTrapOnOpponentAttack(oppAtt, oIdx) {
			continue
		}
		if oIdx >= len(st.OpponentField) {
			continue
		}
		oppAtt = st.OpponentField[oIdx]
		oppATK = st.computeMonsterEffectiveATK(oppAtt, false)

		if len(st.PlayerField) == 0 {
			if !st.TryKuribohHandTrap(oppATK) {
				st.PlayerLP = maxInt(0, st.PlayerLP-oppATK)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "opponent", Action: "direct_attack",
					OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppATK, Damage: oppATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("💥 %s attacked directly with %s for %d exact damage!", st.OpponentName, oppAtt.Name, oppATK),
				})
			}
			continue
		}

		if pIdx < 0 || pIdx >= len(st.PlayerField) {
			pIdx = 0
		}
		pDef := st.PlayerField[pIdx]
		wasFaceDown := pDef.FaceDown
		st.PlayerField[pIdx].FaceDown = false
		pATK := st.computeMonsterEffectiveATK(pDef, true)
		out := ResolveOfficialBattle(oppATK, pATK, pDef.DEF, pDef.Position)
		if out.DefenderDamage > 0 && st.TryKuribohHandTrap(out.DefenderDamage) {
			out.DefenderDamage = 0
		}
		st.PlayerLP = maxInt(0, st.PlayerLP-out.DefenderDamage)
		st.OpponentLP = maxInt(0, st.OpponentLP-out.AttackerDamage)
		if out.DefenderDestroyed {
			st.PlayerField = append(st.PlayerField[:pIdx], st.PlayerField[pIdx+1:]...)
			st.PlayerGY = append(st.PlayerGY, pDef)
			st.PlayerGYCount = len(st.PlayerGY)
		}
		if out.AttackerDestroyed && oIdx < len(st.OpponentField) {
			st.OpponentGY = append(st.OpponentGY, st.OpponentField[oIdx])
			st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
			st.OpponentGYCount = len(st.OpponentGY)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "opponent", Action: "attack",
			Card: pDef.Name, CardImage: pDef.ImageURL, CardATK: pATK,
			OppCard: oppAtt.Name, OppCardImage: oppAtt.ImageURL, OppCardATK: oppATK,
			Damage: out.DefenderDamage, PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔴 %s (%d ATK) attacked your %s (%s) — you took %d dmg, opp took %d dmg.",
				oppAtt.Name, oppATK, pDef.Name, pDef.Position, out.DefenderDamage, out.AttackerDamage),
		})
		if wasFaceDown {
			st.TriggerFlipEffect(pDef)
		}
		// Wall of Illusion (SDY-032): returns attacking monster to opponent's hand after damage calculation!
		if strings.EqualFold(pDef.Name, "Wall of Illusion") && !out.AttackerDestroyed && oIdx < len(st.OpponentField) {
			bounced := st.OpponentField[oIdx]
			st.OpponentField = append(st.OpponentField[:oIdx], st.OpponentField[oIdx+1:]...)
			bounced.HasAttacked = false
			st.npcPool = append(st.npcPool, bounced)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: pDef.Name, CardImage: pDef.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💨 [Wall of Illusion] Effect: Returned attacking [%s] to opponent's hand!", bounced.Name),
			})
		}
		if out.DefenderDestroyed {
			st.TriggerMonsterDestroyed(pDef)
		}
	}
}

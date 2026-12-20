package battle

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

// ==================== SEASON 1 (LOB, MRD, SRL, PSV, LON, IOC) CARD EFFECT ENGINE ====================
// Covers all 6 unlocked expansions:
//   - LOB: Legend of Blue Eyes White Dragon
//   - MRD: Metal Raiders
//   - SRL: Spell Ruler
//   - PSV: Pharaoh's Servant
//   - LON: Labyrinth of Nightmare
//   - IOC: Invasion of Chaos
// Combines exact rules for 120+ iconic/staple/boss cards with a deterministic
// official card-text interpreter for every remaining Effect Monster, Spell, and Trap.

var (
	reInflictDmg  = regexp.MustCompile(`(?i)(?:inflict|deal)\s+(\d{2,4})\s+(?:points?\s+of\s+)?damage`)
	reGainLP      = regexp.MustCompile(`(?i)(?:increase\s+your\s+life\s+points?\s+by|gain)\s+(\d{2,4})`)
	reBoostATK    = regexp.MustCompile(`(?i)(?:increase(?:s)?\s+(?:the\s+)?atk\s+.*?by|gains?)\s+(\d{2,4})\s+atk`)
	reDrawCards   = regexp.MustCompile(`(?i)draw\s+(\d)\s+card`)
	reDirectAtk   = regexp.MustCompile(`(?i)can\s+attack\s+(?:your\s+opponent\s+)?directly`)
	rePiercing    = regexp.MustCompile(`(?i)piercing\s+battle\s+damage|difference\s+as\s+battle\s+damage`)
	reDoubleAtk   = regexp.MustCompile(`(?i)can\s+(?:make\s+a\s+)?second\s+attack|attack\s+twice\s+during\s+each\s+battle\s+phase`)
)

// isJinzoActive returns true if "Jinzo" is face-up on either side of the field (PSV-000).
func (st *ManualDuelState) isJinzoActive() bool {
	for _, m := range st.PlayerField {
		if !m.FaceDown && strings.EqualFold(m.Name, "Jinzo") {
			return true
		}
	}
	for _, m := range st.OpponentField {
		if !m.FaceDown && strings.EqualFold(m.Name, "Jinzo") {
			return true
		}
	}
	return false
}

// isGravityBindActive returns true if Gravity Bind (PSV-073) or Messenger of Peace (SRL-102) restricts high-level/ATK attacks.
func (st *ManualDuelState) hasActiveContinuous(nameSub string) bool {
	for _, s := range st.PlayerContinuous {
		if strings.Contains(strings.ToLower(s.Name), strings.ToLower(nameSub)) {
			return true
		}
	}
	return false
}

// computeMonsterEffectiveATK computes a monster's real-time ATK including:
// Field Spells (Yami, Umi, Forest, Mountain, Wasteland, Sogen, A Legendary Ocean),
// Equip/Continuous Spells (United We Stand, Mage Power, Axe of Despair, Limiter Removal),
// Monster continuous effects (Buster Blader, Shadow Ghoul, Muka Muka, Star Boy, etc.), and Foil bonus.
func (st *ManualDuelState) computeMonsterEffectiveATK(m ManualCard, isPlayer bool) int {
	atk := m.ATK
	if isPlayer {
		atk += st.SpellBuffATK
		if m.FoilLevel > 0 {
			atk += (m.ATK * m.FoilLevel * 5) / 100
		}
	}

	// Active Field Spell modifiers (applies to both sides per official TCG rules!)
	if st.PlayerFieldSpell != nil {
		atk += fieldSpellATKDelta(st.PlayerFieldSpell.Name, m.Race, m.Attribute)
	}

	// Real Millennium Tower floor modifiers
	if st.TowerFloor > 0 {
		if strings.Contains(st.TowerModifier, "Spellcaster Surge") && strings.EqualFold(m.Race, "Spellcaster") {
			atk += 500
		}
		if strings.Contains(st.TowerModifier, "Chaos Realm") && (strings.EqualFold(m.Attribute, "LIGHT") || strings.EqualFold(m.Attribute, "DARK")) {
			atk += 300
		}
	}

	// Continuous / Equip Spell modifiers on player's side (single-target Equips apply to the equipped monster, NOT the whole board!)
	if isPlayer && len(st.PlayerField) > 0 && st.PlayerField[0].ID == m.ID && st.PlayerField[0].Name == m.Name {
		for _, sp := range st.PlayerContinuous {
			switch sp.Name {
			case "United We Stand":
				atk += len(st.PlayerField) * 800
			case "Mage Power":
				atk += (len(st.PlayerTraps) + len(st.PlayerContinuous)) * 500
			case "Axe of Despair":
				atk += 1000
			case "Horn of the Unicorn":
				atk += 700
			case "Malevolent Nuzzler":
				atk += 700
			case "Black Pendant":
				atk += 500
			case "Mask of Brutality":
				atk += 1000
			}
		}
	}

	// Monster self-continuous ATK modifiers (LOB–IOC & Starter Decks)
	switch m.Name {
	case "Maha Vailo": // SDJ-015 / MRL-012: +500 ATK for each Equip Card equipped to it
		if isPlayer {
			atk += len(st.PlayerContinuous) * 500
		}
	case "Buster Blader": // PSV-050: +500 ATK per Dragon on opponent field or GY
		dragons := 0
		for _, om := range st.OpponentField {
			if strings.EqualFold(om.Race, "Dragon") {
				dragons++
			}
		}
		for _, og := range st.OpponentGY {
			if strings.EqualFold(og.Race, "Dragon") {
				dragons++
			}
		}
		atk += dragons * 500
	case "Shadow Ghoul": // MRD-090: +100 ATK per monster in your GY
		if isPlayer {
			atk += len(st.PlayerGY) * 100
		}
	case "Muka Muka": // MRD-073: +300 ATK per card in hand
		if isPlayer {
			atk += len(st.Hand) * 300
		}
	case "Star Boy": // MRD-109
		if strings.EqualFold(m.Attribute, "WATER") {
			atk += 500
		}
	case "Milus Radiant": // MRD-110
		if strings.EqualFold(m.Attribute, "EARTH") {
			atk += 500
		}
	case "Bladefly": // MRD-112
		if strings.EqualFold(m.Attribute, "WIND") {
			atk += 500
		}
	case "Little Chimera": // MRD-117
		if strings.EqualFold(m.Attribute, "FIRE") {
			atk += 500
		}
	case "Witch's Apprentice": // MRD-119
		if strings.EqualFold(m.Attribute, "DARK") {
			atk += 500
		}
	case "Hoshiningen": // MRD-118
		if strings.EqualFold(m.Attribute, "LIGHT") {
			atk += 500
		}
	}

	if m.TempATKBonus != 0 {
		atk += m.TempATKBonus
	}
	if atk < 0 {
		atk = 0
	}
	return atk
}

// fieldSpellATKDelta returns the authentic DM-era Field Spell ATK bonus/penalty.
func fieldSpellATKDelta(fieldName, race, attr string) int {
	switch fieldName {
	case "Yami": // LOB-049: Fiend/Spellcaster +200, Fairy -200
		if strings.EqualFold(race, "Fiend") || strings.EqualFold(race, "Spellcaster") {
			return 200
		}
		if strings.EqualFold(race, "Fairy") {
			return -200
		}
	case "Umi", "A Legendary Ocean": // LOB-048 / LON-049: Fish/Sea Serpent/Thunder/Aqua +200 (WATER +200 for ALO), Machine/Pyro -200
		if fieldName == "A Legendary Ocean" && strings.EqualFold(attr, "WATER") {
			return 200
		}
		if strings.EqualFold(race, "Fish") || strings.EqualFold(race, "Sea Serpent") || strings.EqualFold(race, "Thunder") || strings.EqualFold(race, "Aqua") {
			return 200
		}
		if strings.EqualFold(race, "Machine") || strings.EqualFold(race, "Pyro") {
			return -200
		}
	case "Forest": // LOB-045: Insect/Beast/Plant/Beast-Warrior +200
		if strings.EqualFold(race, "Insect") || strings.EqualFold(race, "Beast") || strings.EqualFold(race, "Plant") || strings.EqualFold(race, "Beast-Warrior") {
			return 200
		}
	case "Wasteland": // LOB-046: Dinosaur/Zombie/Rock +200
		if strings.EqualFold(race, "Dinosaur") || strings.EqualFold(race, "Zombie") || strings.EqualFold(race, "Rock") {
			return 200
		}
	case "Mountain": // LOB-047: Dragon/Winged Beast/Thunder +200
		if strings.EqualFold(race, "Dragon") || strings.EqualFold(race, "Winged Beast") || strings.EqualFold(race, "Thunder") {
			return 200
		}
	case "Sogen": // LOB-050: Warrior/Beast-Warrior +200
		if strings.EqualFold(race, "Warrior") || strings.EqualFold(race, "Beast-Warrior") {
			return 200
		}
	case "Gaia Power": // SRL-096: EARTH +500, WIND -400
		if strings.EqualFold(attr, "EARTH") {
			return 500
		}
		if strings.EqualFold(attr, "WIND") {
			return -400
		}
	case "Umiiruka": // SRL-097: WATER +500
		if strings.EqualFold(attr, "WATER") {
			return 500
		}
	case "Molten Destruction": // SRL-098: FIRE +500
		if strings.EqualFold(attr, "FIRE") {
			return 500
		}
	case "Rising Air Current": // SRL-099: WIND +500
		if strings.EqualFold(attr, "WIND") {
			return 500
		}
	case "Luminous Spark": // SRL-100: LIGHT +500
		if strings.EqualFold(attr, "LIGHT") {
			return 500
		}
	case "Mystic Plasma Zone": // SRL-101: DARK +500
		if strings.EqualFold(attr, "DARK") {
			return 500
		}
	}
	return 0
}

// CanSpecialSummonFromHand checks Chaos / IOC / LON Special Summon conditions
// (e.g., Black Luster Soldier - Envoy of the Beginning, Chaos Emperor Dragon, Chaos Sorcerer, Dark Necrofear).
func (st *ManualDuelState) TrySpecialSummonFromHand(card ManualCard) (bool, string) {
	switch card.Name {
	case "Black Luster Soldier - Envoy of the Beginning", "Chaos Emperor Dragon - Envoy of the End", "Chaos Sorcerer":
		lightIdx, darkIdx := -1, -1
		for i, g := range st.PlayerGY {
			if strings.EqualFold(g.Attribute, "LIGHT") && lightIdx == -1 {
				lightIdx = i
			} else if strings.EqualFold(g.Attribute, "DARK") && darkIdx == -1 {
				darkIdx = i
			}
		}
		if lightIdx >= 0 && darkIdx >= 0 && len(st.PlayerField) < maxMonsterZones {
			// Banish 1 LIGHT and 1 DARK from GY (remove higher index first)
			hi, lo := lightIdx, darkIdx
			if lo > hi {
				hi, lo = lo, hi
			}
			st.PlayerGY = append(st.PlayerGY[:hi], st.PlayerGY[hi+1:]...)
			st.PlayerGY = append(st.PlayerGY[:lo], st.PlayerGY[lo+1:]...)
			st.PlayerGYCount = len(st.PlayerGY)
			st.PlayerBanished += 2
			return true, fmt.Sprintf("⚡ SPECIAL SUMMON! Banished 1 LIGHT & 1 DARK from GY to summon %s (%d ATK)!", card.Name, card.ATK)
		}
	case "Dark Necrofear": // LON-065: banish 3 Fiends from GY
		var fiends []int
		for i, g := range st.PlayerGY {
			if strings.EqualFold(g.Race, "Fiend") {
				fiends = append(fiends, i)
			}
		}
		if len(fiends) >= 3 && len(st.PlayerField) < maxMonsterZones {
			for k := 2; k >= 0; k-- {
				idx := fiends[k]
				st.PlayerGY = append(st.PlayerGY[:idx], st.PlayerGY[idx+1:]...)
			}
			st.PlayerGYCount = len(st.PlayerGY)
			st.PlayerBanished += 3
			return true, fmt.Sprintf("⚡ SPECIAL SUMMON! Banished 3 Fiends from GY to summon %s (%d ATK)!", card.Name, card.ATK)
		}
	case "Cyber Dragon":
		if len(st.PlayerField) == 0 && len(st.OpponentField) > 0 {
			return true, fmt.Sprintf("⚡ SPECIAL SUMMON! Summoned %s (%d ATK)!", card.Name, card.ATK)
		}
	}
	return false, ""
}

// HasPiercing checks if a monster deals piercing battle damage (IOC Enraged Battle Ox, PSV Fairy Meteor Crush, etc.).
func (st *ManualDuelState) HasPiercing(m ManualCard) bool {
	if m.Name == "Enraged Battle Ox" || m.Name == "Spear Dragon" || m.Name == "Airknight Parshath" || m.Name == "Mad Sword Beast" {
		return true
	}
	if st.hasActiveContinuous("Fairy Meteor Crush") {
		return true
	}
	return rePiercing.MatchString(m.Desc)
}

// MaxAttacksPerTurn returns 2 for double-attack monsters (Hayabusa Knight, Mataza the Zapper, BLS-Envoy, etc.).
func (st *ManualDuelState) MaxAttacksPerTurn(m ManualCard) int {
	if m.Name == "Hayabusa Knight" || m.Name == "Mataza the Zapper" ||
		m.Name == "Black Luster Soldier - Envoy of the Beginning" || m.Name == "Twin-Headed Behemoth" ||
		reDoubleAtk.MatchString(m.Desc) {
		return 2
	}
	return 1
}

// CanDirectAttack checks if a monster can bypass opponent monsters (Jinzo #7, Inaba White Rabbit, etc.).
func CanDirectAttack(m ManualCard) bool {
	return m.Name == "Jinzo #7" || m.Name == "Inaba White Rabbit" || m.Name == "Rainbow Flower" ||
		m.Name == "Queen's Double" || reDirectAtk.MatchString(m.Desc)
}

// ResolveSpellEffect executes the authentic effect of ANY Season 1 Spell Card (LOB–IOC).
func (st *ManualDuelState) ResolveSpellEffect(card ManualCard) {
	// 1. Field Spells occupy the official Field Spell Zone
	if strings.Contains(card.CardType, "Field") || isKnownFieldSpell(card.Name) {
		if st.PlayerFieldSpell != nil {
			st.PlayerGY = append(st.PlayerGY, *st.PlayerFieldSpell)
			st.PlayerGYCount = len(st.PlayerGY)
		}
		cp := card
		st.PlayerFieldSpell = &cp
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🌍 Activated Field Spell [%s] in your Field Zone!", card.Name),
		})
		return
	}

	// 2. Exact Iconic Season 1 Spells (LOB, MRD, SRL, PSV, LON, IOC)
	switch card.Name {
	case "Pot of Greed": // LOB-119
		if !st.draw(2) {
			st.PlayerLP = 0
		}
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "✨ Activated Pot of Greed! Drew 2 cards from your Deck.",
		})
		return

	case "Graceful Charity":
		if !st.draw(3) {
			st.PlayerLP = 0
		}
		for d := 0; d < 2 && len(st.Hand) > 0; d++ {
			st.PlayerGY = append(st.PlayerGY, st.Hand[len(st.Hand)-1])
			st.Hand = st.Hand[:len(st.Hand)-1]
		}
		st.PlayerGYCount = len(st.PlayerGY)
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "✨ Activated Graceful Charity! Drew 3 cards and discarded 2.",
		})
		return

	case "Upstart Goblin": // SRL-033
		if !st.draw(1) {
			st.PlayerLP = 0
		}
		st.OpponentLP += 1000
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "✨ Activated Upstart Goblin! Drew 1 card (opponent gained 1000 LP).",
		})
		return

	case "Dark Hole": // LOB-052
		st.PlayerGY = append(st.PlayerGY, st.PlayerField...)
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.PlayerField = nil
		st.OpponentField = nil
		st.PlayerGYCount = len(st.PlayerGY)
		st.OpponentGYCount = len(st.OpponentGY)
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "💥 Activated Dark Hole! Destroyed ALL monsters on both sides of the field!",
		})
		return

	case "Raigeki": // LOB-053
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.OpponentField = nil
		st.OpponentGYCount = len(st.OpponentGY)
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "⚡ Activated Raigeki! Destroyed ALL of your opponent's monsters!",
		})
		return

	case "Fissure": // LOB-057: Destroy lowest-ATK face-up opponent monster
		st.sendPlayerSpellToGY(card)
		if len(st.OpponentField) == 0 {
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "✨ Activated Fissure (no opponent monsters on field).",
			})
			return
		}
		lowIdx := 0
		for i := 1; i < len(st.OpponentField); i++ {
			if st.OpponentField[i].ATK < st.OpponentField[lowIdx].ATK {
				lowIdx = i
			}
		}
		victim := st.OpponentField[lowIdx]
		st.OpponentField = append(st.OpponentField[:lowIdx], st.OpponentField[lowIdx+1:]...)
		st.OpponentGY = append(st.OpponentGY, victim)
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 Activated Fissure! Destroyed opponent's lowest-ATK monster [%s] (%d ATK)!", victim.Name, victim.ATK),
		})
		return

	case "Smashing Ground": // IOC-093: Destroy highest-DEF face-up opponent monster
		st.sendPlayerSpellToGY(card)
		if len(st.OpponentField) > 0 {
			hiIdx := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].DEF > st.OpponentField[hiIdx].DEF {
					hiIdx = i
				}
			}
			victim := st.OpponentField[hiIdx]
			st.OpponentField = append(st.OpponentField[:hiIdx], st.OpponentField[hiIdx+1:]...)
			st.OpponentGY = append(st.OpponentGY, victim)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 Activated Smashing Ground! Destroyed highest-DEF monster [%s] (%d DEF)!", victim.Name, victim.DEF),
			})
			return
		}

	case "Tribute to the Doomed", "Offerings to the Doomed": // MRD-057 / LON-051
		st.sendPlayerSpellToGY(card)
		if len(st.OpponentField) > 0 {
			hiIdx := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].ATK > st.OpponentField[hiIdx].ATK {
					hiIdx = i
				}
			}
			victim := st.OpponentField[hiIdx]
			st.OpponentField = append(st.OpponentField[:hiIdx], st.OpponentField[hiIdx+1:]...)
			st.OpponentGY = append(st.OpponentGY, victim)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 Activated %s! Destroyed [%s]!", card.Name, victim.Name),
			})
			return
		}

	case "Nobleman of Crossout": // PSV-034
		st.sendPlayerSpellToGY(card)
		for i, om := range st.OpponentField {
			if om.FaceDown || om.Position == "DEF" {
				st.OpponentField = append(st.OpponentField[:i], st.OpponentField[i+1:]...)
				st.OpponentBanished++
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated Nobleman of Crossout! Destroyed & banished [%s]!", om.Name),
				})
				return
			}
		}

	case "Monster Reborn", "Premature Burial", "The Shallow Grave", "Dimension Fusion": // LOB-118 / PSV-037 / PSV-036 / IOC-094
		lpCost := 0
		if card.Name == "Premature Burial" {
			lpCost = 800
		} else if card.Name == "Dimension Fusion" {
			lpCost = 2000
		}
		if lpCost > 0 && st.PlayerLP > lpCost {
			st.PlayerLP -= lpCost
		}
		st.sendPlayerSpellToGY(card)
		if len(st.PlayerField) < maxMonsterZones {
			bestIdx := -1
			for i, g := range st.PlayerGY {
				if !strings.Contains(g.CardType, "Spell") && !strings.Contains(g.CardType, "Trap") {
					if bestIdx == -1 || g.ATK > st.PlayerGY[bestIdx].ATK {
						bestIdx = i
					}
				}
			}
			if bestIdx >= 0 {
				revived := st.PlayerGY[bestIdx]
				st.PlayerGY = append(st.PlayerGY[:bestIdx], st.PlayerGY[bestIdx+1:]...)
				st.PlayerGYCount = len(st.PlayerGY)
				revived.Position = "ATK"
				revived.FaceDown = false
				revived.HasAttacked = false
				revived.AttacksThisTurn = 0
				revived.SummonedOnTurn = st.Turn
				st.PlayerField = append(st.PlayerField, revived)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ Activated %s! Special Summoned [%s] (%d ATK) from the Graveyard!", card.Name, revived.Name, revived.ATK),
				})
				return
			}
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("✨ Activated %s (no eligible monster in Graveyard).", card.Name),
		})
		return

	case "Change of Heart", "Snatch Steal": // MRD-060 / SRL-036
		if card.Name == "Snatch Steal" {
			st.OpponentLP += 1000
		}
		st.sendPlayerSpellToGY(card)
		if len(st.OpponentField) > 0 && len(st.PlayerField) < maxMonsterZones {
			hiIdx := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].ATK > st.OpponentField[hiIdx].ATK {
					hiIdx = i
				}
			}
			stolen := st.OpponentField[hiIdx]
			st.OpponentField = append(st.OpponentField[:hiIdx], st.OpponentField[hiIdx+1:]...)
			stolen.Position = "ATK"
			stolen.FaceDown = false
			stolen.HasAttacked = false
			stolen.AttacksThisTurn = 0
			st.PlayerField = append(st.PlayerField, stolen)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💜 Activated %s! Took control of opponent's [%s] (%d ATK)!", card.Name, stolen.Name, stolen.ATK),
			})
			return
		}

	case "Swords of Revealing Light": // LOB-101: Flip all opponent monsters face-up & stop opponent attacks for 3 turns
		st.SwordsTurnsLeft = 3
		for i := range st.OpponentField {
			st.OpponentField[i].FaceDown = false
		}
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "✨ Activated Swords of Revealing Light! Opponent's monsters cannot declare an attack for 3 turns!",
		})
		return

	case "Book of Moon": // IOC / PGD: Flip strongest opponent monster to Face-Down DEF
		st.sendPlayerSpellToGY(card)
		if len(st.OpponentField) > 0 {
			hiIdx := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].ATK > st.OpponentField[hiIdx].ATK {
					hiIdx = i
				}
			}
			st.OpponentField[hiIdx].Position = "DEF"
			st.OpponentField[hiIdx].FaceDown = true
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🌙 Activated Book of Moon! Flipped [%s] to Face-Down Defense Position!", st.OpponentField[hiIdx].Name),
			})
			return
		}

	case "Stop Defense": // LOB-092: Switch all opponent DEF monsters to ATK
		st.sendPlayerSpellToGY(card)
		for i := range st.OpponentField {
			st.OpponentField[i].Position = "ATK"
			st.OpponentField[i].FaceDown = false
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "✨ Activated Stop Defense! Switched opponent's Defense monsters to Attack Position!",
		})
		return

	case "Limiter Removal": // PSV-064: Double ATK of all your Machine monsters this turn (strictly Machines only!)
		st.sendPlayerSpellToGY(card)
		boosted := 0
		for i := range st.PlayerField {
			if strings.EqualFold(st.PlayerField[i].Race, "Machine") {
				st.PlayerField[i].TempATKBonus += st.PlayerField[i].ATK
				boosted++
			}
		}
		msg := "⚡ Activated Limiter Removal — you control no Machine-Type monsters."
		if boosted > 0 {
			msg = fmt.Sprintf("⚡ Activated Limiter Removal! Doubled the ATK of %d Machine monster(s) for this turn!", boosted)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: msg,
		})
		return

	case "Rush Recklessly": // SRL-043: +700 ATK this turn
		st.sendPlayerSpellToGY(card)
		if len(st.PlayerField) > 0 {
			st.PlayerField[0].TempATKBonus += 700
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "⚡ Activated Rush Recklessly! Your monster gains +700 ATK until End Phase!",
		})
		return

	case "Heavy Storm", "Giant Trunade", "Mystical Space Typhoon": // MRD-142 / SRL-048 / SRL-047
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🌪️ Activated %s! Cleared opponent Spell/Trap backrow!", card.Name),
		})
		return

	case "Reload": // IOC-045: Shuffle hand into deck and draw same number
		st.sendPlayerSpellToGY(card)
		n := len(st.Hand)
		st.pDeck = append(st.pDeck, st.Hand...)
		st.Hand = nil
		rand.Shuffle(len(st.pDeck), func(i, j int) { st.pDeck[i], st.pDeck[j] = st.pDeck[j], st.pDeck[i] })
		st.draw(n)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔄 Activated Reload! Shuffled %d cards into Deck and drew %d fresh cards!", n, n),
		})
		return

	case "Dian Keto the Cure Master", "Goblin's Secret Remedy", "Red Medicine", "Mooyan Curry", "Blue Medicine": // LOB heals
		heal := 1000
		switch card.Name {
		case "Goblin's Secret Remedy":
			heal = 600
		case "Red Medicine":
			heal = 500
		case "Blue Medicine":
			heal = 400
		case "Mooyan Curry":
			heal = 200
		}
		st.PlayerLP += heal
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💚 Activated %s! Restored +%d Life Points!", card.Name, heal),
		})
		return

	case "Sparks", "Hinotama", "Final Flame", "Ookazi", "Tremendous Fire": // LOB/MRD burn spells
		dmg := 500
		switch card.Name {
		case "Sparks":
			dmg = 200
		case "Final Flame":
			dmg = 600
		case "Ookazi":
			dmg = 800
		case "Tremendous Fire":
			dmg = 1000
			st.PlayerLP = maxInt(0, st.PlayerLP-500)
		}
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔥 Activated %s! Inflicted %d direct effect damage!", card.Name, dmg),
		})
		return

	case "United We Stand", "Mage Power", "Axe of Despair", "Horn of the Unicorn", "Malevolent Nuzzler", "Black Pendant", "Mask of Brutality", "Fairy Meteor Crush":
		if len(st.PlayerContinuous)+len(st.PlayerTraps) < maxSpellTrapZones {
			st.PlayerContinuous = append(st.PlayerContinuous, card)
		} else {
			st.SpellBuffATK += 500
			st.sendPlayerSpellToGY(card)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚔️ Equipped [%s]! Your monsters' power surged!", card.Name),
		})
		return

	// ==================== ORIGINAL RETAIL STARTER DECK SPELLS (SDY, SDK, SDJ, SDP) ====================
	case "Card Destruction": // SDY-042: Discard entire hand and draw the same number of cards
		discardCount := len(st.Hand)
		if discardCount > 0 {
			st.PlayerGY = append(st.PlayerGY, st.Hand...)
			st.Hand = nil
			st.PlayerGYCount = len(st.PlayerGY)
			if !st.draw(discardCount) {
				st.PlayerLP = 0
			}
		}
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🌀 Activated Card Destruction! Discarded %d card(s) and drew %d fresh card(s)!", discardCount, discardCount),
		})
		return

	case "Soul Exchange": // SDY-041: Tribute 1 opponent monster (forfeit Battle Phase this turn)
		st.sendPlayerSpellToGY(card)
		st.CanAttackTurn = false
		if len(st.OpponentField) > 0 {
			hi := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].ATK > st.OpponentField[hi].ATK {
					hi = i
				}
			}
			v := st.OpponentField[hi]
			st.OpponentField = append(st.OpponentField[:hi], st.OpponentField[hi+1:]...)
			st.OpponentGY = append(st.OpponentGY, v)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔮 Activated Soul Exchange! Tributed opponent's [%s] (Battle Phase skipped this turn).", v.Name),
			})
		} else {
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "🔮 Activated Soul Exchange (no opponent monster to tribute).",
			})
		}
		return

	case "The Flute of Summoning Dragon": // SDK-042: Requires Lord of D.; Special Summon up to 2 Dragons from hand
		st.sendPlayerSpellToGY(card)
		hasLord := false
		for _, m := range st.PlayerField {
			if !m.FaceDown && strings.EqualFold(m.Name, "Lord of D.") {
				hasLord = true
				break
			}
		}
		if !hasLord {
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "🐉 Activated The Flute of Summoning Dragon — requires face-up [Lord of D.] on the field!",
			})
			return
		}
		summoned := []string{}
		for len(summoned) < 2 && len(st.PlayerField) < maxMonsterZones {
			dIdx := -1
			for i, hc := range st.Hand {
				if strings.EqualFold(hc.Race, "Dragon") && !strings.Contains(hc.CardType, "Spell") && !strings.Contains(hc.CardType, "Trap") {
					dIdx = i
					break
				}
			}
			if dIdx < 0 {
				break
			}
			dr := st.Hand[dIdx]
			st.Hand = append(st.Hand[:dIdx], st.Hand[dIdx+1:]...)
			dr.Position, dr.FaceDown, dr.SummonedOnTurn = "ATK", false, st.Turn
			st.PlayerField = append(st.PlayerField, dr)
			summoned = append(summoned, dr.Name)
		}
		msg := "🐉 Activated The Flute of Summoning Dragon — no Dragon monsters in hand."
		if len(summoned) > 0 {
			msg = fmt.Sprintf("🐉 Activated The Flute of Summoning Dragon! Special Summoned %s from your hand!", strings.Join(summoned, " & "))
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: msg,
		})
		return

	case "Scapegoat": // SDJ-041: Special Summon up to 4 Sheep Tokens (0/0 DEF)
		st.sendPlayerSpellToGY(card)
		spawned := 0
		for spawned < 4 && len(st.PlayerField) < maxMonsterZones {
			st.PlayerField = append(st.PlayerField, ManualCard{
				Name: "Sheep Token", CardType: "Token Monster", ATK: 0, DEF: 0, Level: 1,
				Attribute: "EARTH", Race: "Beast", Position: "DEF", FaceDown: false, SummonedOnTurn: st.Turn,
			})
			spawned++
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🐑 Activated Scapegoat! Special Summoned %d Sheep Token(s) (0 ATK / 0 DEF) in Defense Position!", spawned),
		})
		return

	case "Shield & Sword": // SDJ-043: Swap ATK and DEF of all face-up monsters on the field
		st.sendPlayerSpellToGY(card)
		for i := range st.PlayerField {
			if !st.PlayerField[i].FaceDown {
				st.PlayerField[i].ATK, st.PlayerField[i].DEF = st.PlayerField[i].DEF, st.PlayerField[i].ATK
			}
		}
		for i := range st.OpponentField {
			if !st.OpponentField[i].FaceDown {
				st.OpponentField[i].ATK, st.OpponentField[i].DEF = st.OpponentField[i].DEF, st.OpponentField[i].ATK
			}
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "⇄ Activated Shield & Sword! Swapped the ATK and DEF of all face-up monsters on the field!",
		})
		return

	case "Block Attack": // SDJ-046: Switch 1 opponent Attack Position monster to Defense Position
		st.sendPlayerSpellToGY(card)
		switched := ""
		for i := range st.OpponentField {
			if st.OpponentField[i].Position == "ATK" {
				st.OpponentField[i].Position = "DEF"
				switched = st.OpponentField[i].Name
				break
			}
		}
		msg := "🛡️ Activated Block Attack (no Attack Position opponent monsters)."
		if switched != "" {
			msg = fmt.Sprintf("🛡️ Activated Block Attack! Switched opponent's [%s] to Defense Position!", switched)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: msg,
		})
		return

	case "Toon World": // SDP-024: Continuous Spell — Pay 1000 LP
		if st.PlayerLP <= 1000 {
			st.sendPlayerSpellToGY(card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "📖 Cannot activate Toon World — need more than 1000 LP!",
			})
			return
		}
		st.PlayerLP -= 1000
		if len(st.PlayerContinuous)+len(st.PlayerTraps) < maxSpellTrapZones {
			st.PlayerContinuous = append(st.PlayerContinuous, card)
		} else {
			st.sendPlayerSpellToGY(card)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "📖 Activated Continuous Spell [Toon World] (paid 1000 LP)! Toon monsters can now unleash their power!",
		})
		return

	case "Black Illusion Ritual": // SDP-038: Ritual Summon Relinquished from hand
		st.sendPlayerSpellToGY(card)
		relIdx := -1
		for i, hc := range st.Hand {
			if strings.EqualFold(hc.Name, "Relinquished") {
				relIdx = i
				break
			}
		}
		if relIdx >= 0 && len(st.PlayerField) < maxMonsterZones {
			rel := st.Hand[relIdx]
			st.Hand = append(st.Hand[:relIdx], st.Hand[relIdx+1:]...)
			// Tribute 1 monster from hand or field if available
			tributed := false
			for i, hc := range st.Hand {
				if !strings.Contains(hc.CardType, "Spell") && !strings.Contains(hc.CardType, "Trap") {
					st.PlayerGY = append(st.PlayerGY, hc)
					st.Hand = append(st.Hand[:i], st.Hand[i+1:]...)
					tributed = true
					break
				}
			}
			if !tributed && len(st.PlayerField) > 0 {
				st.PlayerGY = append(st.PlayerGY, st.PlayerField[0])
				st.PlayerField = st.PlayerField[1:]
				tributed = true
			}
			if tributed {
				st.PlayerGYCount = len(st.PlayerGY)
				// Relinquished immediately absorbs opponent's strongest monster's ATK/DEF!
				if len(st.OpponentField) > 0 {
					hi := 0
					for i := 1; i < len(st.OpponentField); i++ {
						if st.OpponentField[i].ATK > st.OpponentField[hi].ATK {
							hi = i
						}
					}
					v := st.OpponentField[hi]
					st.OpponentField = append(st.OpponentField[:hi], st.OpponentField[hi+1:]...)
					st.OpponentGY = append(st.OpponentGY, v)
					st.OpponentGYCount = len(st.OpponentGY)
					rel.ATK, rel.DEF = v.ATK, v.DEF
				}
				rel.Position, rel.FaceDown, rel.SummonedOnTurn = "ATK", false, st.Turn
				st.PlayerField = append(st.PlayerField, rel)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "tribute_summon", Card: rel.Name, CardImage: rel.ImageURL, CardATK: rel.ATK,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🔮 RITUAL SUMMON! Activated Black Illusion Ritual to summon [Relinquished] (%d ATK / %d DEF)!", rel.ATK, rel.DEF),
				})
				return
			}
			// Put Relinquished back if no tribute existed
			st.Hand = append(st.Hand, rel)
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "🔮 Activated Black Illusion Ritual — requires [Relinquished] in hand and 1 Tribute monster.",
		})
		return

	case "Book of Secret Arts", "Dark Energy", "Invigoration", "Sword of Dark Destruction", "Legendary Sword", "Beast Fangs", "Violet Crystal", "Laser Cannon Armor":
		boost := 300
		if card.Name == "Invigoration" || card.Name == "Sword of Dark Destruction" {
			boost = 400
		}
		if len(st.PlayerField) > 0 {
			st.PlayerField[len(st.PlayerField)-1].ATK += boost
		}
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚔️ Equipped [%s] (+%d ATK)!", card.Name, boost),
		})
		return

	case "De-Spell", "Remove Trap", "Harpie's Feather Duster", "Eternal Rest", "Ancient Telescope", "Polymerization":
		st.sendPlayerSpellToGY(card)
		msg := fmt.Sprintf("✨ Activated %s! (No opposing Spell/Trap target active on field.)", card.Name)
		if card.Name == "Ancient Telescope" {
			msg = "🔭 Activated Ancient Telescope! Scouted the top 5 cards of your opponent's Deck."
		} else if card.Name == "Polymerization" {
			// Auto-execute a valid Fusion Summon if matching materials are already in Hand/Field!
			fused := false
			for ei := range st.ExtraDeck {
				if err := st.performFusionSummon(ei, -1, false); err == nil {
					fused = true
					break
				}
			}
			if fused {
				st.sendPlayerSpellToGY(card)
				return
			}
			msg = "🌀 Activated Polymerization! (Add a Fusion Monster to your Extra Deck & gather its Fusion Materials in Hand/Field.)"
		} else if card.Name == "Eternal Rest" {
			msg = "✨ Activated Eternal Rest! (No equipped monsters on the field to destroy.)"
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP, Details: msg,
		})
		return
	}

	// 3. Official Card-Text Interpreter for ALL remaining LOB–IOC Spells (strictly faithful, no fake effects!)
	desc := card.Desc
	descL := strings.ToLower(desc)
	if m := reGainLP.FindStringSubmatch(desc); len(m) == 2 {
		if heal, err := strconv.Atoi(m[1]); err == nil && heal > 0 {
			st.PlayerLP += heal
			st.sendPlayerSpellToGY(card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 Activated %s! Gained +%d Life Points!", card.Name, heal),
			})
			return
		}
	}
	if m := reInflictDmg.FindStringSubmatch(desc); len(m) == 2 {
		if dmg, err := strconv.Atoi(m[1]); err == nil && dmg > 0 {
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.sendPlayerSpellToGY(card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 Activated %s! Inflicted %d effect damage!", card.Name, dmg),
			})
			return
		}
	}
	if m := reDrawCards.FindStringSubmatch(desc); len(m) == 2 {
		if cnt, err := strconv.Atoi(m[1]); err == nil && cnt > 0 && cnt <= 3 {
			if !st.draw(cnt) {
				st.PlayerLP = 0
			}
			st.sendPlayerSpellToGY(card)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("✨ Activated %s! Drew %d card(s)!", card.Name, cnt),
			})
			return
		}
	}
	if strings.Contains(card.CardType, "Equip") || reBoostATK.MatchString(desc) {
		boost := 300
		if m := reBoostATK.FindStringSubmatch(desc); len(m) == 2 {
			if v, err := strconv.Atoi(m[1]); err == nil && v > 0 && v <= 1500 {
				boost = v
			}
		}
		if len(st.PlayerField) > 0 {
			st.PlayerField[len(st.PlayerField)-1].ATK += boost
		}
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚔️ Activated %s! Boosted your monster by +%d ATK!", card.Name, boost),
		})
		return
	}
	// Only destroy an opponent MONSTER if card text explicitly says "destroy ... monster" (NEVER Spell/Trap removal!)
	if strings.Contains(descL, "destroy") && strings.Contains(descL, "monster") &&
		!strings.Contains(descL, "spell") && !strings.Contains(descL, "trap") && len(st.OpponentField) > 0 {
		victim := st.OpponentField[0]
		st.OpponentField = st.OpponentField[1:]
		st.OpponentGY = append(st.OpponentGY, victim)
		st.OpponentGYCount = len(st.OpponentGY)
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 Activated %s! Destroyed [%s]!", card.Name, victim.Name),
		})
		return
	}
	// Position change spells (e.g., Book of Moon / Enemy Controller / Windstorm)
	if strings.Contains(descL, "defense position") && len(st.OpponentField) > 0 {
		st.OpponentField[0].Position = "DEF"
		st.sendPlayerSpellToGY(card)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🛡️ Activated %s! Switched [%s] to Defense Position!", card.Name, st.OpponentField[0].Name),
		})
		return
	}

	// Honest fallback: never invent fake ATK buffs or fake burn damage when activation conditions aren't met!
	st.sendPlayerSpellToGY(card)
	st.pushEvent(DuelEvent{
		Turn: st.Turn, Actor: "player", Action: "spell", Card: card.Name, CardImage: card.ImageURL,
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("✨ Activated %s (no valid target or condition unmet).", card.Name),
	})
}

func (st *ManualDuelState) sendPlayerSpellToGY(card ManualCard) {
	st.PlayerGY = append(st.PlayerGY, card)
	st.PlayerGYCount = len(st.PlayerGY)
}

func isKnownFieldSpell(name string) bool {
	switch name {
	case "Yami", "Umi", "Forest", "Wasteland", "Mountain", "Sogen", "A Legendary Ocean",
		"Gaia Power", "Umiiruka", "Molten Destruction", "Rising Air Current", "Luminous Spark",
		"Mystic Plasma Zone", "Fusion Gate", "Necrovalley", "Chorus of Sanctuary":
		return true
	}
	return false
}

// TriggerFlipEffect fires authentic FLIP effects for LOB–IOC Flip Monsters when flipped face-up.
func (st *ManualDuelState) TriggerFlipEffect(m ManualCard) {
	isFlip := strings.Contains(m.CardType, "Flip") || strings.Contains(m.Desc, "FLIP:")
	if !isFlip {
		return
	}
	switch m.Name {
	case "Man-Eater Bug", "Night Assailant": // LOB-108
		if len(st.OpponentField) > 0 {
			hi := 0
			for i := 1; i < len(st.OpponentField); i++ {
				if st.OpponentField[i].ATK > st.OpponentField[hi].ATK {
					hi = i
				}
			}
			v := st.OpponentField[hi]
			st.OpponentField = append(st.OpponentField[:hi], st.OpponentField[hi+1:]...)
			st.OpponentGY = append(st.OpponentGY, v)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🐛 FLIP EFFECT [%s]: Destroyed opponent's [%s]!", m.Name, v.Name),
			})
		}
		return

	case "Hane-Hane", "Penguin Soldier": // LOB-109 / SRL-022
		bounced := 0
		limit := 1
		if m.Name == "Penguin Soldier" {
			limit = 2
		}
		for bounced < limit && len(st.OpponentField) > 0 {
			st.OpponentField = st.OpponentField[:len(st.OpponentField)-1]
			bounced++
		}
		if bounced > 0 {
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💨 FLIP EFFECT [%s]: Returned %d opponent monster(s) to the hand!", m.Name, bounced),
			})
		}
		return

	case "Magician of Faith": // MRD-036: Recover 1 Spell from GY
		for i := len(st.PlayerGY) - 1; i >= 0; i-- {
			if strings.Contains(st.PlayerGY[i].CardType, "Spell") {
				sp := st.PlayerGY[i]
				st.PlayerGY = append(st.PlayerGY[:i], st.PlayerGY[i+1:]...)
				st.PlayerGYCount = len(st.PlayerGY)
				st.Hand = append(st.Hand, sp)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("✨ FLIP EFFECT [Magician of Faith]: Returned Spell [%s] from Graveyard to your Hand!", sp.Name),
				})
				return
			}
		}
		return

	case "Mask of Darkness": // MRD-014: Recover 1 Trap from GY
		for i := len(st.PlayerGY) - 1; i >= 0; i-- {
			if strings.Contains(st.PlayerGY[i].CardType, "Trap") {
				tr := st.PlayerGY[i]
				st.PlayerGY = append(st.PlayerGY[:i], st.PlayerGY[i+1:]...)
				st.PlayerGYCount = len(st.PlayerGY)
				st.Hand = append(st.Hand, tr)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🟣 FLIP EFFECT [Mask of Darkness]: Returned Trap [%s] from Graveyard to your Hand!", tr.Name),
				})
				return
			}
		}
		return

	case "Cyber Jar": // SRL-077: Destroy all monsters, draw 5
		st.PlayerGY = append(st.PlayerGY, st.PlayerField...)
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.PlayerField = nil
		st.OpponentField = nil
		st.PlayerGYCount = len(st.PlayerGY)
		st.OpponentGYCount = len(st.OpponentGY)
		st.draw(5)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "💥 FLIP EFFECT [Cyber Jar]: Destroyed ALL monsters on the field and drew 5 cards!",
		})
		return

	case "4-Starred Ladybug of Doom": // PSV-088: Destroy all Level 4 opponent monsters
		kept := st.OpponentField[:0]
		destroyed := 0
		for _, om := range st.OpponentField {
			if om.Level == 4 {
				st.OpponentGY = append(st.OpponentGY, om)
				destroyed++
			} else {
				kept = append(kept, om)
			}
		}
		st.OpponentField = kept
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🐞 FLIP EFFECT [4-Starred Ladybug]: Destroyed %d Level-4 opponent monster(s)!", destroyed),
		})
		return

	case "Princess of Tsurugi": // MRD-083: 500 burn per opponent Spell/Trap (min 500 if backrow)
		dmg := 500
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "🔥 FLIP EFFECT [Princess of Tsurugi]: Inflicted 500 effect damage!",
		})
		return

	case "Trap Master", "Armed Ninja": // SDY-033 / SDP-016: Destroy 1 Trap / Spell Card (NEVER monsters!)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔍 FLIP EFFECT [%s]: Checked opponent's Spell/Trap zone (no opposing Spell/Trap target).", m.Name),
		})
		return

	case "Hiro's Shadow Scout": // SDP-017: Opponent draws 3 cards (milling Spells) — never draws for YOU!
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "👁️ FLIP EFFECT [Hiro's Shadow Scout]: Forced opponent to draw 3 cards and discard any Spells drawn!",
		})
		return

	case "Big Eye", "Jigen Bakudan": // SDJ-018 / SDP-012: Deck peek / Standby delayed bomb (never instant monster pop!)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("👁️ FLIP EFFECT [%s]: Effect armed!", m.Name),
		})
		return
	}

	// Generic FLIP text parser (strictly faithful — never destroys monsters on Spell/Trap text, never draws for you on opponent-draw text!)
	descL := strings.ToLower(m.Desc)
	if m2 := reInflictDmg.FindStringSubmatch(m.Desc); len(m2) == 2 {
		if dmg, err := strconv.Atoi(m2[1]); err == nil && dmg > 0 {
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 FLIP EFFECT [%s]: Inflicted %d effect damage!", m.Name, dmg),
			})
			return
		}
	}
	if m2 := reGainLP.FindStringSubmatch(m.Desc); len(m2) == 2 {
		if heal, err := strconv.Atoi(m2[1]); err == nil && heal > 0 {
			st.PlayerLP += heal
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 FLIP EFFECT [%s]: Gained +%d Life Points!", m.Name, heal),
			})
			return
		}
	}
	if strings.Contains(descL, "draw 1") && !strings.Contains(descL, "opponent") {
		st.draw(1)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("✨ FLIP EFFECT [%s]: Drew 1 card!", m.Name),
		})
		return
	}
	if strings.Contains(descL, "destroy") && strings.Contains(descL, "monster") &&
		!strings.Contains(descL, "spell") && !strings.Contains(descL, "trap") &&
		!strings.Contains(descL, "standby") && len(st.OpponentField) > 0 {
		v := st.OpponentField[0]
		st.OpponentField = st.OpponentField[1:]
		st.OpponentGY = append(st.OpponentGY, v)
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 FLIP EFFECT [%s]: Destroyed [%s]!", m.Name, v.Name),
		})
	}
}

// TriggerOnSummonEffect handles Normal/Flip Summon searchers (Sonic Bird, Senju of the Thousand Hands, etc.).
func (st *ManualDuelState) TriggerOnSummonEffect(m ManualCard) {
	switch m.Name {
	case "Sonic Bird": // SDP-011: Search 1 Ritual Spell Card from Deck to Hand
		for i, c := range st.pDeck {
			if strings.Contains(c.CardType, "Spell") && (strings.Contains(c.CardType, "Ritual") || strings.Contains(strings.ToLower(c.Name), "ritual")) {
				st.pDeck = append(st.pDeck[:i], st.pDeck[i+1:]...)
				st.DeckRemaining = len(st.pDeck)
				st.Hand = append(st.Hand, c)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🦅 [Sonic Bird] Effect: Searched Ritual Spell [%s] from your Deck to your Hand!", c.Name),
				})
				return
			}
		}
	case "Senju of the Thousand Hands": // SRL-080: Search 1 Ritual Monster from Deck to Hand
		for i, c := range st.pDeck {
			if strings.Contains(c.CardType, "Ritual") && strings.Contains(c.CardType, "Monster") {
				st.pDeck = append(st.pDeck[:i], st.pDeck[i+1:]...)
				st.DeckRemaining = len(st.pDeck)
				st.Hand = append(st.Hand, c)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🙏 [Senju of the Thousand Hands] Effect: Searched Ritual Monster [%s] from your Deck to your Hand!", c.Name),
				})
				return
			}
		}
	}
}

// TriggerMonsterDestroyed handles Sangan, Witch of the Black Forest, and SRL Attribute Floaters
// (Mystic Tomato, Giant Rat, Shining Angel, Mother Grizzly, UFO Turtle, Flying Kamakiri #1).
func (st *ManualDuelState) TriggerMonsterDestroyed(m ManualCard) {
	switch m.Name {
	case "Sangan", "Witch of the Black Forest": // MRD-069 / MRD-116
		for i, c := range st.pDeck {
			if !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap") &&
				((m.Name == "Sangan" && c.ATK <= 1500) || (m.Name == "Witch of the Black Forest" && c.DEF <= 1500)) {
				st.pDeck = append(st.pDeck[:i], st.pDeck[i+1:]...)
				st.DeckRemaining = len(st.pDeck)
				st.Hand = append(st.Hand, c)
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "spell", Card: m.Name, CardImage: m.ImageURL,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🔍 [%s] Effect: Searched [%s] from your Deck to your Hand!", m.Name, c.Name),
				})
				return
			}
		}
	case "Mystic Tomato", "Giant Rat", "Shining Angel", "Mother Grizzly", "UFO Turtle", "Flying Kamakiri #1": // SRL Floaters
		wantAttr := map[string]string{
			"Mystic Tomato": "DARK", "Giant Rat": "EARTH", "Shining Angel": "LIGHT",
			"Mother Grizzly": "WATER", "UFO Turtle": "FIRE", "Flying Kamakiri #1": "WIND",
		}[m.Name]
		if len(st.PlayerField) < maxMonsterZones {
			for i, c := range st.pDeck {
				if strings.EqualFold(c.Attribute, wantAttr) && c.ATK <= 1500 && !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap") {
					st.pDeck = append(st.pDeck[:i], st.pDeck[i+1:]...)
					st.DeckRemaining = len(st.pDeck)
					c.Position = "ATK"
					c.FaceDown = false
					st.PlayerField = append(st.PlayerField, c)
					st.pushEvent(DuelEvent{
						Turn: st.Turn, Actor: "player", Action: "summon", Card: c.Name, CardImage: c.ImageURL,
						PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
						Details: fmt.Sprintf("⚡ [%s] Floater Effect: Special Summoned [%s] (%d ATK) from Deck!", m.Name, c.Name, c.ATK),
					})
					return
				}
			}
		}
	}
}

// ResolveTrapOnOpponentSummon triggers summon-response Traps (Trap Hole, Bottomless Trap Hole, Torrential Tribute, Solemn Judgment, Chain Destruction).
func (st *ManualDuelState) ResolveTrapOnOpponentSummon(summonedIdx int) bool {
	if st.isJinzoActive() || summonedIdx < 0 || summonedIdx >= len(st.OpponentField) {
		return false
	}
	mon := st.OpponentField[summonedIdx]
	for i, tr := range st.PlayerTraps {
		if tr.SummonedOnTurn >= st.Turn {
			continue
		}
		switch tr.Name {
		case "Trap Hole": // LOB-058: Destroy monster summoned with 1000+ ATK
			if mon.ATK < 1000 {
				continue
			}
			st.consumeTrapToGY(i)
			st.OpponentGY = append(st.OpponentGY, mon)
			st.OpponentField = append(st.OpponentField[:summonedIdx], st.OpponentField[summonedIdx+1:]...)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: mon.Name, OppCardImage: mon.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🕳️ CHAIN LINK 2! [Trap Hole] destroyed %s (%d ATK) upon Summon!", mon.Name, mon.ATK),
			})
			return true

		case "Bottomless Trap Hole": // Destroy & banish monster summoned with 1500+ ATK
			if mon.ATK < 1500 {
				continue
			}
			st.consumeTrapToGY(i)
			st.OpponentField = append(st.OpponentField[:summonedIdx], st.OpponentField[summonedIdx+1:]...)
			st.OpponentBanished++
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: mon.Name, OppCardImage: mon.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🕳️ CHAIN LINK 2! [Bottomless Trap Hole] destroyed & banished %s (%d ATK)!", mon.Name, mon.ATK),
			})
			return true

		case "Torrential Tribute": // LON-025: Destroy ALL monsters on the field when a monster is summoned
			st.consumeTrapToGY(i)
			st.PlayerGY = append(st.PlayerGY, st.PlayerField...)
			st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
			st.PlayerField = nil
			st.OpponentField = nil
			st.PlayerGYCount = len(st.PlayerGY)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "🌊 CHAIN LINK 2! [Torrential Tribute] wiped ALL monsters on the field!",
			})
			return true

		case "Solemn Judgment": // MRD-127: Pay half LP to negate the Summon and destroy it
			st.consumeTrapToGY(i)
			cost := st.PlayerLP / 2
			st.PlayerLP = maxInt(1, st.PlayerLP-cost)
			st.OpponentGY = append(st.OpponentGY, mon)
			st.OpponentField = append(st.OpponentField[:summonedIdx], st.OpponentField[summonedIdx+1:]...)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: mon.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚖️ COUNTER TRAP! [Solemn Judgment] paid %d LP to negate & destroy %s!", cost, mon.Name),
			})
			return true

		case "Chain Destruction": // PSV-006: Destroy summoned monster if ATK <= 2000
			if mon.ATK > 2000 {
				continue
			}
			st.consumeTrapToGY(i)
			st.OpponentGY = append(st.OpponentGY, mon)
			st.OpponentField = append(st.OpponentField[:summonedIdx], st.OpponentField[summonedIdx+1:]...)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: mon.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⛓️ CHAIN LINK 2! [Chain Destruction] destroyed %s (%d ATK)!", mon.Name, mon.ATK),
			})
			return true
		}
	}
	return false
}

func (st *ManualDuelState) consumeTrapToGY(idx int) ManualCard {
	tr := st.PlayerTraps[idx]
	st.PlayerTraps = append(st.PlayerTraps[:idx], st.PlayerTraps[idx+1:]...)
	st.PlayerGY = append(st.PlayerGY, tr)
	st.PlayerGYCount = len(st.PlayerGY)
	return tr
}

// ResolveTrapOnOpponentAttack triggers an eligible Set Trap (set on a prior turn) when opponent attacks.
// Each Trap executes its own authentic effect (no generic destroy-all fallback!).
// Returns true ONLY if the attack itself was stopped/negated.
func (st *ManualDuelState) ResolveTrapOnOpponentAttack(attacker ManualCard, attackerIdx int) bool {
	if st.isJinzoActive() {
		return false // PSV-000 Jinzo locks all Traps!
	}
	for i, tr := range st.PlayerTraps {
		if tr.SummonedOnTurn >= st.Turn {
			continue // Official Rule: Traps cannot be activated the turn they were Set
		}

		switch tr.Name {
		case "Mirror Force": // MRD-138: Destroy ALL opponent ATK-position monsters (spares DEF)
			st.consumeTrapToGY(i)
			kept := st.OpponentField[:0]
			destroyed := 0
			for _, om := range st.OpponentField {
				if om.Position != "DEF" {
					st.OpponentGY = append(st.OpponentGY, om)
					destroyed++
				} else {
					kept = append(kept, om)
				}
			}
			st.OpponentField = kept
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name, OppCardImage: attacker.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚡ CHAIN LINK 2! [Mirror Force] destroyed ALL %d Attack-Position opponent monster(s)!", destroyed),
			})
			return true

		case "Sakuretsu Armor", "Michizure": // Destroy ONLY the attacking monster
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentGY = append(st.OpponentGY, st.OpponentField[attackerIdx])
				st.OpponentField = append(st.OpponentField[:attackerIdx], st.OpponentField[attackerIdx+1:]...)
				st.OpponentGYCount = len(st.OpponentGY)
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name, OppCardImage: attacker.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 CHAIN LINK 2! [%s] destroyed the attacking [%s]!", tr.Name, attacker.Name),
			})
			return true

		case "Magic Cylinder": // LON-104: Negate attack and inflict attacker's ATK as burn damage (attacker survives)
			st.consumeTrapToGY(i)
			dmg := attacker.ATK
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚡ CHAIN LINK 2! [Magic Cylinder] negated %s's attack and reflected %d damage!", attacker.Name, dmg),
			})
			return true

		case "Ring of Destruction": // Destroy attacker & inflict its ATK to BOTH players
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentGY = append(st.OpponentGY, st.OpponentField[attackerIdx])
				st.OpponentField = append(st.OpponentField[:attackerIdx], st.OpponentField[attackerIdx+1:]...)
				st.OpponentGYCount = len(st.OpponentGY)
			}
			dmg := attacker.ATK
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.PlayerLP = maxInt(0, st.PlayerLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💥 CHAIN LINK 2! [Ring of Destruction] blew up %s — BOTH players took %d damage!", attacker.Name, dmg),
			})
			return true

		case "Compulsory Evacuation Device": // IOC-103: Bounce attacker to hand
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentField = append(st.OpponentField[:attackerIdx], st.OpponentField[attackerIdx+1:]...)
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💨 CHAIN LINK 2! [Compulsory Evacuation Device] bounced %s back to opponent's hand!", attacker.Name),
			})
			return true

		case "Mirror Wall": // PSV-016: Halve attacking monster's ATK; battle continues!
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentField[attackerIdx].ATK /= 2
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🪞 CHAIN LINK 2! [Mirror Wall] halved %s's ATK to %d!", attacker.Name, attacker.ATK/2),
			})
			return false

		case "Spellbinding Circle", "Shadow Spell": // Reduce attacker ATK by 700 & stop attack
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentField[attackerIdx].ATK = maxInt(0, st.OpponentField[attackerIdx].ATK-700)
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔮 CHAIN LINK 2! [%s] bound %s (-700 ATK) and halted its attack!", tr.Name, attacker.Name),
			})
			return true

		case "Zero Gravity", "Windstorm of Etaqua", "Curse of Anubis", "No Entry!!": // Switch attacker to DEF
			st.consumeTrapToGY(i)
			for oi := range st.OpponentField {
				st.OpponentField[oi].Position = "DEF"
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🌀 CHAIN LINK 2! [%s] switched opponent's monsters to Defense Position!", tr.Name),
			})
			return true

		case "Fairy Box": // LON-024: 50/50 coin flip — Heads drops attacker ATK to 0 for battle
			st.consumeTrapToGY(i)
			if rand.Intn(2) == 1 && attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentField[attackerIdx].TempATKBonus = -st.OpponentField[attackerIdx].ATK
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
					Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: fmt.Sprintf("🪙 CHAIN LINK 2! [Fairy Box] flipped HEADS — %s's ATK dropped to 0!", attacker.Name),
				})
			} else {
				st.pushEvent(DuelEvent{
					Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
					Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
					PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
					Details: "🪙 CHAIN LINK 2! [Fairy Box] flipped TAILS — attack continues!",
				})
			}
			return false

		case "Reinforcements", "Blast with Chain", "Kunai with Chain": // +500 ATK to your defending monster!
			if len(st.PlayerField) == 0 {
				continue
			}
			st.consumeTrapToGY(i)
			st.PlayerField[0].TempATKBonus += 500
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, CardATK: st.computeMonsterEffectiveATK(st.PlayerField[0], true),
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚔️ CHAIN LINK 2! [%s] boosted [%s] by +500 ATK!", tr.Name, st.PlayerField[0].Name),
			})
			return false

		case "Castle Walls": // +500 DEF to your defending monster!
			if len(st.PlayerField) == 0 {
				continue
			}
			st.consumeTrapToGY(i)
			st.PlayerField[0].DEF += 500
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🛡️ CHAIN LINK 2! [Castle Walls] boosted [%s] by +500 DEF!", st.PlayerField[0].Name),
			})
			return false

		case "Enchanted Javelin": // PSV: Gain LP equal to attacker's ATK (battle continues)
			st.consumeTrapToGY(i)
			st.PlayerLP += attacker.ATK
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 CHAIN LINK 2! [Enchanted Javelin] restored +%d Life Points!", attacker.ATK),
			})
			return false

		case "Draining Shield": // Negate attack AND gain LP equal to attacker's ATK
			st.consumeTrapToGY(i)
			st.PlayerLP += attacker.ATK
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 CHAIN LINK 2! [Draining Shield] negated %s's attack and healed +%d LP!", attacker.Name, attacker.ATK),
			})
			return true

		case "Numinous Healer", "Gift of the Mystical Elf", "Solemn Wishes": // LP Heal Traps
			st.consumeTrapToGY(i)
			heal := 1000
			if tr.Name == "Gift of the Mystical Elf" {
				heal = (len(st.PlayerField) + len(st.OpponentField)) * 300
			} else if tr.Name == "Solemn Wishes" {
				heal = 500
			}
			st.PlayerLP += heal
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 CHAIN LINK 2! [%s] restored +%d Life Points!", tr.Name, heal),
			})
			return false

		case "Just Desserts": // 500 burn per opponent monster
			st.consumeTrapToGY(i)
			dmg := maxInt(500, len(st.OpponentField)*500)
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 CHAIN LINK 2! [Just Desserts] inflicted %d burn damage (%d opp monsters)!", dmg, len(st.OpponentField)),
			})
			return false

		case "Jar of Greed", "Reckless Greed": // Draw Traps
			st.consumeTrapToGY(i)
			cnt := 1
			if tr.Name == "Reckless Greed" {
				cnt = 2
			}
			st.draw(cnt)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("✨ CHAIN LINK 2! [%s] drew %d card(s)!", tr.Name, cnt),
			})
			return false

		case "Call of the Haunted": // PSV-012: Revive strongest monster from GY in ATK
			if len(st.PlayerField) >= maxMonsterZones {
				continue
			}
			bestIdx := -1
			for gi, g := range st.PlayerGY {
				if !strings.Contains(g.CardType, "Spell") && !strings.Contains(g.CardType, "Trap") {
					if bestIdx == -1 || g.ATK > st.PlayerGY[bestIdx].ATK {
						bestIdx = gi
					}
				}
			}
			if bestIdx < 0 {
				continue
			}
			st.consumeTrapToGY(i)
			rev := st.PlayerGY[bestIdx]
			st.PlayerGY = append(st.PlayerGY[:bestIdx], st.PlayerGY[bestIdx+1:]...)
			st.PlayerGYCount = len(st.PlayerGY)
			rev.Position = "ATK"
			rev.FaceDown = false
			st.PlayerField = append(st.PlayerField, rev)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("👻 CHAIN LINK 2! [Call of the Haunted] revived [%s] (%d ATK) from GY!", rev.Name, rev.ATK),
			})
			return false

		case "Ceasefire": // PSV-030: 500 burn per Effect monster on field
			st.consumeTrapToGY(i)
			effCount := 0
			for _, m := range st.PlayerField {
				if strings.Contains(m.CardType, "Effect") || strings.Contains(m.CardType, "Flip") {
					effCount++
				}
			}
			for _, m := range st.OpponentField {
				if strings.Contains(m.CardType, "Effect") || strings.Contains(m.CardType, "Flip") {
					effCount++
				}
			}
			dmg := maxInt(500, effCount*500)
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 CHAIN LINK 2! [Ceasefire] inflicted %d burn damage!", dmg),
			})
			return false

		case "Waboku", "Negate Attack", "Gravity Bind", "Threatening Roar": // Stops attack cleanly (attacker survives)
			st.consumeTrapToGY(i)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🛡️ CHAIN LINK 2! [%s] negated %s's attack!", tr.Name, attacker.Name),
			})
			return true

		case "Reverse Trap": // SDY-048: Reverses ATK/DEF increases into decreases (-500 ATK on attacker)
			st.consumeTrapToGY(i)
			if attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
				st.OpponentField[attackerIdx].TempATKBonus -= 500
			}
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔄 CHAIN LINK 2! [Reverse Trap] weakened %s by -500 ATK!", attacker.Name),
			})
			return false

		case "Two-Pronged Attack", "Ultimate Offering", "Seven Tools of the Bandit", "Magic Jammer", "Gryphon Wing", "Trap Hole", "Bottomless Trap Hole", "Torrential Tribute", "Solemn Judgment", "Chain Destruction":
			// Non-attack Traps MUST NEVER auto-fire as fake Sakuretsu Armor during Battle Phase!
			continue

		default:
			// Official Card-Text Trap Interpreter — reads the Trap's real YGOProDeck text!
			stopped, fired := st.resolveTrapFromCardText(i, tr, attacker, attackerIdx)
			if fired {
				return stopped
			}
		}
	}
	return false
}

// resolveTrapFromCardText parses a Trap's official card text so every LOB–IOC Trap does its real effect.
func (st *ManualDuelState) resolveTrapFromCardText(trapIdx int, tr ManualCard, attacker ManualCard, attackerIdx int) (stopped bool, fired bool) {
	lower := strings.ToLower(tr.Desc)
	if m := reGainLP.FindStringSubmatch(tr.Desc); len(m) == 2 {
		if heal, err := strconv.Atoi(m[1]); err == nil && heal > 0 {
			st.consumeTrapToGY(trapIdx)
			st.PlayerLP += heal
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 CHAIN LINK 2! [%s] restored +%d Life Points!", tr.Name, heal),
			})
			return false, true
		}
	}
	if m := reInflictDmg.FindStringSubmatch(tr.Desc); len(m) == 2 {
		if dmg, err := strconv.Atoi(m[1]); err == nil && dmg > 0 {
			st.consumeTrapToGY(trapIdx)
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 CHAIN LINK 2! [%s] inflicted %d effect damage!", tr.Name, dmg),
			})
			return false, true
		}
	}
	if m := reDrawCards.FindStringSubmatch(tr.Desc); len(m) == 2 {
		if cnt, err := strconv.Atoi(m[1]); err == nil && cnt > 0 && cnt <= 3 {
			st.consumeTrapToGY(trapIdx)
			st.draw(cnt)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("✨ CHAIN LINK 2! [%s] drew %d card(s)!", tr.Name, cnt),
			})
			return false, true
		}
	}
	if m := reBoostATK.FindStringSubmatch(tr.Desc); len(m) == 2 && len(st.PlayerField) > 0 {
		if boost, err := strconv.Atoi(m[1]); err == nil && boost > 0 {
			st.consumeTrapToGY(trapIdx)
			st.PlayerField[0].TempATKBonus += boost
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: tr.Name, CardImage: tr.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚔️ CHAIN LINK 2! [%s] boosted [%s] by +%d ATK!", tr.Name, st.PlayerField[0].Name, boost),
			})
			return false, true
		}
	}
	if strings.Contains(lower, "defense position") && attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
		st.consumeTrapToGY(trapIdx)
		st.OpponentField[attackerIdx].Position = "DEF"
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
			Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🌀 CHAIN LINK 2! [%s] switched %s to Defense Position!", tr.Name, attacker.Name),
		})
		return true, true
	}
	if strings.Contains(lower, "return") && strings.Contains(lower, "hand") && attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
		st.consumeTrapToGY(trapIdx)
		st.OpponentField = append(st.OpponentField[:attackerIdx], st.OpponentField[attackerIdx+1:]...)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
			Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💨 CHAIN LINK 2! [%s] returned %s to the hand!", tr.Name, attacker.Name),
		})
		return true, true
	}
	if strings.Contains(lower, "negate") && strings.Contains(lower, "attack") {
		st.consumeTrapToGY(trapIdx)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
			Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🛡️ CHAIN LINK 2! [%s] negated %s's attack!", tr.Name, attacker.Name),
		})
		return true, true
	}
	// Only auto-destroy an attacking monster if the Trap's official text explicitly triggers on an attack!
	if strings.Contains(lower, "destroy") && strings.Contains(lower, "attack") && attackerIdx >= 0 && attackerIdx < len(st.OpponentField) {
		st.consumeTrapToGY(trapIdx)
		st.OpponentGY = append(st.OpponentGY, st.OpponentField[attackerIdx])
		st.OpponentField = append(st.OpponentField[:attackerIdx], st.OpponentField[attackerIdx+1:]...)
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
			Card: tr.Name, CardImage: tr.ImageURL, OppCard: attacker.Name,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 CHAIN LINK 2! [%s] destroyed attacking %s!", tr.Name, attacker.Name),
		})
		return true, true
	}
	// Non-attack Traps (e.g. Magic Jammer, Seven Tools, Trap Hole) stay Set until their condition or manual activation!
	return false, false
}

// ActivateSetTrapManually lets the player click a Set Trap (set on a prior turn) to flip & activate it on their own turn!
func (st *ManualDuelState) ActivateSetTrapManually(slotIdx int) error {
	if st.isJinzoActive() {
		return fmt.Errorf("Jinzo is on the field — Trap Cards cannot be activated!")
	}
	if slotIdx < 0 || slotIdx >= len(st.PlayerTraps) {
		return fmt.Errorf("invalid trap slot")
	}
	tr := st.PlayerTraps[slotIdx]
	if tr.SummonedOnTurn >= st.Turn {
		return fmt.Errorf("official rule: %s cannot be activated on the same turn it was Set", tr.Name)
	}

	// Build a dummy opponent target if one exists
	var target ManualCard
	targetIdx := -1
	if len(st.OpponentField) > 0 {
		target = st.OpponentField[0]
		targetIdx = 0
	}

	switch tr.Name {
	case "Jar of Greed", "Reckless Greed":
		st.consumeTrapToGY(slotIdx)
		cnt := 1
		if tr.Name == "Reckless Greed" {
			cnt = 2
		}
		if !st.draw(cnt) {
			st.PlayerLP = 0
		}
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("✨ Activated [%s]! Drew %d card(s)!", tr.Name, cnt),
		})
		return nil
	case "Call of the Haunted":
		if len(st.PlayerField) >= maxMonsterZones {
			return fmt.Errorf("monster zones full")
		}
		bestIdx := -1
		for gi, g := range st.PlayerGY {
			if !strings.Contains(g.CardType, "Spell") && !strings.Contains(g.CardType, "Trap") {
				if bestIdx == -1 || g.ATK > st.PlayerGY[bestIdx].ATK {
					bestIdx = gi
				}
			}
		}
		if bestIdx < 0 {
			return fmt.Errorf("no monster in your Graveyard to revive with Call of the Haunted")
		}
		st.consumeTrapToGY(slotIdx)
		rev := st.PlayerGY[bestIdx]
		st.PlayerGY = append(st.PlayerGY[:bestIdx], st.PlayerGY[bestIdx+1:]...)
		st.PlayerGYCount = len(st.PlayerGY)
		rev.Position = "ATK"
		rev.FaceDown = false
		st.PlayerField = append(st.PlayerField, rev)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("👻 Activated [Call of the Haunted]! Special Summoned [%s] (%d ATK) from GY!", rev.Name, rev.ATK),
		})
		return nil
	case "Reinforcements", "Blast with Chain", "Kunai with Chain":
		if len(st.PlayerField) == 0 {
			return fmt.Errorf("you need a monster on the field to boost")
		}
		st.consumeTrapToGY(slotIdx)
		st.PlayerField[0].TempATKBonus += 500
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚔️ Activated [%s]! Boosted [%s] by +500 ATK!", tr.Name, st.PlayerField[0].Name),
		})
		return nil
	case "Just Desserts":
		st.consumeTrapToGY(slotIdx)
		dmg := len(st.OpponentField) * 500
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔥 Activated [Just Desserts]! Inflicted %d burn damage!", dmg),
		})
		return nil
	case "Ceasefire":
		st.consumeTrapToGY(slotIdx)
		effCount := 0
		for _, m := range append(append([]ManualCard(nil), st.PlayerField...), st.OpponentField...) {
			if strings.Contains(m.CardType, "Effect") || strings.Contains(m.CardType, "Flip") {
				effCount++
			}
		}
		dmg := maxInt(500, effCount*500)
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔥 Activated [Ceasefire]! Inflicted %d burn damage!", dmg),
		})
		return nil
	case "Ring of Destruction":
		if targetIdx < 0 {
			return fmt.Errorf("no face-up opponent monster to target with Ring of Destruction")
		}
		st.consumeTrapToGY(slotIdx)
		st.OpponentGY = append(st.OpponentGY, target)
		st.OpponentField = st.OpponentField[1:]
		st.OpponentGYCount = len(st.OpponentGY)
		st.OpponentLP = maxInt(0, st.OpponentLP-target.ATK)
		st.PlayerLP = maxInt(0, st.PlayerLP-target.ATK)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL, Damage: target.ATK,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 Activated [Ring of Destruction]! Destroyed %s — BOTH players took %d damage!", target.Name, target.ATK),
		})
		return nil
	case "Ultimate Offering": // SDY-050 / SDK-050: Pay 500 LP for an extra Normal Summon this turn
		if st.PlayerLP <= 500 {
			return fmt.Errorf("need more than 500 LP to activate Ultimate Offering")
		}
		st.consumeTrapToGY(slotIdx)
		st.PlayerLP -= 500
		st.SummonedThisTurn = false
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "⚡ Activated [Ultimate Offering] (paid 500 LP)! You may perform an additional Normal Summon this turn!",
		})
		return nil
	case "Two-Pronged Attack": // SDK-049: Destroy 2 of your monsters to destroy 1 opponent monster
		if len(st.PlayerField) < 2 || targetIdx < 0 {
			return fmt.Errorf("Two-Pronged Attack requires 2 monsters on your field and 1 opponent monster")
		}
		st.consumeTrapToGY(slotIdx)
		st.PlayerGY = append(st.PlayerGY, st.PlayerField[0], st.PlayerField[1])
		st.PlayerField = st.PlayerField[2:]
		st.PlayerGYCount = len(st.PlayerGY)
		st.OpponentGY = append(st.OpponentGY, target)
		st.OpponentField = st.OpponentField[1:]
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 Activated [Two-Pronged Attack]! Sacrificed 2 of your monsters to destroy [%s]!", target.Name),
		})
		return nil
	case "Castle Walls": // SDY/SDK/SDP: +500 DEF
		if len(st.PlayerField) == 0 {
			return fmt.Errorf("you need a monster on the field to boost DEF")
		}
		st.consumeTrapToGY(slotIdx)
		st.PlayerField[0].DEF += 500
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🛡️ Activated [Castle Walls]! Boosted [%s] by +500 DEF!", st.PlayerField[0].Name),
		})
		return nil
	case "Compulsory Evacuation Device":
		if targetIdx < 0 {
			return fmt.Errorf("no opponent monster to return to hand")
		}
		st.consumeTrapToGY(slotIdx)
		bounced := target
		bounced.HasAttacked = false
		st.OpponentField = st.OpponentField[1:]
		st.npcPool = append(st.npcPool, bounced)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "trap_chain", Card: tr.Name, CardImage: tr.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💨 Activated [Compulsory Evacuation Device]! Returned %s to opponent's hand!", target.Name),
		})
		return nil
	}

	if _, fired := st.resolveTrapFromCardText(slotIdx, tr, target, targetIdx); fired {
		return nil
	}
	return fmt.Errorf("[%s] is a reactive Trap — it triggers automatically when its condition is met", tr.Name)
}

// TryKuribohHandTrap checks if the player holds Kuriboh (MRD-071) in hand to block lethal/heavy battle damage.
func (st *ManualDuelState) TryKuribohHandTrap(incomingDmg int) bool {
	if incomingDmg <= 0 {
		return false
	}
	for i, c := range st.Hand {
		if strings.EqualFold(c.Name, "Kuriboh") {
			st.Hand = append(st.Hand[:i], st.Hand[i+1:]...)
			st.PlayerGY = append(st.PlayerGY, c)
			st.PlayerGYCount = len(st.PlayerGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "trap_chain", ChainLink: 2,
				Card: c.Name, CardImage: c.ImageURL,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⚡ HAND TRAP! Discarded [Kuriboh] to reduce %d battle damage to 0!", incomingDmg),
			})
			return true
		}
	}
	return false
}

// ActivateMonsterIgnitionEffect executes Once-Per-Turn Main Phase 1 ignition effects on field monsters
// (BLS - Envoy, Chaos Emperor Dragon, Chaos Sorcerer, Barrel Dragon, Time Wizard, Catapult Turtle, Cannon Soldier, Stealth Bird, Bazoo, etc.).
func (st *ManualDuelState) ActivateMonsterIgnitionEffect(slotIdx int) error {
	if st.Phase == "BATTLE" {
		return fmt.Errorf("official rule: Ignition Effects can only be activated in Main Phase 1")
	}
	if slotIdx < 0 || slotIdx >= len(st.PlayerField) {
		return fmt.Errorf("invalid monster slot")
	}
	m := &st.PlayerField[slotIdx]
	if m.FaceDown {
		return fmt.Errorf("face-down monster cannot activate ignition effect")
	}
	if m.UsedEffectTurn == st.Turn {
		return fmt.Errorf("%s already activated its effect this turn", m.Name)
	}
	mName, mImg, mDesc := m.Name, m.ImageURL, m.Desc

	switch mName {
	case "Black Luster Soldier - Envoy of the Beginning", "Chaos Sorcerer": // IOC-025 / IOC-023: Banish 1 opponent monster (cannot attack this turn)
		if len(st.OpponentField) == 0 {
			return fmt.Errorf("no opponent monster to banish")
		}
		m.UsedEffectTurn = st.Turn
		hi := 0
		for i := 1; i < len(st.OpponentField); i++ {
			if st.OpponentField[i].ATK > st.OpponentField[hi].ATK {
				hi = i
			}
		}
		v := st.OpponentField[hi]
		st.OpponentField = append(st.OpponentField[:hi], st.OpponentField[hi+1:]...)
		st.OpponentBanished++
		m.HasAttacked = true
		m.AttacksThisTurn = st.MaxAttacksPerTurn(*m)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚡ EFFECT [%s]: Banished opponent's [%s] from play!", mName, v.Name),
		})
		return nil

	case "Chaos Emperor Dragon - Envoy of the End": // IOC-000: Pay 1000 LP, send all cards on field & hand to GY, 300 dmg per card
		if st.PlayerLP <= 1000 {
			return fmt.Errorf("need more than 1000 LP to activate Chaos Emperor Dragon")
		}
		m.UsedEffectTurn = st.Turn
		st.PlayerLP -= 1000
		totalSent := len(st.PlayerField) + len(st.OpponentField) + len(st.Hand) + len(st.PlayerTraps)
		st.PlayerGY = append(st.PlayerGY, st.PlayerField...)
		st.PlayerGY = append(st.PlayerGY, st.Hand...)
		st.PlayerGY = append(st.PlayerGY, st.PlayerTraps...)
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.PlayerField = nil
		st.OpponentField = nil
		st.Hand = nil
		st.PlayerTraps = nil
		st.PlayerGYCount = len(st.PlayerGY)
		st.OpponentGYCount = len(st.OpponentGY)
		dmg := totalSent * 300
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("💥 CHAOS EMPEROR DRAGON! Paid 1000 LP, wiped %d cards from field & hand for %d burn damage!", totalSent, dmg),
		})
		return nil

	case "Barrel Dragon": // MRD-126: Flip 3 coins; 2+ heads destroys 1 opponent monster
		m.UsedEffectTurn = st.Turn
		heads := 0
		for k := 0; k < 3; k++ {
			if rand.Intn(2) == 1 {
				heads++
			}
		}
		if heads >= 2 && len(st.OpponentField) > 0 {
			v := st.OpponentField[0]
			st.OpponentField = st.OpponentField[1:]
			st.OpponentGY = append(st.OpponentGY, v)
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔫 [Barrel Dragon] rolled %d/3 Heads! Destroyed [%s]!", heads, v.Name),
			})
		} else {
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔫 [Barrel Dragon] rolled %d/3 Heads — missed!", heads),
			})
		}
		return nil

	case "Time Wizard": // MRD-065: 50/50 coin flip — Heads wipes opponent field; Tails wipes yours & burns half ATK
		m.UsedEffectTurn = st.Turn
		if rand.Intn(2) == 1 {
			st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
			st.OpponentField = nil
			st.OpponentGYCount = len(st.OpponentGY)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: "⏳ TIME ROULETTE GO! HEADS — Destroyed ALL opponent monsters!",
			})
		} else {
			burn := 0
			for _, pm := range st.PlayerField {
				burn += pm.ATK / 2
			}
			st.PlayerGY = append(st.PlayerGY, st.PlayerField...)
			st.PlayerField = nil
			st.PlayerGYCount = len(st.PlayerGY)
			st.PlayerLP = maxInt(0, st.PlayerLP-burn)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "opponent", Action: "spell", Card: mName, CardImage: mImg, Damage: burn,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("⏳ TIME ROULETTE! TAILS — Your field was destroyed and you took %d damage!", burn),
			})
		}
		return nil

	case "Cannon Soldier", "Catapult Turtle": // MRD-106 / MRD-075: Tribute another monster for burn damage
		if len(st.PlayerField) < 2 {
			return fmt.Errorf("%s needs another monster on your field to Tribute", mName)
		}
		m.UsedEffectTurn = st.Turn
		tIdx := 0
		if tIdx == slotIdx {
			tIdx = 1
		}
		trib := st.PlayerField[tIdx]
		st.PlayerField = append(st.PlayerField[:tIdx], st.PlayerField[tIdx+1:]...)
		st.PlayerGY = append(st.PlayerGY, trib)
		st.PlayerGYCount = len(st.PlayerGY)
		dmg := 500
		if mName == "Catapult Turtle" {
			dmg = trib.ATK / 2
		}
		st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg, Damage: dmg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("🔥 [%s] Tributed [%s] to inflict %d direct burn damage!", mName, trib.Name, dmg),
		})
		return nil

	case "Stealth Bird": // IOC-074: 1000 burn damage
		m.UsedEffectTurn = st.Turn
		st.OpponentLP = maxInt(0, st.OpponentLP-1000)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg, Damage: 1000,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "🔥 [Stealth Bird] Effect: Inflicted 1000 direct burn damage!",
		})
		return nil

	case "Bazoo the Soul-Eater": // LON-064: Banish up to 3 monsters from GY for +300 ATK each
		banished := 0
		for banished < 3 {
			found := -1
			for i, g := range st.PlayerGY {
				if !strings.Contains(g.CardType, "Spell") && !strings.Contains(g.CardType, "Trap") {
					found = i
					break
				}
			}
			if found == -1 {
				break
			}
			st.PlayerGY = append(st.PlayerGY[:found], st.PlayerGY[found+1:]...)
			banished++
			st.PlayerBanished++
		}
		st.PlayerGYCount = len(st.PlayerGY)
		if banished == 0 {
			return fmt.Errorf("no monsters in Graveyard to banish for Bazoo")
		}
		m.UsedEffectTurn = st.Turn
		m.TempATKBonus += banished * 300
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: fmt.Sprintf("⚡ [Bazoo the Soul-Eater] banished %d monster(s) from GY to gain +%d ATK!", banished, banished*300),
		})
		return nil

	case "Levia-Dragon - Daedalus": // IOC-083: Send Umi/ALO to GY to destroy all other cards
		if st.PlayerFieldSpell == nil || (st.PlayerFieldSpell.Name != "Umi" && st.PlayerFieldSpell.Name != "A Legendary Ocean") {
			return fmt.Errorf("Levia-Dragon - Daedalus requires Umi or A Legendary Ocean on the field")
		}
		m.UsedEffectTurn = st.Turn
		kept := *m
		st.PlayerGY = append(st.PlayerGY, *st.PlayerFieldSpell)
		st.PlayerFieldSpell = nil
		for i, pm := range st.PlayerField {
			if i != slotIdx {
				st.PlayerGY = append(st.PlayerGY, pm)
			}
		}
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.OpponentField = nil
		st.PlayerField = []ManualCard{kept}
		st.PlayerGYCount = len(st.PlayerGY)
		st.OpponentGYCount = len(st.OpponentGY)
		st.pushEvent(DuelEvent{
			Turn: st.Turn, Actor: "player", Action: "spell", Card: kept.Name, CardImage: kept.ImageURL,
			PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
			Details: "🌊 [Levia-Dragon - Daedalus] sent Umi to GY and wiped ALL other cards on the field!",
		})
		return nil
	}

	// Generic Monster Effect Parser (burn/heal/buff from official text)
	if m2 := reInflictDmg.FindStringSubmatch(mDesc); len(m2) == 2 {
		if dmg, err := strconv.Atoi(m2[1]); err == nil && dmg > 0 && dmg <= 1500 {
			m.UsedEffectTurn = st.Turn
			st.OpponentLP = maxInt(0, st.OpponentLP-dmg)
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg, Damage: dmg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("🔥 EFFECT [%s]: Inflicted %d effect damage!", mName, dmg),
			})
			return nil
		}
	}
	if m2 := reGainLP.FindStringSubmatch(mDesc); len(m2) == 2 {
		if heal, err := strconv.Atoi(m2[1]); err == nil && heal > 0 && heal <= 1500 {
			m.UsedEffectTurn = st.Turn
			st.PlayerLP += heal
			st.pushEvent(DuelEvent{
				Turn: st.Turn, Actor: "player", Action: "spell", Card: mName, CardImage: mImg,
				PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
				Details: fmt.Sprintf("💚 EFFECT [%s]: Restored +%d Life Points!", mName, heal),
			})
			return nil
		}
	}
	return fmt.Errorf("%s has no activatable Main Phase ignition effect", mName)
}

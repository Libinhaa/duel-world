package battle

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var reQuotedMaterial = regexp.MustCompile(`"([^"]+)"`)

// parseFusionMaterials extracts the quoted Fusion Material monster names from the
// first sentence/line of a Yu-Gi-Oh! Fusion Monster's official card text.
func parseFusionMaterials(desc string) []string {
	line := strings.TrimSpace(desc)
	if idx := strings.IndexAny(line, "\r\n"); idx >= 0 {
		line = line[:idx]
	}
	if idx := strings.Index(line, "."); idx >= 0 && strings.Contains(line[:idx], "+") {
		line = line[:idx]
	}
	if !strings.Contains(line, "+") {
		return nil
	}
	matches := reQuotedMaterial.FindAllStringSubmatch(line, -1)
	if len(matches) < 2 {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func (s *Service) loadPlayerExtraDeck(ctx context.Context, accountID, deckID string) []duelCard {
	var resolvedID string
	var err error
	if deckID != "" {
		err = s.db.QueryRow(ctx, `SELECT id FROM player_decks WHERE id = $1 AND account_id = $2`, deckID, accountID).Scan(&resolvedID)
	} else {
		err = s.db.QueryRow(ctx, `SELECT id FROM player_decks WHERE account_id = $1 ORDER BY is_active DESC, slot ASC LIMIT 1`, accountID).Scan(&resolvedID)
	}
	if err != nil {
		return nil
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
		WHERE dc.deck_id = $1 AND dc.zone = 'extra'
		GROUP BY c.id, c.name, c.name_pt, c.name_es, c.card_type, c.atk, c.def, c.level, c.archetype, c.attribute, c.race, c.description, c.description_pt, c.description_es, c.image_url_small, c.image_url, dc.quantity`,
		resolvedID, accountID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []duelCard
	for rows.Next() {
		var c duelCard
		var qty int
		if err := rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.ATK, &c.DEF, &c.Level,
			&c.Archetype, &c.Attribute, &c.Race, &c.Desc, &c.DescPT, &c.DescES, &c.ImageURL, &c.ImageFull, &qty, &c.FoilLevel); err == nil {
			if qty <= 0 {
				qty = 1
			}
			for q := 0; q < qty; q++ {
				out = append(out, c)
			}
		}
	}
	return out
}

func isMonsterCard(c ManualCard) bool {
	return !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap")
}

func (st *ManualDuelState) hasPolymerizationOrGate() (polyIdx int, hasGate bool) {
	polyIdx = -1
	if st.PlayerFieldSpell != nil && strings.EqualFold(st.PlayerFieldSpell.Name, "Fusion Gate") {
		hasGate = true
	}
	for i, c := range st.Hand {
		if strings.EqualFold(c.Name, "Polymerization") || strings.EqualFold(c.Name, "Fusion Substitution") {
			polyIdx = i
			break
		}
	}
	return polyIdx, hasGate
}

// findFusionMaterialSlots locates hand & field indices satisfying a Fusion Monster's materials.
// If skipHandIdx >= 0 (e.g. Polymerization being consumed), that hand index cannot be used as material.
func (st *ManualDuelState) findFusionMaterialSlots(fusion ManualCard, skipHandIdx int) (handIdxs []int, fieldIdxs []int, ok bool) {
	mats := parseFusionMaterials(fusion.Desc)
	usedHand := map[int]bool{}
	usedField := map[int]bool{}

	if len(mats) >= 2 {
		for _, reqName := range mats {
			reqL := strings.ToLower(reqName)
			found := false
			for i, c := range st.Hand {
				if i == skipHandIdx || usedHand[i] || !isMonsterCard(c) {
					continue
				}
				if strings.ToLower(c.Name) == reqL {
					usedHand[i] = true
					handIdxs = append(handIdxs, i)
					found = true
					break
				}
			}
			if !found {
				for i, c := range st.PlayerField {
					if usedField[i] {
						continue
					}
					if strings.ToLower(c.Name) == reqL {
						usedField[i] = true
						fieldIdxs = append(fieldIdxs, i)
						found = true
						break
					}
				}
			}
			if !found {
				return nil, nil, false
			}
		}
		return handIdxs, fieldIdxs, true
	}

	// Generic 2-monster fusion fallback when card text doesn't list quoted material names
	for i, c := range st.Hand {
		if i == skipHandIdx || !isMonsterCard(c) {
			continue
		}
		handIdxs = append(handIdxs, i)
		if len(handIdxs)+len(fieldIdxs) == 2 {
			return handIdxs, fieldIdxs, true
		}
	}
	for i := range st.PlayerField {
		fieldIdxs = append(fieldIdxs, i)
		if len(handIdxs)+len(fieldIdxs) == 2 {
			return handIdxs, fieldIdxs, true
		}
	}
	return nil, nil, false
}

// removeDescending removes indices from a slice without shifting earlier elements.
func removeIndices(slice []ManualCard, idxs []int) ([]ManualCard, []ManualCard) {
	drop := map[int]bool{}
	for _, i := range idxs {
		drop[i] = true
	}
	var kept, removed []ManualCard
	for i, c := range slice {
		if drop[i] {
			removed = append(removed, c)
		} else {
			kept = append(kept, c)
		}
	}
	return kept, removed
}

// FusionSummon executes an official Fusion Summon from the Extra Deck using Polymerization or Fusion Gate.
func (st *ManualDuelState) FusionSummon(extraIndex int) error {
	if st.Phase == "BATTLE" || st.Phase != "MAIN1" && st.Phase != "MAIN2" {
		return fmt.Errorf("cannot Fusion Summon during %s Phase", st.Phase)
	}
	if extraIndex < 0 || extraIndex >= len(st.ExtraDeck) {
		return fmt.Errorf("invalid Extra Deck slot")
	}
	fusion := st.ExtraDeck[extraIndex]
	if !strings.Contains(fusion.CardType, "Fusion") {
		return fmt.Errorf("%s is not a Fusion Monster", fusion.Name)
	}
	polyIdx, hasGate := st.hasPolymerizationOrGate()
	if polyIdx < 0 && !hasGate {
		return fmt.Errorf("need Polymerization in hand or Fusion Gate active to Fusion Summon %s", fusion.Name)
	}
	return st.performFusionSummon(extraIndex, polyIdx, hasGate)
}

func (st *ManualDuelState) performFusionSummon(extraIndex, polyIdx int, viaGate bool) error {
	fusion := st.ExtraDeck[extraIndex]
	hIdxs, fIdxs, ok := st.findFusionMaterialSlots(fusion, polyIdx)
	if !ok {
		return fmt.Errorf("missing required Fusion Materials for %s", fusion.Name)
	}
	if len(st.PlayerField)-len(fIdxs) >= maxMonsterZones {
		return fmt.Errorf("monster zones full (max %d)", maxMonsterZones)
	}

	var usedNames []string
	removeHand := append([]int(nil), hIdxs...)
	useGate := viaGate
	if !useGate && polyIdx >= 0 {
		removeHand = append(removeHand, polyIdx)
	}
	var removedHand, removedField []ManualCard
	st.Hand, removedHand = removeIndices(st.Hand, removeHand)
	st.PlayerField, removedField = removeIndices(st.PlayerField, fIdxs)
	for _, c := range removedHand {
		if isMonsterCard(c) {
			usedNames = append(usedNames, c.Name)
		}
		if useGate && isMonsterCard(c) {
			st.PlayerBanished++
		} else {
			st.PlayerGY = append(st.PlayerGY, c)
		}
	}
	for _, c := range removedField {
		usedNames = append(usedNames, c.Name)
		if useGate {
			st.PlayerBanished++
		} else {
			st.PlayerGY = append(st.PlayerGY, c)
		}
	}
	st.PlayerGYCount = len(st.PlayerGY)

	// Remove from Extra Deck and place on Monster Zone in Face-Up Attack Position
	st.ExtraDeck = append(st.ExtraDeck[:extraIndex], st.ExtraDeck[extraIndex+1:]...)
	fusion.Position = "ATK"
	fusion.FaceDown = false
	fusion.SummonedOnTurn = st.Turn
	st.PlayerField = append(st.PlayerField, fusion)

	viaLabel := "Polymerization"
	if useGate {
		viaLabel = "Fusion Gate"
	}
	st.pushEvent(DuelEvent{
		Turn: st.Turn, Actor: "player", Action: "fusion_summon",
		Card: fusion.Name, CardImage: fusion.ImageURL, CardATK: fusion.ATK + st.SpellBuffATK,
		PlayerLP: st.PlayerLP, OpponentLP: st.OpponentLP,
		Details: fmt.Sprintf("🌀 FUSION SUMMON (%s)! Fused %s → %s (%d ATK / %d DEF)!",
			viaLabel, strings.Join(usedNames, " + "), fusion.Name, fusion.ATK+st.SpellBuffATK, fusion.DEF),
	})
	st.TriggerOnSummonEffect(fusion)
	return nil
}

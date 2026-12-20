package cards

import (
	"context"
	"strings"
)

// SeasonRuleset defines the official format & banlist overrides for a Yu-Gi-Oh! era/season.
type SeasonRuleset struct {
	Season      int      `json:"season"`
	Era         string   `json:"era"`
	Label       string   `json:"label"`
	Editions    string   `json:"editions"`
	Description string   `json:"description"`
	Forbidden   []string `json:"forbidden"`
	Limited     []string `json:"limited"`
	SemiLimited []string `json:"semi_limited"`
	Overrides   map[string]string `json:"-"` // lowercase card name -> "Unlimited" | "Semi-Limited" | "Limited" | "Forbidden"
}

func buildOverrides(forbidden, limited, semiLimited []string) map[string]string {
	m := make(map[string]string, len(forbidden)+len(limited)+len(semiLimited))
	for _, n := range semiLimited {
		m[strings.ToLower(strings.TrimSpace(n))] = "Semi-Limited"
	}
	for _, n := range limited {
		m[strings.ToLower(strings.TrimSpace(n))] = "Limited"
	}
	for _, n := range forbidden {
		m[strings.ToLower(strings.TrimSpace(n))] = "Forbidden"
	}
	return m
}

// SeasonRulesCatalog holds the curated banlist ruleset for every era in the game.
// Cards not explicitly listed in a season's overrides fall back to their DB ban_status.
var SeasonRulesCatalog = []SeasonRuleset{
	{
		Season:      1,
		Era:         "Duel Monsters",
		Label:       "Season 1 — Duel Monsters Classic (2002–2004)",
		Editions:    "LOB, MRD, SRL, PSV, LON, IOC + SDY/SDK/SDJ/SDP",
		Description: "Classic Duel Monsters format! All 4 authentic Starter Decks (Yugi, Kaiba, Joey, Pegasus) are 100% legal. Iconic power staples are Limited to 1 copy instead of Forbidden.",
		Forbidden:   []string{},
		Limited: []string{
			// Starter Deck staples (SDY, SDK, SDJ, SDP) — legally playable at 1 copy in Season 1!
			"Change of Heart",
			"Graceful Charity",
			"Monster Reborn",
			"Dark Hole",
			"Card Destruction",
			"Sangan",
			"Witch of the Black Forest",
			"Ultimate Offering",
			// Classic Season 1 Power Staples
			"Pot of Greed",
			"Raigeki",
			"Heavy Storm",
			"Harpie's Feather Duster",
			"Delinquent Duo",
			"The Forceful Sentry",
			"Confiscation",
			"Snatch Steal",
			"Premature Burial",
			"Call of the Haunted",
			"Imperial Order",
			"Mirror Force",
			"Torrential Tribute",
			"Ring of Destruction",
			"Jinzo",
			"Painful Choice",
			"Fiber Jar",
			"Cyber Jar",
			"Yata-Garasu",
			"Black Luster Soldier - Envoy of the Beginning",
			"Chaos Emperor Dragon - Envoy of the End",
			"Breaker the Magical Warrior",
			"Sinister Serpent",
			"Tribe-Infecting Virus",
			"Mage Power",
			"United We Stand",
			// Exodia Pieces
			"Exodia the Forbidden One",
			"Right Arm of the Forbidden One",
			"Left Arm of the Forbidden One",
			"Right Leg of the Forbidden One",
			"Left Leg of the Forbidden One",
		},
		SemiLimited: []string{
			"Reinforcement of the Army",
			"Nobleman of Crossout",
			"Scapegoat",
			"Upstart Goblin",
			"Book of Moon",
		},
	},
	{
		Season:      2,
		Era:         "GX Era",
		Label:       "Season 2 — GX Era (TLM, CRV)",
		Editions:    "LOB–IOC + TLM, CRV",
		Description: "Classic Fusion era rules. Chaos Emperor Dragon, Yata-Garasu, Pot of Greed, and Graceful Charity rotate to Forbidden while classic staples remain Limited.",
		Forbidden: []string{
			"Chaos Emperor Dragon - Envoy of the End",
			"Yata-Garasu",
			"Pot of Greed",
			"Graceful Charity",
			"Change of Heart",
			"Delinquent Duo",
			"The Forceful Sentry",
			"Confiscation",
			"Painful Choice",
			"Imperial Order",
		},
		Limited: []string{
			"Monster Reborn",
			"Dark Hole",
			"Heavy Storm",
			"Snatch Steal",
			"Premature Burial",
			"Call of the Haunted",
			"Mirror Force",
			"Torrential Tribute",
			"Black Luster Soldier - Envoy of the Beginning",
			"Sangan",
			"Witch of the Black Forest",
			"Card Destruction",
			"Cyber-Stein",
		},
		SemiLimited: []string{
			"Cyber Dragon",
			"Power Bond",
			"Book of Moon",
		},
	},
	{
		Season:      3,
		Era:         "5D's Era",
		Label:       "Season 3 — 5D's Synchro Era (TDGS)",
		Editions:    "LOB–TDGS",
		Description: "Synchro Summoning era. Follows tighter competitive restrictions on generic draw, hand-rip, and board-wipe staples.",
		Forbidden: []string{
			"Pot of Greed",
			"Graceful Charity",
			"Change of Heart",
			"Delinquent Duo",
			"The Forceful Sentry",
			"Confiscation",
			"Painful Choice",
			"Imperial Order",
			"Chaos Emperor Dragon - Envoy of the End",
			"Yata-Garasu",
			"Raigeki",
			"Harpie's Feather Duster",
			"Snatch Steal",
			"Ring of Destruction",
		},
		Limited: []string{
			"Monster Reborn",
			"Heavy Storm",
			"Call of the Haunted",
			"Mirror Force",
			"Torrential Tribute",
			"Sangan",
			"Card Destruction",
			"Emergency Teleport",
			"Brain Control",
		},
		SemiLimited: []string{
			"Book of Moon",
			"Allure of Darkness",
		},
	},
}

func init() {
	for i := range SeasonRulesCatalog {
		r := &SeasonRulesCatalog[i]
		r.Overrides = buildOverrides(r.Forbidden, r.Limited, r.SemiLimited)
	}
}

// FindSeasonRuleset returns the ruleset for the given season number (defaults to Season 1).
func FindSeasonRuleset(season int) SeasonRuleset {
	for _, r := range SeasonRulesCatalog {
		if r.Season == season {
			return r
		}
	}
	return SeasonRulesCatalog[0]
}

// EffectiveBanStatus resolves a card's ban status under the specified Season ruleset.
// If the card is explicitly governed by the season's format list, that status wins over
// the modern TCG ban_status stored in the cards table.
func EffectiveBanStatus(season int, cardName, dbBanStatus string) string {
	norm := strings.ToLower(strings.TrimSpace(cardName))
	rules := FindSeasonRuleset(season)
	if status, ok := rules.Overrides[norm]; ok {
		return status
	}
	// In Season 1 (Duel Monsters Classic), any card not explicitly listed as Limited/Semi-Limited
	// is playable under classic rules even if modern TCG later banned it — unless explicitly forbidden above.
	if season == 1 && dbBanStatus == "Forbidden" {
		return "Limited"
	}
	if dbBanStatus == "" {
		return "Unlimited"
	}
	return dbBanStatus
}

// MaxCopiesForStatus returns the legal deck copy limit for a resolved ban status.
func MaxCopiesForStatus(status string) int {
	switch status {
	case "Forbidden":
		return 0
	case "Limited":
		return 1
	case "Semi-Limited":
		return 2
	default:
		return 3
	}
}

// GetActiveSeason queries the highest currently unlocked season from editions (defaults to 1).
func (s *Service) GetActiveSeason(ctx context.Context) int {
	var season int
	if err := s.db.QueryRow(ctx, `SELECT COALESCE(MAX(season), 1) FROM editions WHERE is_unlocked = TRUE`).Scan(&season); err != nil || season < 1 {
		return 1
	}
	return season
}

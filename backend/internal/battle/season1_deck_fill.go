package battle

import "strings"

const officialDeckSize = 40

// Authentic Season 1 (LOB, MRD, SRL, PSV, LON, IOC) thematic filler pools organized by difficulty tier.
// Every card respects official Season 1 copy limits via MaxAllowedCopies when filling NPC decks to 40 cards.
var season1FillerByTier = map[int][]string{
	1: {
		// Tier 1 (Lv. 1–5): Classic beginner Duelist Kingdom cards
		"Beaver Warrior", "Silver Fang", "Mammoth Graveyard", "Dragon Zombie",
		"Hitotsu-Me Giant", "Ryu-Kishin", "Petit Angel", "Petit Dragon",
		"Kojikocy", "Uraby", "Armored Lizard", "Island Turtle",
		"Feral Imp", "Giant Soldier of Stone", "Rogue Doll", "Terra the Terrible",
		"Dark Energy", "Stop Defense", "De-Spell", "Remove Trap",
		"Reinforcements", "Castle Walls", "Waboku", "Two-Pronged Attack",
		"Dian Keto the Cure Master", "Fissure", "Ookazi", "Mooyan Curry",
		"Block Attack", "Reverse Trap", "Just Desserts", "Dragon Capture Jar",
		"Celtic Guardian", "Mystic Clown", "Great White", "Skull Red Bird",
	},
	2: {
		// Tier 2 (Lv. 6–18): Stronger Duelist Kingdom / early Battle City cards
		"La Jinn the Mystical Genie of the Lamp", "7 Colored Fish", "Axe Raider",
		"Battle Ox", "Neo the Magic Swordsman", "Ryu-Kishin Powered",
		"Man-Eater Bug", "Wall of Illusion", "Trap Master", "Penguin Soldier",
		"Magician of Faith", "Sangan", "Witch of the Black Forest",
		"Giant Soldier of Stone", "White Magical Hat", "Buster Rancher",
		"Fissure", "Dark Hole", "Monster Reborn", "De-Spell", "Remove Trap",
		"Rush Recklessly", "Malevolent Nuzzler", "Axe of Despair",
		"Trap Hole", "Waboku", "Magic Jammer", "Seven Tools of the Bandit",
		"Reinforcements", "Just Desserts", "Gravity Bind", "Dust Tornado",
		"Kuriboh", "Hane-Hane", "Flash Assailant", "Gearfried the Iron Knight",
	},
	3: {
		// Tier 3 (Lv. 20–36): Competitive Battle City staples
		"Gemini Elf", "Vorse Raider", "Kycoo the Ghost Destroyer", "Bazoo the Soul-Eater",
		"Man-Eater Bug", "Wall of Illusion", "Magician of Faith", "Cyber Jar",
		"Mystic Tomato", "Shining Angel", "Sangan", "Witch of the Black Forest",
		"Dark Hole", "Monster Reborn", "Pot of Greed", "Graceful Charity",
		"Change of Heart", "Fissure", "Snatch Steal", "Premature Burial",
		"Mystical Space Typhoon", "Heavy Storm", "Nobleman of Crossout",
		"Axe of Despair", "Mage Power", "United We Stand",
		"Mirror Force", "Torrential Tribute", "Call of the Haunted",
		"Trap Hole", "Magic Cylinder", "Ring of Destruction",
		"Magic Jammer", "Seven Tools of the Bandit", "Waboku", "Dust Tornado",
		"Bottomless Trap Hole", "Scapegoat", "Book of Moon",
	},
	4: {
		// Tier 4 (Lv. 40–55): Elite Duel Monsters boss decks
		"Gemini Elf", "Kycoo the Ghost Destroyer", "Breaker the Magical Warrior",
		"Tribe-Infecting Virus", "D.D. Warrior Lady", "Sinister Serpent",
		"Sangan", "Witch of the Black Forest", "Magician of Faith", "Cyber Jar",
		"Pot of Greed", "Graceful Charity", "Change of Heart", "Monster Reborn",
		"Dark Hole", "Raigeki", "Heavy Storm", "Harpie's Feather Duster",
		"Snatch Steal", "Premature Burial", "Mystical Space Typhoon",
		"Nobleman of Crossout", "Book of Moon", "Scapegoat", "Painful Choice",
		"Delinquent Duo", "The Forceful Sentry", "Confiscation",
		"Mirror Force", "Torrential Tribute", "Call of the Haunted",
		"Ring of Destruction", "Imperial Order", "Magic Cylinder",
		"Solemn Judgment", "Waboku", "Seven Tools of the Bandit",
	},
	5: {
		// Tier 5 (Lv. 60): Pharaoh / King of Games championship pool
		"Breaker the Magical Warrior", "Tribe-Infecting Virus", "D.D. Warrior Lady",
		"Kycoo the Ghost Destroyer", "Sinister Serpent", "Magician of Faith",
		"Sangan", "Witch of the Black Forest", "Cyber Jar", "Fiber Jar",
		"Pot of Greed", "Graceful Charity", "Change of Heart", "Monster Reborn",
		"Dark Hole", "Raigeki", "Heavy Storm", "Harpie's Feather Duster",
		"Snatch Steal", "Premature Burial", "Mystical Space Typhoon",
		"Nobleman of Crossout", "Book of Moon", "Scapegoat", "Painful Choice",
		"Delinquent Duo", "The Forceful Sentry", "Confiscation",
		"Black Luster Soldier - Envoy of the Beginning", "Chaos Emperor Dragon - Envoy of the End",
		"Mirror Force", "Torrential Tribute", "Call of the Haunted",
		"Ring of Destruction", "Imperial Order", "Solemn Judgment",
	},
}

func init() {
	season1Editions := map[string]bool{
		"LOB": true, "MRD": true, "SRL": true, "PSV": true, "LON": true, "IOC": true,
	}
	for i := range AnimeDuelistCatalog {
		d := &AnimeDuelistCatalog[i]
		ok, _ := EvaluateDuelistUnlock(*d, season1Editions)
		if !ok || len(d.Deck) >= officialDeckSize {
			continue
		}

		// Track existing copy counts so no Limited/Semi-Limited/Unlimited cap is ever exceeded
		counts := make(map[string]int, officialDeckSize)
		for _, cname := range d.Deck {
			counts[strings.ToLower(strings.TrimSpace(cname))]++
		}

		filler := season1FillerByTier[d.Tier]
		if len(filler) == 0 {
			filler = season1FillerByTier[3]
		}

		// Pass 1: Add distinct thematic cards up to 1 copy first for variety
		for _, cname := range filler {
			if len(d.Deck) >= officialDeckSize {
				break
			}
			k := strings.ToLower(strings.TrimSpace(cname))
			if counts[k] >= 1 || counts[k] >= MaxAllowedCopies(cname) {
				continue
			}
			d.Deck = append(d.Deck, cname)
			counts[k]++
		}

		// Pass 2: If still under 40, allow legal additional copies (up to MaxAllowedCopies)
		for round := 0; round < 3 && len(d.Deck) < officialDeckSize; round++ {
			for _, cname := range filler {
				if len(d.Deck) >= officialDeckSize {
					break
				}
				k := strings.ToLower(strings.TrimSpace(cname))
				if counts[k] >= MaxAllowedCopies(cname) {
					continue
				}
				d.Deck = append(d.Deck, cname)
				counts[k]++
			}
		}
	}
}

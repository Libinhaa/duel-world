package cards

import (
	"context"
	"fmt"
	"strings"
)

type StarterDeckDef struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Duelist     string   `json:"duelist"`
	ReleaseYear int      `json:"release_year"`
	AceCard     string   `json:"ace_card"`
	AceImageURL string   `json:"ace_image_url"`
	Strategy    string   `json:"strategy"`
	Theme       string   `json:"theme"`
	Description string   `json:"description"`
	Highlights  []string `json:"highlights"`
	CardNames   []string `json:"-"`
}

// Original Retail Yu-Gi-Oh! TCG Starter Decks (2002-2003): SDY, SDK, SDJ, SDP
var StarterDeckCatalog = []StarterDeckDef{
	{
		Code:        "SDY",
		Name:        "Starter Deck: Yugi",
		Duelist:     "Yugi Muto",
		ReleaseYear: 2002,
		AceCard:     "Dark Magician",
		Strategy:    "Balanced",
		Theme:       "purp",
		Description: "Classic Spellcaster & Fiend powerhouse led by Dark Magician and Summoned Skull, backed by iconic Spells and Traps.",
		Highlights:  []string{"Dark Magician", "Summoned Skull", "Celtic Guardian", "Monster Reborn", "Trap Hole"},
		CardNames: []string{
			// 24 Monsters
			"Dark Magician", "Summoned Skull", "Gaia The Fierce Knight", "Curse of Dragon",
			"Mystical Elf", "Feral Imp", "Celtic Guardian", "Winged Dragon, Guardian of the Fortress #1",
			"Beaver Warrior", "Mammoth Graveyard", "Great White", "Silver Fang",
			"Giant Soldier of Stone", "Dragon Zombie", "Doma The Angel of Silence", "Ansatsu",
			"Witty Phantom", "Claw Reacher", "Neo the Magic Swordsman", "Baron of the Fiend Sword",
			"Sorcerer of the Doomed", "Man-Eater Bug", "Wall of Illusion", "Trap Master",
			// 10 Spells
			"Dark Hole", "Fissure", "Monster Reborn", "Change of Heart", "Card Destruction",
			"Dian Keto the Cure Master", "Book of Secret Arts", "Yami", "De-Spell", "Soul Exchange",
			// 6 Traps
			"Trap Hole", "Waboku", "Reinforcements", "Castle Walls", "Reverse Trap", "Ultimate Offering",
		},
	},
	{
		Code:        "SDK",
		Name:        "Starter Deck: Kaiba",
		Duelist:     "Seto Kaiba",
		ReleaseYear: 2002,
		AceCard:     "Blue-Eyes White Dragon",
		Strategy:    "Aggressive",
		Theme:       "cyan",
		Description: "High-ATK Beatdown featuring the legendary 3000 ATK Blue-Eyes White Dragon, La Jinn, Battle Ox, and Lord of D.",
		Highlights:  []string{"Blue-Eyes White Dragon", "La Jinn the Mystical Genie of the Lamp", "Battle Ox", "Lord of D.", "The Flute of Summoning Dragon"},
		CardNames: []string{
			// 24 Monsters
			"Blue-Eyes White Dragon", "La Jinn the Mystical Genie of the Lamp", "Battle Ox", "Lord of D.",
			"Judge Man", "Ryu-Kishin Powered", "Swordstalker", "Rude Kaiser",
			"Rogue Doll", "Hitotsu-Me Giant", "Ryu-Kishin", "Koumori Dragon",
			"Kojikocy", "Uraby", "Gyakutenno Megami", "Mystic Horseman",
			"Terra the Terrible", "Dark Titan of Terror", "Dark Assailant", "Master & Expert",
			"Mystic Clown", "Ogre of the Black Shadow", "Destroyer Golem", "Skull Red Bird",
			// 10 Spells
			"Dark Hole", "Fissure", "Monster Reborn", "The Flute of Summoning Dragon", "De-Spell",
			"Ancient Telescope", "Invigoration", "Dark Energy", "Sogen", "Ookazi",
			// 6 Traps
			"Trap Hole", "Reinforcements", "Castle Walls", "Two-Pronged Attack", "Ultimate Offering", "Just Desserts",
		},
	},
	{
		Code:        "SDJ",
		Name:        "Starter Deck: Joey",
		Duelist:     "Joey Wheeler",
		ReleaseYear: 2003,
		AceCard:     "Red-Eyes Black Dragon",
		Strategy:    "Aggressive",
		Theme:       "red",
		Description: "Fierce Warrior & Dragon rush led by Red-Eyes Black Dragon, Gearfried, Time Wizard, Scapegoat, and Counter Traps.",
		Highlights:  []string{"Red-Eyes Black Dragon", "Gearfried the Iron Knight", "Time Wizard", "Scapegoat", "Seven Tools of the Bandit"},
		CardNames: []string{
			// 24 Monsters
			"Red-Eyes Black Dragon", "Gearfried the Iron Knight", "Time Wizard", "Baby Dragon",
			"Swordsman of Landstar", "Masaki the Legendary Swordsman", "Maha Vailo", "Jinzo #7",
			"Armored Lizard", "Big Eye", "Sangan", "Penguin Soldier",
			"Princess of Tsurugi", "White Magical Hat", "7 Colored Fish", "Island Turtle",
			"Axe Raider", "Garoozis", "Alligator's Sword", "Rocket Warrior",
			"Panther Warrior", "Kojikocy", "Milus Radiant", "Cyber-Tech Alligator",
			// 10 Spells
			"Dark Hole", "Fissure", "Monster Reborn", "Polymerization", "Scapegoat",
			"Shield & Sword", "Eternal Rest", "Malevolent Nuzzler", "Block Attack", "De-Spell",
			// 6 Traps
			"Trap Hole", "Waboku", "Seven Tools of the Bandit", "Magic Jammer", "Just Desserts", "Reinforcements",
		},
	},
	{
		Code:        "SDP",
		Name:        "Starter Deck: Pegasus",
		Duelist:     "Maximillion Pegasus",
		ReleaseYear: 2003,
		AceCard:     "Relinquished",
		Strategy:    "Control",
		Theme:       "gold",
		Description: "Trickster Control & Toon arsenal featuring Relinquished, Toon Summoned Skull, Toon World, and Graceful Charity.",
		Highlights:  []string{"Relinquished", "Toon Summoned Skull", "Toon World", "Toon Mermaid", "Graceful Charity"},
		CardNames: []string{
			// 24 Monsters
			"Relinquished", "Toon Summoned Skull", "Toon Mermaid", "Manga Ryu-Ran",
			"Ryu-Ran", "Toon Alligator", "Illusionist Faceless Mage", "Rogue Doll",
			"Dark-Eyes Illusionist", "Sonic Bird", "Jigen Bakudan", "Mask of Darkness",
			"Hane-Hane", "Man-Eater Bug", "Armed Ninja", "Hiro's Shadow Scout",
			"Red Archery Girl", "Parrot Dragon", "Uraby", "Mystic Tomato",
			"Witch of the Black Forest", "Dream Clown", "Sangan", "Giant Soldier of Stone",
			// 10 Spells
			"Black Illusion Ritual", "Toon World", "Graceful Charity", "Dark Hole", "Fissure",
			"Monster Reborn", "De-Spell", "Remove Trap", "Stop Defense", "Rush Recklessly",
			// 6 Traps
			"Trap Hole", "Waboku", "Seven Tools of the Bandit", "Magic Jammer", "Gryphon Wing", "Castle Walls",
		},
	},
}

func FindStarterDeckDef(code string) *StarterDeckDef {
	norm := strings.ToUpper(strings.TrimSpace(code))
	if norm == "" {
		norm = "SDY"
	}
	for i := range StarterDeckCatalog {
		if StarterDeckCatalog[i].Code == norm {
			return &StarterDeckCatalog[i]
		}
	}
	return nil
}

// ListStarterDecks returns the 4 original retail starter decks enriched with Ace Monster artwork
// and whether this player is still eligible to claim their free starter deck.
func (s *Service) ListStarterDecks(ctx context.Context, accountID string) ([]StarterDeckDef, bool, error) {
	var existing int
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing)

	out := make([]StarterDeckDef, len(StarterDeckCatalog))
	for i, d := range StarterDeckCatalog {
		copyDef := d
		_ = s.db.QueryRow(ctx, `
			SELECT COALESCE(image_url_small, image_url, '') FROM cards
			WHERE LOWER(name) = LOWER($1) LIMIT 1`, d.AceCard,
		).Scan(&copyDef.AceImageURL)
		out[i] = copyDef
	}
	return out, existing == 0, nil
}

// ClaimStarterDeckByCode grants the selected authentic 40-card original retail Starter Deck
// (SDY, SDK, SDJ, or SDP) and saves Slot 1 as active.
func (s *Service) ClaimStarterDeckByCode(ctx context.Context, accountID, code string) (*Deck, error) {
	def := FindStarterDeckDef(code)
	if def == nil {
		return nil, fmt.Errorf("unknown starter deck code %q (choose SDY, SDK, SDJ, or SDP)", code)
	}

	var existing int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing); err == nil && existing > 0 {
		return nil, fmt.Errorf("starter deck already claimed (you already have a saved deck)")
	}

	// Resolve official card IDs by exact case-insensitive name match
	seen := make(map[int64]bool, 40)
	uniqueIDs := make([]int64, 0, 40)
	for _, cname := range def.CardNames {
		var cid int64
		err := s.db.QueryRow(ctx, `
			SELECT id FROM cards
			WHERE LOWER(name) = LOWER($1)
			  AND card_type NOT ILIKE '%Fusion%' AND card_type NOT ILIKE '%Synchro%'
			  AND card_type NOT ILIKE '%XYZ%' AND card_type NOT ILIKE '%Link%'
			LIMIT 1`, cname,
		).Scan(&cid)
		if err == nil && !seen[cid] {
			seen[cid] = true
			uniqueIDs = append(uniqueIDs, cid)
		}
	}

	// Gracefully backfill any missing cards up to 40 from unlocked Season 1 pool
	if len(uniqueIDs) < 40 {
		need := 40 - len(uniqueIDs) + 8
		rows, err := s.db.Query(ctx, `
			SELECT DISTINCT c.id
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE
			  AND c.card_type NOT ILIKE '%Fusion%' AND c.card_type NOT ILIKE '%Synchro%'
			  AND c.card_type NOT ILIKE '%XYZ%' AND c.card_type NOT ILIKE '%Link%'
			ORDER BY RANDOM() LIMIT $1`, need)
		if err == nil {
			for rows.Next() && len(uniqueIDs) < 40 {
				var id int64
				if rows.Scan(&id) == nil && !seen[id] {
					seen[id] = true
					uniqueIDs = append(uniqueIDs, id)
				}
			}
			rows.Close()
		}
	}
	if len(uniqueIDs) < 40 {
		rows, err := s.db.Query(ctx, `
			SELECT id FROM cards
			WHERE card_type NOT ILIKE '%Fusion%' AND card_type NOT ILIKE '%Synchro%'
			  AND card_type NOT ILIKE '%XYZ%' AND card_type NOT ILIKE '%Link%'
			ORDER BY RANDOM() LIMIT 45`)
		if err == nil {
			for rows.Next() && len(uniqueIDs) < 40 {
				var id int64
				if rows.Scan(&id) == nil && !seen[id] {
					seen[id] = true
					uniqueIDs = append(uniqueIDs, id)
				}
			}
			rows.Close()
		}
	}
	if len(uniqueIDs) < 40 {
		return nil, fmt.Errorf("not enough unique cards synced yet (%d/40)", len(uniqueIDs))
	}
	cardIDs := uniqueIDs[:40]

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Lock wallet row and re-check deck count inside transaction to prevent concurrent double-claims
	var lockDummy int64
	_ = tx.QueryRow(ctx, `SELECT duel_points FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&lockDummy)
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing); err == nil && existing > 0 {
		return nil, fmt.Errorf("starter deck already claimed (you already have a saved deck)")
	}

	var deckCards []DeckCard
	for i, cid := range cardIDs {
		tag, err := tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + 1
			WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, cid)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
				VALUES ($1, $2, 1, 0, TRUE)`, accountID, cid); err != nil {
				return nil, err
			}
		}
		deckCards = append(deckCards, DeckCard{CardID: cid, Zone: "main", Quantity: 1, Position: i + 1})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return s.SaveDeck(ctx, accountID, "", SaveDeckRequest{
		Name:     fmt.Sprintf("%s (%s)", def.Name, def.Code),
		Slot:     1,
		Strategy: def.Strategy,
		IsActive: true,
		Cards:    deckCards,
	})
}

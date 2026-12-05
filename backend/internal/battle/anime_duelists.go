package battle

import (
	"context"
	"fmt"
	"strings"
)

// AnimeDuelist represents a canonical Yu-Gi-Oh! anime duelist, their signature deck,
// and the TCG editions required to unlock them.
type AnimeDuelist struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Title            string   `json:"title"`
	Era              string   `json:"era"` // "Duel Monsters", "GX Era", "5D's Era", "ZEXAL Era", "ARC-V Era", "VRAINS Era"
	Arc              string   `json:"arc"`
	Archetype        string   `json:"archetype"`
	AceCard          string   `json:"ace_card"`
	AceImageURL      string   `json:"ace_image_url,omitempty"`
	Tier             int      `json:"tier"` // 1..5
	RequiredEditions []string `json:"required_editions"`
	Deck             []string `json:"deck"`
	Unlocked         bool     `json:"unlocked"`
	MissingEditions  []string `json:"missing_editions,omitempty"`
}

// AnimeDuelistCatalog contains duelists who appeared and dueled across the Yu-Gi-Oh! anime series.
// Unlock state is computed dynamically from the unlocked 1.0 editions in PostgreSQL (LOB, MRD, SRL, PSV, LON, IOC).
var AnimeDuelistCatalog = []AnimeDuelist{
	// ==================== DUEL MONSTERS ERA — UNLOCKED IN 1.0 (LOB, MRD, SRL, PSV, LON, IOC) ====================
	{
		ID: "yami-yugi", Name: "Yami Yugi", Title: "King of Games", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Dark Magician & Chaos", AceCard: "Dark Magician", Tier: 4,
		RequiredEditions: []string{"LOB", "MRD", "SRL", "PSV", "IOC"},
		Deck: []string{
			"Dark Magician", "Dark Magician", "Summoned Skull", "Buster Blader", "Black Luster Soldier - Envoy of the Beginning",
			"Gaia The Fierce Knight", "Curse of Dragon", "Celtic Guardian", "Mystical Elf", "Beaver Warrior",
			"Feral Imp", "Giant Soldier of Stone", "Kuriboh", "Kuriboh", "Catapult Turtle", "Sangan",
			"Monster Reborn", "Pot of Greed", "Swords of Revealing Light", "Mirror Force", "Spellbinding Circle",
		},
	},
	{
		ID: "yugi-muto", Name: "Yugi Muto", Title: "Vessel of the Millennium Puzzle", Era: "Duel Monsters", Arc: "Duelist Kingdom / Ceremonial Battle",
		Archetype: "Exodia & Classic Monsters", AceCard: "Exodia the Forbidden One", Tier: 3,
		RequiredEditions: []string{"LOB", "MRD", "SRL"},
		Deck: []string{
			"Exodia the Forbidden One", "Right Arm of the Forbidden One", "Left Arm of the Forbidden One",
			"Right Leg of the Forbidden One", "Left Leg of the Forbidden One",
			"Kuriboh", "Silver Fang", "Giant Soldier of Stone", "Winged Dragon, Guardian of the Fortress #1",
			"Celtic Guardian", "Mystical Elf", "Summoned Skull", "Witch of the Black Forest", "Sangan",
			"Swords of Revealing Light", "Pot of Greed", "Graceful Charity", "Waboku",
		},
	},
	{
		ID: "solomon-muto", Name: "Solomon Muto (Grandpa)", Title: "Legendary Game Shop Master", Era: "Duel Monsters", Arc: "Episode 1 / Grand Championship",
		Archetype: "Ancient Treasures & Exodia", AceCard: "Exodia the Forbidden One", Tier: 2,
		RequiredEditions: []string{"LOB", "MRD"},
		Deck: []string{
			"Exodia the Forbidden One", "Blue-Eyes White Dragon", "Mystical Elf", "Celtic Guardian",
			"Giant Soldier of Stone", "Sangan", "Summoned Skull", "Dark Magician",
			"Swords of Revealing Light", "Dark Hole", "Monster Reborn",
		},
	},
	{
		ID: "seto-kaiba", Name: "Seto Kaiba", Title: "CEO of KaibaCorp", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Blue-Eyes White Dragon", AceCard: "Blue-Eyes White Dragon", Tier: 4,
		RequiredEditions: []string{"LOB", "MRD", "SRL", "PSV"},
		Deck: []string{
			"Blue-Eyes White Dragon", "Blue-Eyes White Dragon", "Blue-Eyes White Dragon",
			"La Jinn the Mystical Genie of the Lamp", "La Jinn the Mystical Genie of the Lamp",
			"Battle Ox", "Lord of D.", "Ryu-Kishin Powered", "Swordstalker", "Judge Man",
			"Saggi the Dark Clown", "Mystic Horseman", "Hitotsu-Me Giant", "Rude Kaiser",
			"The Flute of Summoning Dragon", "Ring of Destruction", "Soul Exchange", "Monster Reborn",
		},
	},
	{
		ID: "joey-wheeler", Name: "Joey Wheeler", Title: "Red-Eyes Street Duelist", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Red-Eyes & Gamble Warriors", AceCard: "Red-Eyes Black Dragon", Tier: 3,
		RequiredEditions: []string{"LOB", "MRD", "PSV", "IOC"},
		Deck: []string{
			"Red-Eyes Black Dragon", "Jinzo", "Time Wizard", "Baby Dragon", "Flame Swordsman",
			"Gearfried the Iron Knight", "Axe Raider", "Alligator's Sword", "Garoozis", "Battle Warrior",
			"Masaki the Legendary Swordsman", "Tiger Axe", "Swordsman of Landstar", "Little-Winguard",
			"Scapegoat", "Kunai with Chain", "Graceful Dice", "Skull Dice",
		},
	},
	{
		ID: "mai-valentine", Name: "Mai Valentine", Title: "Mistress of the Harpies", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Harpie Lady", AceCard: "Harpie Lady Sisters", Tier: 2,
		RequiredEditions: []string{"MRD", "PSV"},
		Deck: []string{
			"Harpie Lady", "Harpie Lady", "Harpie Lady", "Harpie Lady Sisters",
			"Birdface", "Sonic Bird", "Shadow of Eyes", "Elegant Egotist",
			"Cyber Shield", "Mirror Wall", "Harpie's Feather Duster", "Rising Air Current",
		},
	},
	{
		ID: "maximillion-pegasus", Name: "Maximillion Pegasus", Title: "Creator of Duel Monsters", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Toon & Relinquished", AceCard: "Relinquished", Tier: 3,
		RequiredEditions: []string{"SRL", "PSV"},
		Deck: []string{
			"Relinquished", "Thousand-Eyes Restrict", "Blue-Eyes Toon Dragon", "Toon Summoned Skull",
			"Toon Mermaid", "Manga Ryu-Ran", "Toon Alligator", "Parrot Dragon", "Dark Rabbit",
			"Ryu-Ran", "Sonic Bird", "Senju of the Thousand Hands", "Toon World", "Black Illusion Ritual",
		},
	},
	{
		ID: "weevil-underwood", Name: "Weevil Underwood", Title: "Regional Insect Champion", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Insects & Great Moth", AceCard: "Perfectly Ultimate Great Moth", Tier: 2,
		RequiredEditions: []string{"LOB", "MRD", "PSV"},
		Deck: []string{
			"Perfectly Ultimate Great Moth", "Great Moth", "Insect Queen", "Cocoon of Evolution",
			"Jirai Gumo", "Basic Insect", "Killer Needle", "Hercules Beetle", "Man-Eater Bug",
			"Kuwagata Alpha", "Gokibore", "Leghul", "Forest", "Laser Cannon Armor",
		},
	},
	{
		ID: "rex-raptor", Name: "Rex Raptor", Title: "Dinosaur Duelist Runner-Up", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Dinosaurs & Dragons", AceCard: "Serpent Night Dragon", Tier: 2,
		RequiredEditions: []string{"LOB", "MRD", "SRL"},
		Deck: []string{
			"Serpent Night Dragon", "Red-Eyes Black Dragon", "Two-Headed King Rex", "Two-Headed King Rex",
			"Crawling Dragon #2", "Sword Arm of Dragon", "Uraby", "Megazowler", "Trakodon",
			"Bracchio-raidus", "Wasteland", "Raise Body Heat",
		},
	},
	{
		ID: "mako-tsunami", Name: "Mako Tsunami", Title: "Master of the Seven Seas", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Umi Ocean & Fish", AceCard: "The Legendary Fisherman", Tier: 2,
		RequiredEditions: []string{"LOB", "MRD", "PSV", "LON"},
		Deck: []string{
			"The Legendary Fisherman", "Kairyu-Shin", "Amphibian Beast", "Great White",
			"7 Colored Fish", "7 Colored Fish", "Giant Red Seasnake", "Fiend Kraken", "Jellyfish",
			"Flying Fish", "Umi", "A Legendary Ocean", "Tornado Wall",
		},
	},
	{
		ID: "tea-gardner", Name: "Téa Gardner", Title: "Heart of Friendship", Era: "Duel Monsters", Arc: "Duelist Kingdom / Virtual World",
		Archetype: "Fairies & Spellcasters", AceCard: "Magician of Faith", Tier: 1,
		RequiredEditions: []string{"LOB", "MRD", "SRL"},
		Deck: []string{
			"Magician of Faith", "Gemini Elf", "Mystical Elf", "Petit Angel", "Shining Friendship",
			"Happy Lover", "Fire Sorcerer", "Skelengel", "Waboku", "Dian Keto the Cure Master", "Silver Bow and Arrow",
		},
	},
	{
		ID: "tristan-taylor", Name: "Tristan Taylor", Title: "Loyal Frontline Brawler", Era: "Duel Monsters", Arc: "Virtual World",
		Archetype: "Warriors & Machines", AceCard: "Cyber Commander", Tier: 1,
		RequiredEditions: []string{"LOB", "MRD", "IOC"},
		Deck: []string{
			"Cyber Commander", "Battle Steer", "Lava Battleguard", "Swamp Battleguard",
			"Gagagigo", "Giga Gagagigo", "Karbonala Warrior", "Hitotsu-Me Giant", "Block Attack",
		},
	},
	{
		ID: "mokuba-kaiba", Name: "Mokuba Kaiba", Title: "Vice President of KaibaCorp", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Hungry Burger & Beasts", AceCard: "Hungry Burger", Tier: 1,
		RequiredEditions: []string{"LOB", "MRD", "SRL"},
		Deck: []string{
			"Hungry Burger", "Krokodilus", "Man-Eating Plant", "Mystical Sheep #2",
			"Kuriboh", "Petit Dragon", "Bio Plant", "Hamburger Recipe",
		},
	},
	{
		ID: "yami-bakura", Name: "Yami Bakura", Title: "Spirit of the Millennium Ring", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Occult Fiends & Destiny Board", AceCard: "Dark Necrofear", Tier: 4,
		RequiredEditions: []string{"MRD", "LON"},
		Deck: []string{
			"Dark Necrofear", "Dark Necrofear", "Earl of Demise", "Headless Knight",
			"The Gross Ghost of Fled Dreams", "Portrait's Secret", "Earthbound Spirit",
			"Morphing Jar", "Man-Eater Bug", "Summoned Skull", "Change of Heart", "Destiny Board", "The Dark Door",
		},
	},
	{
		ID: "bandit-keith", Name: "Bandit Keith", Title: "Former Intercontinental Champion", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Heavy Machines", AceCard: "Barrel Dragon", Tier: 3,
		RequiredEditions: []string{"MRD", "SRL", "PSV"},
		Deck: []string{
			"Barrel Dragon", "Barrel Dragon", "Slot Machine", "Pendulum Machine", "Launcher Spider",
			"Mechanicalchaser", "Blast Juggler", "7 Completed", "Limiter Removal", "Time Machine",
		},
	},
	{
		ID: "panik", Name: "PaniK", Title: "Player Killer of Darkness", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Castle of Dark Illusions", AceCard: "Castle of Dark Illusions", Tier: 2,
		RequiredEditions: []string{"MRD"},
		Deck: []string{
			"Castle of Dark Illusions", "King of Yamimakai", "Barox", "Dark Chimera",
			"Metal Guardian", "Reaper of the Cards", "Wall of Illusion", "Yami",
		},
	},
	{
		ID: "paradox-brothers", Name: "Paradox Brothers", Title: "Labyrinth Gate Guardians", Era: "Duel Monsters", Arc: "Duelist Kingdom",
		Archetype: "Gate Guardian & Labyrinth", AceCard: "Gate Guardian", Tier: 3,
		RequiredEditions: []string{"MRD"},
		Deck: []string{
			"Gate Guardian", "Sanga of the Thunder", "Kazejin", "Suijin",
			"Labyrinth Wall", "Wall Shadow", "Shadow Ghoul", "Dungeon Worm",
			"Monster Tamer", "Jirai Gumo", "Labyrinth Tank",
		},
	},
	{
		ID: "bonz", Name: "Bonz", Title: "Graveyard Zombie Duelist", Era: "Duel Monsters", Arc: "Duelist Kingdom / Battle City",
		Archetype: "Zombies & Pumpking", AceCard: "Pumpking the King of Ghosts", Tier: 2,
		RequiredEditions: []string{"MRD", "PSV"},
		Deck: []string{
			"Pumpking the King of Ghosts", "Armored Zombie", "Clown Zombie", "Dragon Zombie",
			"Crass Clown", "Castle of Dark Illusions", "Zanki", "Call of the Haunted", "Wasteland",
		},
	},
	{
		ID: "rebecca-hawkins", Name: "Rebecca Hawkins", Title: "Child Prodigy Champion", Era: "Duel Monsters", Arc: "Post-Duelist Kingdom / Grand Championship",
		Archetype: "Graveyard Burn & Stall", AceCard: "Shadow Ghoul", Tier: 3,
		RequiredEditions: []string{"MRD", "SRL", "PSV"},
		Deck: []string{
			"Shadow Ghoul", "Cannon Soldier", "Witch of the Black Forest", "Sangan",
			"Millennium Shield", "Marie the Fallen One", "Gravity Bind", "Ring of Magnetism", "Tribute to the Doomed",
		},
	},
	{
		ID: "espa-roba", Name: "Espa Roba", Title: "Self-Proclaimed Psychic Duelist", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Jinzo & Cyber Machines", AceCard: "Jinzo", Tier: 3,
		RequiredEditions: []string{"PSV", "IOC"},
		Deck: []string{
			"Jinzo", "Jinzo", "Reflect Bounder", "Cyber Raider", "Jinzo #7",
			"Psychic Kappa", "Blast Juggler", "Limiter Removal", "Premature Burial",
		},
	},
	{
		ID: "arkana", Name: "Arkana (Pandora)", Title: "Master of Magicians", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Dark Magician Control", AceCard: "Dark Magician", Tier: 3,
		RequiredEditions: []string{"LOB", "MRD", "SRL", "PSV", "LON"},
		Deck: []string{
			"Dark Magician", "Dark Magician", "Mystic Tomato", "Dark Elf", "Rogue Doll",
			"Illusionist Faceless Mage", "Thousand Knives", "Monster Reborn", "Ectoplasmer", "Mirror Force",
		},
	},
	{
		ID: "rare-hunter", Name: "Rare Hunter (Seeker)", Title: "Ghouls Exodia Collector", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Exodia Turbo", AceCard: "Exodia the Forbidden One", Tier: 3,
		RequiredEditions: []string{"LOB", "MRD", "SRL"},
		Deck: []string{
			"Exodia the Forbidden One", "Right Arm of the Forbidden One", "Left Arm of the Forbidden One",
			"Right Leg of the Forbidden One", "Left Leg of the Forbidden One",
			"Sangan", "Witch of the Black Forest", "Gearfried the Iron Knight",
			"Pot of Greed", "Graceful Charity", "Painful Choice", "Swords of Revealing Light",
		},
	},
	{
		ID: "lumis-umbra", Name: "Lumis & Umbra", Title: "Rare Hunter Tag-Team Duo", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Masked Beasts & Masks", AceCard: "The Masked Beast", Tier: 3,
		RequiredEditions: []string{"LON"},
		Deck: []string{
			"The Masked Beast", "Masked Beast Des Gardius", "Melchid the Four-Face Beast",
			"Grand Tiki Elder", "Shining Abyss", "Nuvia the Wicked",
			"Mask of Brutality", "Mask of Restrict", "Mask of Dispel", "Mask of the Accursed",
		},
	},
	{
		ID: "johnny-steps", Name: "Johnny Steps", Title: "Dance Floor Duelist", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Musician King & Sound", AceCard: "Musician King", Tier: 1,
		RequiredEditions: []string{"MRD", "SRL"},
		Deck: []string{
			"Musician King", "Witch of the Black Forest", "Lady of Faith",
			"Sonic Maid", "Spirit of the Harp", "High Tide Gyojin",
		},
	},
	{
		ID: "duke-devlin", Name: "Duke Devlin", Title: "Creator of Dungeon Dice Monsters", Era: "Duel Monsters", Arc: "Dungeon Dice / Virtual World",
		Archetype: "Dice & Strike Ninja", AceCard: "Strike Ninja", Tier: 2,
		RequiredEditions: []string{"MRD", "PSV", "IOC"},
		Deck: []string{
			"Strike Ninja", "Gradius", "Gradius' Option", "Dungeon Worm",
			"Summoned Skull", "Graceful Dice", "Skull Dice",
		},
	},
	{
		ID: "serenity-wheeler", Name: "Serenity Wheeler", Title: "Courageous Younger Sister", Era: "Duel Monsters", Arc: "Virtual World",
		Archetype: "Healing Angels & Fairies", AceCard: "St. Joan", Tier: 1,
		RequiredEditions: []string{"LOB", "LON"},
		Deck: []string{
			"St. Joan", "Marie the Fallen One", "Goddess with the Third Eye",
			"Cure Mermaid", "Mystical Elf", "Dian Keto the Cure Master",
		},
	},

	// ==================== DUEL MONSTERS ERA — LOCKED (REQUIRES POST-1.0 DM EXPANSIONS) ====================
	{
		ID: "marik-ishtar", Name: "Marik Ishtar", Title: "Leader of the Rare Hunters", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Egyptian God & Slime", AceCard: "The Winged Dragon of Ra", Tier: 4,
		RequiredEditions: []string{"PGD"},
		Deck: []string{"The Winged Dragon of Ra", "Revival Jam", "Humanoid Worm Drake", "Drillago", "Jam Breeding Machine"},
	},
	{
		ID: "yami-marik", Name: "Yami Marik", Title: "Master of the Shadow Game", Era: "Duel Monsters", Arc: "Battle City Finals",
		Archetype: "Ra & Torture Burn", AceCard: "Lava Golem", Tier: 5,
		RequiredEditions: []string{"PGD"},
		Deck: []string{"The Winged Dragon of Ra", "Lava Golem", "Helpoemer", "Newdoria", "Bowganian", "Nightmare Wheel"},
	},
	{
		ID: "odion", Name: "Odion (Rishid)", Title: "Devoted Tombkeeper", Era: "Duel Monsters", Arc: "Battle City Finals",
		Archetype: "Trap Monsters & Serket", AceCard: "Mystical Beast of Serket", Tier: 3,
		RequiredEditions: []string{"PGD"},
		Deck: []string{"Mystical Beast of Serket", "Embodiment of Apophis", "Temple of the Kings", "Mirror Force"},
	},
	{
		ID: "ishizu-ishtar", Name: "Ishizu Ishtar", Title: "Keeper of the Millennium Necklace", Era: "Duel Monsters", Arc: "Battle City Finals",
		Archetype: "Earth Fairies & Mill", AceCard: "Mudora", Tier: 4,
		RequiredEditions: []string{"DCR"},
		Deck: []string{"Mudora", "Kelbek", "Agido", "Zolga", "Blast Held by a Tribute", "Exchange of the Spirit"},
	},
	{
		ID: "strings", Name: "Strings", Title: "Marik's Silent Puppet", Era: "Duel Monsters", Arc: "Battle City",
		Archetype: "Slifer & Revival Jam Loop", AceCard: "Slifer the Sky Dragon", Tier: 4,
		RequiredEditions: []string{"PGD"},
		Deck: []string{"Slifer the Sky Dragon", "Revival Jam", "Humanoid Slime", "Infinite Cards", "Card of Safe Return"},
	},
	{
		ID: "noah-kaiba", Name: "Noah Kaiba", Title: "Ruler of the Virtual World", Era: "Duel Monsters", Arc: "Virtual World",
		Archetype: "Spirit Monsters & Shinato", AceCard: "Shinato, King of a Higher Plane", Tier: 4,
		RequiredEditions: []string{"LOD", "DCR"},
		Deck: []string{"Shinato, King of a Higher Plane", "Hino-Kagu-Tsuchi", "Yamata Dragon", "Susa Soldier", "Asura Priest"},
	},
	{
		ID: "dartz", Name: "Dartz", Title: "King of Atlantis", Era: "Duel Monsters", Arc: "Waking the Dragons",
		Archetype: "Orichalcos & Divine Serpent", AceCard: "The Seal of Orichalcos", Tier: 5,
		RequiredEditions: []string{"ORICHALCOS"},
		Deck: []string{"The Seal of Orichalcos", "Divine Serpent Geh", "Orichalcos Shunoros", "Mirror Knight Calling"},
	},
	{
		ID: "rafael", Name: "Rafael", Title: "Guardian of the Seal", Era: "Duel Monsters", Arc: "Waking the Dragons",
		Archetype: "Guardians", AceCard: "Guardian Eatos", Tier: 4,
		RequiredEditions: []string{"DCR"},
		Deck: []string{"Guardian Eatos", "Guardian Dreadscythe", "Guardian Grarl", "Guardian Elma", "Backup Gardna"},
	},
	{
		ID: "alister", Name: "Alister (Amelda)", Title: "Avenger of Atlantis", Era: "Duel Monsters", Arc: "Waking the Dragons",
		Archetype: "Fire & Air Fortress", AceCard: "Gorlag", Tier: 3,
		RequiredEditions: []string{"DCR"},
		Deck: []string{"Gorlag", "The Seal of Orichalcos", "Toon World", "Cyber Soldier"},
	},
	{
		ID: "valon", Name: "Valon", Title: "Armor Brawler of Doma", Era: "Duel Monsters", Arc: "Waking the Dragons",
		Archetype: "Psychic Armor", AceCard: "The Seal of Orichalcos", Tier: 3,
		RequiredEditions: []string{"ORICHALCOS"},
		Deck: []string{"The Seal of Orichalcos", "Psychic Armor Head", "Active Guard", "Burning Knuckle"},
	},
	{
		ID: "zigfried-von-schroeder", Name: "Zigfried von Schroeder", Title: "Schroeder Corp Aristocrat", Era: "Duel Monsters", Arc: "Grand Championship",
		Archetype: "Valkyrie", AceCard: "Valkyrie Brunhilde", Tier: 4,
		RequiredEditions: []string{"SHVA"},
		Deck: []string{"Valkyrie Brunhilde", "Valkyrie Erste", "Valkyrie Zweite", "Ride of the Valkyries"},
	},
	{
		ID: "leon-von-schroeder", Name: "Leon von Schroeder", Title: "Fairy Tale Prodigy", Era: "Duel Monsters", Arc: "Grand Championship",
		Archetype: "Golden Castle Fairy Tales", AceCard: "Golden Castle of Stromberg", Tier: 3,
		RequiredEditions: []string{"BLRR"},
		Deck: []string{"Golden Castle of Stromberg", "Prinzessin", "Pumpkin Carriage", "Hexe Trude"},
	},
	{
		ID: "thief-king-bakura", Name: "Thief King Bakura", Title: "Avatar of Zorc Necrophades", Era: "Duel Monsters", Arc: "Dawn of the Duel",
		Archetype: "Diabound & Undead Lock", AceCard: "Diabound Kernel", Tier: 5,
		RequiredEditions: []string{"DCR"},
		Deck: []string{"Diabound Kernel", "Dark Necrofear", "Necroface", "Curse Necrofear"},
	},

	// ==================== GX ERA — LOCKED (REQUIRES TLM / CRV) ====================
	{
		ID: "jaden-yuki", Name: "Jaden Yuki", Title: "Slifer Red Prodigy", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Elemental HERO", AceCard: "Elemental HERO Flame Wingman", Tier: 3,
		RequiredEditions: []string{"TLM"},
		Deck: []string{"Elemental HERO Flame Wingman", "Elemental HERO Avian", "Elemental HERO Burstinatrix", "Elemental HERO Sparkman", "Elemental HERO Clayman", "Winged Kuriboh"},
	},
	{
		ID: "chazz-princeton", Name: "Chazz Princeton", Title: "The Chazz", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Armed Dragon & Ojama", AceCard: "Armed Dragon LV7", Tier: 3,
		RequiredEditions: []string{"TLM", "CRV"},
		Deck: []string{"Armed Dragon LV7", "Armed Dragon LV5", "Ojama Yellow", "Ojama Green", "Ojama Black", "VWXYZ-Dragon Catapult Cannon"},
	},
	{
		ID: "zane-truesdale", Name: "Zane Truesdale", Title: "Kaiser of Obelisk Blue", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Cyber Dragon", AceCard: "Cyber End Dragon", Tier: 4,
		RequiredEditions: []string{"CRV"},
		Deck: []string{"Cyber End Dragon", "Cyber Twin Dragon", "Cyber Dragon", "Proto-Cyber Dragon", "Power Bond", "Limiter Removal"},
	},
	{
		ID: "alexis-rhodes", Name: "Alexis Rhodes", Title: "Queen of Obelisk Blue", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Cyber Girls & Cyber Angels", AceCard: "Cyber Blader", Tier: 3,
		RequiredEditions: []string{"CRV"},
		Deck: []string{"Cyber Blader", "Etoile Cyber", "Blade Skater", "Cyber Angel Benten"},
	},
	{
		ID: "syrus-truesdale", Name: "Syrus Truesdale", Title: "Vehicroid Tactician", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Vehicroid", AceCard: "Steam Gyroid", Tier: 2,
		RequiredEditions: []string{"CRV"},
		Deck: []string{"Steam Gyroid", "Steamroid", "Drillroid", "Jetroid", "Gyroid", "Power Bond"},
	},
	{
		ID: "vellian-crowler", Name: "Dr. Vellian Crowler", Title: "Obelisk Blue Chancellor", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Ancient Gear", AceCard: "Ancient Gear Golem", Tier: 3,
		RequiredEditions: []string{"TLM"},
		Deck: []string{"Ancient Gear Golem", "Ancient Gear Beast", "Ancient Gear Soldier", "Ancient Gear Castle"},
	},
	{
		ID: "bastion-misawa", Name: "Bastion Misawa", Title: "Ra Yellow Strategist", Era: "GX Era", Arc: "Duel Academy",
		Archetype: "Water Dragon & Chemical", AceCard: "Water Dragon", Tier: 3,
		RequiredEditions: []string{"TLM", "CRV"},
		Deck: []string{"Water Dragon", "Hydrogeddon", "Oxygeddon", "Bonding - H2O"},
	},
	{
		ID: "aster-phoenix", Name: "Aster Phoenix", Title: "Pro League Prodigy", Era: "GX Era", Arc: "Society of Light",
		Archetype: "Destiny HERO", AceCard: "Destiny HERO - Plasma", Tier: 4,
		RequiredEditions: []string{"TLM"},
		Deck: []string{"Destiny HERO - Plasma", "Destiny HERO - Dogma", "Destiny HERO - Malicious", "Destiny HERO - Diamond Dude"},
	},
	{
		ID: "jesse-anderson", Name: "Jesse Anderson", Title: "Crystal Beast Duelist", Era: "GX Era", Arc: "Dimension World",
		Archetype: "Crystal Beast", AceCard: "Rainbow Dragon", Tier: 4,
		RequiredEditions: []string{"TLM"},
		Deck: []string{"Rainbow Dragon", "Crystal Beast Sapphire Pegasus", "Crystal Beast Ruby Carbuncle", "Crystal Beast Topaz Tiger"},
	},
	{
		ID: "yubel", Name: "Yubel", Title: "Spirit of Twisted Love", Era: "GX Era", Arc: "Dimension World",
		Archetype: "Yubel & Sacred Beasts", AceCard: "Yubel", Tier: 5,
		RequiredEditions: []string{"TLM"},
		Deck: []string{"Yubel", "Yubel - Terror Incarnate", "Yubel - The Ultimate Nightmare", "Mystic Tomato"},
	},

	// ==================== 5D's ERA — LOCKED (REQUIRES TDGS) ====================
	{
		ID: "yusei-fudo", Name: "Yusei Fudo", Title: "Crimson Dragon Signer", Era: "5D's Era", Arc: "Fortune Cup / Dark Signers",
		Archetype: "Synchron & Stardust", AceCard: "Stardust Dragon", Tier: 4,
		RequiredEditions: []string{"TDGS"},
		Deck: []string{"Stardust Dragon", "Junk Warrior", "Junk Synchron", "Speed Warrior", "Quillbolt Hedgehog", "Sonic Chick"},
	},
	{
		ID: "jack-atlas", Name: "Jack Atlas", Title: "Master of Faster", Era: "5D's Era", Arc: "Fortune Cup / WRGP",
		Archetype: "Resonator & Red Dragon", AceCard: "Red Dragon Archfiend", Tier: 4,
		RequiredEditions: []string{"TDGS"},
		Deck: []string{"Red Dragon Archfiend", "Vice Dragon", "Dark Resonator", "Mad Archfiend", "Exploder Dragonwing"},
	},
	{
		ID: "akiza-izinski", Name: "Akiza Izinski", Title: "Black Rose Witch", Era: "5D's Era", Arc: "Fortune Cup / Dark Signers",
		Archetype: "Rose Plants", AceCard: "Black Rose Dragon", Tier: 4,
		RequiredEditions: []string{"TDGS"},
		Deck: []string{"Black Rose Dragon", "Copy Plant", "Twilight Rose Knight", "Rose Tentacles"},
	},
	{
		ID: "crow-hogan", Name: "Crow Hogan", Title: "Blackwing Ace", Era: "5D's Era", Arc: "Dark Signers / WRGP",
		Archetype: "Blackwing", AceCard: "Blackwing Armor Master", Tier: 4,
		RequiredEditions: []string{"TDGS"},
		Deck: []string{"Blackwing Armor Master", "Blackwing - Gale the Whirlwind", "Blackwing - Bora the Spear", "Blackwing - Shura the Blue Flame"},
	},
	{
		ID: "kalin-kessler", Name: "Kalin Kessler", Title: "Enforcer of the Handless Combo", Era: "5D's Era", Arc: "Dark Signers / Crash Town",
		Archetype: "Infernity", AceCard: "Infernity Doom Dragon", Tier: 4,
		RequiredEditions: []string{"TDGS"},
		Deck: []string{"Infernity Doom Dragon", "Infernity Archfiend", "Infernity Necromancer", "Hundred Eyes Dragon"},
	},

	// ==================== ZEXAL ERA — LOCKED (REQUIRES GENF) ====================
	{
		ID: "yuma-tsukumo", Name: "Yuma Tsukumo", Title: "High-Five the Sky Duelist", Era: "ZEXAL Era", Arc: "World Duel Carnival",
		Archetype: "Utopia & Onomat", AceCard: "Number 39: Utopia", Tier: 4,
		RequiredEditions: []string{"GENF"},
		Deck: []string{"Number 39: Utopia", "Gagaga Magician", "Gogogo Golem", "Zubaba Knight", "Gagaga Girl"},
	},
	{
		ID: "shark-kastle", Name: "Reginald \"Shark\" Kastle", Title: "Barian Emperor Nasch", Era: "ZEXAL Era", Arc: "World Duel Carnival",
		Archetype: "Shark Water Xyz", AceCard: "Number 17: Leviathan Dragon", Tier: 4,
		RequiredEditions: []string{"GENF"},
		Deck: []string{"Number 17: Leviathan Dragon", "Number 32: Shark Drake", "Big Jaws", "Hammer Shark"},
	},
	{
		ID: "kite-tenjo", Name: "Kite Tenjo", Title: "Number Hunter", Era: "ZEXAL Era", Arc: "World Duel Carnival",
		Archetype: "Galaxy-Eyes Photon", AceCard: "Galaxy-Eyes Photon Dragon", Tier: 5,
		RequiredEditions: []string{"GENF"},
		Deck: []string{"Galaxy-Eyes Photon Dragon", "Photon Thrasher", "Photon Lizard", "Daybreaker"},
	},

	// ==================== ARC-V ERA — LOCKED (REQUIRES DUEA) ====================
	{
		ID: "yuya-sakaki", Name: "Yuya Sakaki", Title: "Entertainment Duelist", Era: "ARC-V Era", Arc: "Miami Championship",
		Archetype: "Odd-Eyes Performapal", AceCard: "Odd-Eyes Pendulum Dragon", Tier: 4,
		RequiredEditions: []string{"DUEA"},
		Deck: []string{"Odd-Eyes Pendulum Dragon", "Stargazer Magician", "Timegazer Magician", "Performapal Hip Hippo"},
	},
	{
		ID: "declan-akaba", Name: "Declan Akaba", Title: "CEO of Leo Corporation", Era: "ARC-V Era", Arc: "Miami Championship",
		Archetype: "D/D/D", AceCard: "D/D/D Doom King Armageddon", Tier: 5,
		RequiredEditions: []string{"DUEA"},
		Deck: []string{"D/D/D Doom King Armageddon", "D/D/D Flame King Genghis", "D/D Savant Kepler", "Dark Contract with the Gate"},
	},
	{
		ID: "shay-obsidian", Name: "Shay Obsidian", Title: "Resistance Falcon", Era: "ARC-V Era", Arc: "Miami Championship",
		Archetype: "Raidraptor", AceCard: "Raidraptor - Rise Falcon", Tier: 4,
		RequiredEditions: []string{"DUEA"},
		Deck: []string{"Raidraptor - Rise Falcon", "Raidraptor - Force Strix", "Raidraptor - Vanishing Lanius", "Raidraptor - Mimicry Lanius", "Raidraptor - Tribute Lanius"},
	},

	// ==================== VRAINS ERA — LOCKED (REQUIRES COTD) ====================
	{
		ID: "playmaker", Name: "Playmaker (Yusaku Fujiki)", Title: "Cyberse Hacker Duelist", Era: "VRAINS Era", Arc: "LINK VRAINS",
		Archetype: "Cyberse & Code Talker", AceCard: "Firewall Dragon", Tier: 5,
		RequiredEditions: []string{"COTD"},
		Deck: []string{"Firewall Dragon", "Decode Talker", "Cyberse Wizard", "Backup Secretary", "Linkslayer"},
	},
	{
		ID: "varis", Name: "Varis (Revolver)", Title: "Leader of the Knights of Hanoi", Era: "VRAINS Era", Arc: "LINK VRAINS",
		Archetype: "Rokket & Borrel", AceCard: "Borreload Dragon", Tier: 5,
		RequiredEditions: []string{"COTD"},
		Deck: []string{"Borreload Dragon", "Topologic Bomber Dragon", "Magnarokket Dragon", "Anesthrokket Dragon"},
	},
	{
		ID: "soulburner", Name: "Soulburner", Title: "Flame Ignis Partner", Era: "VRAINS Era", Arc: "LINK VRAINS",
		Archetype: "Salamangreat", AceCard: "Salamangreat Heatleo", Tier: 4,
		RequiredEditions: []string{"COTD"},
		Deck: []string{"Salamangreat Heatleo", "Salamangreat Gazelle", "Salamangreat Spinny", "Salamangreat Sunlight Wolf"},
	},
}

// GetAnimeDuelistByID looks up a duelist from the canonical catalog.
func GetAnimeDuelistByID(id string) (*AnimeDuelist, bool) {
	id = strings.TrimSpace(strings.ToLower(id))
	for i := range AnimeDuelistCatalog {
		if AnimeDuelistCatalog[i].ID == id {
			cp := AnimeDuelistCatalog[i]
			return &cp, true
		}
	}
	return nil, false
}

// EvaluateDuelistUnlock computes whether a duelist is unlocked given the set of currently unlocked edition codes.
func EvaluateDuelistUnlock(d AnimeDuelist, unlockedEditions map[string]bool) (bool, []string) {
	if len(d.RequiredEditions) == 0 {
		return false, []string{"TBD"}
	}
	var missing []string
	for _, code := range d.RequiredEditions {
		if !unlockedEditions[strings.ToUpper(code)] {
			missing = append(missing, code)
		}
	}
	return len(missing) == 0, missing
}

func (s *Service) unlockedEditionSet(ctx context.Context) (map[string]bool, []string) {
	unlocked := map[string]bool{}
	var list []string
	if s.db == nil {
		// Default 1.0 launch editions fallback for offline/unit tests
		for _, c := range []string{"LOB", "MRD", "SRL", "PSV", "LON", "IOC"} {
			unlocked[c] = true
			list = append(list, c)
		}
		return unlocked, list
	}
	rows, err := s.db.Query(ctx, `SELECT code FROM editions WHERE is_unlocked = TRUE ORDER BY release_order ASC`)
	if err != nil {
		return unlocked, list
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if rows.Scan(&code) == nil && code != "" {
			u := strings.ToUpper(code)
			unlocked[u] = true
			list = append(list, u)
		}
	}
	return unlocked, list
}

// ListAnimeDuelists returns the full anime roster with dynamic 1.0 edition unlock state and Ace Card artwork.
func (s *Service) ListAnimeDuelists(ctx context.Context) ([]AnimeDuelist, int, []string, error) {
	unlockedSet, unlockedList := s.unlockedEditionSet(ctx)

	// Batch-load Ace Card images from PostgreSQL cards table
	aceNames := make([]string, 0, len(AnimeDuelistCatalog))
	seenAce := map[string]bool{}
	for _, d := range AnimeDuelistCatalog {
		if d.AceCard != "" && !seenAce[d.AceCard] {
			seenAce[d.AceCard] = true
			aceNames = append(aceNames, d.AceCard)
		}
	}
	aceImgs := map[string]string{}
	if s.db != nil && len(aceNames) > 0 {
		rows, err := s.db.Query(ctx, `SELECT name, COALESCE(image_url_small, '') FROM cards WHERE name = ANY($1)`, aceNames)
		if err == nil {
			for rows.Next() {
				var name, img string
				if rows.Scan(&name, &img) == nil && img != "" {
					aceImgs[name] = img
				}
			}
			rows.Close()
		}
	}

	out := make([]AnimeDuelist, 0, len(AnimeDuelistCatalog))
	unlockedCount := 0
	for _, d := range AnimeDuelistCatalog {
		cp := d
		ok, missing := EvaluateDuelistUnlock(cp, unlockedSet)
		cp.Unlocked = ok
		cp.MissingEditions = missing
		if img, exists := aceImgs[cp.AceCard]; exists {
			cp.AceImageURL = img
		}
		if ok {
			unlockedCount++
		}
		out = append(out, cp)
	}
	return out, unlockedCount, unlockedList, nil
}

// LoadAnimeDuelistDeck resolves a duelist's signature deck into real duelCard entries from PostgreSQL.
// Only monster cards (with real ATK/DEF/Level/Image) populate the PvE NPC monster pool,
// falling back cleanly to zone archetype cards if any card isn't yet synced.
func (s *Service) LoadAnimeDuelistDeck(ctx context.Context, d *AnimeDuelist) ([]duelCard, error) {
	if d == nil {
		return nil, fmt.Errorf("anime duelist not found")
	}
	unlockedSet, _ := s.unlockedEditionSet(ctx)
	ok, missing := EvaluateDuelistUnlock(*d, unlockedSet)
	if !ok {
		return nil, fmt.Errorf("%s is locked in Version 1.0 — requires expansion(s): %s", d.Name, strings.Join(missing, ", "))
	}

	cardByName := map[string]duelCard{}
	if s.db != nil && len(d.Deck) > 0 {
		rows, err := s.db.Query(ctx, `
			SELECT id, name, card_type, COALESCE(atk, 0), COALESCE(def, 0), COALESCE(level, 0),
			       COALESCE(archetype, ''), COALESCE(attribute, ''), COALESCE(race, ''),
			       COALESCE(description, ''), COALESCE(image_url_small, ''), COALESCE(image_url, '')
			FROM cards WHERE name = ANY($1)`, d.Deck)
		if err == nil {
			for rows.Next() {
				var c duelCard
				if rows.Scan(&c.ID, &c.Name, &c.CardType, &c.ATK, &c.DEF, &c.Level,
					&c.Archetype, &c.Attribute, &c.Race, &c.Desc, &c.ImageURL, &c.ImageFull) == nil {
					cardByName[strings.ToLower(c.Name)] = c
				}
			}
			rows.Close()
		}
	}

	var monsters []duelCard
	for _, name := range d.Deck {
		if c, exists := cardByName[strings.ToLower(name)]; exists {
			if !strings.Contains(c.CardType, "Spell") && !strings.Contains(c.CardType, "Trap") &&
				!strings.Contains(c.CardType, "Fusion") && !strings.Contains(c.CardType, "Synchro") &&
				!strings.Contains(c.CardType, "XYZ") && !strings.Contains(c.CardType, "Link") {
				monsters = append(monsters, c)
			}
		}
	}
	if len(monsters) >= 4 {
		return monsters, nil
	}

	// Supplement with archetype-matched 1.0 cards if the duelist's deck had many Spells/Traps/Fusions
	fallback := s.loadNPCDeck(ctx, d.Archetype, d.Tier)
	monsters = append(monsters, fallback...)
	return monsters, nil
}

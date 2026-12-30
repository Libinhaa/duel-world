package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/duelworld/backend/internal/account"
	"github.com/duelworld/backend/internal/admin"
	"github.com/duelworld/backend/internal/auth"
	"github.com/duelworld/backend/internal/battle"
	"github.com/duelworld/backend/internal/cards"
	"github.com/duelworld/backend/internal/db"
	"github.com/duelworld/backend/internal/farming"
	"github.com/duelworld/backend/internal/guild"
	"github.com/duelworld/backend/internal/market"
	"github.com/duelworld/backend/internal/monetization"
	"github.com/duelworld/backend/internal/pvp"
	"github.com/duelworld/backend/internal/social"
	"github.com/duelworld/backend/internal/tournament"
	"github.com/duelworld/backend/internal/trade"
	"github.com/duelworld/backend/pkg/config"
	"github.com/duelworld/backend/pkg/middleware"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, reading from environment")
	}

	cfg := config.Load()

	pgPool, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("PostgreSQL: %v", err)
	}
	defer pgPool.Close()

	if err := db.RunMigrations(context.Background(), pgPool, cfg.MigrationsDir); err != nil {
		log.Fatalf("Migrations: %v", err)
	}

	rdb := db.NewRedis(cfg.RedisURL)
	if rdb != nil {
		defer rdb.Close()
	}

	cardSvc    := cards.NewService(pgPool, rdb, cfg)
	authSvc    := auth.NewService(pgPool, rdb, cfg)
	accountSvc := account.NewService(pgPool, rdb)
	farmSvc    := farming.NewService(pgPool, rdb)
	marketSvc  := market.NewService(pgPool)
	tradeSvc   := trade.NewService(pgPool)
	battleSvc  := battle.NewService(pgPool)
	pvpSvc     := pvp.NewService(pgPool, rdb)
	guildSvc   := guild.NewService(pgPool)
	socialSvc  := social.NewService(pgPool)
	tournSvc   := tournament.NewService(pgPool)
	monSvc     := monetization.NewService(pgPool)
	adminSvc   := admin.NewService(pgPool)

	authH    := auth.NewHandler(authSvc)
	accountH := account.NewHandler(accountSvc)
	cardH    := cards.NewHandler(cardSvc)
	farmH    := farming.NewHandler(farmSvc)
	marketH  := market.NewHandler(marketSvc)
	tradeH   := trade.NewHandler(tradeSvc)
	battleH  := battle.NewHandler(battleSvc)
	pvpH     := pvp.NewHandler(pvpSvc)
	guildH   := guild.NewHandler(guildSvc)
	chatHub  := social.NewChatHub(socialSvc)
	socialH  := social.NewHandler(socialSvc, chatHub)
	tournH   := tournament.NewHandler(tournSvc)
	monH     := monetization.NewHandler(monSvc)
	adminH   := admin.NewHandler(adminSvc)

	app := fiber.New(fiber.Config{
		AppName:      "Duel World API v1",
		ProxyHeader:  fiber.HeaderXForwardedFor,
		BodyLimit:    256 * 1024,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := "internal server error"
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				msg = e.Message
			} else {
				log.Printf("[error] %s %s: %v", c.Method(), c.Path(), err)
			}
			return c.Status(code).JSON(fiber.Map{"error": msg, "code": code})
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())
	// Security headers
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		return c.Next()
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Authorization,X-Device-Fingerprint",
	}))
	app.Use(limiter.New(limiter.Config{
		Max:        240,
		Expiration: time.Minute,
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			return p == "/health" || p == "/api/v1/version"
		},
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := pgPool.Ping(pingCtx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "degraded", "service": "duelworld-api", "db": "unreachable",
			})
		}
		return c.JSON(fiber.Map{"status": "ok", "service": "duelworld-api"})
	})

	// Prevent stale browser caching of index.html so versioned (?v=...) assets always update cleanly
	app.Use(func(c *fiber.Ctx) error {
		p := c.Path()
		if p == "/" || p == "/index.html" {
			c.Set("Cache-Control", "no-store, no-cache, must-revalidate")
			c.Set("Pragma", "no-cache")
			c.Set("Expires", "0")
		}
		return c.Next()
	})
	// Serve playable web client
	app.Static("/", cfg.WebDir)

	// Global async server audit logger (never blocks gameplay, never stores passwords/tokens)
	app.Use(adminSvc.AuditMiddleware())

	api := app.Group("/api/v1")

	// Secret-key protected Admin Control Panel API (fails closed if ADMIN_SECRET_KEY is unset)
	adm := api.Group("/admin", admin.RequireAdminKey())
	adm.Get("/overview", adminH.Overview)
	adm.Get("/logs", adminH.ListLogs)
	adm.Delete("/logs", adminH.PurgeLogs)
	adm.Get("/accounts", adminH.ListAccounts)
	adm.Get("/accounts/:id", adminH.GetAccountDetail)
	adm.Put("/accounts/:id", adminH.UpdateAccount)
	adm.Delete("/accounts/:id", adminH.DeleteAccount)
	adm.Post("/accounts/:id/ban", adminH.SetBan)
	adm.Post("/accounts/:id/wallet", adminH.AdjustWallet)
	adm.Post("/accounts/:id/vip", adminH.GrantVIP)
	adm.Post("/accounts/:id/cards", adminH.ManageCard)
	adm.Delete("/accounts/:id/cards/:cardId", adminH.RemoveCard)
	adm.Get("/cards/search", adminH.SearchCards)
	adm.Get("/market", adminH.ListMarket)
	adm.Post("/market/:id/cancel", adminH.CancelMarketListing)
	adm.Get("/tournaments", adminH.ListTournaments)
	adm.Post("/tournaments/:id/cancel", adminH.CancelTournament)
	adm.Get("/announcements", adminH.ListAnnouncements)
	adm.Post("/announcements", adminH.Broadcast)

	// Public Season Banlist & Format Rules endpoint
	api.Get("/seasons/rules", cardH.GetSeasonRules)

	// Resume any unfinished Auto-Duels saved before the server stopped/restarted
	go battleSvc.ResumePendingAutoDuels(context.Background())

	// Public version & changelog endpoint (powers auto-update banner & floating changelog modal)
	api.Get("/version", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"version":    "20261225r",
			"build_date": "2026-12-30",
			"changelog": []fiber.Map{
				{
					"version": "20261225r",
					"date":    "2026-12-30",
					"title":   "Security Hardening, Card Bucket Integrity & Gameplay Bug Fixes",
					"items": []string{
						"Enforced unique player_cards buckets (migration 039) & foil_level=0 isolation across drops, boosters, crafting, market, trades, and multi-stack foil evolution",
						"Applied advertised 2% Market sale tax for active VIP sellers (vs 5% standard) and logged daily VIP +10 SC in transaction audit trail",
						"Added automatic Mercado Pago Checkout Pro card payment reconciliation on order polling and fail-closed vote webhook authentication",
						"Enforced immediate JWT session revocation & background Auto-Duel worker stop on Logout, case-insensitive login email matching, and removed plaintext password persistence in localStorage",
						"Fixed opponent direct-attack / player-heal SVG targeting arrows, post-refresh Arena mirror race conditions, WebSocket chat logout cleanup, per-account Binder sort storage, and 24-chapter Story progress display",
					},
				},
				{
					"version": "20261225q",
					"date":    "2026-12-30",
					"title":   "Complete Sidebar Redesign (Matching Basalt & Brass Frame)",
					"items": []string{
						"Integrated matte basalt & brushed antique brass sidebar frame (sidebar-bg.jpg) matching the new top bar",
						"Added chamfered brass active menu plaque (side-btn-active.png), rotating collapse chevron (side-collapse.png), and diamond ornamental dividers (side-divider.png)",
						"Preserved clean 68px collapsed sidebar layout",
					},
				},
				{
					"version": "20261225p",
					"date":    "2026-12-30",
					"title":   "Complete Top Bar Redesign (13 Custom Brass Icons)",
					"items": []string{
						"Integrated matte basalt & brushed antique brass top bar frame (topbar-bg.jpg)",
						"Sliced and wired 13 transparent PNG emblems replacing all top bar emojis: Audio, Gift, Scroll, Gear, Bell, Refresh, Logout, VIP Crown, Battle Pass Seal, Rank Shield, AUTO Gear, Offline Hourglass, and Eye of Horus",
					},
				},
				{
					"version": "20261225o",
					"date":    "2026-12-30",
					"title":   "Remove Unused Guest Login Endpoint & Refresh Docs",
					"items": []string{
						"Removed public POST /api/v1/auth/guest route and handler (keeping upgrade-guest so any legacy guest can still bind an email)",
						"Updated PROJECT_GUIDE.md and LAYOUT_GUIDE.md to v20261225o",
					},
				},
				{
					"version": "20261225n",
					"date":    "2026-12-22",
					"title":   "Clean Login Screen & Remember Credentials",
					"items": []string{
						"Removed the Guest Login button and Alt Account checkbox from the login screen",
						"Added Remember Email & Password checkbox (with native browser PasswordCredential support) that auto-fills returning players on the Sign In tab",
					},
				},
				{
					"version": "20261225m",
					"date":    "2026-12-22",
					"title":   "Restore Clean Basalt Arena Playmat",
					"items": []string{
						"Reverted arena playmat and .holo-field to the clean matte basalt & brass look without doubled-up baked-in card slots or LP labels",
					},
				},
				{
					"version": "20261225l",
					"date":    "2026-12-22",
					"title":   "Display Carved Basalt Playmat Directly on 3D Field",
					"items": []string{
						"Moved arena-playmat.jpg onto .holo-field to replace the 92%-opaque dark blue overlay that was hiding the artwork",
						"Playmat now tilts cleanly with the 3D board perspective while .mat-zone slots stay lightly translucent",
					},
				},
				{
					"version": "20261225k",
					"date":    "2026-12-22",
					"title":   "New Carved Basalt & Brass Arena Playmat",
					"items": []string{
						"Replaced arena playmat with optimized 1600x900 high-resolution carved basalt & antique brass Egyptian board",
						"Lightened vignette and made .mat-zone slots translucent so the glowing cyan conduits and scarab centerpiece shine cleanly",
					},
				},
				{
					"version": "20261225j",
					"date":    "2026-12-22",
					"title":   "Fix Duel Freeze After Update Hard Refresh",
					"items": []string{
						"Reset stale duel/action locks on enterApp() and prevented checkResumeActiveDuel() from racing the server-side arena_auto worker",
						"Always fetch live duel snapshot on first Arena AUTO poll after refresh, with 3s/7s safety retries if the newly restarted server is still resuming workers",
						"Added automatic backoff retries (up to 3x) in runManualAutoStep() on transient 502/503/429/network blips instead of freezing the duel paused",
					},
				},
				{
					"version": "20261225i",
					"date":    "2026-12-22",
					"title":   "Visual Targeting & Effect Arrows in Duels",
					"items": []string{
						"Added animated curved SVG targeting arrows in CardFX for Attacks, Direct Attacks (aiming at LP gauge), Spells (Destroy / Buff / Heal / Draw), and Trap Counters",
						"Added live dashed golden aim arrow preview when hovering your ATK-mode monsters during manual turns",
					},
				},
				{
					"version": "20261225h",
					"date":    "2026-12-21",
					"title":   "Floating Chat Bubble Only (Removed Top Bar Chat Button)",
					"items": []string{
						"Removed the duplicate chat button from the top HUD bar",
						"Kept the floating chat bubble always available in the bottom-right minimize position (hidden on login screen)",
						"Closing or minimizing the chat window now cleanly collapses back to the floating bubble",
					},
				},
				{
					"version": "20261225g",
					"date":    "2026-12-21",
					"title":   "Rebalanced Booster Pack Odds (F2P vs Premium SC)",
					"items": []string{
						"DP Pack (F2P) Slot 5 tuned to 76% Rare / 17% Super / 5.8% Ultra / 1.2% Secret (still guarantees 2 Rare+ per pack)",
						"SC Pack (Premium) Slot 5 tuned to 48% Rare / 33% Super / 15% Ultra / 4% Secret (~3.3x Secret & ~2.6x Ultra vs DP)",
						"Updated Store transparency box to show exact side-by-side DP vs SC Slot 5 odds",
					},
				},
				{
					"version": "20261225f",
					"date":    "2026-12-21",
					"title":   "Fix Payment & Vote Webhooks Returning 401",
					"items": []string{
						"Moved Mercado Pago, PayPal, Stripe, TopIdle, and IdleHub webhooks above the JWTAuth middleware group so external callbacks are no longer rejected with 401 Unauthorized",
						"Added automatic Mercado Pago payment verification when polling awaiting_payment orders so paid orders deliver even if a webhook is delayed",
						"Fixed nil account_id panic in Vote & Ganhe / Coupon / Referral endpoints",
					},
				},
				{
					"version": "20261225e",
					"date":    "2026-12-21",
					"title":   "Remove All Shadow Essence (ESS) References",
					"items": []string{
						"Removed Essence / ESS from Expedition Farm, Offline Farm modal, Millennium Tower, Shadow Raid chests, Guild Raid chests, VIP gift, Store carousel, Market, Trades, Binder, Craft, Evolve, and i18n",
						"Zeroed Essence costs in Card Crafting and Card Evolution (now strictly DP + Dust/duplicates)",
					},
				},
				{
					"version": "20261225d",
					"date":    "2026-12-21",
					"title":   "Auto-Close Result Overlay on Next Match",
					"items": []string{
						"Automatically hides the duel outcome overlay whenever the countdown reaches 0.0s in AUTO mode",
						"Forces outcome overlay cleanup whenever renderManualBoard or Arena AUTO mirror renders an active non-finished duel",
					},
				},
				{
					"version": "20261225c",
					"date":    "2026-12-21",
					"title":   "Fix 40s Auto-Duel Countdown (Clock Skew)",
					"items": []string{
						"Added relative next_duel_in_ms field (clamped 0-5000ms) to ArenaAutoStatus so players with skewed local clocks never wait longer than 4s between matches",
						"Capped client outcome countdown strictly to 5s max even if the player's system clock is behind UTC",
					},
				},
				{
					"version": "20261225b",
					"date":    "2026-12-21",
					"title":   "Live Duel Speed Control (1x / 2x / 4x)",
					"items": []string{
						"Connected 1x/2x/4x speed selector directly to the running Arena AUTO worker via POST /api/v1/duels/pve/arena-auto/speed",
						"Updated runAutoDuel and foreground auto-duel timers to apply speed changes immediately mid-match",
						"Adjusted live Arena mirror polling rate to match selected speed (1x=650ms, 2x=420ms, 4x=260ms)",
					},
				},
				{
					"version": "20261225a",
					"date":    "2026-12-21",
					"title":   "Guest Account Binding & HUD Vote Reminder",
					"items": []string{
						"Added POST /api/v1/auth/upgrade-guest so guests can bind a permanent username, email, and password without losing progress",
						"Added discreet glowing vote reminder dot on the HUD Gift button when TopIdle or IdleHub votes are available",
						"Attached pending ?ref= creator codes immediately on login and 1-click guest entry",
					},
				},
				{
					"version": "20261224z",
					"date":    "2026-12-21",
					"title":   "1-Click Guest Login (Instant Onboarding)",
					"items": []string{
						"Added POST /api/v1/auth/guest endpoint with crypto-random guest identity, strict IP rate limiting, and 2-account-per-device protection",
						"Added Jogar como Convidado (1 clique) button on the title screen for frictionless instant entry",
					},
				},
				{
					"version": "20261224y",
					"date":    "2026-12-21",
					"title":   "Vote & Ganhe (TopIdle/IdleHub), Promo Coupons & Referrals",
					"items": []string{
						"Added migration 038_vote_and_referrals.sql (vote_logs, redeem_codes, redeem_code_claims, accounts.referred_by)",
						"Added TopIdle & IdleHub webhook endpoints with cooldown, idempotency, +150 DP, XP boost extension, and daily combo bonus (+250 DP & +25 SC)",
						"Added creator ?ref= attribution, promo coupon redemption (LAUNCH2026, DUELWORLD), and invite link stats in the new Vote & Cupom modal",
					},
				},
				{
					"version": "20261224x",
					"date":    "2026-12-21",
					"title":   "Let Players Choose Pix or Card on Direct SC Bundle Buy",
					"items": []string{
						"Direct Buy on Soul Crystal bundles now opens the Cart checkout modal so players can choose between Pix or Credit/Debit Card in BRL (or Card / PayPal in USD) instead of forcing Pix",
					},
				},
				{
					"version": "20261224w",
					"date":    "2026-12-21",
					"title":   "Real BRL Card Payments via Mercado Pago Checkout Pro",
					"items": []string{
						"Added Mercado Pago Checkout Pro (/checkout/preferences) for real Credit/Debit Card payments in BRL using the existing MP_ACCESS_TOKEN and webhook",
						"Updated order modal in store_cart.js to display the Mercado Pago card checkout button and auto-polling status",
					},
				},
				{
					"version": "20261224v",
					"date":    "2026-12-21",
					"title":   "Unified Rarity-Weighted Drop System Overhaul",
					"items": []string{
						"Added shared rarity-weighted drop helper (drops.go) used across Manual Duels, Arena AUTO, Sim Duels, and Sweeps",
						"Locked every single drop source (including fallback queries and Battle Pass random card rewards) strictly to unlocked editions (editions.is_unlocked = TRUE)",
						"Added card rarity to DroppedCard responses and Victory/Defeat outcome subtitles so rare drops stand out clearly",
					},
				},
				{
					"version": "20261224u",
					"date":    "2026-12-21",
					"title":   "Payment Security Fixes",
					"items": []string{
						"PayPal payments are verified and captured through the PayPal API before delivery",
						"Mercado Pago deliveries require the full order amount",
						"Sandbox payment confirmation is disabled in production",
					},
				},
				{
					"version": "20261224t",
					"date":    "2026-12-21",
					"title":   "Hotfix: Remove Repeating Gold Filigree Grid on Panels",
					"items": []string{
						"Fixed CSS shorthand conflict between .chamfer-panel background and legacy 22×22 corner filigree SVG that caused a repeating gold lattice grid over panels",
					},
				},
				{
					"version": "20261224s",
					"date":    "2026-12-21",
					"title":   "Complete 16/16 Engraved Antique Brass Sidebar Icon Set",
					"items": []string{
						"Integrated the final 7 matching antique-brass sidebar icons (PvP, Quests, Cards, Guild, Friends, Tournaments, Market) — completing the cohesive 16/16 navigation set",
					},
				},
				{
					"version": "20261224r",
					"date":    "2026-12-21",
					"title":   "Fix Collapsed Sidebar Layout & Active Brass Icon Contrast",
					"items": []string{
						"Fixed collapsed sidebar button dimensions (44×44 centered icon rail) and removed conflicting grid spacing",
						"Replaced bright yellow background behind active PNG brass icons with a clean translucent antique-gold frame",
					},
				},
				{
					"version": "20261224q",
					"date":    "2026-12-21",
					"title":   "Full Sovereign Cartouche & Basalt HUD Polish + Editorial Avatars",
					"items": []string{
						"Applied cohesive matte basalt & brushed antique brass frames across Top Bar, Currency Plates, Sidebar Rail, LP Gauges, Card Slots, Modal Panels, and Gold Buttons",
						"Integrated all 4 new editorial anime-TCG portraits into the Profile Avatar Picker and live HUD avatar badge",
					},
				},
				{
					"version": "20261224p",
					"date":    "2026-12-21",
					"title":   "Fix False 'Active Duel in Progress' Prompt in Arena",
					"items": []string{
						"Ignored mirrored arena_auto duels and programmatic timer clicks when checking for an active manual duel before starting a new Arena match",
					},
				},
				{
					"version": "20261224o",
					"date":    "2026-12-21",
					"title":   "Sovereign Cartouche HUD Assets (Icons, VS Medallion & Portraits)",
					"items": []string{
						"Integrated sliced antique-brass currency icons (DP Coin, SC Crystal, Card Dust Vial) into the top HUD bar",
						"Integrated 9 cohesive engraved sidebar navigation icons (Arena, Story, Tower, Raid, Academy, Binder, Backpack, Decks, Shop)",
						"Integrated brushed brass VS Medallion and editorial anime-TCG Duelist portraits in the Arena",
					},
				},
				{
					"version": "20261224n",
					"date":    "2026-12-21",
					"title":   "New Sovereign Basalt Arena Playmat",
					"items": []string{
						"Replaced Arena playmat texture with the new matte basalt & antique brass scarab playmat (optimized to 1600×900, 233 KB)",
						"Lightened the top dark vignette slightly so the fine brass compass and corner engravings shine clearly",
					},
				},
				{
					"version": "20261224m",
					"date":    "2026-12-21",
					"title":   "Store Priority Reorder & 50 SC Minimum Pack",
					"items": []string{
						"Added Mini Pack (50 SC minimum purchase) to Soul Crystal bundles",
						"Reordered Store sections: 1) Soul Crystals (main highlight), 2) VIP & Pass, 3) Booster Packs, 4) Special Items",
						"Removed Season 1 labels and Upcoming Chronological Era Roadmap from the Store",
					},
				},
				{
					"version": "20261224l",
					"date":    "2026-12-21",
					"title":   "Remove Foil ATK & Shadow Essence (Pure TCG Economy)",
					"items": []string{
						"Removed Foil +5% ATK bonuses across Arena, Tower, and Raid so cards always use their authentic official stats",
						"Retired Shadow Essence (ESS) from the HUD, Store wallet bar, Store catalog, Backpack, and Binder UI (keeping DP, SC, and Card Dust)",
						"Converted Battle Pass Essence & Foil reward tiers into Card Dust and Bonus Cards",
					},
				},
				{
					"version": "20261224k",
					"date":    "2026-12-21",
					"title":   "Store Reorganization (Sticky Wallet, Clean Tabs & Pack Odds)",
					"items": []string{
						"Added sticky wallet bar at top of Shop displaying live DP, SC, Dust, and Essence alongside Daily Bonus, Cart, and Order History",
						"Reorganized Store primary tabs into a clean, separated segmented navigation bar (Highlights, Boosters, Boosts, Forge, VIP & Pass, Crystals)",
						"Added transparent rarity probability breakdown inside the Booster Pack Opening Chamber",
					},
				},
				{
					"version": "20261224j",
					"date":    "2026-12-21",
					"title":   "Duel Arena Audit & Stability Fixes",
					"items": []string{
						"Fixed shuffle/draw animations and phase flashes overlapping the Victory/Defeat result overlay during AUTO countdown",
						"Fixed initial page load firing a false match-complete event & HUD storm when background AUTO already had recorded wins",
						"Prevented pollBgArenaAuto() from overwriting manualAutoOn during interactive foreground duels and reduced idle polling overhead",
						"Raised #duelOutcomeOverlay z-index to 40 so board FX never cover match results",
					},
				},
				{
					"version": "20261224i",
					"date":    "2026-12-21",
					"title":   "Fix False Multi-Tab Warning After Update Refresh",
					"items": []string{
						"Persisted TAB_ID in sessionStorage so same-tab reloads and update hard refreshes keep the same tab identity and never trigger 'Account Open in Another Tab'",
						"Released the tab lock cleanly on pagehide and inside hardRefreshNow() before navigating",
					},
				},
				{
					"version": "20261224h",
					"date":    "2026-12-21",
					"title":   "Deck Shuffle & Card Draw Animations",
					"items": []string{
						"Created card_fx.js with tactile riffle-shuffle overlay animation on new duels and shuffle events",
						"Added flying 3D-flip card draw animation from the Deck zone to your Hand on duel start, turn transitions, and draw effects",
						"Added Deck zone golden glow pulse synchronized with shuffles and draws (accelerated cleanly in AUTO mode)",
					},
				},
				{
					"version": "20261224g",
					"date":    "2026-12-21",
					"title":   "Full Duel Phase Animations (DP → SP → MP1 → BP → EP)",
					"items": []string{
						"Added distinct color themes and pop animations for every duel phase pill (Draw, Standby, Main 1, Battle, End)",
						"Added sweeping #duelPhaseFlash banner animation across the Duel Board on phase transitions",
						"Animated full turn sequences (EP → DP → SP → MP1/BP) cleanly when starting duels, advancing turns, switching phases, or finishing matches",
					},
				},
				{
					"version": "20261224f",
					"date":    "2026-12-21",
					"title":   "Persist Arena Settings (Duelist, Difficulty & Speed)",
					"items": []string{
						"Saved selected Duelist, Difficulty (Normal/Hard/Shadow), and Speed (1x/2x/4x) per account in localStorage",
						"Automatically restores saved selections on page reload and syncs stylized Arena control pills",
					},
				},
				{
					"version": "20261224e",
					"date":    "2026-12-21",
					"title":   "Story Mode Expansion: 3 Anime Sagas & 24 Chapters",
					"items": []string{
						"Expanded Visual Novel Story Mode from 7 to 24 chapters based on iconic anime battles",
						"Organized into 3 playable sagas: Duelist Kingdom (10), Battle City (9), and Millennium Legacy (5) with per-saga progress pills",
						"Added future-season roadmap tabs (GX, 5D's, ZEXAL) for long-term campaign scalability",
						"Preserved existing player progress on ch1–ch7 IDs",
					},
				},
				{
					"version": "20261224d",
					"date":    "2026-12-21",
					"title":   "Fix Battle Pass Reward Claims (Schema Migration 037)",
					"items": []string{
						"Added migration 037_fix_duel_pass_claims_schema.sql to fix the mismatch between migration 012 (tier_level) and migration 030 (level, track) on duel_pass_claims",
						"Updated ClaimAllBattlePassRewards to surface errors instead of silently returning 0 claimed rewards",
					},
				},
				{
					"version": "20261224c",
					"date":    "2026-12-21",
					"title":   "Codex Restricted to Unlocked Editions",
					"items": []string{
						"Updated Card Codex API (/api/v1/cards) to join card_set_membership and editions with e.is_unlocked = TRUE so cards from unreleased editions no longer appear",
					},
				},
				{
					"version": "20261224b",
					"date":    "2026-12-21",
					"title":   "Global Top-Layer Rule for Confirmation Modals",
					"items": []string{
						"Pinned #dwConfirmModal (and .dw-confirm-top) to z-index: 2147483000 !important so confirmation & prompt dialogs ALWAYS appear above every other modal, tutorial, cart, or overlay",
						"Updated dwConfirm() and dwPrompt() to always re-mount #dwConfirmModal at the end of document.body before opening",
					},
				},
				{
					"version": "20261224a",
					"date":    "2026-12-21",
					"title":   "Interactive Card Binder (Search, Multi-Filters & Free Drag-and-Drop)",
					"items": []string{
						"Added real-time search bar (name, effect, archetype, race) in the Card Binder",
						"Added 8 filter dropdowns (Card Type, Attribute, Rarity, Race, Archetype, Level, Foil/Evolvable, Copies) plus quick sort presets",
						"Added free drag-and-drop card organization inside numbered physical binder sleeve slots with lift/tilt/snap animations and persistent per-account order",
						"Added quick nudge buttons (◀ ▶), Pin Current Order, and Reset Order controls",
					},
				},
				{
					"version": "20261223z",
					"date":    "2026-12-21",
					"title":   "Match Result Window Restored & AUTO Countdown Timer",
					"items": []string{
						"Restored #duelOutcomeOverlay (Victory/Defeat window) when matches finish in unified Arena AUTO mode",
						"Added live countdown timer pill (#outcomeCountdown) showing exact seconds until the next match when AUTO is enabled",
						"Added last_dp, last_xp, last_card_drop, and next_duel_at fields to ArenaAutoStatus with a 4.0s inter-match breather",
					},
				},
				{
					"version": "20261223y",
					"date":    "2026-12-21",
					"title":   "Mochila (Backpack), Battle Pass Rewards Fix & Clean Notifications",
					"items": []string{
						"Removed redundant Tutorial button from the top bar (now accessible inside Duel Academy)",
						"Fixed Battle Pass reward delivery logging/audit (soul_crystal_transactions) and added detailed claim summaries + instant HUD badge refresh",
						"Added new Mochila (Backpack) menu in the sidebar displaying active boosts (VIP, Farm Speed, XP Booster, Offline Cap) and account resources",
						"Cleaned up Content Timers & Notifications to remove legacy Idle Farm / Campaign 2x Spotlight / VIP Pts references and translated alerts to PT-BR",
					},
				},
				{
					"version": "20261223x",
					"date":    "2026-12-21",
					"title":   "Transform Puzzles into Duel Academy (Rules + Tutorial + Puzzles)",
					"items": []string{
						"Renamed sidebar tab 'Puzzles' to 'Academy' ('Academia' in PT-BR/ES) with graduation cap icon",
						"Added quick-launch buttons for Interactive Tutorial (How to Play) and App Guide inside Duel Academy",
						"Added 4-card visual Quick Mechanics Guide (Summoning/Tributes, Battle Phases, Spells/Traps, Fusions/Extra Deck) above the 1-Turn Lethal Puzzles",
					},
				},
				{
					"version": "20261223w",
					"date":    "2026-12-21",
					"title":   "Dynamic Card Zoom Preview Next to Duel Board",
					"items": []string{
						"Positioned #duelCardPreview dynamically beside the hovered card / Duel Board instead of pinned over the left sidebar (left: 18px; bottom: 68px)",
						"Raised card zoom preview z-index to 10030 so it also displays cleanly over the Floating Duel Window",
					},
				},
				{
					"version": "20261223v",
					"date":    "2026-12-21",
					"title":   "Hotfix: Restore .modal-backdrop.hidden Visibility",
					"items": []string{
						"Added .modal-backdrop.hidden { display: none !important; } so closed modals stay hidden while keeping open modals dead-center at z-index 10070",
					},
				},
				{
					"version": "20261223u",
					"date":    "2026-12-21",
					"title":   "Fix Distorted Defense-Mode Cards on Duel Playmat",
					"items": []string{
						"Swapped .def-mode container to exact 64x46 (desktop) / 50x36 (mobile) and centered rotated 46x64 / 36x50 card art instead of stretching 100%x100% with scale(1.25)",
					},
				},
				{
					"version": "20261223t",
					"date":    "2026-12-21",
					"title":   "Center All Confirmation Modals Above Every Overlay",
					"items": []string{
						"Enforced fixed full-viewport flexbox centering and z-index 10070 on .modal-backdrop",
						"Added margin: auto and overflow scroll guard on .dw-confirm-box so every confirmation dialog always appears dead-center",
					},
				},
				{
					"version": "20261223s",
					"date":    "2026-12-21",
					"title":   "Restore Live FX, SFX, Logs & 450ms Fluidity in Unified Arena AUTO",
					"items": []string{
						"Adaptive polling: 450ms live mirroring on Arena tab (captures every server step without skipping), 3.5s lightweight polling on other tabs",
						"Diff-checked board mirroring with playFX=true restores attack beams, clash banners, floating damage, SFX, and duel log with zero flicker",
						"Added match completion SFX/toast and clean duel log reset between mirrored matches",
					},
				},
				{
					"version": "20261223r",
					"date":    "2026-12-21",
					"title":   "Refined Daily Bonus Claim Button in Shop",
					"items": []string{
						"Redesigned the Shop Daily Bonus button with golden shimmer sweep, animated gift box icon, 'GRÁTIS' pill badge, and clear two-line reward display",
						"Added clean claimed state ('RESGATADO HOJE • Volte em 24h') synced automatically across claims and server responses",
					},
				},
				{
					"version": "20261223q",
					"date":    "2026-12-21",
					"title":   "Unified Arena AUTO & AUTO BG Engine",
					"items": []string{
						"Unified all AUTO buttons (top HUD, Arena controls, and Hand tray) into one server-side 'arena_auto' worker via toggleUnifiedArenaAuto()",
						"Added ?include_duel=1 to GET /duels/pve/arena-auto/status so the Arena board mirrors the running server AUTO duel live when visible",
						"Eliminated duplicate foreground/background AUTO loops and double-counted session stats",
					},
				},
				{
					"version": "20261223p",
					"date":    "2026-12-21",
					"title":   "Fix VIP Purchase 500 Panic (index out of range)",
					"items": []string{
						"Fixed POST /api/v1/vip/activate-pass indexing VIPTiers[offer.Level] (3) on 2-element unified VIPTiers slice; now uses ActiveVIPTierInfo directly",
					},
				},
				{
					"version": "20261223o",
					"date":    "2026-12-21",
					"title":   "Graceful Sandbox Payment Fallback for Testing",
					"items": []string{
						"When ALLOW_SANDBOX_PAYMENTS=true and Mercado Pago/PayPal returns an error, /pay automatically falls back to Sandbox mode with a timeline warning so checkout, confirmation & delivery can always be tested end-to-end",
						"Production mode (without ALLOW_SANDBOX_PAYMENTS) remains strictly fail-closed",
					},
				},
				{
					"version": "20261223n",
					"date":    "2026-12-21",
					"title":   "Fix Tutorial Card Hidden Behind Arena Spotlight (z-index)",
					"items": []string{
						"Lowered .tut-spotlight z-index from 10051 to 10040 and raised .tut-backdrop to 10060 so the mandatory Tutorial card always renders above the highlighted Duel Arena",
						"Updated styles.css cache-busting version to v20261223n",
					},
				},
				{
					"version": "20261223m",
					"date":    "2026-12-21",
					"title":   "Fix New Account Tutorial Double-Launch & Starter Deck Overlap",
					"items": []string{
						"Prevented DuelTutorial.open() from resetting back to Step 1 when MutationObserver fires after enterApp()",
						"Sequenced onboarding cleanly: Mandatory Tutorial completes first, then Starter Deck Picker opens",
						"Closed Tutorial overlay properly on Logout in resetClientState()",
					},
				},
				{
					"version": "20261223l",
					"date":    "2026-12-21",
					"title":   "Fix Logout Flow & Server-Side Session Revocation",
					"items": []string{
						"Added POST /api/v1/auth/logout clearing active_session_id and evicting session cache immediately",
						"Fixed logout cleanup to stop background Arena AUTO polling, close all floating modals/windows, and reset HUD avatar chip",
					},
				},
				{
					"version": "20261223k",
					"date":    "2026-12-21",
					"title":   "Single Active Session Enforcement (Multi-Tab & Multi-Browser)",
					"items": []string{
						"Added migration 036_single_active_session adding active_session_id to accounts",
						"JWT tokens now embed a unique session ID ('sid'); signing in on another browser/device immediately invalidates the old session (401 session_replaced)",
						"Added web/single_tab.js BroadcastChannel + localStorage heartbeat lock blocking multiple simultaneous tabs in the same browser with a one-click takeover option",
					},
				},
				{
					"version": "20261223j",
					"date":    "2026-12-21",
					"title":   "Fix Mercado Pago Live Token Payer Email",
					"items": []string{
						"Stopped overriding real player emails with @testuser.com on APP_USR- live Mercado Pago tokens when ALLOW_SANDBOX_PAYMENTS is still set",
					},
				},
				{
					"version": "20261223i",
					"date":    "2026-12-21",
					"title":   "Fix Mercado Pago Test Pix Payer Email (401 code 7)",
					"items": []string{
						"Automatically uses MP_TEST_PAYER_EMAIL or a @testuser.com payer email when using Mercado Pago test credentials / sandbox mode",
					},
				},
				{
					"version": "20261223h",
					"date":    "2026-12-21",
					"title":   "Comprehensive Duel Arena Bugfix Pass",
					"items": []string{
						"Fixed backend slot persistence in DoManualAction so background 'arena_auto' duels are never overwritten into 'interactive' slot",
						"Stopped server restart ResumePendingAutoDuels from racing foreground interactive duels while preserving DuelistID for background Arena AUTO",
						"Fixed Live PvP disconnect crash (ReferenceError: activeLiveState / sendAction) that permanently locked START DUEL, END TURN & FORFEIT in Duel Arena",
						"Fixed startup race condition loading Anime Duelists before Arena Rival picker so legacy Zone Guardians don't replace Mokuba/Joey/Kaiba",
						"Fixed AUTO BG reading #duelDifficultySelect and syncing /auto-mode on stop; isolated Floating Duel Window from Arena controls & Story auto-next timer",
					},
				},
				{
					"version": "20261223g",
					"date":    "2026-12-21",
					"title":   "Route Direct Bundle Purchases to Mercado Pago / PayPal Order Flow",
					"items": []string{
						"Direct price buttons on Soul Crystal bundles now create a real store order and open the Checkout modal (Pix BRL / PayPal USD) instead of hitting legacy /stripe/checkout",
						"Added DWStoreCart.openOrder(order) helper for seamless one-click checkout",
					},
				},
				{
					"version": "20261223f",
					"date":    "2026-12-21",
					"title":   "Mercado Pago Pix & PayPal Orders v2 Payment Gateways",
					"items": []string{
						"Added migration 035_order_payment_gateways storing provider, pix_qr_base64, approve_url & external_payment_id",
						"Added Mercado Pago Pix adapter (/v1/payments) with X-Idempotency-Key & verified webhook POST /api/v1/webhooks/mercadopago",
						"Added PayPal Orders v2 adapter (/v2/checkout/orders) with NO_SHIPPING & webhook POST /api/v1/webhooks/paypal",
						"Added real Pix QR Code image display, PayPal approval button & 4s auto-polling in Store Order modal",
					},
				},
				{
					"version": "20261223e",
					"date":    "2026-12-21",
					"title":   "Full Store Checkout: Cart, Orders, Payment, Confirmation & Delivery Receipt",
					"items": []string{
						"Added migration 034_store_orders with store_orders, store_order_items, and store_order_events audit timeline",
						"Added backend endpoints: POST/GET /store/orders, GET /store/orders/:id, POST /store/orders/:id/pay, /confirm-payment, and /cancel",
						"Added persistent floating Shopping Cart & Order Checkout UI (web/store_cart.js) with Pix/Card/PayPal/Wallet SC flows",
						"Added Order History, status progress bar, Pix Copia-e-Cola code, Sandbox payment confirmation & itemized Delivery Receipt",
					},
				},
				{
					"version": "20261223d",
					"date":    "2026-12-21",
					"title":   "Fix HUD Profile Avatar Overlap",
					"items": []string{
						"Fixed #hudAvatarChip overlapping the legacy .hud-avatar-img inside the 42x42 .hud-crest-wrap",
						"Centered the live profile avatar cleanly inside the XP ring with level badge layered above it",
					},
				},
				{
					"version": "20261223c",
					"date":    "2026-12-21",
					"title":   "Floating Booster Opening Animation, Pull Results Modal & Multi-Pack (1x/3x/5x/10x)",
					"items": []string{
						"Added floating animated booster opening overlay with energy rings, foil tear shake, flash & particle burst",
						"Added floating Pull Results window with 3D card flip reveal, rarity summary chips, filter (All / Super+Ultra+Secret), Reveal All, and Open Again",
						"Added multi-booster pack opening support (1x, 3x, 5x, 10x) atomically on backend and in Shop/Chamber UI",
						"Fixed uppercase currency bug ('DP'/'SC') on quick Shop booster buttons",
					},
				},
				{
					"version": "20261223b",
					"date":    "2026-12-21",
					"title":   "Separate PvE vs Ranked PvP Duel Records",
					"items": []string{
						"Added migration 033_separate_pve_pvp_stats adding pve_wins and pve_losses and backfilling historical duel_logs accurately",
						"Stopped PvE duels (Arena, Story, Tower, Quick Sweep, Auto-Duel) from incrementing total_wins/total_losses used by Ranked & Overall PvP Leaderboard",
						"Duelist Profile now displays PvP Record, PvP Win Rate, and PvE Record separately",
					},
				},
				{
					"version": "20261223a",
					"date":    "2026-12-21",
					"title":   "Profile v2: Banners, 3-Card Showcase, Progress Badges & Live Avatars",
					"items": []string{
						"Added migration 032_profile_banners_showcase with 5 customizable Profile Banners (including VIP Millennium Temple) and up to 3 Showcase Cards",
						"Added live Avatar & Frame badges in the top HUD and clickable rows in the Millennium Tower Leaderboard",
						"Added Copy ID & Share buttons, expanded stats (Total Duels, Battle Pass Lv., Story X/7), and achievement badges with real progress bars",
					},
				},
				{
					"version": "20261222z",
					"date":    "2026-12-21",
					"title":   "Duel Arena Polish & Current Parameter Sync",
					"items": []string{
						"Updated Arena outcome placeholder rewards (+75 DP / +140 XP), simplified AUTO button label/tooltip, removed legacy 'Zone Guardian' tooltip, and added real base DP/XP reward tooltips on Normal/Hard/Shadow difficulty buttons",
						"Updated Arena ready log to reflect automatic move-by-move server persistence",
					},
				},
				{
					"version": "20261222y",
					"date":    "2026-12-21",
					"title":   "Pure Visual Novel Story Tab & Progress Bar",
					"items": []string{
						"Hidden the redundant legacy guardian list/filters from the Story tab so it focuses purely on the 7-chapter Visual Novel saga",
						"Added live chapter completion counter (X / 7) and progress bar to the Story header",
					},
				},
				{
					"version": "20261222x",
					"date":    "2026-12-21",
					"title":   "Visual Novel Story Mode (Duelist Kingdom Saga)",
					"items": []string{
						"Added 7 interactive Visual Novel chapters (Mokuba, Rex Raptor, Mai Valentine, Mako Tsunami, Joey Wheeler, Seto Kaiba, Maximillion Pegasus) inside the Story tab",
						"Features typewriter dialogue, branching choices, themed backdrops, post-duel win/loss epilogues, floating duel launch, and StoryMode flag bypassing Arena level gates",
					},
				},
				{
					"version": "20261222w",
					"date":    "2026-12-21",
					"title":   "Fix Profile Modal ID Collision",
					"items": []string{
						"Renamed the new full Duelist Profile modal to dwProfileModal so it no longer collides with the legacy #duelistProfileModal element in index.html",
					},
				},
				{
					"version": "20261222v",
					"date":    "2026-12-21",
					"title":   "Full Duelist Profiles & Customization",
					"items": []string{
						"Added migration 031_player_profiles with customizable Avatar, Border Frame (including VIP-exclusive Millennium frame), Title, Bio, and Favorite Card showcase",
						"Added /social/profile/catalog, /social/profile/me (GET/PUT), and /social/profile/:id/full with achievement badges, Tower best floor, VIP status, and last 5 duels",
						"Added interactive Duelist Profile modal accessible directly by clicking your username or level badge in the top HUD",
					},
				},
				{
					"version": "20261222u",
					"date":    "2026-12-21",
					"title":   "Centered Priority Mandatory Tutorials",
					"items": []string{
						"Centered the interactive tutorial overlay with top priority layering (z-index: 10050), stronger blur backdrop, and wider golden frame so it never sits behind the Arena",
						"Guaranteed mandatory first-access tutorial launch per account explicitly inside enterApp() after accountId loads",
					},
				},
				{
					"version": "20261222t",
					"date":    "2026-12-21",
					"title":   "Unified AUTO BG HUD Toggle",
					"items": []string{
						"The top HUD AUTO BG button now recognizes and controls both background Arena AUTO and foreground Arena AUTO cleanly",
					},
				},
				{
					"version": "20261222s",
					"date":    "2026-12-21",
					"title":   "Stop Looping Finished Duel IDs",
					"items": []string{
						"When a duel has already ended on the server (e.g. after a restart or auto-resume), the client now cleanly clears manualState, stops AUTO, refreshes HUD, and shows a friendly message instead of retrying the dead duel_id",
					},
				},
				{
					"version": "20261222r",
					"date":    "2026-12-21",
					"title":   "Unified VIP Badge in Top HUD",
					"items": []string{
						"Fixed refreshHUD() in app.js to display '👑 VIP' (active) or 'VIP' (free) instead of the legacy 'VIP 3' tier number",
					},
				},
				{
					"version": "20261222q",
					"date":    "2026-12-21",
					"title":   "Sidebar Binder & Packs Relocated to Shop",
					"items": []string{
						"Replaced the Packs button in the left sidebar with Binder (Fichário) dedicated solely to browsing all owned cards",
						"Relocated the full Booster Pack Chamber (pedestal, archetype focus, editions shelf & pack results) directly into the Shop Boosters section",
					},
				},
				{
					"version": "20261222p",
					"date":    "2026-12-21",
					"title":   "Full-Project Audit & Polish Pass",
					"items": []string{
						"Auto-loads Battle Pass claimable reward badge immediately on login",
						"Translated Battle Pass, Shop Boost, and VIP error/confirmation pop-ups to PT-BR and ES",
						"Verified all 17 frontend JS modules (node --check), zero duplicate HTML IDs, and full Go test/build health",
					},
				},
				{
					"version": "20261222o",
					"date":    "2026-12-21",
					"title":   "Featured Battle Pass HUD Button",
					"items": []string{
						"Removed the redundant non-clickable FREE PASS badge from the top HUD",
						"Added a larger, glowing purple-and-gold BATTLE PASS button with live claimable reward counter",
					},
				},
				{
					"version": "20261222n",
					"date":    "2026-12-21",
					"title":   "Season 1 Battle Pass (30 Levels)",
					"items": []string{
						"Added full 30-level Season 1 Battle Pass with Free and Premium tracks (DP, SC, Card Dust, Shadow Essence, Random Cards & guaranteed Foil Lv.1 Cards)",
						"Added migration 030_battle_pass_claims and endpoints /pass/tiers, /pass/claim, /pass/claim-all, and /pass/buy-sc (Gold Pass 600 SC / Shadow Pass 1100 SC with 2x numeric premium rewards)",
						"Added interactive horizontal Battle Pass modal accessible from the top HUD (🎫) and Shop VIP & Passe tab",
					},
				},
				{
					"version": "20261222m",
					"date":    "2026-12-21",
					"title":   "Unified Temporary VIP System Overhaul",
					"items": []string{
						"Replaced confusing legacy 6-tier points VIP with a clean Free vs Active VIP subscription (7 / 30 / 90 days, stacking time)",
						"Real VIP perks: 2.0x Offline Farm, 36h Cap, 15m collect cooldown, faster AUTO BG (500ms), +30% DP, +35% XP, +20% Drops, 20% off Shop Boosts, and daily VIP gift (+150 DP, +10 SC, +50 Dust, +2 Ess.)",
						"Added clean Free vs VIP comparison table in the Shop VIP section",
					},
				},
				{
					"version": "20261222l",
					"date":    "2026-12-21",
					"title":   "Featured Items Carousel in Shop",
					"items": []string{
						"Added auto-rotating Featured Items Carousel in the Grand Emporium highlighting Time Warp 2h, Premium Foil Pack, Triple Pack Combo, Hyper Speed 6h, and Duelist Supply Chest with direct buy buttons",
					},
				},
				{
					"version": "20261222k",
					"date":    "2026-12-21",
					"title":   "Cleaner UI: Removed Obsolete Bottom Bar",
					"items": []string{
						"Removed the redundant full-width bottom status dock to free up vertical screen space",
						"Moved the live AUTO BG toggle/record pill and Offline Farm remaining time pill into the top HUD bar",
					},
				},
				{
					"version": "20261222j",
					"date":    "2026-12-21",
					"title":   "Grand Emporium Shop Redesign & Idle-Game Catalog",
					"items": []string{
						"Expanded the Shop catalog from 4 to 13 functional items across Boosts & Time (Time Warp 2h, 6h Hyper Speed, 48h Millennium Clock), Forging & Resources (Duelist Supply Chest, Coin Pouch, Arcane Dust, Shadow Essence), and Packs (Triple Combo, guaranteed Foil Lv.1 Pack)",
						"Redesigned the Shop UI with a Grand Emporium hero banner, live SC chip, category filter tabs, rarity-tinted item cards, badges, and upgraded SC Bundle cards",
					},
				},
				{
					"version": "20261222i",
					"date":    "2026-12-20",
					"title":   "Millennium Tower Competitive Leaderboard",
					"items": []string{
						"Added GET /api/v1/pve/tower/leaderboard ranking all active players by Best Floor, Current Floor, LP, and earliest clear time",
						"Added Tower Ranking panel inside the Millennium Tower tab with Season 1 badge, personal position highlight, medals, and refresh button (ready for future reward campaigns)",
					},
				},
				{
					"version": "20261222h",
					"date":    "2026-12-20",
					"title":   "Clean Arena Casual Duelist List (Levels Only)",
					"items": []string{
						"Removed the 3 legacy Zone Guardians (without Lv. labels) from the Arena duelist picker when the curated 8-duelist Arena lineup is loaded, defaulting to the first unlocked Arena duelist",
					},
				},
				{
					"version": "20261222g",
					"date":    "2026-12-20",
					"title":   "Replace Legacy Map Name in Offline Farm Modal",
					"items": []string{
						"Updated the Offline Farm Results modal header and collected view to show 'Arena de Duelos' / 'Duel Arena' instead of legacy expedition map names",
					},
				},
				{
					"version": "20261222f",
					"date":    "2026-12-20",
					"title":   "Fix Tower/Raid/Puzzle State Isolation vs Arena AUTO",
					"items": []string{
						"Added registerInteractiveDuel() so StartTowerDuel, StartRaidDuel, and StartPuzzleDuel persist cleanly in the 'interactive' slot and never evict or collide with a running background 'arena_auto' duel",
					},
				},
				{
					"version": "20261222e",
					"date":    "2026-12-20",
					"title":   "Offline Farm Time Tracker & Welcome Results Modal",
					"items": []string{
						"Added live remaining Offline Farm time indicator pill in the bottom status dock (click anytime to view progress, rates & collect)",
						"Added floating Offline Farm Results modal that automatically pops up whenever the player opens the game with accumulated offline rewards",
					},
				},
				{
					"version": "20261222d",
					"date":    "2026-12-20",
					"title":   "Floating Duel, AUTO BG & Persistence Polish",
					"items": []string{
						"Fixed Exit button in floating duel window (capture-phase click handler bypasses stopPropagation)",
						"Fixed Tower Sanctuary Blessing button to close floating modal cleanly and dynamically update window title on next floor",
						"Top HUD DP/XP/Level now live-updates every time a background Arena AUTO duel finishes",
						"Continuous Arena AUTO BG workers now resume seamlessly after server restarts",
						"Clamped floating window dragging bounds so it can never be dragged off-screen",
					},
				},
				{
					"version": "20261222c",
					"date":    "2026-12-20",
					"title":   "Dedicated Floating Duel Window for Tower, Raid & Puzzles",
					"items": []string{
						"Added web/floating_duel.js: Tower, Raid, and Puzzle duels now open in their own draggable, minimizable floating Duel Board window instead of kicking you out of your current tab",
						"Arena AUTO keeps running uninterrupted in the background while you duel inside the floating window",
					},
				},
				{
					"version": "20261222b",
					"date":    "2026-12-20",
					"title":   "Automatic Arena AUTO Background Handoff",
					"items": []string{
						"Starting a Tower, Story, Raid, or Puzzle duel while Arena AUTO is active now automatically moves Arena AUTO into the independent background server loop so neither duel interrupts the other",
					},
				},
				{
					"version": "20261222a",
					"date":    "2026-12-20",
					"title":   "Fixed Arena Tab Shortcut in Bottom Bar",
					"items": []string{
						"Fixed bottom bar Arena/AUTO buttons and duel resume helper to switch to the real Duel Arena tab ('farm') instead of non-existent 'arena'",
					},
				},
				{
					"version": "20261221z",
					"date":    "2026-12-20",
					"title":   "Parallel Background Arena AUTO",
					"items": []string{
						"Arena AUTO now runs in its own independent server-side slot (migration 029_arena_auto_slot), so you can duel in Story, Tower, Raid, Puzzles, or PvP while Arena AUTO keeps farming",
						"Added Start/Stop AUTO toggle directly in the persistent bottom bar with live W/L, +DP, and current opponent/turn status",
					},
				},
				{
					"version": "20261221y",
					"date":    "2026-12-20",
					"title":   "Live Arena AUTO Status in Bottom Bar",
					"items": []string{
						"Replaced the legacy offline farm display in the bottom status dock with a live Arena AUTO indicator showing active status, session W/L record, DP earned, and a quick ARENA shortcut",
					},
				},
				{
					"version": "20261221x",
					"date":    "2026-12-20",
					"title":   "Official Duel World Game Icon",
					"items": []string{
						"Added the new official winged golden pyramid app icon (web/assets/app-icon.jpg) as favicon and apple-touch-icon on both the game client and Admin Console",
					},
				},
				{
					"version": "20261221w",
					"date":    "2026-12-20",
					"title":   "Seamless Duel Resume Fix & Translated Duel Errors",
					"items": []string{
						"Fixed checkResumeActiveDuel() to call renderManualBoard() when restoring a saved duel after restart",
						"Added automatic recovery retry in runManualAutoStep if a deploy restarts the server mid-duel",
						"Translated duel not-found/expired errors and system toasts into PT-BR and ES",
					},
				},
				{
					"version": "20261221v",
					"date":    "2026-12-20",
					"title":   "Crash-Safe Persistent Duels & Auto-Resume",
					"items": []string{
						"Added migration 028_active_manual_duels: every active duel state is now saved in PostgreSQL after every move",
						"Server restarts/deploys no longer lose in-progress duels: AUTO duels finish automatically on server startup, and manual duels resume seamlessly when the player returns",
						"Synced AUTO toggle state with the server via /duels/pve/manual/:id/auto-mode and added /duels/pve/manual/active",
					},
				},
				{
					"version": "20261221u",
					"date":    "2026-12-20",
					"title":   "Full PT-BR & ES Confirmation Pop-ups",
					"items": []string{
						"Translated every action confirmation and prompt modal (Market, Trades, Shop, Guild, Passes, Disenchant, Foil Evolution, Crafting, Decks & Live PvP) into PT-BR and ES",
						"Fixed dwPrompt confirm button label to also pass through the translation layer",
					},
				},
				{
					"version": "20261221t",
					"date":    "2026-12-20",
					"title":   "Removed Duelists Entry from Sidebar",
					"items": []string{
						"Removed the Duelists button from the left sidebar menu to keep the interface focused on playable modes",
					},
				},
				{
					"version": "20261221s",
					"date":    "2026-12-20",
					"title":   "Full Admin Console & Player Account Editor",
					"items": []string{
						"Added full transactional player editor (profile, email verification, password reset, ban reason, alt flag, wallet, progression, rank, W/L & timed VIP)",
						"Added player card inventory manager (search catalog, grant/set/remove cards & foil level), decks viewer & per-player audit logs",
						"Added Market moderation (cancel & refund listings), Tournament moderation (cancel & refund DP entry fees), log purge & announcement history",
					},
				},
				{
					"version": "20261221r",
					"date":    "2026-12-20",
					"title":   "Server Audit Log & Secret-Key Admin Panel",
					"items": []string{
						"Added migration 027_admin_audit_logs and async AuditMiddleware logging every /api/v1/* action safely without secrets",
						"Added full-power Admin API protected by constant-time X-Admin-Key verification (ADMIN_SECRET_KEY env var, fail-closed)",
						"Added standalone Admin Dashboard at /admin.html with live server metrics, filterable logs, ban/unban, wallet adjustment, VIP grants & global announcements",
					},
				},
				{
					"version": "20261221q",
					"date":    "2026-12-20",
					"title":   "Daily/Weekly/Monthly/Season Missions, PT-BR & DP Rebalance",
					"items": []string{
						"Fully localized all missions (Daily, Weekly, Monthly & Season) in EN / PT-BR / ES with category filter tabs",
						"Added Weekly (3), Monthly (3) & Season (3) progression missions alongside Daily missions",
						"Rebalanced DP gains across Arena duels (320 -> 75 base win DP), Offline Farm (500 -> 180 DP/hr), Raid & Daily Quests so free boosters feel earned",
					},
				},
				{
					"version": "20261221p",
					"date":    "2026-12-20",
					"title":   "Removed Farm Sidebar Entry",
					"items": []string{
						"Removed the standalone Farm entry from the left sidebar menu now that continuous auto-farming runs directly inside the Duel Arena",
					},
				},
				{
					"version": "20261221o",
					"date":    "2026-12-20",
					"title":   "Continuous Auto-Duel Farm Loop in Arena",
					"items": []string{
						"When AUTO is enabled in the Duel Arena, winning or losing automatically launches the next duel after 1.4s while accumulating real rewards",
						"Added live Arena Farm Session Bar showing Wins/Losses, DP gained, XP gained & Card Drops with one-click reset",
					},
				},
				{
					"version": "20261221n",
					"date":    "2026-12-20",
					"title":   "Offline Farm Timed-VIP Integration & UI Polish",
					"items": []string{
						"Enforced time-based VIP expiry (vip_expires_at) inside farming.GetFarmStatus so offline speed, cap & DP bonuses accurately reflect active VIP",
						"Added live VIP Bonus pill in the Expedition hero (one-click link to Shop for Free players)",
						"Cleaned up Expedition copy & fixed legacy CP -> Dust label",
					},
				},
				{
					"version": "20261221m",
					"date":    "2026-12-20",
					"title":   "Simplified AUTO Button & Instant Toggle",
					"items": []string{
						"Simplified Auto-Duel toggle button label to clean 'AUTO' (visual glow shows ON/OFF state)",
						"Removed unnecessary pause/resume confirmation when toggling AUTO during an active duel",
					},
				},
				{
					"version": "20261221l",
					"date":    "2026-12-20",
					"title":   "Offline Farm 30-Minute Collect Cooldown",
					"items": []string{
						"Updated AFK/Offline Farm reward collect interval to 30 minutes (1800s) with clean MM:SS countdown on Collect buttons",
					},
				},
				{
					"version": "20261221k",
					"date":    "2026-12-20",
					"title":   "Shop Booster Packs, Official Pack Art, Timed VIP & BRL/USD Checkout",
					"items": []string{
						"Added all Season 1 Booster Packs directly inside the Shop with official Konami pack artwork (LOB, MRD, SRL, PSV, LON, IOC)",
						"Converted VIP to time-based passes (7 Days / 30 Days / 90 Days) with live remaining-time display and vip_expires_at DB migration 026",
						"Prepared Soul Crystal bundles for both Brazil (BRL / Pix & Cartão) and International (USD / Card & PayPal) with a live currency switcher",
					},
				},
				{
					"version": "20261221j",
					"date":    "2026-12-20",
					"title":   "Translate All Pop-Ups & Arena Ready Log",
					"items": []string{
						"Wired dwConfirm and dwPrompt pop-up modals through DW_I18N.tText() so titles, messages, labels & buttons translate cleanly in PT-BR & ES",
						"Translated the initial #duelLog ready text (which was previously skipped by SKIP_IDS) via data-i18n-html",
					},
				},
				{
					"version": "20261221i",
					"date":    "2026-12-20",
					"title":   "Smart Case-Insensitive & Emoji-Aware i18n Matcher",
					"items": []string{
						"Upgraded i18n.js with a case-insensitive, emoji-stripped & trailing-colon-aware lookup index so uppercase headers and emoji buttons across the entire game translate cleanly in PT-BR & ES",
					},
				},
				{
					"version": "20261221h",
					"date":    "2026-12-20",
					"title":   "Fix Arena Rival Selector Clipping",
					"items": []string{
						"Moved the Arena Rival dropdown menu to a fixed viewport portal on document.body with smart flip positioning so parent overflow/clip-path never cuts it off",
					},
				},
				{
					"version": "20261221g",
					"date":    "2026-12-20",
					"title":   "Curated 8-Duelist Arena Casual Lineup",
					"items": []string{
						"Curated the Arena Casual selector to 8 iconic Season 1 duelists in ascending order (Mokuba, Téa, Rex, Mai, Solomon, Espa Roba, Joey & Kaiba)",
						"All 26 unlocked Season 1 duelists remain fully available in the Duelists and Campaign tabs",
					},
				},
				{
					"version": "20261221f",
					"date":    "2026-12-20",
					"title":   "Stylized Arena Rival, Difficulty & Speed Button Controls",
					"items": []string{
						"Replaced rustic native Arena dropdowns with a stylized bronze/gold control bar featuring a rich Rival selector menu, glowing Difficulty buttons (Normal/Hard/Shadow), and Speed toggle buttons (1x/2x/4x)",
						"Fully localized in EN / PT-BR / ES while keeping native selects synced underneath for 100% compatibility",
					},
				},
				{
					"version": "20261221e",
					"date":    "2026-12-20",
					"title":   "Anti-Cache Headers & Final Shop USD/Stripe Cleanup",
					"items": []string{
						"Added Cache-Control: no-store on index.html so browsers always load the latest versioned scripts and styles automatically",
						"Removed remaining $9.99, $19.99, and Stripe text inside Shop confirmation dialogs in app.js",
					},
				},
				{
					"version": "20261221d",
					"date":    "2026-12-20",
					"title":   "VIP Center & Shop Cleanup",
					"items": []string{
						"Removed stale 'VIP Perk Rework Coming Soon' placeholders and updated VIP tier summaries to match active perks (Speed, Offline Cap, DP Bonus & Drop Bonus)",
						"Removed USD/Stripe labels ($9.99 / $19.99 / STRIPE) from the Shop UI to match the in-game currency model",
					},
				},
				{
					"version": "20261221c",
					"date":    "2026-12-20",
					"title":   "UI Copy Simplification & Declutter Pass",
					"items": []string{
						"Removed internal technical jargon (WebSocket, Version 1.0 gating, card-count taglines) and shortened redundant banner kickers across all game modes",
						"Updated trade currency hint from legacy CP to Dust",
					},
				},
				{
					"version": "20261221b",
					"date":    "2026-12-20",
					"title":   "Expanded PT-BR & ES Translations Across All Newer Modules",
					"items": []string{
						"Added 120+ PT-BR & ES dictionary entries to i18n.js covering Updates/Changelog, Social Hub, Friends, Floating Chat, Tournaments, Live PvP, Tower, Raid, Puzzles, Deck Manager, Guilds & Market",
					},
				},
				{
					"version": "20261221a",
					"date":    "2026-12-20",
					"title":   "Floating Post-Duel Action Buttons (Rematch / Continue / Exit)",
					"items": []string{
						"Added floating Rematch, contextual Continue, and Exit buttons on the post-duel overlay (EN / PT-BR / ES)",
						"Supports Arena, Campaign, Millennium Tower (next floor / Sanctuary blessing), Shadow Boss Raid, Duel Puzzles & Live PvP",
					},
				},
				{
					"version": "20261220z",
					"date":    "2026-12-20",
					"title":   "Season-Based Banlist Rules & Starter Deck Fix",
					"items": []string{
						"Replaced modern TCG Forbidden checks with a Season-based format ruleset (Season 1 Duel Monsters, Season 2 GX, Season 3 5D's)",
						"Fixed all 4 original Starter Decks (Yugi SDY, Kaiba SDK, Joey SDJ, Pegasus SDP) so Change of Heart, Graceful Charity & classic staples are legally playable at 1 copy in Season 1",
						"Added public GET /api/v1/seasons/rules endpoint & synced effective ban_status across Deck Save, ListDecks & Card Codex",
					},
				},
				{
					"version": "20261220y",
					"date":    "2026-12-20",
					"title":   "Interactive Yu-Gi-Oh! How-to-Play Academy Tutorial",
					"items": []string{
						"Rebuilt the mandatory tutorial into a 10-lesson Yu-Gi-Oh! Rules Academy (EN / PT-BR / ES) covering 8000 LP, card types, ATK/DEF, Tributes, Battle Positions, Turn Phases, Battle Math, Spells, Traps & Fusions",
						"Added interactive quick-check practice quizzes on Tributes and Battle Damage calculation",
						"Kept the Duel World App Guide available in a second tab inside the same 🎓 modal",
					},
				},
				{
					"version": "20261220x",
					"date":    "2026-12-20",
					"title":   "Interactive Mandatory Tutorial & Revisit Guide",
					"items": []string{
						"Added 10-step interactive spotlight tutorial (EN / PT-BR / ES) covering HUD, Decks, Expedition, Arena, Fusions, Campaign, Tower, Raid, Puzzles, PvP, Tournaments & Market",
						"Mandatory on first login for every new account (cannot skip before completing)",
						"Always replayable anytime via the new 🎓 button in the top HUD bar",
					},
				},
				{
					"version": "20261220w",
					"date":    "2026-12-20",
					"title":   "PvE Mode Localization (EN / PT-BR / ES)",
					"items": []string{
						"Added EN / PT-BR / ES translations for Campaign Mastery, Quick-Sweep, Millennium Tower & Shadow Boss Raid UI in pve.js",
					},
				},
				{
					"version": "20261220v",
					"date":    "2026-12-20",
					"title":   "Live PvP 60-Second Turn Timer",
					"items": []string{
						"Added server-synced 60s turn deadline timer to Live PvP matches with automatic turn pass on expiry",
						"Cleaned up timer interval cleanly on WebSocket close and match finish",
					},
				},
				{
					"version": "20261220u",
					"date":    "2026-12-20",
					"title":   "Real Millennium Tower Modifiers & Live PvP Polish",
					"items": []string{
						"Enforced real Millennium Tower floor modifiers: Jinzo Aura (blocks Traps), Spellcaster Surge (+500 ATK), and Chaos Realm (+300 ATK LIGHT/DARK)",
						"Added friendly 1v1 mode badge and fixed falsy 0 ATK display in Live PvP",
					},
				},
				{
					"version": "20261220t",
					"date":    "2026-12-20",
					"title":   "Tournament Refunds, Private Room Security & Tower Polish",
					"items": []string{
						"Added Leave and Cancel endpoints for open Community Mini-Tournaments with full atomic DP refunds",
						"Added double-submit guard on Tournament creation and refund buttons inside the bracket modal",
						"Verified participant membership on private 1v1 Friendly rooms to prevent room sniping",
						"Disabled Millennium Tower Fight button above floor 50 & replaced whole-page scroll hijack with container scroll",
					},
				},
				{
					"version": "20261220s",
					"date":    "2026-12-20",
					"title":   "All-Mode Bug Fixes & Anti-Exploit Pass",
					"items": []string{
						"Fixed Millennium Tower infinite Sanctuary blessing exploit & added floor match guard",
						"Serialized Shadow Boss Raid daily 3-key checks inside DB transactions & aligned chest reward UI",
						"Fixed Campaign first-clear double-reward race condition via atomic RETURNING check",
						"Fixed Arena Battle Phase rules, BLS-Envoy banish/double-attack, Special Summon triggers, Fusion Gate banishing & 1-turn Puzzle End Turn failure",
						"Fixed Live PvP private room cleanup, blocked match_ai_now in friendly rooms & added ws.onclose recovery",
						"Checked previously ignored DB errors across PvP, Tournaments, Guilds, Farm & PvE transactions",
						"Validated Deck activation (40-60 Main Deck), included ban_status in ListDecks & auto-promoted deck on delete",
						"Fixed logout farm timer leak, quest badge mismatch & test notification tab target",
					},
				},
				{
					"version": "20261220r",
					"date":    "2026-12-20",
					"title":   "Server Concurrency & Performance Optimizations",
					"items": []string{
						"Added 30s bounded in-memory ban-status cache in JWTAuth to cut redundant DB queries per authenticated request",
						"Expanded Postgres connection pool to 25 max connections with jittered lifetimes while keeping scale-to-zero idle behavior",
						"Excluded /health and /api/v1/version from the global rate limiter and doubled per-IP quota to 240 req/min for shared NAT/Wi-Fi players",
					},
				},
				{
					"version": "20261220q",
					"date":    "2026-12-20",
					"title":   "Sidebar Label & Status Badge Layout Fix",
					"items": []string{
						"Moved sidebar timer/status badges onto a clean sub-line below each label so button names are never clipped",
					},
				},
				{
					"version": "20261220p",
					"date":    "2026-12-20",
					"title":   "Simplified Sidebar & Stylized Icon Medallions",
					"items": []string{
						"Simplified sidebar labels to crisp 1-word terms (EN / PT-BR / ES)",
						"Upgraded all 17 navigation icons to duotone gold emblems inside carved bronze medallions",
					},
				},
				{
					"version": "20261220o",
					"date":    "2026-12-20",
					"title":   "Auto-Update Banner & Changelog",
					"items": []string{
						"Added live new-update detection banner with one-click hard refresh",
						"Added floating Changelog window accessible from the top HUD bar",
					},
				},
				{
					"version": "20261220n",
					"date":    "2026-12-20",
					"title":   "Real Playmat Duels for Tower & Shadow Raid",
					"items": []string{
						"Millennium Tower floors now launch real turn-by-turn playmat duels with carry-over LP",
						"Shadow Boss Raid now launches real playmat duels (50,000 Boss LP) feeding personal & guild chests",
					},
				},
				{
					"version": "20261220m",
					"date":    "2026-12-20",
					"title":   "Dedicated Mode Key-Art Banners",
					"items": []string{
						"Added bespoke painted artwork for Campaign, Millennium Tower, Shadow Raid & Market",
					},
				},
				{
					"version": "20261220l",
					"date":    "2026-12-20",
					"title":   "Extra Deck & Fusion Summons",
					"items": []string{
						"Loaded player Extra Deck into manual duels with Fusion purple tray",
						"Added official Fusion Summon using Polymerization / Fusion Gate with automatic material parsing",
					},
				},
				{
					"version": "20261220k",
					"date":    "2026-12-20",
					"title":   "Community Mini-Tournaments (4 & 8 Players)",
					"items": []string{
						"Host and join 4- or 8-player cups with DP entry fees, auto-brackets and 70%/30% prize pools",
					},
				},
				{
					"version": "20261220j",
					"date":    "2026-12-20",
					"title":   "Live Notification Bell & Social Hub",
					"items": []string{
						"Unified HUD notification bell for friend requests, 1v1 rooms, trades and guild raid chests",
						"Added independent draggable/resizable floating Chat window (Global, Trade, Guild, DM + card links)",
						"Added Friends list, online presence, public Duelist Profiles, Activity Feed & Co-op Guild Raid",
						"Added private 1v1 friendly duel rooms without bot fallback",
					},
				},
				{
					"version": "20261220d",
					"date":    "2026-12-20",
					"title":   "Antique Bronze HUD & Typography Suite",
					"items": []string{
						"Overhauled HUD with carved bronze/stone textures, custom arena playmat and 4-corner SVG filigrees",
						"Added bespoke 5-family typography system (Cinzel Decorative, Spectral SC, Chakra Petch, Cormorant Garamond, Plus Jakarta Sans)",
					},
				},
				{
					"version": "20261205d",
					"date":    "2026-12-05",
					"title":   "Card Effect Localization (EN / PT-BR / ES)",
					"items": []string{
						"Synced official Konami Portuguese and Spanish card effect texts + client-side PSCT fallback",
						"Localized duel logs and metadata across all game modes",
					},
				},
			},
		})
	})

	// Public (with strict per-IP rate limiting on auth endpoints)
	a := api.Group("/auth", limiter.New(limiter.Config{Max: 15, Expiration: time.Minute}))
	a.Post("/register", authH.Register)
	a.Post("/login", authH.Login)
	a.Post("/refresh", authH.Refresh)
	a.Get("/oauth/:provider", authH.OAuthRedirect)
	a.Get("/oauth/:provider/callback", authH.OAuthCallback)

	// Public webhooks (MUST be registered BEFORE JWTAuth group so Fiber does not return 401)
	api.Post("/stripe/webhook",       monH.StripeWebhook)
	api.Post("/webhooks/mercadopago", monH.MercadoPagoWebhook)
	api.Post("/webhooks/paypal",      monH.PayPalWebhook)
	api.Post("/webhooks/topidle",     monH.TopIdleWebhook)
	api.Post("/webhooks/idlehub",     monH.IdleHubWebhook)

	// Protected (verifies JWT signature + live account ban status)
	p := api.Group("", middleware.JWTAuth(cfg.JWTSecret, pgPool))
	p.Post("/auth/logout", func(c *fiber.Ctx) error {
		if acctID, ok := c.Locals("account_id").(string); ok && acctID != "" {
			battleSvc.StopArenaAuto(c.Context(), acctID)
		}
		return authH.Logout(c)
	})
	p.Post("/auth/upgrade-guest", authH.UpgradeGuest)

	p.Get("/me",             accountH.GetMe)
	p.Get("/me/hud",         accountH.GetHUD)
	p.Put("/me",             accountH.UpdateMe)
	p.Get("/me/progression", accountH.GetProgression)
	p.Get("/me/wallet",      accountH.GetWallet)
	p.Get("/me/cards",       cardH.ListMyCards)
	p.Get("/me/decks",       cardH.ListDecks)
	p.Post("/me/decks",      cardH.SaveDeck)
	p.Put("/me/decks/:id",   cardH.UpdateDeck)
	p.Delete("/me/decks/:id", cardH.DeleteDeck)
	p.Post("/me/decks/:id/activate", cardH.ActivateDeck)

	p.Get("/cards",                        cardH.ListCards)
	p.Get("/editions",                     cardH.ListEditions)
	p.Get("/cards/archetypes",             cardH.ListArchetypes)
	p.Post("/cards/open-pack",             cardH.OpenPack)
	p.Get("/cards/starter-decks",          cardH.ListStarterDecks)
	p.Post("/cards/starter-deck",          cardH.ClaimStarterDeck)
	p.Post("/cards/disenchant",            cardH.DisenchantCard)
	p.Post("/cards/craft",                 cardH.CraftCard)
	p.Post("/cards/evolve",                cardH.EvolveCard)
	p.Get("/cards/:id",                    cardH.GetCard)

	p.Get("/zones",          farmH.ListZones)
	p.Post("/farm/start",    farmH.StartFarm)
	p.Post("/farm/stop",     farmH.StopFarm)
	p.Post("/farm/collect",  farmH.CollectFarm)
	p.Get("/farm/status",    farmH.GetFarmStatus)

	p.Get("/market",                        marketH.ListListings)
	p.Get("/market/watchlist",              marketH.GetWatchlist)
	p.Get("/market/:id",                    marketH.GetListing)
	p.Post("/market",                       marketH.CreateListing)
	p.Delete("/market/:id",                 marketH.CancelListing)
	p.Post("/market/:id/buy",               marketH.BuyListing)
	p.Post("/market/:id/bid",               marketH.PlaceBid)
	p.Post("/market/:id/watch",             marketH.ToggleWatchlist)
	p.Get("/market/cards/:cardId/history",  marketH.GetPriceHistory)

	p.Get("/trades",              tradeH.ListTrades)
	p.Post("/trades",             tradeH.InitiateTrade)
	p.Put("/trades/:id/confirm",  tradeH.ConfirmTrade)
	p.Put("/trades/:id/cancel",   tradeH.CancelTrade)

	p.Post("/duels/pve",              battleH.StartPvEDuel)
	p.Get("/duels/pve/arena-auto/status", battleH.GetArenaAutoStatus)
	p.Post("/duels/pve/arena-auto/start", battleH.StartArenaAuto)
	p.Post("/duels/pve/arena-auto/stop", battleH.StopArenaAuto)
	p.Post("/duels/pve/arena-auto/speed", battleH.SetArenaAutoSpeed)
	p.Get("/duels/pve/manual/active", battleH.GetActiveManualDuel)
	p.Post("/duels/pve/manual/start", battleH.StartManualPvE)
	p.Post("/duels/pve/manual/:id/auto-mode", battleH.SetManualAutoMode)
	p.Post("/duels/pve/manual/:id/action", battleH.DoManualAction)
	p.Post("/duels/pve/manual/:id/ai-step", battleH.DoAutoDuelStep)
	p.Get("/duels/logs",              battleH.ListLogs)

	// PvE Progression: Campaign Mastery, Anime Duelists Roster, Quick-Sweep, Millennium Tower, Duel Puzzles & Shadow Boss Raids
	p.Get("/pve/campaign",            battleH.GetCampaign)
	p.Get("/pve/duelists",            battleH.ListAnimeDuelists)
	p.Post("/pve/sweep",              battleH.QuickSweep)
	p.Get("/pve/tower",               battleH.GetTower)
	p.Get("/pve/tower/leaderboard",   battleH.GetTowerLeaderboard)
	p.Post("/pve/tower/fight",        battleH.FightTower)
	p.Post("/pve/tower/duel",         battleH.StartTowerDuel)
	p.Post("/pve/tower/blessing",     battleH.ChooseTowerBlessing)
	p.Get("/pve/puzzles",             battleH.ListPuzzles)
	p.Post("/pve/puzzles/:id/start",  battleH.StartPuzzle)
	p.Get("/pve/raid",                battleH.GetBossRaid)
	p.Post("/pve/raid/attack",        battleH.AttackBossRaid)
	p.Post("/pve/raid/duel",          battleH.StartRaidDuel)

	// Phase 2: Ranked PvP, Casual Match, Live WebSocket Matchmaking & King of Games Ranking
	livePvPHub := pvp.NewLiveHub(pvpSvc)
	p.Use("/pvp/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("ws_mode", c.Query("mode", "ranked"))
			c.Locals("ws_room", c.Query("room", ""))
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	p.Get("/pvp/ws", websocket.New(func(c *websocket.Conn) {
		acctID, _ := c.Locals("account_id").(string)
		mode, _ := c.Locals("ws_mode").(string)
		room, _ := c.Locals("ws_room").(string)
		livePvPHub.HandleWS(c, acctID, mode, room)
	}))
	p.Post("/pvp/match",          pvpH.PlayMatch)
	p.Post("/pvp/casual",         pvpH.PlayCasualMatch)
	p.Get("/pvp/history",         pvpH.GetHistory)
	p.Get("/pvp/rank",            pvpH.GetRank)
	p.Get("/pvp/leaderboard",     pvpH.GetLeaderboard)

	// Phase 2: Guilds & Guild Wars
	p.Get("/guilds",              guildH.ListGuilds)
	p.Post("/guilds",             guildH.CreateGuild)
	p.Get("/guilds/me",           guildH.GetMyGuild)
	p.Post("/guilds/:id/join",    guildH.JoinGuild)
	p.Post("/guilds/leave",       guildH.LeaveGuild)
	p.Post("/guilds/vault/donate", guildH.DonateVault)
	p.Post("/guilds/war/battle",  guildH.PlayWarBattle)
	p.Get("/guilds/chat",         guildH.ListChat)
	p.Post("/guilds/chat",        guildH.PostChat)

	// Social Phase 1: Friends, Presence, Public Duelist Profiles & Friendly Challenges
	p.Get("/social/search",               socialH.Search)
	p.Get("/social/profile/catalog",      socialH.GetProfileCatalog)
	p.Get("/social/profile/me",           socialH.GetMyFullProfile)
	p.Put("/social/profile/me",           socialH.UpdateMyProfile)
	p.Get("/social/profile/:id/full",     socialH.GetFullPublicProfile)
	p.Get("/social/profile/:id",          socialH.GetProfile)
	p.Get("/social/friends",              socialH.ListFriends)
	p.Post("/social/friends/request",     socialH.SendRequest)
	p.Put("/social/friends/:id/accept",   socialH.AcceptRequest)
	p.Delete("/social/friends/:id",       socialH.RemoveFriendship)
	p.Get("/social/challenges",           socialH.ListChallenges)
	p.Post("/social/challenges",          socialH.CreateChallenge)
	p.Put("/social/challenges/:id/respond", socialH.RespondChallenge)

	// Social Phase 2: Real-Time Multi-Channel Chat Hub (Global, Trade, Guild, DM + Card Links)
	p.Get("/social/chat/history", socialH.GetChatHistory)
	p.Post("/social/chat/send",   socialH.PostChatMessage)
	p.Use("/social/chat/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	p.Get("/social/chat/ws", websocket.New(func(c *websocket.Conn) {
		acctID, _ := c.Locals("account_id").(string)
		chatHub.HandleWS(c, acctID)
	}))

	// Social Phase 3: Activity Feed & Co-op Guild Raid Chests
	p.Get("/social/feed",              socialH.GetFeed)
	p.Get("/social/guild-raid",        socialH.GetGuildRaid)
	p.Post("/social/guild-raid/claim", socialH.ClaimGuildRaid)
	p.Get("/social/notifications",     socialH.GetNotifications)

	// Community Mini-Tournaments (4 or 8 players, DP prize pools)
	p.Get("/tournaments",            tournH.List)
	p.Get("/tournaments/:id",        tournH.Get)
	p.Post("/tournaments",           tournH.Create)
	p.Post("/tournaments/:id/join",   tournH.Join)
	p.Post("/tournaments/:id/leave",  tournH.Leave)
	p.Post("/tournaments/:id/cancel", tournH.Cancel)

	// Store, Duel Pass & VIP Center
	p.Get("/store/catalog",                  monH.GetCatalog)
	p.Post("/store/daily-bonus",             monH.ClaimDailyBonus)
	p.Post("/store/spend",                   monH.SpendSC)
	p.Post("/store/orders",                  monH.CreateOrder)
	p.Get("/store/orders",                   monH.ListOrders)
	p.Get("/store/orders/:id",               monH.GetOrder)
	p.Post("/store/orders/:id/pay",          monH.PayOrder)
	p.Post("/store/orders/:id/confirm-payment", monH.ConfirmOrderPayment)
	p.Post("/store/orders/:id/cancel",       monH.CancelOrder)
	p.Get("/vip/status",           monH.GetVIPStatus)
	p.Post("/vip/activate-pass",   monH.ActivateVIPPass)
	p.Post("/vip/autofarm/toggle", monH.ToggleVIPAutoFarm)
	p.Post("/vip/daily-claim",     monH.ClaimDailyVIP)
	p.Get("/pass/status",          monH.GetDuelPass)
	p.Get("/pass/tiers",           monH.GetBattlePassTiers)
	p.Post("/pass/claim",          monH.ClaimBattlePass)
	p.Post("/pass/claim-all",      monH.ClaimAllBattlePass)
	p.Post("/pass/buy-sc",         monH.BuyBattlePassSC)
	p.Get("/quests/daily",         monH.GetDailyQuests)
	p.Post("/quests/:id/claim",    monH.ClaimDailyQuest)
	p.Post("/stripe/checkout",          monH.CreateStripeCheckout)
	p.Get("/growth/vote-status",        monH.GetVoteStatus)
	p.Post("/growth/redeem",            monH.RedeemCoupon)
	p.Post("/growth/referral/attach",   monH.AttachReferral)
	p.Get("/growth/referral/stats",     monH.GetReferralStats)

	bgCtx, stopBg := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopBg()

	go runCardSync(bgCtx, cardSvc)
	go func() {
		settle := func() {
			if n, err := marketSvc.SettleExpiredListings(bgCtx); err == nil && n > 0 {
				log.Printf("[market] Settled %d expired listings/auctions", n)
			}
			if n, err := tradeSvc.ExpireStaleTrades(bgCtx); err == nil && n > 0 {
				log.Printf("[trade] Expired %d stale trades", n)
			}
		}
		settle()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-bgCtx.Done():
				return
			case <-ticker.C:
				settle()
			}
		}
	}()

	go func() {
		<-bgCtx.Done()
		log.Println("Shutting down Duel World API...")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			log.Printf("Shutdown error: %v", err)
		}
	}()

	log.Printf("Duel World API listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func runCardSync(ctx context.Context, svc *cards.Service) {
	log.Println("[cardsync] Syncing unlocked Season 1 editions...")
	svc.SyncUnlockedEditions(ctx)
	log.Println("[cardsync] Running initial sync with YGOProDeck...")
	if err := svc.SyncWithYGOProDeck(ctx); err != nil {
		log.Printf("[cardsync] Error: %v", err)
	}
	log.Println("[cardsync] Syncing localized PT-BR & ES card descriptions...")
	svc.SyncLocalizedCardTexts(ctx)
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			log.Println("[cardsync] Running scheduled sync...")
			if err := svc.SyncWithYGOProDeck(ctx); err != nil {
				log.Printf("[cardsync] Error: %v", err)
			}
			svc.SyncLocalizedCardTexts(ctx)
		case <-ctx.Done():
			return
		}
	}
}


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
	api.Get("/version", serveVersion)

	// Public (with strict per-IP rate limiting on auth endpoints)
	a := api.Group("/auth", limiter.New(limiter.Config{Max: 15, Expiration: time.Minute}))
	a.Post("/register", authH.Register)
	a.Post("/login", authH.Login)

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


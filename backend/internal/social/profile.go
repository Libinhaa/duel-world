package social

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ProfileCatalogOption struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Icon    string `json:"icon,omitempty"`
	Color   string `json:"color,omitempty"`
	VIPOnly bool   `json:"vip_only,omitempty"`
}

type ProfileRecentDuel struct {
	OpponentName string    `json:"opponent_name"`
	PlayerWon    bool      `json:"player_won"`
	TurnsPlayed  int       `json:"turns_played"`
	Mode         string    `json:"mode"`
	CreatedAt    time.Time `json:"created_at"`
}

type ProfileBadge struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	Current  int    `json:"current,omitempty"`
	Target   int    `json:"target,omitempty"`
	Unlocked bool   `json:"unlocked"`
}

type ProfileCardOption struct {
	CardID     int64  `json:"card_id"`
	Name       string `json:"name"`
	ImageSmall string `json:"image_url_small"`
}

type ProfileExtended struct {
	AvatarID          string              `json:"avatar_id"`
	FrameID           string              `json:"frame_id"`
	BannerID          string              `json:"banner_id"`
	Title             string              `json:"title"`
	Bio               string              `json:"bio"`
	FavoriteCardID    *int64              `json:"favorite_card_id,omitempty"`
	FavoriteCardName  string              `json:"favorite_card_name,omitempty"`
	FavoriteCardImage string              `json:"favorite_card_image,omitempty"`
	ShowcaseCards     []ProfileCardOption `json:"showcase_cards"`
	TowerBestFloor    int                 `json:"tower_best_floor"`
	TotalDuels        int                 `json:"total_duels"`
	PvEWins           int                 `json:"pve_wins"`
	PvELosses         int                 `json:"pve_losses"`
	BattlePassLevel   int                 `json:"battle_pass_level"`
	IsVIP             bool                `json:"is_vip"`
	MemberSince       time.Time           `json:"member_since"`
	Badges            []ProfileBadge      `json:"badges"`
	RecentDuels       []ProfileRecentDuel `json:"recent_duels"`
	OwnedCards        []ProfileCardOption `json:"owned_cards,omitempty"`
}

var (
	ProfileAvatars = []ProfileCatalogOption{
		{ID: "yami", Label: "Pharaoh", Icon: "👑", Color: "#f4d27a"},
		{ID: "kaiba", Label: "Dragon Master", Icon: "🐉", Color: "#38bdf8"},
		{ID: "magician", Label: "Spellcaster", Icon: "🧙", Color: "#c084fc"},
		{ID: "joey", Label: "Street Duelist", Icon: "🔥", Color: "#fb923c"},
		{ID: "mai", Label: "Sky Hunter", Icon: "🦅", Color: "#f472b6"},
		{ID: "marik", Label: "Shadow Keeper", Icon: "👁️", Color: "#ef4444"},
		{ID: "bakura", Label: "Occultist", Icon: "💀", Color: "#a3a3a3"},
		{ID: "pegasus", Label: "Creator", Icon: "🎭", Color: "#4ade80"},
	}
	ProfileFrames = []ProfileCatalogOption{
		{ID: "bronze", Label: "Bronze", Color: "#b45309"},
		{ID: "gold", Label: "Golden Relic", Color: "#f4d27a"},
		{ID: "sapphire", Label: "Blue-Eyes", Color: "#38bdf8"},
		{ID: "shadow", Label: "Shadow Realm", Color: "#c084fc"},
		{ID: "millennium", Label: "Millennium VIP", Color: "#fde047", VIPOnly: true},
	}
	ProfileBanners = []ProfileCatalogOption{
		{ID: "kingdom", Label: "Duelist Kingdom", Color: "#d97706"},
		{ID: "kaibacorp", Label: "KaibaCorp", Color: "#0284c7"},
		{ID: "shadow", Label: "Shadow Castle", Color: "#7e22ce"},
		{ID: "forest", Label: "Ancient Forest", Color: "#15803d"},
		{ID: "millennium", Label: "Millennium Temple", Color: "#facc15", VIPOnly: true},
	}
	ProfileTitles = []ProfileCatalogOption{
		{ID: "Novice Duelist", Label: "Novice Duelist"},
		{ID: "Kingdom Challenger", Label: "Kingdom Challenger"},
		{ID: "Dragon Tamer", Label: "Dragon Tamer"},
		{ID: "Dark Spellcaster", Label: "Dark Spellcaster"},
		{ID: "Tower Climber", Label: "Tower Climber"},
		{ID: "Shadow Hunter", Label: "Shadow Hunter"},
		{ID: "Market Baron", Label: "Market Baron"},
		{ID: "King of Games", Label: "King of Games", VIPOnly: true},
	}
)

func isValidOption(list []ProfileCatalogOption, id string) (ProfileCatalogOption, bool) {
	for _, o := range list {
		if o.ID == id {
			return o, true
		}
	}
	return ProfileCatalogOption{}, false
}

func (s *Service) GetFullProfile(ctx context.Context, callerID, targetID string) (map[string]any, error) {
	if targetID == "" || targetID == "me" {
		targetID = callerID
	}
	pub, err := s.GetPublicProfile(ctx, callerID, targetID)
	if err != nil {
		return nil, err
	}

	var ext ProfileExtended
	var favName, favImg string
	var showcaseRaw []byte
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(a.avatar_id, 'yami'), COALESCE(a.frame_id, 'gold'),
		       COALESCE(a.banner_id, 'kingdom'),
		       COALESCE(a.title, 'Novice Duelist'), COALESCE(a.bio, ''),
		       a.favorite_card_id, COALESCE(c.name, ''), COALESCE(c.image_url_small, ''),
		       COALESCE(a.showcase_cards, '[]'::jsonb),
		       a.created_at,
		       COALESCE((SELECT best_floor FROM pve_tower_runs WHERE account_id = a.id AND season = 1), 0),
		       COALESCE((SELECT COUNT(*) FROM duel_logs WHERE account_id = a.id), 0),
		       COALESCE((SELECT pve_wins FROM account_progression WHERE account_id = a.id), 0),
		       COALESCE((SELECT pve_losses FROM account_progression WHERE account_id = a.id), 0),
		       EXISTS(SELECT 1 FROM player_vip pv WHERE pv.account_id = a.id AND pv.vip_expires_at > NOW())
		FROM accounts a
		LEFT JOIN cards c ON c.id = a.favorite_card_id
		WHERE a.id = $1::uuid`, targetID).Scan(
		&ext.AvatarID, &ext.FrameID, &ext.BannerID, &ext.Title, &ext.Bio,
		&ext.FavoriteCardID, &favName, &favImg, &showcaseRaw,
		&ext.MemberSince, &ext.TowerBestFloor, &ext.TotalDuels, &ext.PvEWins, &ext.PvELosses, &ext.IsVIP,
	)
	ext.FavoriteCardName = favName
	ext.FavoriteCardImage = favImg
	ext.BattlePassLevel = ext.TotalDuels * 40 / 250
	if ext.BattlePassLevel > 30 {
		ext.BattlePassLevel = 30
	}

	// Enrich up to 3 showcase cards
	ext.ShowcaseCards = make([]ProfileCardOption, 0, 3)
	var showcaseIDs []int64
	_ = json.Unmarshal(showcaseRaw, &showcaseIDs)
	if len(showcaseIDs) == 0 && ext.FavoriteCardID != nil && *ext.FavoriteCardID > 0 {
		showcaseIDs = []int64{*ext.FavoriteCardID}
	}
	if len(showcaseIDs) > 3 {
		showcaseIDs = showcaseIDs[:3]
	}
	for _, cid := range showcaseIDs {
		var co ProfileCardOption
		if s.db.QueryRow(ctx, `SELECT id, name, COALESCE(image_url_small, '') FROM cards WHERE id = $1`, cid).Scan(&co.CardID, &co.Name, &co.ImageSmall) == nil {
			ext.ShowcaseCards = append(ext.ShowcaseCards, co)
		}
	}

	// Compute real achievement badges with progress targets
	ext.Badges = []ProfileBadge{
		{ID: "vip", Label: "VIP", Icon: "👑", Color: "#f4d27a", Unlocked: ext.IsVIP},
		{ID: "kog", Label: "King of Games", Icon: "🏆", Color: "#fde047", Unlocked: strings.EqualFold(pub.PeakRankTier, "King of Games")},
		{ID: "tower", Label: "Tower Climber", Icon: "🗼", Color: "#38bdf8", Current: ext.TowerBestFloor, Target: 10, Unlocked: ext.TowerBestFloor >= 10},
		{ID: "veteran", Label: "Veteran", Icon: "⚔️", Color: "#fb923c", Current: pub.TotalWins + ext.PvEWins, Target: 25, Unlocked: (pub.TotalWins + ext.PvEWins) >= 25},
		{ID: "collector", Label: "Collector", Icon: "🎴", Color: "#c084fc", Current: pub.UniqueCards, Target: 50, Unlocked: pub.UniqueCards >= 50},
		{ID: "trader", Label: "Trader", Icon: "🤝", Color: "#4ade80", Current: pub.CompletedTrades, Target: 5, Unlocked: pub.CompletedTrades >= 5},
	}

	// Recent 5 duels
	ext.RecentDuels = make([]ProfileRecentDuel, 0, 5)
	if rows, err := s.db.Query(ctx, `
		SELECT opponent_name, player_won, turns_played, mode, created_at
		FROM duel_logs
		WHERE account_id = $1::uuid
		ORDER BY created_at DESC
		LIMIT 5`, targetID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var rd ProfileRecentDuel
			if rows.Scan(&rd.OpponentName, &rd.PlayerWon, &rd.TurnsPlayed, &rd.Mode, &rd.CreatedAt) == nil {
				ext.RecentDuels = append(ext.RecentDuels, rd)
			}
		}
	}

	// Include owned cards picker only for the player's own profile
	if targetID == callerID {
		ext.OwnedCards = make([]ProfileCardOption, 0, 60)
		if rows, err := s.db.Query(ctx, `
			SELECT DISTINCT ON (c.id) c.id, c.name, COALESCE(c.image_url_small, '')
			FROM player_cards pc
			JOIN cards c ON c.id = pc.card_id
			WHERE pc.account_id = $1::uuid
			ORDER BY c.id, c.name ASC
			LIMIT 80`, callerID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var co ProfileCardOption
				if rows.Scan(&co.CardID, &co.Name, &co.ImageSmall) == nil {
					ext.OwnedCards = append(ext.OwnedCards, co)
				}
			}
		}
	}

	return fiber.Map{
		"profile":  pub,
		"extended": ext,
	}, nil
}

func (s *Service) UpdateMyProfile(ctx context.Context, accountID, avatarID, frameID, bannerID, title, bio string, favCardID *int64, showcaseIDs []int64) error {
	if _, ok := isValidOption(ProfileAvatars, avatarID); !ok {
		avatarID = "yami"
	}
	frameOpt, ok := isValidOption(ProfileFrames, frameID)
	if !ok {
		frameID = "gold"
	}
	bannerOpt, ok := isValidOption(ProfileBanners, bannerID)
	if !ok {
		bannerID = "kingdom"
	}
	titleOpt, ok := isValidOption(ProfileTitles, title)
	if !ok {
		title = "Novice Duelist"
	}
	bio = strings.TrimSpace(bio)
	if len([]rune(bio)) > 160 {
		bio = string([]rune(bio)[:160])
	}

	var isVIP bool
	_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_vip WHERE account_id = $1::uuid AND vip_expires_at > NOW())`, accountID).Scan(&isVIP)
	if frameOpt.VIPOnly && !isVIP {
		return fmt.Errorf("this frame requires active VIP membership")
	}
	if bannerOpt.VIPOnly && !isVIP {
		return fmt.Errorf("this banner requires active VIP membership")
	}
	if titleOpt.VIPOnly && !isVIP {
		return fmt.Errorf("this title requires active VIP membership")
	}

	if favCardID != nil && *favCardID > 0 {
		var owns bool
		_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_cards WHERE account_id = $1::uuid AND card_id = $2)`, accountID, *favCardID).Scan(&owns)
		if !owns {
			favCardID = nil
		}
	} else {
		favCardID = nil
	}

	// Verify up to 3 unique owned showcase cards
	cleanShowcase := make([]int64, 0, 3)
	seen := map[int64]bool{}
	for _, cid := range showcaseIDs {
		if cid <= 0 || seen[cid] || len(cleanShowcase) >= 3 {
			continue
		}
		var owns bool
		_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_cards WHERE account_id = $1::uuid AND card_id = $2)`, accountID, cid).Scan(&owns)
		if owns {
			seen[cid] = true
			cleanShowcase = append(cleanShowcase, cid)
		}
	}
	showcaseJSON, _ := json.Marshal(cleanShowcase)
	if favCardID == nil && len(cleanShowcase) > 0 {
		c0 := cleanShowcase[0]
		favCardID = &c0
	}

	_, err := s.db.Exec(ctx, `
		UPDATE accounts
		SET avatar_id = $1, frame_id = $2, banner_id = $3, title = $4, bio = $5,
		    favorite_card_id = $6, showcase_cards = $7::jsonb, updated_at = NOW()
		WHERE id = $8::uuid`,
		avatarID, frameID, bannerID, title, bio, favCardID, showcaseJSON, accountID)
	return err
}

// ==================== PROFILE HANDLERS ====================

func (h *Handler) GetProfileCatalog(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"avatars": ProfileAvatars,
		"frames":  ProfileFrames,
		"banners": ProfileBanners,
		"titles":  ProfileTitles,
	})
}

func (h *Handler) GetMyFullProfile(c *fiber.Ctx) error {
	uid := c.Locals("account_id").(string)
	data, err := h.svc.GetFullProfile(c.Context(), uid, uid)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(data)
}

func (h *Handler) GetFullPublicProfile(c *fiber.Ctx) error {
	uid := c.Locals("account_id").(string)
	data, err := h.svc.GetFullProfile(c.Context(), uid, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(data)
}

func (h *Handler) UpdateMyProfile(c *fiber.Ctx) error {
	uid := c.Locals("account_id").(string)
	var req struct {
		AvatarID       string  `json:"avatar_id"`
		FrameID        string  `json:"frame_id"`
		BannerID       string  `json:"banner_id"`
		Title          string  `json:"title"`
		Bio            string  `json:"bio"`
		FavoriteCardID *int64  `json:"favorite_card_id"`
		ShowcaseCards  []int64 `json:"showcase_cards"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.UpdateMyProfile(c.Context(), uid, req.AvatarID, req.FrameID, req.BannerID, req.Title, req.Bio, req.FavoriteCardID, req.ShowcaseCards); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	data, err := h.svc.GetFullProfile(c.Context(), uid, uid)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(data)
}

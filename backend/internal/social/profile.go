package social

import (
	"context"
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
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type ProfileCardOption struct {
	CardID     int64  `json:"card_id"`
	Name       string `json:"name"`
	ImageSmall string `json:"image_url_small"`
}

type ProfileExtended struct {
	AvatarID          string              `json:"avatar_id"`
	FrameID           string              `json:"frame_id"`
	Title             string              `json:"title"`
	Bio               string              `json:"bio"`
	FavoriteCardID    *int64              `json:"favorite_card_id,omitempty"`
	FavoriteCardName  string              `json:"favorite_card_name,omitempty"`
	FavoriteCardImage string              `json:"favorite_card_image,omitempty"`
	TowerBestFloor    int                 `json:"tower_best_floor"`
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
	_ = s.db.QueryRow(ctx, `
		SELECT COALESCE(a.avatar_id, 'yami'), COALESCE(a.frame_id, 'gold'),
		       COALESCE(a.title, 'Novice Duelist'), COALESCE(a.bio, ''),
		       a.favorite_card_id, COALESCE(c.name, ''), COALESCE(c.image_url_small, ''),
		       a.created_at,
		       COALESCE((SELECT best_floor FROM pve_tower_runs WHERE account_id = a.id AND season = 1), 0),
		       EXISTS(SELECT 1 FROM player_vip pv WHERE pv.account_id = a.id AND pv.vip_expires_at > NOW())
		FROM accounts a
		LEFT JOIN cards c ON c.id = a.favorite_card_id
		WHERE a.id = $1::uuid`, targetID).Scan(
		&ext.AvatarID, &ext.FrameID, &ext.Title, &ext.Bio,
		&ext.FavoriteCardID, &favName, &favImg,
		&ext.MemberSince, &ext.TowerBestFloor, &ext.IsVIP,
	)
	ext.FavoriteCardName = favName
	ext.FavoriteCardImage = favImg

	// Compute real achievement badges
	ext.Badges = make([]ProfileBadge, 0, 6)
	if ext.IsVIP {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "vip", Label: "VIP", Icon: "👑", Color: "#f4d27a"})
	}
	if strings.EqualFold(pub.PeakRankTier, "King of Games") {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "kog", Label: "King of Games", Icon: "🏆", Color: "#fde047"})
	}
	if ext.TowerBestFloor >= 10 {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "tower", Label: fmt.Sprintf("Tower F%d", ext.TowerBestFloor), Icon: "🗼", Color: "#38bdf8"})
	}
	if pub.TotalWins >= 25 {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "veteran", Label: "Veteran", Icon: "⚔️", Color: "#fb923c"})
	}
	if pub.UniqueCards >= 50 {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "collector", Label: "Collector", Icon: "🎴", Color: "#c084fc"})
	}
	if pub.CompletedTrades >= 5 {
		ext.Badges = append(ext.Badges, ProfileBadge{ID: "trader", Label: "Trader", Icon: "🤝", Color: "#4ade80"})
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

func (s *Service) UpdateMyProfile(ctx context.Context, accountID, avatarID, frameID, title, bio string, favCardID *int64) error {
	if _, ok := isValidOption(ProfileAvatars, avatarID); !ok {
		avatarID = "yami"
	}
	frameOpt, ok := isValidOption(ProfileFrames, frameID)
	if !ok {
		frameID = "gold"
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

	_, err := s.db.Exec(ctx, `
		UPDATE accounts
		SET avatar_id = $1, frame_id = $2, title = $3, bio = $4, favorite_card_id = $5, updated_at = NOW()
		WHERE id = $6::uuid`,
		avatarID, frameID, title, bio, favCardID, accountID)
	return err
}

// ==================== PROFILE HANDLERS ====================

func (h *Handler) GetProfileCatalog(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"avatars": ProfileAvatars,
		"frames":  ProfileFrames,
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
		AvatarID       string `json:"avatar_id"`
		FrameID        string `json:"frame_id"`
		Title          string `json:"title"`
		Bio            string `json:"bio"`
		FavoriteCardID *int64 `json:"favorite_card_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.UpdateMyProfile(c.Context(), uid, req.AvatarID, req.FrameID, req.Title, req.Bio, req.FavoriteCardID); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	data, err := h.svc.GetFullProfile(c.Context(), uid, uid)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(data)
}

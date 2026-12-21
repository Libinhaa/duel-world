package cards

import (
	"context"
	"fmt"

	"github.com/duelworld/backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	cfg *config.Config
}

func NewService(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	return &Service{db: db, rdb: rdb, cfg: cfg}
}

func (s *Service) ListCards(ctx context.Context, archetype, attribute, cardType, editionCode string, limit, offset int) ([]Card, int, error) {
	fromWhere := ` FROM cards c JOIN card_set_membership csm ON csm.card_id = c.id JOIN editions e ON e.set_name = csm.set_name AND e.is_unlocked = TRUE`
	var args []interface{}
	i := 1
	if editionCode != "" {
		fromWhere += fmt.Sprintf(" AND UPPER(e.code) = UPPER($%d)", i)
		args = append(args, editionCode)
		i++
	}
	fromWhere += " WHERE 1=1"
	if archetype != "" {
		fromWhere += fmt.Sprintf(" AND (c.archetype ILIKE $%d OR c.name ILIKE $%d)", i, i)
		args = append(args, "%"+archetype+"%")
		i++
	}
	if attribute != "" {
		fromWhere += fmt.Sprintf(" AND c.attribute=$%d", i)
		args = append(args, attribute)
		i++
	}
	if cardType != "" {
		fromWhere += fmt.Sprintf(" AND c.card_type ILIKE $%d", i)
		args = append(args, "%"+cardType+"%")
		i++
	}

	var total int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(DISTINCT c.id)"+fromWhere, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := `SELECT DISTINCT c.id,c.name,COALESCE(c.name_pt,''),COALESCE(c.name_es,''),c.card_type,c.description,
	             COALESCE(c.description_pt,''),COALESCE(c.description_es,''),
	             c.atk,c.def,c.level,c.race,c.attribute,c.archetype,
	             c.ban_status,c.image_url,c.image_url_small,c.image_url_art,c.is_in_pool,c.season_added,c.synced_at` +
		fromWhere + fmt.Sprintf(" ORDER BY c.name LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	activeSeason := s.GetActiveSeason(ctx)
	var out []Card
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.Description,
			&c.DescPT, &c.DescES, &c.ATK, &c.DEF,
			&c.Level, &c.Race, &c.Attribute, &c.Archetype, &c.BanStatus,
			&c.ImageURL, &c.ImageSmall, &c.ImageArt, &c.IsInPool, &c.SeasonAdded, &c.SyncedAt); err != nil {
			return nil, 0, err
		}
		c.BanStatus = EffectiveBanStatus(activeSeason, c.Name, c.BanStatus)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	s.attachEconomyMetadata(ctx, out)
	return out, total, nil
}

func (s *Service) resolveCardRarities(ctx context.Context, cardIDs []int64) map[int64]RarityTier {
	out := make(map[int64]RarityTier, len(cardIDs))
	if s.db == nil || len(cardIDs) == 0 {
		return out
	}
	// Prefer highest canonical rarity across unlocked editions; fall back to any set if card is future-edition only.
	rows, err := s.db.Query(ctx, `
		SELECT csm.card_id, COALESCE(csm.set_rarity, ''), COALESCE(e.is_unlocked, FALSE)
		FROM card_set_membership csm
		LEFT JOIN editions e ON e.set_name = csm.set_name
		WHERE csm.card_id = ANY($1)`, cardIDs)
	if err != nil {
		return out
	}
	defer rows.Close()

	unlockedBest := map[int64]RarityTier{}
	anyBest := map[int64]RarityTier{}
	for rows.Next() {
		var cid int64
		var raw string
		var unlocked bool
		if rows.Scan(&cid, &raw, &unlocked) != nil {
			continue
		}
		tier := NormalizeRarityTier(raw)
		if cur, ok := anyBest[cid]; !ok || RarityRank(tier) > RarityRank(cur) {
			anyBest[cid] = tier
		}
		if unlocked {
			if cur, ok := unlockedBest[cid]; !ok || RarityRank(tier) > RarityRank(cur) {
				unlockedBest[cid] = tier
			}
		}
	}
	for _, cid := range cardIDs {
		if t, ok := unlockedBest[cid]; ok {
			out[cid] = t
		} else if t, ok := anyBest[cid]; ok {
			out[cid] = t
		} else {
			out[cid] = RarityCommon
		}
	}
	return out
}

func applyEconomyToCard(c *Card, r RarityTier) {
	if c == nil {
		return
	}
	if r == "" {
		r = RarityCommon
	}
	cc := CraftCostForRarity(r)
	c.Rarity = r
	c.DisenchantDust = DisenchantDustForRarity(r)
	c.CraftCost = &cc
}

func (s *Service) attachEconomyMetadata(ctx context.Context, list []Card) {
	if len(list) == 0 {
		return
	}
	ids := make([]int64, len(list))
	for i := range list {
		ids[i] = list[i].ID
	}
	rarities := s.resolveCardRarities(ctx, ids)
	for i := range list {
		r := rarities[list[i].ID]
		applyEconomyToCard(&list[i], r)
	}
}

func (s *Service) GetCard(ctx context.Context, id int64) (*Card, error) {
	var c Card
	err := s.db.QueryRow(ctx, `
		SELECT id,name,COALESCE(name_pt,''),COALESCE(name_es,''),card_type,description,
		       COALESCE(description_pt,''),COALESCE(description_es,''),
		       atk,def,level,race,attribute,archetype,
		       ban_status,image_url,image_url_small,image_url_art,is_in_pool,season_added,synced_at
		FROM cards WHERE id=$1`, id,
	).Scan(&c.ID,&c.Name,&c.NamePT,&c.NameES,&c.CardType,&c.Description,&c.DescPT,&c.DescES,&c.ATK,&c.DEF,
		&c.Level,&c.Race,&c.Attribute,&c.Archetype,&c.BanStatus,
		&c.ImageURL,&c.ImageSmall,&c.ImageArt,&c.IsInPool,&c.SeasonAdded,&c.SyncedAt)
	if err != nil {
		return nil, err
	}
	s.EnsureCardLocalized(ctx, &c)
	rarities := s.resolveCardRarities(ctx, []int64{c.ID})
	applyEconomyToCard(&c, rarities[c.ID])
	return &c, nil
}

func (s *Service) GetPlayerCards(ctx context.Context, accountID string) ([]PlayerCard, error) {
	rows, err := s.db.Query(ctx, `
		SELECT pc.id,pc.account_id,pc.card_id,pc.quantity,pc.foil_level,pc.obtained_at,
		       c.name,COALESCE(c.name_pt,''),COALESCE(c.name_es,''),c.card_type,
		       COALESCE(c.description,''),COALESCE(c.description_pt,''),COALESCE(c.description_es,''),
		       c.atk,c.def,c.level,COALESCE(c.race,''),c.image_url,c.image_url_small,c.attribute,c.archetype
		FROM player_cards pc JOIN cards c ON c.id=pc.card_id
		WHERE pc.account_id=$1 ORDER BY c.name`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerCard
	var ids []int64
	for rows.Next() {
		var pc PlayerCard
		pc.Card = &Card{}
		if rows.Scan(&pc.ID,&pc.AccountID,&pc.CardID,&pc.Quantity,&pc.FoilLevel,&pc.ObtainedAt,
			&pc.Card.Name,&pc.Card.NamePT,&pc.Card.NameES,&pc.Card.CardType,
			&pc.Card.Description,&pc.Card.DescPT,&pc.Card.DescES,
			&pc.Card.ATK,&pc.Card.DEF,&pc.Card.Level,&pc.Card.Race,
			&pc.Card.ImageURL,&pc.Card.ImageSmall,&pc.Card.Attribute,&pc.Card.Archetype) == nil {
			pc.Card.ID = pc.CardID
			if pc.FoilLevel >= 0 && pc.FoilLevel < len(foilTierNames) {
				pc.FoilTierName = foilTierNames[pc.FoilLevel]
			}
			pc.NextEvolve = FoilEvolutionSpecFor(pc.FoilLevel)
			out = append(out, pc)
			ids = append(ids, pc.CardID)
		}
	}
	rarities := s.resolveCardRarities(ctx, ids)
	for i := range out {
		applyEconomyToCard(out[i].Card, rarities[out[i].CardID])
	}
	return out, nil
}

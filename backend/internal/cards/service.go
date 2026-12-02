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

func (s *Service) ListCards(ctx context.Context, archetype, attribute, cardType string, limit, offset int) ([]Card, int, error) {
	q := `SELECT id,name,card_type,description,atk,def,level,race,attribute,archetype,
	             ban_status,image_url,image_url_small,image_url_art,is_in_pool,season_added,synced_at
	      FROM cards WHERE 1=1`
	var args []interface{}
	i := 1
	if archetype != "" {
		q += fmt.Sprintf(" AND archetype ILIKE $%d", i); args = append(args, "%"+archetype+"%"); i++
	}
	if attribute != "" {
		q += fmt.Sprintf(" AND attribute=$%d", i); args = append(args, attribute); i++
	}
	if cardType != "" {
		q += fmt.Sprintf(" AND card_type ILIKE $%d", i); args = append(args, "%"+cardType+"%"); i++
	}
	q += fmt.Sprintf(" ORDER BY name LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Card
	for rows.Next() {
		var c Card
		rows.Scan(&c.ID,&c.Name,&c.CardType,&c.Description,&c.ATK,&c.DEF,
			&c.Level,&c.Race,&c.Attribute,&c.Archetype,&c.BanStatus,
			&c.ImageURL,&c.ImageSmall,&c.ImageArt,&c.IsInPool,&c.SeasonAdded,&c.SyncedAt)
		out = append(out, c)
	}
	return out, len(out), nil
}

func (s *Service) GetCard(ctx context.Context, id int64) (*Card, error) {
	var c Card
	err := s.db.QueryRow(ctx, `
		SELECT id,name,card_type,description,atk,def,level,race,attribute,archetype,
		       ban_status,image_url,image_url_small,image_url_art,is_in_pool,season_added,synced_at
		FROM cards WHERE id=$1`, id,
	).Scan(&c.ID,&c.Name,&c.CardType,&c.Description,&c.ATK,&c.DEF,
		&c.Level,&c.Race,&c.Attribute,&c.Archetype,&c.BanStatus,
		&c.ImageURL,&c.ImageSmall,&c.ImageArt,&c.IsInPool,&c.SeasonAdded,&c.SyncedAt)
	return &c, err
}

func (s *Service) GetPlayerCards(ctx context.Context, accountID string) ([]PlayerCard, error) {
	rows, err := s.db.Query(ctx, `
		SELECT pc.id,pc.account_id,pc.card_id,pc.quantity,pc.obtained_at,
		       c.name,c.card_type,c.image_url,c.image_url_small,c.attribute,c.archetype
		FROM player_cards pc JOIN cards c ON c.id=pc.card_id
		WHERE pc.account_id=$1 ORDER BY c.name`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerCard
	for rows.Next() {
		var pc PlayerCard
		pc.Card = &Card{}
		rows.Scan(&pc.ID,&pc.AccountID,&pc.CardID,&pc.Quantity,&pc.ObtainedAt,
			&pc.Card.Name,&pc.Card.CardType,&pc.Card.ImageURL,&pc.Card.ImageSmall,
			&pc.Card.Attribute,&pc.Card.Archetype)
		out = append(out, pc)
	}
	return out, nil
}

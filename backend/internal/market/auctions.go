package market

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type PlaceBidRequest struct {
	BidDP int64 `json:"bid_dp"`
}

// PlaceBid places a higher bid on an active auction listing, refunding the previous highest bidder.
func (s *Service) PlaceBid(ctx context.Context, bidderID, listingID string, bidDP int64) error {
	var lvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, bidderID).Scan(&lvl); err != nil || lvl < minBuyerLevel {
		return fmt.Errorf("duelist level %d required to bid on market", minBuyerLevel)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sellerID, mode string
	var currentPrice int64
	err = tx.QueryRow(ctx, `
		SELECT seller_id, mode::text, price_dp
		FROM market_listings
		WHERE id = $1 AND status = 'active' AND is_rmt = FALSE AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &mode, &currentPrice)
	if err != nil {
		return fmt.Errorf("active auction not found")
	}
	if mode != "auction" {
		return fmt.Errorf("listing is not an auction")
	}
	if s.sameAccountOwner(ctx, tx, sellerID, bidderID) {
		return fmt.Errorf("cannot bid on your own or linked alt auction")
	}

	// Find current highest bid
	var prevBidder string
	var prevBid int64
	_ = tx.QueryRow(ctx, `
		SELECT bidder_id::text, bid_dp FROM market_auction_bids
		WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, listingID,
	).Scan(&prevBidder, &prevBid)

	minBid := currentPrice + 10
	if prevBid >= currentPrice {
		minBid = prevBid + 10
	}
	if bidDP < minBid {
		return fmt.Errorf("bid must be at least %d DP", minBid)
	}

	// Escrow new bidder's DP
	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`, bidDP, bidderID)
	if err != nil || tag.RowsAffected() == 0 {
		return fmt.Errorf("insufficient Duel Points for bid")
	}

	// Refund previous highest bidder
	if prevBidder != "" && prevBid > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
			WHERE account_id = $2`, prevBid, prevBidder); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO market_auction_bids (listing_id, bidder_id, bid_dp) VALUES ($1, $2, $3)`,
		listingID, bidderID, bidDP); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE market_listings SET price_dp = $1 WHERE id = $2`, bidDP, listingID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) ToggleWatchlist(ctx context.Context, accountID, listingID string) (bool, error) {
	var count int
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM market_watchlist WHERE account_id = $1`, accountID).Scan(&count)

	tag, err := s.db.Exec(ctx, `DELETE FROM market_watchlist WHERE account_id = $1 AND listing_id = $2`, accountID, listingID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		return false, nil
	}
	if count >= 20 {
		return false, fmt.Errorf("watchlist limit is 20 listings")
	}
	_, err = s.db.Exec(ctx, `INSERT INTO market_watchlist (account_id, listing_id) VALUES ($1, $2)`, accountID, listingID)
	return true, err
}

func (s *Service) ListWatchlist(ctx context.Context, accountID string) ([]Listing, error) {
	rows, err := s.db.Query(ctx, `
		SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
		       ml.quantity, ml.mode::text, ml.price_dp, ml.is_rmt, ml.status::text, ml.expires_at, ml.created_at
		FROM market_watchlist mw
		JOIN market_listings ml ON ml.id = mw.listing_id
		JOIN accounts a ON a.id = ml.seller_id
		JOIN cards c ON c.id = ml.card_id
		WHERE mw.account_id = $1 ORDER BY mw.added_at DESC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardType, &l.CardImage,
			&l.Quantity, &l.Mode, &l.PriceDP, &l.IsRMT, &l.Status, &l.ExpiresAt, &l.CreatedAt); err == nil {
			out = append(out, l)
		}
	}
	return out, nil
}

func (h *Handler) PlaceBid(c *fiber.Ctx) error {
	var req PlaceBidRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.PlaceBid(c.Context(), c.Locals("account_id").(string), c.Params("id"), req.BidDP); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "bid_placed", "bid_dp": req.BidDP})
}

func (h *Handler) ToggleWatchlist(c *fiber.Ctx) error {
	watching, err := h.svc.ToggleWatchlist(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"watching": watching})
}

func (h *Handler) GetWatchlist(c *fiber.Ctx) error {
	listings, err := h.svc.ListWatchlist(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"watchlist": listings})
}

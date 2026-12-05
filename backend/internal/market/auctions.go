package market

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type PlaceBidRequest struct {
	BidAmount int64 `json:"bid_amount"`
	BidDP     int64 `json:"bid_dp"` // backward-compatible alias
}

// PlaceBid places a higher bid in the listing's currency on an active auction, refunding the previous highest bidder.
func (s *Service) PlaceBid(ctx context.Context, bidderID, listingID string, bidAmt int64) error {
	var lvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, bidderID).Scan(&lvl); err != nil || lvl < minBuyerLevel {
		return fmt.Errorf("duelist level %d required to bid on market", minBuyerLevel)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sellerID, mode, cur string
	var currentPrice int64
	err = tx.QueryRow(ctx, `
		SELECT seller_id, mode::text, COALESCE(currency, 'dp'),
		       CASE WHEN price_amount > 0 THEN price_amount ELSE price_dp END
		FROM market_listings
		WHERE id = $1 AND status = 'active' AND is_rmt = FALSE AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &mode, &cur, &currentPrice)
	if err != nil {
		return fmt.Errorf("active auction not found")
	}
	if mode != "auction" {
		return fmt.Errorf("listing is not an auction")
	}
	if s.sameAccountOwner(ctx, tx, sellerID, bidderID) {
		return fmt.Errorf("cannot bid on your own or linked alt auction")
	}

	spec, err := NormalizeCurrency(cur)
	if err != nil {
		return err
	}

	// Find current highest bid
	var prevBidder string
	var prevBid int64
	_ = tx.QueryRow(ctx, `
		SELECT bidder_id::text, bid_dp FROM market_auction_bids
		WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, listingID,
	).Scan(&prevBidder, &prevBid)

	minBid := currentPrice + spec.AuctionInc
	if prevBid >= currentPrice {
		minBid = prevBid + spec.AuctionInc
	}
	if bidAmt < minBid {
		return fmt.Errorf("bid must be at least %d %s", minBid, spec.Label)
	}

	// Escrow new bidder's currency
	if err := debitWalletCurrency(ctx, tx, bidderID, spec, bidAmt); err != nil {
		return fmt.Errorf("insufficient %s for bid (need %d %s)", spec.Label, bidAmt, spec.Label)
	}

	// Refund previous highest bidder
	if prevBidder != "" && prevBid > 0 {
		if err := creditWalletCurrency(ctx, tx, prevBidder, spec, prevBid); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO market_auction_bids (listing_id, bidder_id, bid_dp) VALUES ($1, $2, $3)`,
		listingID, bidderID, bidAmt); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE market_listings SET price_amount = $1, price_dp = $1 WHERE id = $2`, bidAmt, listingID); err != nil {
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
		       ml.quantity, ml.mode::text, COALESCE(ml.currency, 'dp'),
		       CASE WHEN ml.price_amount > 0 THEN ml.price_amount ELSE ml.price_dp END,
		       ml.status::text, ml.expires_at, ml.created_at
		FROM market_watchlist mw
		JOIN market_listings ml ON ml.id = mw.listing_id
		JOIN accounts a ON a.id = ml.seller_id
		JOIN cards c ON c.id = ml.card_id
		WHERE mw.account_id = $1 AND ml.is_rmt = FALSE ORDER BY mw.added_at DESC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(
			&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardType, &l.CardImage,
			&l.Quantity, &l.Mode, &l.Currency, &l.PriceAmount, &l.Status, &l.ExpiresAt, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		l.PriceDP = l.PriceAmount
		out = append(out, l)
	}
	return out, nil
}

func (h *Handler) PlaceBid(c *fiber.Ctx) error {
	var req PlaceBidRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	amt := req.BidAmount
	if amt <= 0 {
		amt = req.BidDP
	}
	if err := h.svc.PlaceBid(c.Context(), c.Locals("account_id").(string), c.Params("id"), amt); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "bid_placed", "bid_amount": amt, "bid_dp": amt})
}

func (h *Handler) ToggleWatchlist(c *fiber.Ctx) error {
	added, err := h.svc.ToggleWatchlist(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"watching": added})
}

func (h *Handler) GetWatchlist(c *fiber.Ctx) error {
	list, err := h.svc.ListWatchlist(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"watchlist": list})
}

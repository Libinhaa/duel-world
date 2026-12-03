package cards

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	syncPageSize = 100
	syncDelay    = 60 * time.Millisecond // stay under 20 req/s
)

// SyncWithYGOProDeck performs a delta sync with the YGOProDeck API.
func (s *Service) SyncWithYGOProDeck(ctx context.Context) error {
	changed, version, err := s.checkDBVersion(ctx)
	if err != nil {
		return fmt.Errorf("checkDBVersion: %w", err)
	}
	if !changed {
		log.Printf("[cardsync] No changes (version %s)", version)
		return nil
	}
	log.Printf("[cardsync] Syncing version %s", version)
	start := time.Now()
	var added, updated int

	offset := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		url := fmt.Sprintf("%s/cardinfo.php?num=%d&offset=%d", s.cfg.YGOAPIBaseURL, syncPageSize, offset)
		var resp ygoAPIResponse
		if err := s.fetchJSON(ctx, url, &resp); err != nil {
			return fmt.Errorf("fetch offset=%d: %w", offset, err)
		}

		for _, c := range resp.Data {
			a, u, err := s.upsertCard(ctx, c)
			if err != nil {
				log.Printf("[cardsync] upsert card %d %q: %v", c.ID, c.Name, err)
				continue
			}
			added += a
			updated += u
		}

		if resp.Meta.PagesLeft == 0 {
			break
		}
		offset = resp.Meta.NextOffset
		time.Sleep(syncDelay)
	}

	if err := s.syncBanList(ctx); err != nil {
		log.Printf("[cardsync] ban list sync: %v", err)
	}

	s.recordSyncLog(ctx, version, added, updated)
	log.Printf("[cardsync] Done in %s — +%d added, %d updated", time.Since(start), added, updated)
	return nil
}

func (s *Service) checkDBVersion(ctx context.Context) (changed bool, version string, err error) {
	var resp []ygoDBVersion
	if err := s.fetchJSON(ctx, s.cfg.YGOAPIBaseURL+"/checkDBVer.php", &resp); err != nil {
		return false, "", err
	}
	if len(resp) == 0 {
		return false, "", fmt.Errorf("empty version response")
	}
	newVer := resp[0].DatabaseVersion
	var lastVer string
	if s.rdb != nil {
		lastVer, _ = s.rdb.Get(ctx, "ygo:db_version").Result()
	}
	if lastVer == "" {
		_ = s.db.QueryRow(ctx, `SELECT db_version FROM card_sync_log ORDER BY synced_at DESC LIMIT 1`).Scan(&lastVer)
	}
	if lastVer == newVer {
		return false, newVer, nil
	}
	if s.rdb != nil {
		_ = s.rdb.Set(ctx, "ygo:db_version", newVer, 0).Err()
	}
	return true, newVer, nil
}

func (s *Service) syncBanList(ctx context.Context) error {
	var resp struct {
		Data []struct {
			ID          int64 `json:"id"`
			BanlistInfo *struct {
				BanTCG string `json:"ban_tcg"`
			} `json:"banlist_info"`
		} `json:"data"`
	}
	if err := s.fetchJSON(ctx, s.cfg.YGOAPIBaseURL+"/cardinfo.php?banlist=tcg", &resp); err != nil {
		return err
	}
	// Reset previously restricted cards back to Unlimited before applying current TCG banlist
	_, _ = s.db.Exec(ctx, `UPDATE cards SET ban_status='Unlimited' WHERE ban_status != 'Unlimited'`)
	for _, c := range resp.Data {
		status := "Limited"
		if c.BanlistInfo != nil {
			switch c.BanlistInfo.BanTCG {
			case "Banned", "Forbidden":
				status = "Forbidden"
			case "Semi-Limited":
				status = "Semi-Limited"
			case "Limited":
				status = "Limited"
			}
		}
		_, _ = s.db.Exec(ctx, `UPDATE cards SET ban_status=$1, synced_at=NOW() WHERE id=$2`, status, c.ID)
	}
	return nil
}

func (s *Service) upsertCard(ctx context.Context, c ygoCard) (added, updated int, err error) {
	var imgURL, imgSmall, imgArt string
	if len(c.Images) > 0 {
		img := c.Images[0]
		if s.cfg.R2PublicURL != "" {
			imgURL   = fmt.Sprintf("%s/cards/%d.jpg",         s.cfg.R2PublicURL, img.ID)
			imgSmall = fmt.Sprintf("%s/cards_small/%d.jpg",   s.cfg.R2PublicURL, img.ID)
			imgArt   = fmt.Sprintf("%s/cards_cropped/%d.jpg", s.cfg.R2PublicURL, img.ID)
		} else {
			imgURL   = img.ImageURL
			imgSmall = img.ImageSmall
			imgArt   = img.ImageCropped
		}
	}

	row := s.db.QueryRow(ctx, `
		INSERT INTO cards (id,name,card_type,description,atk,def,level,race,attribute,archetype,image_url,image_url_small,image_url_art,synced_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW())
		ON CONFLICT (id) DO UPDATE SET
			name=$2,card_type=$3,description=$4,atk=$5,def=$6,level=$7,
			race=$8,attribute=$9,archetype=$10,image_url=$11,image_url_small=$12,image_url_art=$13,synced_at=NOW()
		RETURNING (xmax=0) AS inserted`,
		c.ID, c.Name, c.Type, c.Desc, c.ATK, c.DEF, c.Level,
		c.Race, c.Attribute, c.Archetype, imgURL, imgSmall, imgArt,
	)
	var inserted bool
	if err := row.Scan(&inserted); err != nil {
		return 0, 0, err
	}
	if inserted {
		return 1, 0, nil
	}
	return 0, 1, nil
}

func (s *Service) recordSyncLog(ctx context.Context, version string, added, updated int) {
	s.db.Exec(ctx,
		`INSERT INTO card_sync_log (db_version,cards_added,cards_updated) VALUES ($1,$2,$3)`,
		version, added, updated,
	)
}

func (s *Service) fetchJSON(ctx context.Context, url string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "DuelWorld/1.0 (+https://duelworld.gg)")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, body)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

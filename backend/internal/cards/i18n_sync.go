package cards

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const yamlYugiCardCDN = "https://cdn.jsdelivr.net/gh/DawnbrandBots/yaml-yugi/data/cards/%08d.json"

type yamlYugiCard struct {
	Password       int64             `json:"password"`
	Name           map[string]string `json:"name"`
	Text           map[string]string `json:"text"`
	PendulumEffect map[string]string `json:"pendulum_effect"`
}

func combinePendulumAndMonsterText(pend, body, pendHeader string) string {
	b := strings.TrimSpace(body)
	p := strings.TrimSpace(pend)
	if p == "" {
		return b
	}
	if b == "" {
		return p
	}
	return fmt.Sprintf("[ %s ]\n%s\n\n%s", pendHeader, p, b)
}

func extractLocalizedFromYamlYugi(yc yamlYugiCard) (namePT, descPT, nameES, descES string) {
	namePT = strings.TrimSpace(yc.Name["pt"])
	nameES = strings.TrimSpace(yc.Name["es"])
	descPT = combinePendulumAndMonsterText(yc.PendulumEffect["pt"], yc.Text["pt"], "Efeito de Pêndulo")
	descES = combinePendulumAndMonsterText(yc.PendulumEffect["es"], yc.Text["es"], "Efecto de Péndulo")
	return
}

// fetchYamlYugiCard fetches official Konami PT & ES card texts from the yaml-yugi CDN by 8-digit passcode.
func fetchYamlYugiCard(ctx context.Context, client *http.Client, cardID int64) (namePT, descPT, nameES, descES string, ok bool) {
	if cardID <= 0 {
		return "", "", "", "", false
	}
	u := fmt.Sprintf(yamlYugiCardCDN, cardID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", "", "", "", false
	}
	req.Header.Set("User-Agent", "DuelWorld/1.0 (+https://duelworld.gg)")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", false
	}
	var yc yamlYugiCard
	if err := json.NewDecoder(resp.Body).Decode(&yc); err != nil {
		return "", "", "", "", false
	}
	namePT, descPT, nameES, descES = extractLocalizedFromYamlYugi(yc)
	return namePT, descPT, nameES, descES, (descPT != "" || descES != "")
}

// EnsureCardLocalized lazily populates official PT & ES card descriptions on demand
// when a single card is inspected before background backfill completes.
func (s *Service) EnsureCardLocalized(ctx context.Context, c *Card) {
	if s.db == nil || c == nil || c.ID <= 0 || (c.DescPT != "" && c.DescES != "") {
		return
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	client := &http.Client{Timeout: 2500 * time.Millisecond}
	nPT, dPT, nES, dES, ok := fetchYamlYugiCard(fetchCtx, client, c.ID)
	if !ok {
		return
	}
	if c.DescPT == "" && dPT != "" {
		c.DescPT = dPT
	}
	if c.DescES == "" && dES != "" {
		c.DescES = dES
	}
	if c.NamePT == "" && nPT != "" {
		c.NamePT = nPT
	}
	if c.NameES == "" && nES != "" {
		c.NameES = nES
	}
	_, _ = s.db.Exec(ctx, `
		UPDATE cards SET
			name_pt        = CASE WHEN name_pt = '' AND $2 != '' THEN $2 ELSE name_pt END,
			description_pt = CASE WHEN description_pt = '' AND $3 != '' THEN $3 ELSE description_pt END,
			name_es        = CASE WHEN name_es = '' AND $4 != '' THEN $4 ELSE name_es END,
			description_es = CASE WHEN description_es = '' AND $5 != '' THEN $5 ELSE description_es END
		WHERE id = $1`, c.ID, nPT, dPT, nES, dES)
}

// SyncLocalizedCardTexts populates official Portuguese (PT-BR) and Spanish (ES) card texts:
// 1. Unlocked editions PT via YGOProDeck (?cardset=...&language=pt) in ~1-2s
// 2. Priority unlocked Season 1 pool ES + PT via yaml-yugi CDN (~10s)
// 3. Steady background backfill for the remaining catalog
func (s *Service) SyncLocalizedCardTexts(ctx context.Context) {
	if s.db == nil {
		return
	}

	// Phase 1: Fast YGOProDeck PT sync for all unlocked editions
	editions, err := s.ListEditions(ctx)
	if err == nil {
		for _, ed := range editions {
			if !ed.IsUnlocked {
				continue
			}
			var missingPT int
			_ = s.db.QueryRow(ctx, `
				SELECT COUNT(*) FROM cards c
				JOIN card_set_membership csm ON csm.card_id = c.id
				WHERE csm.set_name = $1 AND c.description_pt = ''`, ed.SetName).Scan(&missingPT)
			if missingPT == 0 {
				continue
			}
			endpoint := fmt.Sprintf("%s/cardinfo.php?cardset=%s&language=pt", s.cfg.YGOAPIBaseURL, url.QueryEscape(ed.SetName))
			var resp ygoAPIResponse
			if err := s.fetchJSON(ctx, endpoint, &resp); err == nil {
				updated := 0
				for _, yc := range resp.Data {
					if yc.Desc == "" {
						continue
					}
					if _, uErr := s.db.Exec(ctx, `
						UPDATE cards SET
							name_pt = CASE WHEN $2 != '' THEN $2 ELSE name_pt END,
							description_pt = $3
						WHERE id = $1 AND description_pt = ''`, yc.ID, yc.Name, yc.Desc); uErr == nil {
						updated++
					}
				}
				log.Printf("[cardsync-i18n] Synced %d PT card texts for %s", updated, ed.Code)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(90 * time.Millisecond):
			}
		}
	}

	// Phase 2: Priority ES + PT sync for all unlocked pool cards (is_in_pool = TRUE)
	s.syncYamlYugiBatch(ctx, `SELECT id FROM cards WHERE is_in_pool = TRUE AND (description_es = '' OR description_pt = '') ORDER BY id ASC LIMIT 900`, 8)

	// Phase 3: Bulk YGOProDeck PT pagination if global catalog still has missing PT texts
	var globalMissingPT int
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM cards WHERE description_pt = ''`).Scan(&globalMissingPT)
	if globalMissingPT > 500 {
		s.syncYGOProDeckFullPT(ctx)
	}

	// Phase 4: Gentle background ES backfill for remaining future-edition cards
	s.syncYamlYugiBatch(ctx, `SELECT id FROM cards WHERE description_es = '' ORDER BY is_in_pool DESC, id ASC LIMIT 1200`, 4)
}

func (s *Service) syncYamlYugiBatch(ctx context.Context, selectQuery string, workers int) {
	rows, err := s.db.Query(ctx, selectQuery)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		return
	}

	client := &http.Client{Timeout: 8 * time.Second}
	jobs := make(chan int64, len(ids))
	for _, id := range ids {
		jobs <- id
	}
	close(jobs)

	var wg sync.WaitGroup
	var mu sync.Mutex
	syncedCount := 0

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}
				nPT, dPT, nES, dES, ok := fetchYamlYugiCard(ctx, client, id)
				if ok {
					_, err := s.db.Exec(ctx, `
						UPDATE cards SET
							name_pt        = CASE WHEN name_pt = '' AND $2 != '' THEN $2 ELSE name_pt END,
							description_pt = CASE WHEN description_pt = '' AND $3 != '' THEN $3 ELSE description_pt END,
							name_es        = CASE WHEN name_es = '' AND $4 != '' THEN $4 ELSE name_es END,
							description_es = CASE WHEN description_es = '' AND $5 != '' THEN $5 ELSE description_es END
						WHERE id = $1`, id, nPT, dPT, nES, dES)
					if err == nil {
						mu.Lock()
						syncedCount++
						mu.Unlock()
					}
				}
				time.Sleep(25 * time.Millisecond)
			}
		}()
	}
	wg.Wait()
	if syncedCount > 0 {
		log.Printf("[cardsync-i18n] Synced %d/%d localized ES/PT card texts via CDN", syncedCount, len(ids))
	}
}

func (s *Service) syncYGOProDeckFullPT(ctx context.Context) {
	offset := 0
	const pageSize = 250
	totalUpdated := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		endpoint := fmt.Sprintf("%s/cardinfo.php?language=pt&num=%d&offset=%d", s.cfg.YGOAPIBaseURL, pageSize, offset)
		var resp ygoAPIResponse
		if err := s.fetchJSON(ctx, endpoint, &resp); err != nil {
			break
		}
		for _, yc := range resp.Data {
			if yc.Desc == "" {
				continue
			}
			if tag, err := s.db.Exec(ctx, `
				UPDATE cards SET
					name_pt = CASE WHEN name_pt = '' AND $2 != '' THEN $2 ELSE name_pt END,
					description_pt = CASE WHEN description_pt = '' THEN $3 ELSE description_pt END
				WHERE id = $1 AND description_pt = ''`, yc.ID, yc.Name, yc.Desc); err == nil && tag.RowsAffected() > 0 {
				totalUpdated += int(tag.RowsAffected())
			}
		}
		if resp.Meta.PagesLeft == 0 {
			break
		}
		offset = resp.Meta.NextOffset
		time.Sleep(80 * time.Millisecond)
	}
	if totalUpdated > 0 {
		log.Printf("[cardsync-i18n] Bulk PT catalog sync updated %d cards", totalUpdated)
	}
}

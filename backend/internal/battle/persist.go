package battle

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

var (
	manualAutoMu    sync.RWMutex
	manualAutoModes = map[string]bool{}
)

type persistedDuelEnvelope struct {
	State      *ManualDuelState `json:"state"`
	AccountID  string           `json:"account_id"`
	PlayerGY   []ManualCard     `json:"player_gy,omitempty"`
	OpponentGY []ManualCard     `json:"opponent_gy,omitempty"`
	PDeck      []ManualCard     `json:"p_deck,omitempty"`
	NPCPool    []ManualCard     `json:"npc_pool,omitempty"`
	AllEvs     []DuelEvent      `json:"all_evs,omitempty"`
	Updated    time.Time        `json:"updated"`
}

func (s *Service) isDuelAutoMode(duelID string) bool {
	manualAutoMu.RLock()
	on := manualAutoModes[duelID]
	manualAutoMu.RUnlock()
	return on
}

func (s *Service) setDuelAutoModeLocal(duelID string, autoMode bool) {
	manualAutoMu.Lock()
	manualAutoModes[duelID] = autoMode
	manualAutoMu.Unlock()
}

func (s *Service) saveActiveDuelWithSlot(ctx context.Context, st *ManualDuelState, autoMode bool, slot string) {
	if s == nil || s.db == nil || st == nil || st.DuelID == "" || st.AccountID == "" || st.Finished {
		return
	}
	if slot == "" {
		slot = "interactive"
	}
	env := persistedDuelEnvelope{
		State:      st,
		AccountID:  st.AccountID,
		PlayerGY:   st.PlayerGY,
		OpponentGY: st.OpponentGY,
		PDeck:      st.pDeck,
		NPCPool:    st.npcPool,
		AllEvs:     st.allEvs,
		Updated:    st.updated,
	}
	raw, err := json.Marshal(env)
	if err != nil {
		return
	}
	saveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err = s.db.Exec(saveCtx, `
		INSERT INTO active_manual_duels (duel_id, account_id, auto_mode, slot, state_json, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5::jsonb, NOW())
		ON CONFLICT (duel_id) DO UPDATE SET
			auto_mode = EXCLUDED.auto_mode,
			slot = EXCLUDED.slot,
			state_json = EXCLUDED.state_json,
			updated_at = NOW()`,
		st.DuelID, st.AccountID, autoMode, slot, raw)
	if err != nil {
		log.Printf("[duel-persist] save failed duel=%s err=%v", st.DuelID, err)
	}
}

func (s *Service) saveActiveDuel(ctx context.Context, st *ManualDuelState, autoMode bool) {
	s.saveActiveDuelWithSlot(ctx, st, autoMode, "interactive")
}

func (s *Service) deleteActiveDuel(ctx context.Context, duelID string) {
	manualAutoMu.Lock()
	delete(manualAutoModes, duelID)
	manualAutoMu.Unlock()
	if s == nil || s.db == nil || duelID == "" {
		return
	}
	delCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, _ = s.db.Exec(delCtx, `DELETE FROM active_manual_duels WHERE duel_id = $1::uuid`, duelID)
}

func (s *Service) deleteAccountActiveDuelsBySlot(ctx context.Context, accountID, slot string) {
	if s == nil || s.db == nil || accountID == "" {
		return
	}
	if slot == "" {
		slot = "interactive"
	}
	delCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, _ = s.db.Exec(delCtx, `DELETE FROM active_manual_duels WHERE account_id = $1::uuid AND slot = $2`, accountID, slot)
}

func (s *Service) deleteAccountActiveDuels(ctx context.Context, accountID string) {
	s.deleteAccountActiveDuelsBySlot(ctx, accountID, "interactive")
}

// registerInteractiveDuel stores a Tower, Raid, Puzzle, or manual duel in the
// 'interactive' slot without ever evicting or colliding with a running background 'arena_auto' duel.
func (s *Service) registerInteractiveDuel(ctx context.Context, accountID string, st *ManualDuelState) *ManualDuelState {
	st.Slot = "interactive"
	manualMu.Lock()
	for id, d := range manualDuels {
		if time.Since(d.updated) > 30*time.Minute {
			delete(manualDuels, id)
			continue
		}
		dSlot := d.Slot
		if dSlot == "" {
			dSlot = "interactive"
		}
		if d.AccountID == accountID && dSlot == "interactive" {
			delete(manualDuels, id)
		}
	}
	manualDuels[st.DuelID] = st
	snap := st.clone()
	manualMu.Unlock()

	s.deleteAccountActiveDuelsBySlot(ctx, accountID, "interactive")
	s.saveActiveDuelWithSlot(ctx, snap, false, "interactive")
	return snap
}

func restoreEnvelope(raw []byte) (*ManualDuelState, error) {
	var env persistedDuelEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.State == nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "corrupt saved duel state")
	}
	st := env.State
	st.AccountID = env.AccountID
	st.PlayerGY = env.PlayerGY
	st.OpponentGY = env.OpponentGY
	st.pDeck = env.PDeck
	st.npcPool = env.NPCPool
	st.allEvs = env.AllEvs
	if env.Updated.IsZero() {
		st.updated = time.Now()
	} else {
		st.updated = env.Updated
	}
	st.DeckRemaining = len(st.pDeck)
	st.PlayerGYCount = len(st.PlayerGY)
	st.OpponentGYCount = len(st.OpponentGY)
	return st, nil
}

// loadActiveDuelByID restores an unfinished duel from Postgres into memory if absent.
func (s *Service) loadActiveDuelByID(ctx context.Context, duelID string) (*ManualDuelState, bool, error) {
	if s == nil || s.db == nil || duelID == "" {
		return nil, false, nil
	}
	loadCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var raw []byte
	var autoMode bool
	var slot string
	err := s.db.QueryRow(loadCtx, `
		SELECT state_json, auto_mode, COALESCE(slot, 'interactive') FROM active_manual_duels WHERE duel_id = $1::uuid`, duelID).Scan(&raw, &autoMode, &slot)
	if err != nil {
		return nil, false, err
	}
	st, err := restoreEnvelope(raw)
	if err != nil {
		return nil, false, err
	}
	if st.Slot == "" {
		st.Slot = slot
	}
	manualMu.Lock()
	manualDuels[st.DuelID] = st
	snap := st.clone()
	manualMu.Unlock()
	s.setDuelAutoModeLocal(st.DuelID, autoMode)
	return snap, autoMode, nil
}

// GetLatestActiveDuel returns the player's latest unfinished duel (recovering from DB after restart).
func (s *Service) GetLatestActiveDuel(ctx context.Context, accountID string) (*ManualDuelState, bool, error) {
	if s == nil || s.db == nil || accountID == "" {
		return nil, false, nil
	}
	loadCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var raw []byte
	var autoMode bool
	err := s.db.QueryRow(loadCtx, `
		SELECT state_json, auto_mode
		FROM active_manual_duels
		WHERE account_id = $1::uuid AND slot = 'interactive'
		ORDER BY updated_at DESC
		LIMIT 1`, accountID).Scan(&raw, &autoMode)
	if err != nil {
		return nil, false, nil
	}
	st, err := restoreEnvelope(raw)
	if err != nil {
		return nil, false, nil
	}
	manualMu.Lock()
	if existing, ok := manualDuels[st.DuelID]; ok && !existing.Finished {
		snap := existing.clone()
		manualMu.Unlock()
		return snap, autoMode || s.isDuelAutoMode(st.DuelID), nil
	}
	manualDuels[st.DuelID] = st
	snap := st.clone()
	manualMu.Unlock()
	s.setDuelAutoModeLocal(st.DuelID, autoMode)
	return snap, autoMode, nil
}

// SetDuelAutoMode persists whether AUTO is active for the given duel.
func (s *Service) SetDuelAutoMode(ctx context.Context, accountID, duelID string, autoMode bool) error {
	s.setDuelAutoModeLocal(duelID, autoMode)
	if s == nil || s.db == nil {
		return nil
	}
	upCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := s.db.Exec(upCtx, `
		UPDATE active_manual_duels SET auto_mode = $1, updated_at = NOW()
		WHERE duel_id = $2::uuid AND account_id = $3::uuid`, autoMode, duelID, accountID)
	return err
}

// ResumePendingAutoDuels runs once on server startup to automatically finish any
// unfinished duels that had AUTO enabled before the server stopped/restarted.
func (s *Service) ResumePendingAutoDuels(ctx context.Context) {
	if s == nil || s.db == nil {
		return
	}
	time.Sleep(2 * time.Second)
	cleanCtx, cleanCancel := context.WithTimeout(ctx, 5*time.Second)
	_, _ = s.db.Exec(cleanCtx, `DELETE FROM active_manual_duels WHERE updated_at < NOW() - INTERVAL '7 days'`)
	cleanCancel()

	qCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	rows, err := s.db.Query(qCtx, `
		SELECT duel_id::text, account_id::text, COALESCE(slot, 'interactive')
		FROM active_manual_duels
		WHERE auto_mode = TRUE
		ORDER BY updated_at DESC
		LIMIT 100`)
	cancel()
	if err != nil {
		log.Printf("[duel-resume] query failed: %v", err)
		return
	}
	type pending struct {
		duelID    string
		accountID string
		slot      string
	}
	var list []pending
	for rows.Next() {
		var p pending
		if rows.Scan(&p.duelID, &p.accountID, &p.slot) == nil {
			list = append(list, p)
		}
	}
	rows.Close()
	if len(list) == 0 {
		return
	}
	log.Printf("[duel-resume] Found %d auto-duel(s) to resume after server restart", len(list))
	for _, item := range list {
		if item.slot == "arena_auto" {
			s.resumeArenaAutoWorker(item.accountID, item.duelID)
			continue
		}
		// Leave 'interactive' duels persisted in Postgres so the player's browser (checkResumeActiveDuel)
		// seamlessly resumes them at the exact turn without a background server goroutine racing the UI!
	}
}

func (h *Handler) GetActiveManualDuel(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	st, autoMode, err := h.svc.GetLatestActiveDuel(c.Context(), accountID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if st == nil {
		return c.JSON(fiber.Map{"duel": nil, "auto_mode": false})
	}
	return c.JSON(fiber.Map{"duel": st, "auto_mode": autoMode})
}

func (h *Handler) SetManualAutoMode(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	duelID := c.Params("id")
	var req struct {
		AutoMode bool `json:"auto_mode"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.SetDuelAutoMode(c.Context(), accountID, duelID, req.AutoMode); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"ok": true, "auto_mode": req.AutoMode})
}

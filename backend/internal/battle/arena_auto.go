package battle

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ArenaAutoStatus describes a player's independent background Arena AUTO farm loop.
// It runs in parallel with any interactive duel (Story, Tower, Raid, Puzzles).
type ArenaAutoStatus struct {
	Running         bool   `json:"running"`
	ZoneID          int    `json:"zone_id"`
	DuelistID       string `json:"duelist_id,omitempty"`
	Difficulty      string `json:"difficulty,omitempty"`
	Speed           int    `json:"speed,omitempty"`
	Wins            int    `json:"wins"`
	Losses          int    `json:"losses"`
	DPEarned        int64  `json:"dp_earned"`
	XPEarned        int64  `json:"xp_earned"`
	Drops           int    `json:"drops"`
	CurrentDuelID   string `json:"current_duel_id,omitempty"`
	CurrentOpponent string `json:"current_opponent,omitempty"`
	CurrentTurn     int    `json:"current_turn,omitempty"`
	CurrentPlayerLP int    `json:"current_player_lp,omitempty"`
	CurrentOppLP    int    `json:"current_opp_lp,omitempty"`
	LastOpponent    string `json:"last_opponent,omitempty"`
	LastWon         bool   `json:"last_won,omitempty"`
	LastDP          int64  `json:"last_dp,omitempty"`
	LastXP          int64  `json:"last_xp,omitempty"`
	LastCardDrop    string `json:"last_card_drop,omitempty"`
	NextDuelAt      int64  `json:"next_duel_at,omitempty"`
	NextDuelInMs    int64  `json:"next_duel_in_ms,omitempty"`
	StartedAt       int64  `json:"started_at,omitempty"`
}

type arenaAutoWorker struct {
	mu     sync.Mutex
	status ArenaAutoStatus
	cancel context.CancelFunc
}

var (
	arenaAutoMu      sync.Mutex
	arenaAutoWorkers = map[string]*arenaAutoWorker{}
)

func (s *Service) StartArenaAuto(ctx context.Context, accountID string, req StartDuelRequest) (ArenaAutoStatus, error) {
	if req.ZoneID <= 0 {
		req.ZoneID = 1
	}
	// Ensure Arena AUTO is always a standard farmable Arena duel (never Story/Tower/Raid/Puzzle)
	req.SubZoneID = 0

	// Verify we can actually start a duel before spawning the background worker
	firstDuel, err := s.startManualPvEWithSlot(ctx, accountID, req, "arena_auto", true)
	if err != nil {
		return ArenaAutoStatus{}, err
	}

	arenaAutoMu.Lock()
	if old, ok := arenaAutoWorkers[accountID]; ok && old.cancel != nil {
		old.cancel()
	}
	wCtx, cancel := context.WithCancel(context.Background())
	speed := normalizeArenaAutoSpeed(req.Speed)
	w := &arenaAutoWorker{
		cancel: cancel,
		status: ArenaAutoStatus{
			Running:         true,
			ZoneID:          req.ZoneID,
			DuelistID:       req.DuelistID,
			Difficulty:      req.Difficulty,
			Speed:           speed,
			CurrentDuelID:   firstDuel.DuelID,
			CurrentOpponent: firstDuel.OpponentName,
			CurrentTurn:     firstDuel.Turn,
			CurrentPlayerLP: firstDuel.PlayerLP,
			CurrentOppLP:    firstDuel.OpponentLP,
			StartedAt:       time.Now().Unix(),
		},
	}
	arenaAutoWorkers[accountID] = w
	snap := w.status
	arenaAutoMu.Unlock()

	go s.runArenaAutoLoop(wCtx, accountID, w, req, firstDuel.DuelID)
	return snap, nil
}

// resumeArenaAutoWorker re-attaches a saved 'arena_auto' duel after server restart
// so continuous background farming keeps running and GetArenaAutoStatus reports running=true.
func (s *Service) resumeArenaAutoWorker(accountID, duelID string) {
	st, _, err := s.loadActiveDuelByID(context.Background(), duelID)
	if err != nil || st == nil || st.Finished {
		return
	}
	req := StartDuelRequest{
		ZoneID:     st.ZoneID,
		DuelistID:  st.DuelistID,
		Difficulty: st.Difficulty,
	}
	if req.ZoneID <= 0 {
		req.ZoneID = 1
	}
	arenaAutoMu.Lock()
	if old, ok := arenaAutoWorkers[accountID]; ok && old.cancel != nil {
		old.cancel()
	}
	wCtx, cancel := context.WithCancel(context.Background())
	w := &arenaAutoWorker{
		cancel: cancel,
		status: ArenaAutoStatus{
			Running:         true,
			ZoneID:          req.ZoneID,
			DuelistID:       req.DuelistID,
			Difficulty:      req.Difficulty,
			Speed:           280,
			CurrentDuelID:   st.DuelID,
			CurrentOpponent: st.OpponentName,
			CurrentTurn:     st.Turn,
			CurrentPlayerLP: st.PlayerLP,
			CurrentOppLP:    st.OpponentLP,
			StartedAt:       time.Now().Unix(),
		},
	}
	arenaAutoWorkers[accountID] = w
	arenaAutoMu.Unlock()
	log.Printf("[arena-auto] resumed background worker acct=%s duel=%s zone=%d", accountID, duelID, req.ZoneID)
	go s.runArenaAutoLoop(wCtx, accountID, w, req, duelID)
}

func normalizeArenaAutoSpeed(speed int) int {
	// Only 1x (280, default) and 2x (160) are supported; 4x was retired.
	if speed > 0 && speed < 220 {
		return 160 // 2x
	}
	return 280 // 1x (default)
}

func arenaAutoStepDelay(isVIP bool, speed int) time.Duration {
	switch normalizeArenaAutoSpeed(speed) {
	case 160: // 2x (halved match speed = 2x previous interval)
		if isVIP {
			return 960 * time.Millisecond
		}
		return 1500 * time.Millisecond
	default: // 1x (halved match speed = 2x previous interval)
		if isVIP {
			return 1600 * time.Millisecond
		}
		return 2400 * time.Millisecond
	}
}

func (s *Service) arenaAutoIsVIP(ctx context.Context, accountID string) bool {
	if s == nil || s.db == nil {
		return false
	}
	var isVIP bool
	_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_vip WHERE account_id = $1::uuid AND vip_expires_at > NOW())`, accountID).Scan(&isVIP)
	return isVIP
}

func (s *Service) SetArenaAutoSpeed(accountID string, speed int) ArenaAutoStatus {
	norm := normalizeArenaAutoSpeed(speed)
	arenaAutoMu.Lock()
	w, ok := arenaAutoWorkers[accountID]
	arenaAutoMu.Unlock()
	if !ok {
		return ArenaAutoStatus{Running: false, Speed: norm}
	}
	w.mu.Lock()
	w.status.Speed = norm
	snap := w.status
	w.mu.Unlock()
	return snap
}

func (s *Service) runArenaAutoLoop(ctx context.Context, accountID string, w *arenaAutoWorker, req StartDuelRequest, initialDuelID string) {
	duelID := initialDuelID
	const maxStepsPerDuel = 250
	isVIP := s.arenaAutoIsVIP(ctx, accountID)
	for {
		if ctx.Err() != nil {
			return
		}
		if duelID == "" {
			isVIP = s.arenaAutoIsVIP(ctx, accountID)
			st, err := s.startManualPvEWithSlot(ctx, accountID, req, "arena_auto", true)
			if err != nil {
				log.Printf("[arena-auto] start failed acct=%s err=%v", accountID, err)
				w.mu.Lock()
				w.status.Running = false
				w.mu.Unlock()
				arenaAutoMu.Lock()
				if arenaAutoWorkers[accountID] == w {
					delete(arenaAutoWorkers, accountID)
				}
				arenaAutoMu.Unlock()
				return
			}
			duelID = st.DuelID
			w.mu.Lock()
			w.status.CurrentDuelID = st.DuelID
			w.status.CurrentOpponent = st.OpponentName
			w.status.CurrentTurn = st.Turn
			w.status.CurrentPlayerLP = st.PlayerLP
			w.status.CurrentOppLP = st.OpponentLP
			w.status.NextDuelAt = 0
			w.mu.Unlock()
		}

		for step := 0; step < maxStepsPerDuel; step++ {
			if ctx.Err() != nil {
				return
			}
			st, _, err := s.RunAutoDuelStep(ctx, accountID, duelID)
			if err != nil {
				log.Printf("[arena-auto] step failed acct=%s duel=%s err=%v", accountID, duelID, err)
				duelID = ""
				break
			}
			w.mu.Lock()
			w.status.CurrentDuelID = st.DuelID
			w.status.CurrentOpponent = st.OpponentName
			w.status.CurrentTurn = st.Turn
			w.status.CurrentPlayerLP = st.PlayerLP
			w.status.CurrentOppLP = st.OpponentLP
			if st.Finished {
				w.status.LastOpponent = st.OpponentName
				w.status.LastWon = st.PlayerWon
				w.status.LastDP = st.DPAwarded
				w.status.LastXP = st.XPAwarded
				if st.CardDropped != nil {
					w.status.LastCardDrop = st.CardDropped.Name
					w.status.Drops++
				} else {
					w.status.LastCardDrop = ""
				}
				if st.PlayerWon {
					w.status.Wins++
				} else {
					w.status.Losses++
				}
				w.status.DPEarned += st.DPAwarded
				w.status.XPEarned += st.XPAwarded
				w.status.CurrentDuelID = ""
				w.status.NextDuelAt = time.Now().Add(4000 * time.Millisecond).UnixMilli()
				w.mu.Unlock()
				duelID = ""
				break
			}
			w.mu.Unlock()

			w.mu.Lock()
			curSpeed := w.status.Speed
			w.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-time.After(arenaAutoStepDelay(isVIP, curSpeed)):
			}
		}

		// Breather between Arena AUTO matches so result window & countdown are visible
		select {
		case <-ctx.Done():
			return
		case <-time.After(4000 * time.Millisecond):
		}
	}
}

func (s *Service) StopArenaAuto(ctx context.Context, accountID string) ArenaAutoStatus {
	arenaAutoMu.Lock()
	w, ok := arenaAutoWorkers[accountID]
	if ok {
		if w.cancel != nil {
			w.cancel()
		}
		w.mu.Lock()
		w.status.Running = false
		w.status.CurrentDuelID = ""
		snap := w.status
		w.mu.Unlock()
		delete(arenaAutoWorkers, accountID)
		arenaAutoMu.Unlock()
		s.deleteAccountActiveDuelsBySlot(ctx, accountID, "arena_auto")
		return snap
	}
	arenaAutoMu.Unlock()
	s.deleteAccountActiveDuelsBySlot(ctx, accountID, "arena_auto")
	return ArenaAutoStatus{Running: false}
}

func (s *Service) GetArenaAutoStatus(accountID string) ArenaAutoStatus {
	arenaAutoMu.Lock()
	w, ok := arenaAutoWorkers[accountID]
	arenaAutoMu.Unlock()
	if !ok {
		return ArenaAutoStatus{Running: false}
	}
	w.mu.Lock()
	snap := w.status
	w.mu.Unlock()
	if snap.NextDuelAt > 0 {
		rem := snap.NextDuelAt - time.Now().UnixMilli()
		if rem < 0 {
			rem = 0
		} else if rem > 5000 {
			rem = 5000
		}
		snap.NextDuelInMs = rem
	}
	return snap
}

func (s *Service) GetArenaAutoDuelSnapshot(accountID, duelID string) *ManualDuelState {
	if duelID == "" {
		return nil
	}
	manualMu.Lock()
	st, ok := manualDuels[duelID]
	var snap *ManualDuelState
	if ok && st.AccountID == accountID {
		snap = st.clone()
	}
	manualMu.Unlock()
	return snap
}

func (h *Handler) GetArenaAutoStatus(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	st := h.svc.GetArenaAutoStatus(accountID)
	resp := fiber.Map{"arena_auto": st}
	if c.Query("include_duel") == "1" && st.Running && st.CurrentDuelID != "" {
		if duel := h.svc.GetArenaAutoDuelSnapshot(accountID, st.CurrentDuelID); duel != nil {
			resp["current_duel"] = duel
		}
	}
	return c.JSON(resp)
}

func (h *Handler) StartArenaAuto(c *fiber.Ctx) error {
	var req StartDuelRequest
	_ = c.BodyParser(&req)
	accountID := c.Locals("account_id").(string)
	st, err := h.svc.StartArenaAuto(c.Context(), accountID, req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"arena_auto": st})
}

func (h *Handler) StopArenaAuto(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	st := h.svc.StopArenaAuto(c.Context(), accountID)
	return c.JSON(fiber.Map{"arena_auto": st})
}

func (h *Handler) SetArenaAutoSpeed(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	var body struct {
		Speed int `json:"speed"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	st := h.svc.SetArenaAutoSpeed(accountID, body.Speed)
	return c.JSON(fiber.Map{"arena_auto": st})
}

package social

import "github.com/gofiber/fiber/v2"

type Handler struct {
	svc *Service
	hub *ChatHub
}

func NewHandler(svc *Service, hub *ChatHub) *Handler {
	return &Handler{svc: svc, hub: hub}
}

func (h *Handler) Search(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	duelists, err := h.svc.SearchDuelists(c.Context(), callerID, c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duelists": duelists})
}

func (h *Handler) GetProfile(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	profile, err := h.svc.GetPublicProfile(c.Context(), callerID, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{"profile": profile})
}

func (h *Handler) ListFriends(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	ov, err := h.svc.ListFriends(c.Context(), callerID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(ov)
}

func (h *Handler) SendRequest(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	var req FriendRequestPayload
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	fe, err := h.svc.SendFriendRequest(c.Context(), callerID, req.TargetID, req.Query)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"request": fe})
}

func (h *Handler) AcceptRequest(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	if err := h.svc.AcceptFriendRequest(c.Context(), callerID, c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "accepted"})
}

func (h *Handler) RemoveFriendship(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	if err := h.svc.RemoveFriendship(c.Context(), callerID, c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "removed"})
}

func (h *Handler) ListChallenges(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	list, err := h.svc.ListChallenges(c.Context(), callerID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"challenges": list})
}

func (h *Handler) CreateChallenge(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	var req ChallengeCreatePayload
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	ch, err := h.svc.CreateChallenge(c.Context(), callerID, req.OpponentID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"challenge": ch})
}

func (h *Handler) RespondChallenge(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	var req ChallengeRespondPayload
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.RespondChallenge(c.Context(), callerID, c.Params("id"), req.Accept); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

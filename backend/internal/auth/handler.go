package auth

import "github.com/gofiber/fiber/v2"

type Handler struct{ svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	req.DeviceFingerprint = c.Get("X-Device-Fingerprint")
	res, err := h.svc.Register(c.Context(), req)
	if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
	return c.Status(fiber.StatusCreated).JSON(res)
}
func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	res, err := h.svc.Login(c.Context(), req)
	if err != nil { return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials") }
	return c.JSON(res)
}
func (h *Handler) GuestLogin(c *fiber.Ctx) error {
	res, err := h.svc.GuestLogin(c.Context(), c.Get("X-Device-Fingerprint"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}
func (h *Handler) Logout(c *fiber.Ctx) error {
	acctID, _ := c.Locals("account_id").(string)
	_ = h.svc.Logout(c.Context(), acctID)
	return c.JSON(fiber.Map{"ok": true})
}
func (h *Handler) UpgradeGuest(c *fiber.Ctx) error {
	acctID, _ := c.Locals("account_id").(string)
	var req UpgradeGuestRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	res, err := h.svc.UpgradeGuest(c.Context(), acctID, req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(res)
}
func (h *Handler) Refresh(c *fiber.Ctx) error { return c.JSON(fiber.Map{"message":"refresh — todo"}) }
func (h *Handler) OAuthRedirect(c *fiber.Ctx) error { return c.JSON(fiber.Map{"message":"oauth redirect — todo"}) }
func (h *Handler) OAuthCallback(c *fiber.Ctx) error { return c.JSON(fiber.Map{"message":"oauth callback — todo"}) }

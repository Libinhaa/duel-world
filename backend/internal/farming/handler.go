package farming

import "github.com/gofiber/fiber/v2"

type Handler struct { svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListZones(c *fiber.Ctx) error {
	zones, err := h.svc.ListZones(c.Context())
	if err != nil { return fiber.NewError(fiber.StatusInternalServerError, err.Error()) }
	return c.JSON(fiber.Map{"zones": zones})
}
func (h *Handler) StartFarm(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	var req struct { ZoneID int `json:"zone_id"`; SubZoneID int `json:"subzone_id"` }
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	sess, err := h.svc.StartFarm(c.Context(), accountID, req.ZoneID, req.SubZoneID)
	if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
	return c.JSON(fiber.Map{"session": sess})
}
func (h *Handler) CollectFarm(c *fiber.Ctx) error {
	reward, err := h.svc.CollectFarm(c.Context(), c.Locals("account_id").(string))
	if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
	return c.JSON(fiber.Map{"reward": reward})
}
func (h *Handler) GetFarmStatus(c *fiber.Ctx) error {
	var sess FarmSession
	err := h.svc.db.QueryRow(c.Context(),
		`SELECT id,account_id,zone_id,last_collected,offline_cap_hours,speed_multiplier,is_active
		 FROM player_farm_sessions WHERE account_id=$1 AND is_active=TRUE`,
		c.Locals("account_id").(string),
	).Scan(&sess.ID,&sess.AccountID,&sess.ZoneID,&sess.LastCollected,
		&sess.OfflineCapHours,&sess.SpeedMultiplier,&sess.IsActive)
	if err != nil { return c.JSON(fiber.Map{"active":false}) }
	return c.JSON(fiber.Map{"active":true,"session":sess})
}

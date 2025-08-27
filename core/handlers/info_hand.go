package handlers

import (
	"backend/core/models"
	"backend/core/services"

	"github.com/gofiber/fiber/v2"
)

type infoHandler struct {
	infoSrv services.InfoService
}

func NewInfoHandler(infoSrv services.InfoService) infoHandler {
	return infoHandler{infoSrv: infoSrv}
}

func (h infoHandler) Create(c *fiber.Ctx) error {
	body := models.HandCreateInfoBodyModel{}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    fiber.StatusBadRequest,
			"status":  false,
			"message": "Failed to parse param",
			"data":    "",
		})
	}

	payload := models.SrvCreateInfoModel(body)
	res, err := h.infoSrv.Create(payload)

	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"code":    400,
			"status":  false,
			"message": err.Error(),
			"data":    "",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"code":    201,
		"status":  true,
		"message": "create success",
		"data":    res,
	})

}

func (h infoHandler) Gets(c *fiber.Ctx) error {
	res, err := h.infoSrv.Gets()
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"code":    400,
			"status":  false,
			"message": err.Error(),
			"data":    "",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"code":    200,
		"status":  true,
		"message": "gets success",
		"data":    res,
	})

}

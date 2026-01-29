package controllers

import "github.com/gofiber/fiber/v2"

type ResponseController struct{}

func NewResponseController() *ResponseController {
	return &ResponseController{}
}

func (rc *ResponseController) RespondJSON(c *fiber.Ctx, statusCode int, data interface{}) error {
	return c.Status(statusCode).JSON(data)
}

func (rc *ResponseController) RespondError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"error": message,
	})
}

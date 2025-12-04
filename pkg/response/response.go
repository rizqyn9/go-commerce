package response

import "github.com/gofiber/fiber/v2"

type Envelope map[string]interface{}

func JSON(c *fiber.Ctx, status int, data interface{}) error {
	return c.Status(status).JSON(Envelope{"data": data, "success": true})
}

func Error(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(Envelope{
		"error":   true,
		"message": message,
	})
}

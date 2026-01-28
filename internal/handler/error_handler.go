package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/yourusername/go-fiber-starter/pkg/response"
)

// ErrorHandler handles all errors in the application
func ErrorHandler(c *fiber.Ctx, err error) error {
	// Default status code
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	var e *fiber.Error
	if errors.As(err, &e) {
		code = e.Code
		message = e.Message
	}

	// Return JSON response
	return c.Status(code).JSON(response.Response{
		Success: false,
		Message: message,
	})
}

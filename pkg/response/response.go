package response

import (
	"github.com/gofiber/fiber/v2"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination metadata
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Success returns a successful response
func Success(c *fiber.Ctx, data interface{}, message ...string) error {
	msg := "Success"
	if len(message) > 0 {
		msg = message[0]
	}

	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

// Created returns a created response
func Created(c *fiber.Ctx, data interface{}, message ...string) error {
	msg := "Created successfully"
	if len(message) > 0 {
		msg = message[0]
	}

	return c.Status(fiber.StatusCreated).JSON(Response{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

// NoContent returns a no content response
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Error returns an error response
func Error(c *fiber.Ctx, status int, message string, errors ...interface{}) error {
	resp := Response{
		Success: false,
		Message: message,
	}

	if len(errors) > 0 {
		resp.Errors = errors[0]
	}

	return c.Status(status).JSON(resp)
}

// BadRequest returns a 400 bad request response
func BadRequest(c *fiber.Ctx, message string, errors ...interface{}) error {
	return Error(c, fiber.StatusBadRequest, message, errors...)
}

// Unauthorized returns a 401 unauthorized response
func Unauthorized(c *fiber.Ctx, message ...string) error {
	msg := "Unauthorized"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusUnauthorized, msg)
}

// Forbidden returns a 403 forbidden response
func Forbidden(c *fiber.Ctx, message ...string) error {
	msg := "Forbidden"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusForbidden, msg)
}

// NotFound returns a 404 not found response
func NotFound(c *fiber.Ctx, message ...string) error {
	msg := "Not found"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusNotFound, msg)
}

// Conflict returns a 409 conflict response
func Conflict(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusConflict, message)
}

// UnprocessableEntity returns a 422 unprocessable entity response
func UnprocessableEntity(c *fiber.Ctx, message string, errors interface{}) error {
	return Error(c, fiber.StatusUnprocessableEntity, message, errors)
}

// InternalServerError returns a 500 internal server error response
func InternalServerError(c *fiber.Ctx, message ...string) error {
	msg := "Internal server error"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusInternalServerError, msg)
}

// Paginated returns a paginated response
func Paginated(c *fiber.Ctx, data interface{}, page, perPage int, total int64) error {
	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Data:    data,
		Meta: &Meta{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

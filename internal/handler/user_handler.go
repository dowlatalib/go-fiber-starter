package handler

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"github.com/yourusername/go-fiber-starter/internal/middleware"
	"github.com/yourusername/go-fiber-starter/internal/service"
	"github.com/yourusername/go-fiber-starter/pkg/response"
	"github.com/yourusername/go-fiber-starter/pkg/validator"
)

// UserHandler handles user endpoints
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// UpdateUserRequest represents the update user request body
type UpdateUserRequest struct {
	Name     *string `json:"name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Password *string `json:"password,omitempty"`
}

// GetCurrentUser returns the authenticated user's profile
// @Summary      Get current user
// @Description  Get the profile of the authenticated user
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/users/me [get]
func (h *UserHandler) GetCurrentUser(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	return response.Success(c, user.ToResponse())
}

// UpdateCurrentUser updates the authenticated user's profile
// @Summary      Update current user
// @Description  Update the profile of the authenticated user
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body UpdateUserRequest true "Update details"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Failure      422 {object} response.Response
// @Router       /api/v1/users/me [put]
func (h *UserHandler) UpdateCurrentUser(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	v := validator.New()
	if req.Name != nil {
		v.MinLength("name", *req.Name, 2, "Name must be at least 2 characters")
	}
	if req.Email != nil {
		v.Email("email", *req.Email, "Invalid email format")
	}
	if req.Password != nil {
		v.MinLength("password", *req.Password, 8, "Password must be at least 8 characters")
	}

	if v.HasErrors() {
		return response.UnprocessableEntity(c, "Validation failed", v.Errors())
	}

	// Update user
	updatedUser, err := h.userService.Update(c.Context(), user.ID, &service.UpdateUserRequest{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyTaken) {
			return response.Conflict(c, "Email is already taken")
		}
		return response.InternalServerError(c, "Failed to update user")
	}

	return response.Success(c, updatedUser.ToResponse(), "Profile updated successfully")
}

// GetUserTokens returns all tokens for the authenticated user
// @Summary      Get user tokens
// @Description  Get all access tokens for the authenticated user
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/users/tokens [get]
func (h *UserHandler) GetUserTokens(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	currentToken := middleware.GetCurrentToken(c)

	// We would need to add a method to get tokens through user service
	// For now, returning the current token info
	type TokenInfo struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		IsCurrent bool   `json:"is_current"`
	}

	tokenInfo := TokenInfo{
		ID:        fmt.Sprintf("%d", currentToken.ID),
		Name:      currentToken.Name,
		IsCurrent: true,
	}

	return response.Success(c, []TokenInfo{tokenInfo})
}

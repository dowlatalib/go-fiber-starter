package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/yourusername/go-fiber-starter/internal/domain/repository"
	"github.com/yourusername/go-fiber-starter/internal/middleware"
	"github.com/yourusername/go-fiber-starter/internal/service"
	"github.com/yourusername/go-fiber-starter/pkg/response"
	"github.com/yourusername/go-fiber-starter/pkg/validator"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	DeviceName string   `json:"device_name"`
	Abilities  []string `json:"abilities,omitempty"`
}

// Register handles user registration
// @Summary      Register a new user
// @Description  Create a new user account
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "Registration details"
// @Success      201 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      422 {object} response.Response
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	v := validator.New()
	v.Required("name", req.Name, "Name is required")
	v.Required("email", req.Email, "Email is required")
	v.Email("email", req.Email, "Invalid email format")
	v.Required("password", req.Password, "Password is required")
	v.MinLength("password", req.Password, 8, "Password must be at least 8 characters")
	v.Match("password_confirm", req.Password, req.PasswordConfirm, "Password confirmation does not match")

	if v.HasErrors() {
		return response.UnprocessableEntity(c, "Validation failed", v.Errors())
	}

	// Register user
	user, err := h.authService.Register(c.Context(), &service.RegisterRequest{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return response.Conflict(c, "User with this email already exists")
		}
		return response.InternalServerError(c, "Failed to register user")
	}

	return response.Created(c, user.ToResponse(), "Registration successful")
}

// Login handles user login
// @Summary      Login user
// @Description  Authenticate user and return access token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "Login credentials"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	v := validator.New()
	v.Required("email", req.Email, "Email is required")
	v.Email("email", req.Email, "Invalid email format")
	v.Required("password", req.Password, "Password is required")
	v.Required("device_name", req.DeviceName, "Device name is required")

	if v.HasErrors() {
		return response.UnprocessableEntity(c, "Validation failed", v.Errors())
	}

	// Login user
	authResponse, err := h.authService.Login(c.Context(), &service.LoginRequest{
		Email:      req.Email,
		Password:   req.Password,
		DeviceName: req.DeviceName,
		Abilities:  req.Abilities,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return response.Unauthorized(c, "Invalid credentials")
		}
		return response.InternalServerError(c, "Failed to login")
	}

	return response.Success(c, authResponse, "Login successful")
}

// Logout handles user logout (revokes current token)
// @Summary      Logout user
// @Description  Revoke the current access token
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	tokenHash := middleware.GetCurrentTokenHash(c)
	if tokenHash == "" {
		return response.Unauthorized(c)
	}

	if err := h.authService.Logout(c.Context(), tokenHash); err != nil {
		return response.InternalServerError(c, "Failed to logout")
	}

	return response.Success(c, nil, "Logged out successfully")
}

// LogoutAll handles logout from all devices (revokes all tokens)
// @Summary      Logout from all devices
// @Description  Revoke all access tokens for the user
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/auth/logout-all [post]
func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	if err := h.authService.LogoutAll(c.Context(), user.ID); err != nil {
		return response.InternalServerError(c, "Failed to logout from all devices")
	}

	return response.Success(c, nil, "Logged out from all devices successfully")
}

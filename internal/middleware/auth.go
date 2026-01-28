package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/yourusername/go-fiber-starter/internal/domain/entity"
	"github.com/yourusername/go-fiber-starter/internal/domain/repository"
	"github.com/yourusername/go-fiber-starter/pkg/response"
	"github.com/yourusername/go-fiber-starter/pkg/token"
)

const (
	// AuthUserKey is the key for storing authenticated user in context
	AuthUserKey = "auth_user"
	// AuthTokenKey is the key for storing current token in context
	AuthTokenKey = "auth_token"
	// AuthTokenHashKey is the key for storing token hash in context
	AuthTokenHashKey = "auth_token_hash"
)

// AuthMiddleware handles authentication
type AuthMiddleware struct {
	tokenRepo    *repository.TokenRepository
	tokenManager *token.Manager
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(tokenRepo *repository.TokenRepository, tokenManager *token.Manager) *AuthMiddleware {
	return &AuthMiddleware{
		tokenRepo:    tokenRepo,
		tokenManager: tokenManager,
	}
}

// Authenticate validates the bearer token and sets the user context
func (m *AuthMiddleware) Authenticate(c *fiber.Ctx) error {
	// Get authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return response.Unauthorized(c, "Missing authorization header")
	}

	// Check for Bearer prefix
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return response.Unauthorized(c, "Invalid authorization header format")
	}

	plainToken := parts[1]

	// Validate token format
	if !m.tokenManager.ValidateTokenFormat(plainToken) {
		return response.Unauthorized(c, "Invalid token format")
	}

	// Hash the token to look it up
	hashedToken := m.tokenManager.HashToken(plainToken)

	// Find token with user
	authUser, err := m.tokenRepo.FindByHashWithUser(c.Context(), hashedToken)
	if err != nil {
		return response.Unauthorized(c, "Invalid or expired token")
	}

	// Store in context
	c.Locals(AuthUserKey, authUser.User)
	c.Locals(AuthTokenKey, authUser.CurrentToken)
	c.Locals(AuthTokenHashKey, hashedToken)

	return c.Next()
}

// RequireAbility checks if the token has a specific ability
func (m *AuthMiddleware) RequireAbility(abilities ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser := GetAuthenticatedUser(c)
		if authUser == nil {
			return response.Unauthorized(c)
		}

		currentToken := GetCurrentToken(c)
		if currentToken == nil {
			return response.Unauthorized(c)
		}

		// Check if token has any of the required abilities
		hasAbility := false
		for _, ability := range abilities {
			for _, tokenAbility := range currentToken.Abilities {
				if tokenAbility == "*" || tokenAbility == ability {
					hasAbility = true
					break
				}
			}
			if hasAbility {
				break
			}
		}

		if !hasAbility {
			return response.Forbidden(c, "Token does not have required ability")
		}

		return c.Next()
	}
}

// OptionalAuth tries to authenticate but doesn't require it
func (m *AuthMiddleware) OptionalAuth(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Next()
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return c.Next()
	}

	plainToken := parts[1]

	if !m.tokenManager.ValidateTokenFormat(plainToken) {
		return c.Next()
	}

	hashedToken := m.tokenManager.HashToken(plainToken)

	authUser, err := m.tokenRepo.FindByHashWithUser(c.Context(), hashedToken)
	if err != nil {
		return c.Next()
	}

	c.Locals(AuthUserKey, authUser.User)
	c.Locals(AuthTokenKey, authUser.CurrentToken)
	c.Locals(AuthTokenHashKey, hashedToken)

	return c.Next()
}

// GetAuthenticatedUser retrieves the authenticated user from context
func GetAuthenticatedUser(c *fiber.Ctx) *entity.User {
	user, ok := c.Locals(AuthUserKey).(*entity.User)
	if !ok {
		return nil
	}
	return user
}

// GetCurrentToken retrieves the current token from context
func GetCurrentToken(c *fiber.Ctx) *entity.PersonalAccessToken {
	token, ok := c.Locals(AuthTokenKey).(*entity.PersonalAccessToken)
	if !ok {
		return nil
	}
	return token
}

// GetCurrentTokenHash retrieves the current token hash from context
func GetCurrentTokenHash(c *fiber.Ctx) string {
	hash, ok := c.Locals(AuthTokenHashKey).(string)
	if !ok {
		return ""
	}
	return hash
}

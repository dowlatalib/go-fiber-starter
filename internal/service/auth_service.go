package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/yourusername/go-fiber-starter/config"
	"github.com/yourusername/go-fiber-starter/internal/database/sqlc"
	"github.com/yourusername/go-fiber-starter/internal/domain/entity"
	"github.com/yourusername/go-fiber-starter/internal/domain/repository"
	"github.com/yourusername/go-fiber-starter/pkg/hash"
	"github.com/yourusername/go-fiber-starter/pkg/token"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo     *repository.UserRepository
	tokenRepo    *repository.TokenRepository
	tokenManager *token.Manager
	config       *config.Config
}

// NewAuthService creates a new AuthService
func NewAuthService(
	userRepo *repository.UserRepository,
	tokenRepo *repository.TokenRepository,
	tokenManager *token.Manager,
	cfg *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		tokenManager: tokenManager,
		config:       cfg,
	}
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	DeviceName string   `json:"device_name"`
	Abilities  []string `json:"abilities,omitempty"`
}

// AuthResponse represents an authentication response
type AuthResponse struct {
	User        *entity.UserResponse `json:"user"`
	AccessToken string               `json:"access_token"`
	TokenType   string               `json:"token_type"`
	ExpiresAt   *time.Time           `json:"expires_at,omitempty"`
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*entity.User, error) {
	// Hash password
	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user, err := s.userRepo.Create(ctx, req.Name, req.Email, hashedPassword)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user and returns a token
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Verify password
	if !hash.CheckPassword(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	// Generate token
	tokenResult, err := s.CreateToken(ctx, user.ID, req.DeviceName, req.Abilities)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:        user.ToResponse(),
		AccessToken: tokenResult.PlainToken,
		TokenType:   "Bearer",
		ExpiresAt:   tokenResult.ExpiresAt,
	}, nil
}

// CreateToken creates a new personal access token (Laravel Sanctum style)
// The token format is: {id}|{randomString} where id is the auto-increment ID from database
func (s *AuthService) CreateToken(ctx context.Context, userID uuid.UUID, name string, abilities []string) (*entity.PersonalAccessToken, error) {
	// Generate the random part of the token first
	randomPart, err := s.tokenManager.GenerateRandomPart()
	if err != nil {
		return nil, err
	}

	// Set default abilities if none provided
	if len(abilities) == 0 {
		abilities = []string{"*"} // Full access by default
	}

	// Calculate expiration
	var expiresAt *time.Time
	if s.config.TokenExpiration > 0 {
		exp := time.Now().Add(s.config.TokenExpiration)
		expiresAt = &exp
	}

	// We need to create the token record first to get the auto-increment ID
	// Then construct the final plain token with that ID
	// This requires using a transaction to ensure atomicity

	var resultToken *entity.PersonalAccessToken

	err = s.tokenRepo.Store().WithTx(ctx, func(q *sqlc.Queries) error {
		// Create token with a temporary hash (we'll update it after getting the ID)
		// The temporary hash is just the random part hashed
		tempHash := s.tokenManager.HashToken(randomPart)

		dbToken, err := q.CreateToken(ctx, sqlc.CreateTokenParams{
			UserID:    userID,
			Name:      name,
			Token:     tempHash, // Temporary hash
			Abilities: abilities,
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return err
		}

		// Now we have the ID, construct the real plain token: {id}|{random}
		plainToken := s.tokenManager.CreatePlainToken(dbToken.ID, randomPart)

		// Hash the final plain token
		finalHash := s.tokenManager.HashToken(plainToken)

		// Update the token with the correct hash
		_, err = q.UpdateTokenHash(ctx, sqlc.UpdateTokenHashParams{
			ID:    dbToken.ID,
			Token: finalHash,
		})
		if err != nil {
			return err
		}

		// Construct the result
		resultToken = &entity.PersonalAccessToken{
			ID:         dbToken.ID,
			UserID:     dbToken.UserID,
			Name:       dbToken.Name,
			Token:      finalHash,
			PlainToken: plainToken, // The plain token to return to user
			Abilities:  dbToken.Abilities,
			LastUsedAt: dbToken.LastUsedAt,
			ExpiresAt:  dbToken.ExpiresAt,
			CreatedAt:  dbToken.CreatedAt,
			UpdatedAt:  dbToken.UpdatedAt,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resultToken, nil
}

// Logout revokes the current token
func (s *AuthService) Logout(ctx context.Context, hashedToken string) error {
	return s.tokenRepo.DeleteByHash(ctx, hashedToken)
}

// LogoutAll revokes all tokens for a user
func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return s.tokenRepo.DeleteAllForUser(ctx, userID)
}

// ValidateToken validates a token and returns the authenticated user
func (s *AuthService) ValidateToken(ctx context.Context, plainToken string) (*entity.AuthenticatedUser, error) {
	// Validate token format
	if !s.tokenManager.ValidateTokenFormat(plainToken) {
		return nil, ErrInvalidCredentials
	}

	// Hash the token to look it up
	hashedToken := s.tokenManager.HashToken(plainToken)

	// Find token with user
	authUser, err := s.tokenRepo.FindByHashWithUser(ctx, hashedToken)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	return authUser, nil
}

// RefreshToken revokes the current token and creates a new one
func (s *AuthService) RefreshToken(ctx context.Context, currentToken *entity.PersonalAccessToken) (*entity.PersonalAccessToken, error) {
	// Delete current token
	if err := s.tokenRepo.Delete(ctx, currentToken.ID); err != nil {
		return nil, err
	}

	// Create new token
	return s.CreateToken(ctx, currentToken.UserID, currentToken.Name, currentToken.Abilities)
}

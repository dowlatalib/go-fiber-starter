package entity

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain layer
type User struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Password        string     `json:"-"` // Never expose password
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// UserResponse represents user data safe for API response
type UserResponse struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// ToResponse converts User to UserResponse
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:              u.ID,
		Name:            u.Name,
		Email:           u.Email,
		EmailVerifiedAt: u.EmailVerifiedAt,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

// PersonalAccessToken represents a token entity (Laravel Sanctum-like)
type PersonalAccessToken struct {
	ID         int64      `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	Token      string     `json:"-"`                // Hashed token, never expose
	PlainToken string     `json:"token,omitempty"`  // Only available on creation
	Abilities  []string   `json:"abilities"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// TokenResponse represents token data for API response
type TokenResponse struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Abilities  []string   `json:"abilities"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ToResponse converts PersonalAccessToken to TokenResponse
func (t *PersonalAccessToken) ToResponse() *TokenResponse {
	return &TokenResponse{
		ID:         t.ID,
		Name:       t.Name,
		Abilities:  t.Abilities,
		LastUsedAt: t.LastUsedAt,
		ExpiresAt:  t.ExpiresAt,
		CreatedAt:  t.CreatedAt,
	}
}

// NewTokenResponse creates a response with the plain token (only for newly created tokens)
type NewTokenResponse struct {
	AccessToken string         `json:"access_token"`
	TokenType   string         `json:"token_type"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	Token       *TokenResponse `json:"token"`
}

// AuthenticatedUser represents user with current token context
type AuthenticatedUser struct {
	User         *User
	CurrentToken *PersonalAccessToken
}

// HasAbility checks if the token has a specific ability
func (au *AuthenticatedUser) HasAbility(ability string) bool {
	if au.CurrentToken == nil {
		return false
	}
	
	// Check for wildcard
	for _, a := range au.CurrentToken.Abilities {
		if a == "*" || a == ability {
			return true
		}
	}
	return false
}

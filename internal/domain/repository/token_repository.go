package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yourusername/go-fiber-starter/internal/database/sqlc"
	"github.com/yourusername/go-fiber-starter/internal/domain/entity"
)

var (
	ErrTokenNotFound = errors.New("token not found")
	ErrTokenExpired  = errors.New("token has expired")
)

// TokenRepository handles personal access token database operations
type TokenRepository struct {
	store *Store
}

// NewTokenRepository creates a new TokenRepository
func NewTokenRepository(store *Store) *TokenRepository {
	return &TokenRepository{
		store: store,
	}
}

// Create creates a new personal access token
// Note: PlainToken should be constructed AFTER this call using the returned ID
func (r *TokenRepository) Create(ctx context.Context, params CreateTokenParams) (*entity.PersonalAccessToken, error) {
	token, err := r.store.Queries().CreateToken(ctx, sqlc.CreateTokenParams{
		UserID:    params.UserID,
		Name:      params.Name,
		Token:     params.HashedToken,
		Abilities: params.Abilities,
		ExpiresAt: params.ExpiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create token: %w", err)
	}

	result := r.toEntity(&token)
	result.PlainToken = params.PlainToken // Include plain token for response

	return result, nil
}

// FindByHash finds a token by its hash
func (r *TokenRepository) FindByHash(ctx context.Context, hashedToken string) (*entity.PersonalAccessToken, error) {
	token, err := r.store.Queries().GetTokenByHash(ctx, hashedToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to find token: %w", err)
	}

	return r.toEntity(&token), nil
}

// FindByHashWithUser finds a token by its hash and includes user data
func (r *TokenRepository) FindByHashWithUser(ctx context.Context, hashedToken string) (*entity.AuthenticatedUser, error) {
	row, err := r.store.Queries().GetTokenWithUser(ctx, hashedToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to find token with user: %w", err)
	}

	// Update last used timestamp asynchronously
	go func() {
		_ = r.store.Queries().UpdateTokenLastUsed(context.Background(), row.ID)
	}()

	return &entity.AuthenticatedUser{
		User: &entity.User{
			ID:              row.UserID_2,
			Name:            row.UserName,
			Email:           row.UserEmail,
			Password:        row.UserPassword,
			EmailVerifiedAt: row.UserEmailVerifiedAt,
			CreatedAt:       row.UserCreatedAt,
			UpdatedAt:       row.UserUpdatedAt,
		},
		CurrentToken: &entity.PersonalAccessToken{
			ID:         row.ID,
			UserID:     row.UserID,
			Name:       row.Name,
			Token:      row.Token,
			Abilities:  row.Abilities,
			LastUsedAt: row.LastUsedAt,
			ExpiresAt:  row.ExpiresAt,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
		},
	}, nil
}

// FindByID finds a token by ID
func (r *TokenRepository) FindByID(ctx context.Context, id int64) (*entity.PersonalAccessToken, error) {
	token, err := r.store.Queries().GetTokenByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to find token: %w", err)
	}

	return r.toEntity(&token), nil
}

// FindByUserID returns all tokens for a user
func (r *TokenRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.PersonalAccessToken, error) {
	tokens, err := r.store.Queries().GetTokensByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user tokens: %w", err)
	}

	result := make([]*entity.PersonalAccessToken, len(tokens))
	for i, token := range tokens {
		t := token // Create local copy
		result[i] = r.toEntity(&t)
	}

	return result, nil
}

// UpdateLastUsed updates the last_used_at timestamp
func (r *TokenRepository) UpdateLastUsed(ctx context.Context, id int64) error {
	err := r.store.Queries().UpdateTokenLastUsed(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to update token last used: %w", err)
	}
	return nil
}

// Delete deletes a token by ID
func (r *TokenRepository) Delete(ctx context.Context, id int64) error {
	err := r.store.Queries().DeleteToken(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	return nil
}

// DeleteByHash deletes a token by its hash
func (r *TokenRepository) DeleteByHash(ctx context.Context, hashedToken string) error {
	err := r.store.Queries().DeleteTokenByHash(ctx, hashedToken)
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	return nil
}

// DeleteAllForUser deletes all tokens for a user
func (r *TokenRepository) DeleteAllForUser(ctx context.Context, userID uuid.UUID) error {
	err := r.store.Queries().DeleteAllUserTokens(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user tokens: %w", err)
	}
	return nil
}

// DeleteExpired deletes all expired tokens
func (r *TokenRepository) DeleteExpired(ctx context.Context) error {
	err := r.store.Queries().DeleteExpiredTokens(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete expired tokens: %w", err)
	}
	return nil
}

// CountByUserID returns the number of tokens for a user
func (r *TokenRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	count, err := r.store.Queries().CountUserTokens(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to count user tokens: %w", err)
	}
	return count, nil
}

// Store returns the underlying store for transaction support
func (r *TokenRepository) Store() *Store {
	return r.store
}

// toEntity converts sqlc.PersonalAccessToken to entity.PersonalAccessToken
func (r *TokenRepository) toEntity(t *sqlc.PersonalAccessToken) *entity.PersonalAccessToken {
	return &entity.PersonalAccessToken{
		ID:         t.ID,
		UserID:     t.UserID,
		Name:       t.Name,
		Token:      t.Token,
		Abilities:  t.Abilities,
		LastUsedAt: t.LastUsedAt,
		ExpiresAt:  t.ExpiresAt,
		CreatedAt:  t.CreatedAt,
		UpdatedAt:  t.UpdatedAt,
	}
}

// CreateTokenParams contains parameters for creating a new token
type CreateTokenParams struct {
	UserID      uuid.UUID
	Name        string
	PlainToken  string   // Plain token to return to user (format: {id}|{random})
	HashedToken string   // Hashed token to store
	Abilities   []string
	ExpiresAt   *time.Time
}

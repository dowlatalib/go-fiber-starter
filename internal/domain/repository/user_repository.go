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
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user with this email already exists")
)

// UserRepository handles user database operations
type UserRepository struct {
	store *Store
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(store *Store) *UserRepository {
	return &UserRepository{
		store: store,
	}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, name, email, hashedPassword string) (*entity.User, error) {
	// Check if user already exists
	exists, err := r.store.Queries().UserExistsByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	user, err := r.store.Queries().CreateUser(ctx, name, email, hashedPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return r.toEntity(&user), nil
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := r.store.Queries().GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return r.toEntity(&user), nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	user, err := r.store.Queries().GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return r.toEntity(&user), nil
}

// Update updates a user
func (r *UserRepository) Update(ctx context.Context, id uuid.UUID, params UpdateUserParams) (*entity.User, error) {
	user, err := r.store.Queries().UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:              id,
		Name:            params.Name,
		Email:           params.Email,
		Password:        params.Password,
		EmailVerifiedAt: params.EmailVerifiedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return r.toEntity(&user), nil
}

// Delete deletes a user
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.store.Queries().DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// List returns a paginated list of users
func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]*entity.User, error) {
	users, err := r.store.Queries().ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	result := make([]*entity.User, len(users))
	for i, user := range users {
		u := user // Create local copy
		result[i] = r.toEntity(&u)
	}

	return result, nil
}

// Count returns the total number of users
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	count, err := r.store.Queries().CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	exists, err := r.store.Queries().UserExistsByEmail(ctx, email)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return exists, nil
}

// Store returns the underlying store for transaction support
func (r *UserRepository) Store() *Store {
	return r.store
}

// toEntity converts sqlc.User to entity.User
func (r *UserRepository) toEntity(u *sqlc.User) *entity.User {
	return &entity.User{
		ID:              u.ID,
		Name:            u.Name,
		Email:           u.Email,
		Password:        u.Password,
		EmailVerifiedAt: u.EmailVerifiedAt,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

// UpdateUserParams contains optional fields for updating a user
type UpdateUserParams struct {
	Name            *string
	Email           *string
	Password        *string
	EmailVerifiedAt *time.Time
}

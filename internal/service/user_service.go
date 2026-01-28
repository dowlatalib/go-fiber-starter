package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourusername/go-fiber-starter/internal/domain/entity"
	"github.com/yourusername/go-fiber-starter/internal/domain/repository"
	"github.com/yourusername/go-fiber-starter/pkg/hash"
)

var (
	ErrEmailAlreadyTaken = errors.New("email is already taken")
)

// UserService handles user business logic
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// UpdateUserRequest represents a user update request
type UpdateUserRequest struct {
	Name     *string `json:"name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Password *string `json:"password,omitempty"`
}

// GetByID retrieves a user by ID
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return s.userRepo.FindByID(ctx, id)
}

// GetByEmail retrieves a user by email
func (s *UserService) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	return s.userRepo.FindByEmail(ctx, email)
}

// Update updates a user's information
func (s *UserService) Update(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*entity.User, error) {
	// Check if email is being changed and if it's already taken
	if req.Email != nil {
		exists, err := s.userRepo.ExistsByEmail(ctx, *req.Email)
		if err != nil {
			return nil, err
		}

		// Get current user to check if email belongs to them
		currentUser, err := s.userRepo.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}

		if exists && currentUser.Email != *req.Email {
			return nil, ErrEmailAlreadyTaken
		}
	}

	// Hash password if provided
	var hashedPassword *string
	if req.Password != nil && *req.Password != "" {
		hashed, err := hash.HashPassword(*req.Password)
		if err != nil {
			return nil, err
		}
		hashedPassword = &hashed
	}

	// Update user
	return s.userRepo.Update(ctx, id, repository.UpdateUserParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	})
}

// Delete deletes a user
func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(ctx, id)
}

// List returns a paginated list of users
func (s *UserService) List(ctx context.Context, page, perPage int) ([]*entity.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	offset := (page - 1) * perPage

	users, err := s.userRepo.List(ctx, int32(perPage), int32(offset))
	if err != nil {
		return nil, 0, err
	}

	total, err := s.userRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

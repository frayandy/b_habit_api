package service

import (
	"b_habit_api/internal/api"
	"b_habit_api/internal/repository"
	"b_habit_api/models"
	"context"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(ctx context.Context, req api.RegisterRequest) (api.UserResponse, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return api.UserResponse{}, err
	}

	userTime := time.Now()
	user := models.User{
		ID:           GenerateUUIDHex(),
		Email:        req.Email,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		PasswordHash: string(passwordHash),
		CreatedAt:    userTime,
		UpdatedAt:    userTime,
	}

	if err := s.userRepo.Create(ctx, &user); err != nil {
		return api.UserResponse{}, err
	}

	return api.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

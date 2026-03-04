package service

import (
	"b_habit_api/internal/api"
	"b_habit_api/internal/repository"
	"b_habit_api/models"
	"context"
	"time"
)

type HabitService struct {
	repo repository.HabitRepository
}

func NewHabitService(repo repository.HabitRepository) *HabitService {
	return &HabitService{repo: repo}
}

func (s *HabitService) ListPlaceholder() []models.Habit {
	return []models.Habit{{ID: "1", Name: "Sigarettes"}}
}

func (s *HabitService) Create(ctx context.Context, req api.CreateHabitRequest) (api.HabitResponse, error) {
	habitTime := time.Now()
	habit := models.Habit{
		ID:          GenerateUUIDHex(),
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		Active:      true,
		CreatedAt:   habitTime,
		UpdatedAt:   habitTime,
	}

	if err := s.repo.Create(ctx, &habit); err != nil {
		return api.HabitResponse{}, err
	}

	return api.HabitResponse{
		ID:          habit.ID,
		Name:        habit.Name,
		Category:    habit.Category,
		Description: habit.Description,
		Active:      habit.Active,
		CreatedAt:   habit.CreatedAt,
		UpdatedAt:   habit.UpdatedAt,
	}, nil
}

package service

import "b_habit_api/models"

type SpendService struct{}

func NewSpendService() *SpendService {
	return &SpendService{}
}

func (s *SpendService) ListPlaceholder() []models.Spend {
	return []models.Spend{{ID: "1", HabitID: "1"}}
}

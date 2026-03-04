package repository

import (
	"b_habit_api/models"
	"context"

	"gorm.io/gorm"
)

type HabitRepository interface {
	Create(ctx context.Context, habit *models.Habit) error
}

type GormHabitRepository struct {
	db *gorm.DB
}

func NewGormHabitRepository(db *gorm.DB) *GormHabitRepository {
	return &GormHabitRepository{db: db}
}

func (r *GormHabitRepository) Create(ctx context.Context, habit *models.Habit) error {
	if r.db == nil {
		return ErrDBNotInitialized
	}

	return r.db.WithContext(ctx).Create(habit).Error
}

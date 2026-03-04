package repository

import (
	"b_habit_api/models"
	"context"

	"gorm.io/gorm"
)

type UserRepository interface {
	List(ctx context.Context) ([]models.User, error)
	Create(ctx context.Context, user *models.User) error
}

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) List(ctx context.Context) ([]models.User, error) {
	if r.db == nil {
		return nil, ErrDBNotInitialized
	}

	var users []models.User
	if err := r.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *GormUserRepository) Create(ctx context.Context, user *models.User) error {
	if r.db == nil {
		return ErrDBNotInitialized
	}

	return r.db.WithContext(ctx).Create(user).Error
}

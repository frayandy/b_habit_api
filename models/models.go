package models

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	gorm.Model
	ID           string    `gorm:"primaryKey"`
	FirstName    string    `gorm:"not null"`
	LastName     string    `gorm:"not null"`
	Email        string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

type Habit struct {
	gorm.Model
	ID          string    `gorm:"primaryKey"`
	Name        string    `gorm:"uniqueIndex;not null"`
	Category    string    `gorm:"uniqueIndex;not null"`
	Description string    `gorm:"not null"`
	Active      bool      `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
}

type Spend struct {
	gorm.Model
	ID        string    `gorm:"primaryKey"`
	HabitID   string    `gorm:"uniqueIndex;not null"`
	UserID    string    `gorm:"not null"`
	Amount    float64   `gorm:"not null"`
	Currecy   string    `gorm:"nut null"`
	OccuredAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	Habit     Habit     `gorm:"foreignKey:HabitID"`
	User      User      `gorm:"foreignKey:UserID"`
}

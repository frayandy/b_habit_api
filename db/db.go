package db

import (
	"b_habit_api/internal/config"
	"b_habit_api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectToDB(cfg config.DBConfig) *gorm.DB {
	dsn := cfg.DSN()
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Can't connect to Database")
	}

	return conn
}

func MigrateDB(conn *gorm.DB) {
	if conn == nil {
		panic("database connection is nil")
	}

	conn.AutoMigrate(&models.User{})
	conn.AutoMigrate(&models.Habit{})
	conn.AutoMigrate(&models.Spend{})
}

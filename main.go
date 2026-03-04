package main

import (
	"b_habit_api/db"
	"b_habit_api/internal/config"
	"b_habit_api/internal/handler"
	"b_habit_api/internal/repository"
	"b_habit_api/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupRouter(conn *gorm.DB) *gin.Engine {
	userRepo := repository.NewGormUserRepository(conn)
	habitRepo := repository.NewGormHabitRepository(conn)

	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo)
	habitService := service.NewHabitService(habitRepo)
	spendService := service.NewSpendService()

	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	habitHandler := handler.NewHabitHandler(habitService)
	spendHandler := handler.NewSpendHandler(spendService)

	r := gin.Default()

	r.GET("/users", userHandler.GetUsers)
	r.POST("/auth/register", authHandler.Register)
	r.GET("/habits", habitHandler.GetHabits)
	r.POST("/habits", habitHandler.CreateHabit)
	r.GET("/spends", spendHandler.GetSpends)

	return r
}

func main() {
	cfg := config.Load()
	conn := db.ConnectToDB(cfg.DB)
	db.MigrateDB(conn)

	r := setupRouter(conn)
	r.Run(":8080")
}

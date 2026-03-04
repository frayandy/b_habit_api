package handler

import (
	"b_habit_api/internal/api"
	"b_habit_api/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HabitHandler struct {
	service *service.HabitService
}

func NewHabitHandler(service *service.HabitService) *HabitHandler {
	return &HabitHandler{service: service}
}

func (h *HabitHandler) GetHabits(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.ListPlaceholder())
}

func (h *HabitHandler) CreateHabit(c *gin.Context) {
	var req api.CreateHabitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	habit, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, habit)
}

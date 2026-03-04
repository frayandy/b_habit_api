package handler

import (
	"b_habit_api/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SpendHandler struct {
	service *service.SpendService
}

func NewSpendHandler(service *service.SpendService) *SpendHandler {
	return &SpendHandler{service: service}
}

func (h *SpendHandler) GetSpends(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.ListPlaceholder())
}

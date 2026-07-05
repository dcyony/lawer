package auth

import (
	"law-project/backend/internal/middleware"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Login(c, req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Refresh(req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Logout(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if err := h.service.Logout(c, userID); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func (h *Handler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, err := h.service.Me(userID)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

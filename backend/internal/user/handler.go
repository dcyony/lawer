package user

import (
	"strconv"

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

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.service.List(ListQuery{
		Page:     page,
		PageSize: pageSize,
		Keyword:  c.Query("keyword"),
		Status:   c.Query("status"),
		Role:     c.Query("role"),
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.Get(id)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Create(c, middleware.GetUserID(c), req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Update(c, middleware.GetUserID(c), id, req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	if err := h.service.ResetPassword(c, middleware.GetUserID(c), id, req); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func parseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

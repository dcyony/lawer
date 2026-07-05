package client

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
		Page: page, PageSize: pageSize, Keyword: c.Query("keyword"), ClientType: c.Query("client_type"),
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
	var req UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Create(middleware.GetUserID(c), req)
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
	var req UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Update(middleware.GetUserID(c), id, req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	if err := h.service.Delete(id); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func parseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

package audithandler

import (
	"strconv"

	"law-project/backend/internal/middleware"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/pagination"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type ListQuery struct {
	Page, PageSize             int
	UserID, ResourceID         int64
	Action, ResourceType       string
	CreatedFrom, CreatedTo     string
}

type Item struct {
	ID           int64   `json:"id"`
	UserID       *int64  `json:"user_id,omitempty"`
	Action       string  `json:"action"`
	ResourceType string  `json:"resource_type"`
	ResourceID   *int64  `json:"resource_id,omitempty"`
	IP           *string `json:"ip,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

func (s *Service) List(q ListQuery) (pagination.Result[Item], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.AuditLog{})
	if q.UserID > 0 {
		query = query.Where("user_id = ?", q.UserID)
	}
	if q.Action != "" {
		query = query.Where("action = ?", q.Action)
	}
	if q.ResourceType != "" {
		query = query.Where("resource_type = ?", q.ResourceType)
	}
	if q.ResourceID > 0 {
		query = query.Where("resource_id = ?", q.ResourceID)
	}
	if q.CreatedFrom != "" {
		query = query.Where("created_at >= ?", q.CreatedFrom)
	}
	if q.CreatedTo != "" {
		query = query.Where("created_at <= ?", q.CreatedTo)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[Item]{}, err
	}
	var logs []models.AuditLog
	if err := query.Order("created_at desc").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&logs).Error; err != nil {
		return pagination.Result[Item]{}, err
	}
	items := make([]Item, 0, len(logs))
	for _, l := range logs {
		items = append(items, Item{
			ID: l.ID, UserID: l.UserID, Action: l.Action, ResourceType: l.ResourceType,
			ResourceID: l.ResourceID, IP: l.IP, CreatedAt: l.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return pagination.Result[Item]{Items: items, Page: p.Page, PageSize: p.PageSize, Total: int(total)}, nil
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userID, _ := strconv.ParseInt(c.Query("user_id"), 10, 64)
	resourceID, _ := strconv.ParseInt(c.Query("resource_id"), 10, 64)
	result, err := h.service.List(ListQuery{
		Page: page, PageSize: pageSize, UserID: userID, ResourceID: resourceID,
		Action: c.Query("action"), ResourceType: c.Query("resource_type"),
		CreatedFrom: c.Query("created_from"), CreatedTo: c.Query("created_to"),
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

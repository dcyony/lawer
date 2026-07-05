package timeline

import (
	"strconv"
	"strings"
	"time"

	"law-project/backend/internal/access"
	"law-project/backend/internal/middleware"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type CreateRequest struct {
	Title      string  `json:"title" binding:"required"`
	Content    *string `json:"content"`
	OccurredAt string  `json:"occurred_at" binding:"required"`
}

type Item struct {
	ID         int64   `json:"id"`
	EventType  string  `json:"event_type"`
	Title      string  `json:"title"`
	Content    *string `json:"content,omitempty"`
	OccurredAt string  `json:"occurred_at"`
	CreatedAt  string  `json:"created_at"`
}

func (s *Service) List(caseID, userID int64, roles []string) ([]Item, error) {
	if err := access.EnsureCaseAccess(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	var events []models.CaseEvent
	if err := s.db.Where("case_id = ?", caseID).Order("occurred_at desc").Find(&events).Error; err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(events))
	for _, e := range events {
		items = append(items, Item{
			ID: e.ID, EventType: e.EventType, Title: e.Title, Content: e.Content,
			OccurredAt: e.OccurredAt.Format(time.RFC3339), CreatedAt: e.CreatedAt.Format(time.RFC3339),
		})
	}
	return items, nil
}

func (s *Service) Create(caseID, userID int64, roles []string, req CreateRequest) (*Item, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	occurredAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.OccurredAt))
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	event := models.CaseEvent{
		CaseID: caseID, EventType: "manual", Title: req.Title, Content: req.Content,
		OccurredAt: occurredAt, CreatedBy: userID,
	}
	if err := s.db.Create(&event).Error; err != nil {
		return nil, err
	}
	item := Item{
		ID: event.ID, EventType: event.EventType, Title: event.Title, Content: event.Content,
		OccurredAt: event.OccurredAt.Format(time.RFC3339), CreatedAt: event.CreatedAt.Format(time.RFC3339),
	}
	return &item, nil
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	caseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, apperr.CodeBadRequest, "invalid id", nil)
		return
	}
	result, err := h.service.List(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Create(c *gin.Context) {
	caseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, apperr.CodeBadRequest, "invalid id", nil)
		return
	}
	var req CreateRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, 400, apperr.CodeBadRequest, "invalid request", nil)
		return
	}
	result, err := h.service.Create(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c), req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

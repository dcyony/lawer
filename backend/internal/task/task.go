package task

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"law-project/backend/internal/access"
	"law-project/backend/internal/audit"
	"law-project/backend/internal/middleware"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/pagination"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	db    *gorm.DB
	audit *audit.Service
}

func NewService(db *gorm.DB, auditService *audit.Service) *Service {
	return &Service{db: db, audit: auditService}
}

type UpsertRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	Priority    string  `json:"priority"`
	AssigneeID  *int64  `json:"assignee_id"`
	DueAt       *string `json:"due_at"`
	Status      string  `json:"status"`
}

type Item struct {
	ID          int64   `json:"id"`
	CaseID      int64   `json:"case_id"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	AssigneeID  *int64  `json:"assignee_id,omitempty"`
	DueAt       *string `json:"due_at,omitempty"`
	CompletedAt *string `json:"completed_at,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

type ListQuery struct {
	Page, PageSize int
	Status         string
	AssigneeID     int64
	Overdue        bool
	UserID         int64
	Roles          []string
}

func (s *Service) ListByCase(caseID, userID int64, roles []string, status string) ([]Item, error) {
	if err := access.EnsureCaseAccess(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	query := s.db.Where("case_id = ?", caseID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var tasks []models.Task
	if err := query.Order("due_at asc nulls last").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return toItems(tasks), nil
}

func (s *Service) ListCenter(q ListQuery) (pagination.Result[Item], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.Task{})
	if !models.UserIsAdmin(q.Roles) {
		query = query.Where("assignee_id = ? or created_by = ?", q.UserID, q.UserID)
	}
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}
	if q.AssigneeID > 0 {
		query = query.Where("assignee_id = ?", q.AssigneeID)
	}
	if q.Overdue {
		query = query.Where("due_at < ? and status not in ?", time.Now(), []string{models.TaskStatusDone, models.TaskStatusCancelled})
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[Item]{}, err
	}
	var tasks []models.Task
	if err := query.Order("due_at asc nulls last").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&tasks).Error; err != nil {
		return pagination.Result[Item]{}, err
	}
	return pagination.Result[Item]{Items: toItems(tasks), Page: p.Page, PageSize: p.PageSize, Total: int(total)}, nil
}

func (s *Service) Create(c *gin.Context, caseID, userID int64, roles []string, req UpsertRequest) (*Item, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	dueAt, err := parseTime(req.DueAt)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}
	t := models.Task{
		CaseID: caseID, Title: req.Title, Description: req.Description, Status: models.TaskStatusTodo,
		Priority: priority, AssigneeID: req.AssigneeID, DueAt: dueAt, CreatedBy: userID, UpdatedBy: userID,
	}
	if err := s.db.Create(&t).Error; err != nil {
		return nil, err
	}
	rid := t.ID
	if err := s.audit.Log(c, &userID, "task.create", "task", &rid, nil); err != nil {
		return nil, err
	}
	item := toItem(t)
	return &item, nil
}

func (s *Service) Update(c *gin.Context, id, userID int64, roles []string, req UpsertRequest) (*Item, error) {
	t, err := s.loadTask(id)
	if err != nil {
		return nil, err
	}
	if err := access.EnsureCaseWrite(s.db, t.CaseID, userID, roles); err != nil {
		return nil, err
	}
	dueAt, err := parseTime(req.DueAt)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	t.Title = req.Title
	t.Description = req.Description
	if req.Priority != "" {
		t.Priority = req.Priority
	}
	t.AssigneeID = req.AssigneeID
	t.DueAt = dueAt
	if req.Status != "" {
		t.Status = req.Status
	}
	t.UpdatedBy = userID
	if err := s.db.Save(&t).Error; err != nil {
		return nil, err
	}
	rid := t.ID
	if err := s.audit.Log(c, &userID, "task.update", "task", &rid, nil); err != nil {
		return nil, err
	}
	item := toItem(t)
	return &item, nil
}

func (s *Service) Complete(c *gin.Context, id, userID int64, roles []string) (*Item, error) {
	t, err := s.loadTask(id)
	if err != nil {
		return nil, err
	}
	if err := access.EnsureCaseWrite(s.db, t.CaseID, userID, roles); err != nil {
		return nil, err
	}
	now := time.Now()
	t.Status = models.TaskStatusDone
	t.CompletedAt = &now
	t.UpdatedBy = userID
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&t).Error; err != nil {
			return err
		}
		event := models.CaseEvent{
			CaseID: t.CaseID, EventType: "task.completed", Title: "任务完成：" + t.Title,
			OccurredAt: now, CreatedBy: userID,
		}
		return tx.Create(&event).Error
	})
	if err != nil {
		return nil, err
	}
	rid := t.ID
	if err := s.audit.Log(c, &userID, "task.complete", "task", &rid, nil); err != nil {
		return nil, err
	}
	item := toItem(t)
	return &item, nil
}

func (s *Service) Delete(c *gin.Context, id, userID int64, roles []string) error {
	t, err := s.loadTask(id)
	if err != nil {
		return err
	}
	if err := access.EnsureCaseWrite(s.db, t.CaseID, userID, roles); err != nil {
		return err
	}
	if err := s.db.Delete(&t).Error; err != nil {
		return err
	}
	rid := id
	return s.audit.Log(c, &userID, "task.delete", "task", &rid, nil)
}

func (s *Service) loadTask(id int64) (models.Task, error) {
	var t models.Task
	if err := s.db.First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return t, apperr.ErrNotFound
		}
		return t, err
	}
	return t, nil
}

func toItems(tasks []models.Task) []Item {
	items := make([]Item, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, toItem(t))
	}
	return items
}

func toItem(t models.Task) Item {
	item := Item{
		ID: t.ID, CaseID: t.CaseID, Title: t.Title, Description: t.Description,
		Status: t.Status, Priority: t.Priority, AssigneeID: t.AssigneeID,
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
	}
	if t.DueAt != nil {
		v := t.DueAt.Format(time.RFC3339)
		item.DueAt = &v
	}
	if t.CompletedAt != nil {
		v := t.CompletedAt.Format(time.RFC3339)
		item.CompletedAt = &v
	}
	return item
}

func parseTime(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) ListByCase(c *gin.Context) {
	caseID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.ListByCase(caseID, uid(c), roles(c), c.Query("status"))
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) ListCenter(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	assigneeID, _ := strconv.ParseInt(c.Query("assignee_id"), 10, 64)
	result, err := h.service.ListCenter(ListQuery{
		Page: page, PageSize: pageSize, Status: c.Query("status"), AssigneeID: assigneeID,
		Overdue: c.Query("overdue") == "true", UserID: uid(c), Roles: roles(c),
	})
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Create(c *gin.Context) {
	caseID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req UpsertRequest
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	result, err := h.service.Create(c, caseID, uid(c), roles(c), req)
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Update(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req UpsertRequest
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	result, err := h.service.Update(c, id, uid(c), roles(c), req)
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Complete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.Complete(c, id, uid(c), roles(c))
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.service.Delete(c, id, uid(c), roles(c)); err != nil {
		handle(c, err)
		return
	}
	ok(c, gin.H{"status": "ok"})
}

func uid(c *gin.Context) int64 {
	return middleware.GetUserID(c)
}
func roles(c *gin.Context) []string {
	return middleware.GetUserRoles(c)
}

// avoid import cycle - use middleware via helpers file

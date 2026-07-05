package dashboard

import (
	"time"

	"law-project/backend/internal/middleware"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type Summary struct {
	CaseCount          int64 `json:"case_count"`
	ActiveCaseCount    int64 `json:"active_case_count"`
	OverdueTaskCount   int64 `json:"overdue_task_count"`
	TodayTaskCount     int64 `json:"today_task_count"`
	UpcomingTrialCount int64 `json:"upcoming_trial_count"`
}

func (s *Service) Summary(userID int64, roles []string) (Summary, error) {
	var summary Summary
	caseQuery := s.db.Model(&models.Case{})
	if !models.UserIsAdmin(roles) {
		caseQuery = caseQuery.Joins("join case_members cm on cm.case_id = cases.id").Where("cm.user_id = ?", userID)
	}
	if err := caseQuery.Count(&summary.CaseCount).Error; err != nil {
		return summary, err
	}
	activeQuery := s.db.Model(&models.Case{}).Where("status not in ?", []string{models.CaseStatusClosed, models.CaseStatusArchived})
	if !models.UserIsAdmin(roles) {
		activeQuery = activeQuery.Joins("join case_members cm on cm.case_id = cases.id").Where("cm.user_id = ?", userID)
	}
	if err := activeQuery.Count(&summary.ActiveCaseCount).Error; err != nil {
		return summary, err
	}

	taskQuery := s.db.Model(&models.Task{}).Where("due_at < ? and status not in ?", time.Now(), []string{models.TaskStatusDone, models.TaskStatusCancelled})
	if !models.UserIsAdmin(roles) {
		taskQuery = taskQuery.Where("assignee_id = ?", userID)
	}
	if err := taskQuery.Count(&summary.OverdueTaskCount).Error; err != nil {
		return summary, err
	}

	start := time.Now().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	todayQuery := s.db.Model(&models.Task{}).Where("due_at >= ? and due_at < ? and status not in ?", start, end, []string{models.TaskStatusDone, models.TaskStatusCancelled})
	if !models.UserIsAdmin(roles) {
		todayQuery = todayQuery.Where("assignee_id = ?", userID)
	}
	if err := todayQuery.Count(&summary.TodayTaskCount).Error; err != nil {
		return summary, err
	}

	trialQuery := s.db.Model(&models.Case{}).Where("trial_date >= ? and trial_date <= ?", time.Now(), time.Now().Add(7*24*time.Hour))
	if !models.UserIsAdmin(roles) {
		trialQuery = trialQuery.Joins("join case_members cm on cm.case_id = cases.id").Where("cm.user_id = ?", userID)
	}
	if err := trialQuery.Count(&summary.UpcomingTrialCount).Error; err != nil {
		return summary, err
	}
	return summary, nil
}

func (s *Service) MyTasks(userID int64, limit int) ([]taskItem, error) {
	if limit <= 0 {
		limit = 10
	}
	var tasks []models.Task
	if err := s.db.Where("assignee_id = ? and status not in ?", userID, []string{models.TaskStatusDone, models.TaskStatusCancelled}).
		Order("due_at asc nulls last").Limit(limit).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return toTaskItems(tasks), nil
}

func (s *Service) UpcomingTrials(userID int64, roles []string, limit int) ([]trialItem, error) {
	if limit <= 0 {
		limit = 10
	}
	query := s.db.Model(&models.Case{}).Where("trial_date >= ?", time.Now())
	if !models.UserIsAdmin(roles) {
		query = query.Joins("join case_members cm on cm.case_id = cases.id").Where("cm.user_id = ?", userID)
	}
	var cases []models.Case
	if err := query.Order("trial_date asc").Limit(limit).Find(&cases).Error; err != nil {
		return nil, err
	}
	items := make([]trialItem, 0, len(cases))
	for _, c := range cases {
		item := trialItem{ID: c.ID, CaseNo: c.CaseNo, Title: c.Title, Status: c.Status}
		if c.TrialDate != nil {
			v := c.TrialDate.Format(time.RFC3339)
			item.TrialDate = &v
		}
		items = append(items, item)
	}
	return items, nil
}

type taskItem struct {
	ID       int64   `json:"id"`
	CaseID   int64   `json:"case_id"`
	Title    string  `json:"title"`
	Status   string  `json:"status"`
	Priority string  `json:"priority"`
	DueAt    *string `json:"due_at,omitempty"`
}

type trialItem struct {
	ID        int64   `json:"id"`
	CaseNo    string  `json:"case_no"`
	Title     string  `json:"title"`
	Status    string  `json:"status"`
	TrialDate *string `json:"trial_date,omitempty"`
}

func toTaskItems(tasks []models.Task) []taskItem {
	items := make([]taskItem, 0, len(tasks))
	for _, t := range tasks {
		item := taskItem{ID: t.ID, CaseID: t.CaseID, Title: t.Title, Status: t.Status, Priority: t.Priority}
		if t.DueAt != nil {
			v := t.DueAt.Format(time.RFC3339)
			item.DueAt = &v
		}
		items = append(items, item)
	}
	return items
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Summary(c *gin.Context) {
	result, err := h.service.Summary(middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) MyTasks(c *gin.Context) {
	result, err := h.service.MyTasks(middleware.GetUserID(c), 10)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) UpcomingTrials(c *gin.Context) {
	result, err := h.service.UpcomingTrials(middleware.GetUserID(c), middleware.GetUserRoles(c), 10)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

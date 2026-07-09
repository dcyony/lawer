package casepkg

import (
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
)

func (s *Service) ListCommunications(caseID, userID int64, roles []string) ([]CommunicationItem, error) {
	if _, err := s.getCaseByIDScoped(caseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	var rows []models.CaseCommunication
	if err := s.db.Preload("Creator").Where("case_id = ?", caseID).
		Order("communicated_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]CommunicationItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toCommunicationItem(&r))
	}
	return items, nil
}

func (s *Service) CreateCommunication(c *gin.Context, caseID int64, req CreateCommunicationRequest, userID int64, roles []string) (*CommunicationItem, error) {
	if _, err := s.getCaseByIDScoped(caseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	if !models.UserHasRole(roles, models.RoleAdmin) && !models.UserHasRole(roles, models.RoleAssistant) {
		return nil, apperr.ErrForbidden
	}
	communicatedAt, err := parseDateTimeRequired(req.CommunicatedAt)
	if err != nil {
		return nil, fmt.Errorf("invalid communicated_at")
	}
	row := models.CaseCommunication{
		CaseID:         caseID,
		ContactTarget:  req.ContactTarget,
		ContactMethod:  req.ContactMethod,
		CommunicatedAt: *communicatedAt,
		Summary:        req.Summary,
		Notes:          req.Notes,
		Result:         req.Result,
		CreatedBy:      userID,
	}
	if row.Result == "" {
		row.Result = models.CommResultNone
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		content := req.Summary
		return s.logCaseEvent(tx, caseID, models.EventTypeCommunication, "新增沟通记录", &content, userID, *communicatedAt)
	})
	if err != nil {
		return nil, err
	}
	rid := caseID
	_ = s.audit.Log(c, &userID, "case.communication.create", "case", &rid, nil)
	var loaded models.CaseCommunication
	_ = s.db.Preload("Creator").First(&loaded, row.ID)
	item := toCommunicationItem(&loaded)
	return &item, nil
}

func toCommunicationItem(r *models.CaseCommunication) CommunicationItem {
	item := CommunicationItem{
		ID:             r.ID,
		CaseID:         r.CaseID,
		ContactTarget:  r.ContactTarget,
		ContactMethod:  r.ContactMethod,
		CommunicatedAt: r.CommunicatedAt.Format(time.RFC3339),
		Summary:        r.Summary,
		Notes:          r.Notes,
		Result:         r.Result,
		CreatedAt:      r.CreatedAt.Format(time.RFC3339),
	}
	if r.Creator != nil {
		item.CreatedBy = &UserBrief{ID: r.Creator.ID, Name: r.Creator.Name}
	}
	return item
}

func parseDateTimeRequired(s string) (*time.Time, error) {
	if s == "" {
		return nil, fmt.Errorf("datetime required")
	}
	ptr := &s
	return parseDateTime(ptr)
}

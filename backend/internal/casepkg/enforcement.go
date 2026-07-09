package casepkg

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
)

func (s *Service) ListEnforcements(caseID, userID int64, roles []string) ([]EnforcementItem, error) {
	if _, err := s.getCaseByIDScoped(caseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	var rows []models.EnforcementRecord
	if err := s.db.Where("case_id = ?", caseID).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]EnforcementItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toEnforcementItem(&r))
	}
	return items, nil
}

func toEnforcementItem(r *models.EnforcementRecord) EnforcementItem {
	item := EnforcementItem{
		ID:                     r.ID,
		CaseID:                 r.CaseID,
		EnforcementCourtCaseNo: r.EnforcementCourtCaseNo,
		JudgeName:              r.JudgeName,
		Measure:                r.Measure,
		Conclusion:             r.Conclusion,
		CreatedAt:              r.CreatedAt.Format(time.RFC3339),
	}
	if r.ClosedAt != nil {
		s := r.ClosedAt.Format(time.RFC3339)
		item.ClosedAt = &s
	}
	return item
}

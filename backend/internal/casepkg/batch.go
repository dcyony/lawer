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

func (s *Service) BatchClose(ctx *gin.Context, caseIDs []int64, userID int64) (*BatchResult, error) {
	result := &BatchResult{}
	now := time.Now()

	err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, id := range caseIDs {
			var caseItem models.Case
			if err := tx.First(&caseItem, id).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					result.Errors = append(result.Errors, fmt.Sprintf("案件 %d: 案件不存在", id))
					continue
				}
				return err
			}
			if !models.CanTransitionToClosed(caseItem.Status) {
				result.Errors = append(result.Errors, fmt.Sprintf("案件 %d: 案件已关闭或已归档", id))
				continue
			}
			if err := tx.Model(&caseItem).Updates(map[string]any{
				"status":     models.CaseStatusClosed,
				"closed_at":  now,
				"updated_by": userID,
			}).Error; err != nil {
				return err
			}
			result.Updated++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &userID, "case.batch_close", "case", nil, map[string]any{
		"case_ids": caseIDs,
		"updated":  result.Updated,
	})

	return result, nil
}

func (s *Service) BatchAssign(ctx *gin.Context, caseIDs []int64, assistantID int64, leadLawyerID *int64, userID int64) (*BatchResult, error) {
	ok, err := s.userHasAssistantRole(assistantID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.ErrBadRequest
	}
	if leadLawyerID != nil {
		ok, err := s.userHasLawyerRole(*leadLawyerID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperr.ErrBadRequest
		}
	}

	result := &BatchResult{}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, caseID := range caseIDs {
			var caseItem models.Case
			if err := tx.First(&caseItem, caseID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					result.Errors = append(result.Errors, fmt.Sprintf("案件 %d: 案件不存在", caseID))
					continue
				}
				return err
			}

			if err := s.assignAssistant(tx, caseID, assistantID, userID); err != nil {
				return err
			}
			if leadLawyerID != nil {
				if err := s.upsertMember(tx, caseID, *leadLawyerID, models.CaseMemberRoleLeadLawyer, userID); err != nil {
					return err
				}
				if err := tx.Model(&caseItem).Updates(map[string]any{
					"lead_lawyer_id": *leadLawyerID,
					"updated_by":     userID,
				}).Error; err != nil {
					return err
				}
			}

			if caseItem.Status == models.CaseStatusPendingAssignment {
				if err := s.transitionStatus(tx, &caseItem, models.CaseStatusAssigned, userID); err != nil {
					return err
				}
			}
			result.Updated++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &userID, "case.batch_assign", "case", nil, map[string]any{
		"case_ids":       caseIDs,
		"assistant_id":   assistantID,
		"lead_lawyer_id": leadLawyerID,
		"updated":        result.Updated,
	})

	return result, nil
}

func (s *Service) assignAssistant(tx *gorm.DB, caseID, assistantID, userID int64) error {
	var existing models.CaseMember
	err := tx.Where("case_id = ? AND role = ?", caseID, models.CaseMemberRoleAssistant).First(&existing).Error
	if err == nil {
		return tx.Model(&existing).Updates(map[string]any{
			"user_id":    assistantID,
			"created_by": userID,
		}).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		member := models.CaseMember{
			CaseID:    caseID,
			UserID:    assistantID,
			Role:      models.CaseMemberRoleAssistant,
			CreatedBy: userID,
		}
		return tx.Create(&member).Error
	}
	return err
}

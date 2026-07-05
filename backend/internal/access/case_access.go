package access

import (
	"errors"

	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"

	"gorm.io/gorm"
)

func CanAccessCase(db *gorm.DB, caseID, userID int64, roles []string) (bool, error) {
	if models.UserIsAdmin(roles) {
		return true, nil
	}
	var count int64
	err := db.Model(&models.CaseMember{}).
		Where("case_id = ? and user_id = ?", caseID, userID).
		Count(&count).Error
	return count > 0, err
}

func EnsureCaseAccess(db *gorm.DB, caseID, userID int64, roles []string) error {
	ok, err := CanAccessCase(db, caseID, userID, roles)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.ErrForbidden
	}
	return nil
}

func CanWriteCase(db *gorm.DB, caseID, userID int64, roles []string) (bool, error) {
	if models.UserIsAdmin(roles) {
		return true, nil
	}
	if models.UserHasRole(roles, models.RoleViewer) {
		return false, nil
	}

	var c models.Case
	if err := db.Select("id", "lead_lawyer_id").First(&c, caseID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, apperr.ErrNotFound
		}
		return false, err
	}
	if c.LeadLawyerID != nil && *c.LeadLawyerID == userID {
		return true, nil
	}

	var member models.CaseMember
	err := db.Where("case_id = ? and user_id = ?", caseID, userID).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return member.Role != "viewer", nil
}

func EnsureCaseWrite(db *gorm.DB, caseID, userID int64, roles []string) error {
	ok, err := CanWriteCase(db, caseID, userID, roles)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.ErrForbidden
	}
	return nil
}

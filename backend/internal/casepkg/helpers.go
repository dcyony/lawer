package casepkg

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
)

func (s *Service) nextCaseNo(tx *gorm.DB, year int) (string, error) {
	prefix := fmt.Sprintf("CASE-%d-", year)
	var maxNo string
	err := tx.Model(&models.Case{}).Where("case_no LIKE ?", prefix+"%").Order("case_no DESC").Limit(1).Pluck("case_no", &maxNo).Error
	if err != nil {
		return "", err
	}
	seq := 1
	if maxNo != "" {
		var n int
		_, _ = fmt.Sscanf(maxNo, prefix+"%06d", &n)
		if n > 0 {
			seq = n + 1
		}
	}
	return fmt.Sprintf("%s%06d", prefix, seq), nil
}

func (s *Service) nextBatchNo(tx *gorm.DB, year int) (string, error) {
	prefix := fmt.Sprintf("IMP-%d-", year)
	var maxNo string
	err := tx.Model(&models.CaseImportBatch{}).Where("batch_no LIKE ?", prefix+"%").Order("batch_no DESC").Limit(1).Pluck("batch_no", &maxNo).Error
	if err != nil {
		return "", err
	}
	seq := 1
	if maxNo != "" {
		var n int
		_, _ = fmt.Sscanf(maxNo, prefix+"%06d", &n)
		if n > 0 {
			seq = n + 1
		}
	}
	return fmt.Sprintf("%s%06d", prefix, seq), nil
}

func (s *Service) findDebtorByNo(tx *gorm.DB, debtorNo string) (*models.Debtor, error) {
	normalized := models.NormalizeDebtorNo(debtorNo)
	if normalized == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var debtor models.Debtor
	err := tx.Where("debtor_no = ?", normalized).First(&debtor).Error
	if err != nil {
		return nil, err
	}
	return &debtor, nil
}

func (s *Service) createDebtor(tx *gorm.DB, debtorNo, name, debtorType string, userID int64) (*models.Debtor, error) {
	debtorNo = models.NormalizeDebtorNo(debtorNo)
	if debtorType == "" {
		debtorType = models.DebtorTypeIndividual
	}
	debtorType = models.NormalizeDebtorType(debtorType)
	if !models.IsValidDebtorType(debtorType) {
		debtorType = models.DebtorTypeIndividual
	}
	debtor := models.Debtor{
		DebtorNo:     &debtorNo,
		Name:         strings.TrimSpace(name),
		DebtorType:   debtorType,
		CreditStatus: models.DebtorCreditNormal,
		CreatedBy:    userID,
		UpdatedBy:    userID,
	}
	if err := tx.Create(&debtor).Error; err != nil {
		return nil, err
	}
	return &debtor, nil
}

func (s *Service) getCaseByID(id int64) (*models.Case, error) {
	var c models.Case
	if err := s.db.Preload("Debtor").Preload("LeadLawyer").Preload("ImportBatch").
		Preload("Parties").Preload("Members.User").First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) userHasAssistantRole(userID int64) (bool, error) {
	var count int64
	err := s.db.Model(&models.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("users.id = ? AND roles.code = ?", userID, models.RoleAssistant).
		Count(&count).Error
	return count > 0, err
}

func (s *Service) userHasLawyerRole(userID int64) (bool, error) {
	var count int64
	err := s.db.Model(&models.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("users.id = ? AND roles.code = ?", userID, models.RoleLawyer).
		Count(&count).Error
	return count > 0, err
}

func (s *Service) getUserName(id int64) string {
	var u models.User
	if err := s.db.Select("name").First(&u, id).Error; err != nil {
		return ""
	}
	return u.Name
}

func (s *Service) getCaseByIDScoped(caseID, userID int64, roles []string) (*models.Case, error) {
	if err := s.ensureCaseAccess(caseID, userID, roles); err != nil {
		return nil, err
	}
	return s.getCaseByID(caseID)
}

func (s *Service) ensureCaseAccess(caseID, userID int64, roles []string) error {
	if models.UserIsAdmin(roles) {
		return nil
	}
	var count int64
	err := s.db.Model(&models.CaseMember{}).Where("case_id = ? AND user_id = ?", caseID, userID).Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		if models.UserHasRole(roles, models.RoleAssistant) {
			return apperr.ErrForbidden
		}
		var c models.Case
		if err := s.db.Select("lead_lawyer_id").First(&c, caseID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.ErrNotFound
			}
			return err
		}
		if c.LeadLawyerID != nil && *c.LeadLawyerID == userID {
			return nil
		}
		return apperr.ErrForbidden
	}
	return nil
}

func applyCaseScope(db *gorm.DB, userID int64, roles []string) *gorm.DB {
	if models.UserIsAdmin(roles) {
		return db
	}
	if models.UserHasRole(roles, models.RoleAssistant) {
		return db.Where(`id IN (
			SELECT case_id FROM case_members WHERE user_id = ? AND role = ?
		)`, userID, models.CaseMemberRoleAssistant)
	}
	if models.UserHasRole(roles, models.RoleLawyer) {
		return db.Where(`lead_lawyer_id = ? OR id IN (
			SELECT case_id FROM case_members WHERE user_id = ?
		)`, userID, userID)
	}
	if models.UserHasRole(roles, models.RolePartnerLawyer) {
		return db.Where(`id IN (
			SELECT case_id FROM case_members WHERE user_id = ?
		)`, userID)
	}
	return db.Where("1 = 0")
}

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

func (s *Service) Transition(ctx *gin.Context, id int64, req TransitionRequest, userID int64, roles []string) (*CaseDetail, error) {
	caseItem, err := s.getCaseByIDScoped(id, userID, roles)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}

	allowed := availableTransitions(caseItem.Status, roles)
	if !containsAction(allowed, req.Action) {
		return nil, apperr.ErrForbidden
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		switch req.Action {
		case "start_communicating":
			return s.transitionStatus(tx, caseItem, models.CaseStatusCommunicating, userID)
		case "mediation_success":
			return s.handleMediationSuccess(tx, caseItem, req, models.MediationStagePreLitigation, userID)
		case "start_litigation":
			return s.transitionStatus(tx, caseItem, models.CaseStatusLitigation, userID)
		case "filing_approved":
			return s.handleFilingApproved(tx, caseItem, req, userID)
		case "start_trial":
			return s.handleStartTrial(tx, caseItem, req, userID)
		case "trial_mediation_success":
			return s.handleMediationSuccess(tx, caseItem, req, models.MediationStageInTrial, userID)
		case "trial_mediation_failed":
			return s.handleTrialMediationFailed(tx, caseItem, req, userID)
		case "record_judgment":
			return s.transitionStatus(tx, caseItem, models.CaseStatusJudgment, userID)
		case "create_repayment_plan":
			return s.handleCreateRepaymentPlanTransition(tx, caseItem, req, userID)
		case "complete_repayment":
			return s.handleCompleteRepayment(tx, caseItem, userID)
		case "start_enforcement":
			return s.transitionStatus(tx, caseItem, models.CaseStatusEnforcementPending, userID)
		case "enforcement_filed":
			return s.handleEnforcementFiled(tx, caseItem, req, userID)
		case "start_enforcing":
			return s.transitionStatus(tx, caseItem, models.CaseStatusEnforcing, userID)
		case "enforcement_close":
			return s.handleEnforcementClose(tx, caseItem, req, userID)
		case "archive":
			return s.transitionStatus(tx, caseItem, models.CaseStatusArchived, userID)
		default:
			return fmt.Errorf("unknown action: %s", req.Action)
		}
	})
	if err != nil {
		if errors.Is(err, apperr.ErrBadRequest) {
			return nil, apperr.ErrBadRequest
		}
		return nil, err
	}

	rid := id
	_ = s.audit.Log(ctx, &userID, "case.status_change", "case", &rid, map[string]any{
		"action": req.Action,
	})

	return s.GetDetail(id, userID, roles)
}

func containsAction(actions []string, action string) bool {
	for _, a := range actions {
		if a == action {
			return true
		}
	}
	return false
}

func (s *Service) handleMediationSuccess(tx *gorm.DB, c *models.Case, req TransitionRequest, stage string, userID int64) error {
	if req.Mediation == nil || req.Mediation.Conclusion == "" {
		return apperr.ErrBadRequest
	}
	mediatedAt, err := parseDateRequired(req.Mediation.MediatedAt)
	if err != nil {
		return apperr.ErrBadRequest
	}
	if err := s.transitionStatus(tx, c, models.CaseStatusMediationSuccess, userID); err != nil {
		return err
	}
	rec := models.MediationRecord{
		CaseID:     c.ID,
		Stage:      stage,
		Result:     models.MediationResultSuccess,
		Conclusion: req.Mediation.Conclusion,
		MediatedAt: *mediatedAt,
		CreatedBy:  userID,
	}
	if err := tx.Create(&rec).Error; err != nil {
		return err
	}
	content := req.Mediation.Conclusion
	return s.logCaseEvent(tx, c.ID, models.EventTypeMediation, "????", &content, userID, time.Now())
}

func (s *Service) handleFilingApproved(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	if req.CourtCaseNo == nil || *req.CourtCaseNo == "" {
		return apperr.ErrBadRequest
	}
	updates := map[string]any{
		"court_case_no": req.CourtCaseNo,
		"updated_by":    userID,
	}
	if req.CourtName != nil {
		updates["court_name"] = req.CourtName
	}
	if req.FilingDate != nil {
		d, err := parseDate(req.FilingDate)
		if err != nil {
			return apperr.ErrBadRequest
		}
		updates["filing_date"] = d
	}
	if err := tx.Model(c).Updates(updates).Error; err != nil {
		return err
	}
	return s.transitionStatus(tx, c, models.CaseStatusFiled, userID)
}

func (s *Service) handleStartTrial(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	updates := map[string]any{"updated_by": userID}
	if req.JudgeName != nil {
		updates["judge_name"] = req.JudgeName
	}
	if req.TrialDate != nil {
		d, err := parseDateTime(req.TrialDate)
		if err != nil {
			return apperr.ErrBadRequest
		}
		updates["trial_date"] = d
	}
	if req.PartnerLawyerID != nil {
		if err := s.upsertMember(tx, c.ID, *req.PartnerLawyerID, models.CaseMemberRoleMemberLawyer, userID); err != nil {
			return err
		}
	}
	if len(updates) > 1 {
		if err := tx.Model(c).Updates(updates).Error; err != nil {
			return err
		}
	}
	return s.transitionStatus(tx, c, models.CaseStatusTrial, userID)
}

func (s *Service) handleTrialMediationFailed(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	conclusion := "??????"
	if req.Mediation != nil && req.Mediation.Conclusion != "" {
		conclusion = req.Mediation.Conclusion
	}
	mediatedAt := time.Now()
	if req.Mediation != nil && req.Mediation.MediatedAt != nil {
		d, err := parseDateRequired(req.Mediation.MediatedAt)
		if err == nil {
			mediatedAt = *d
		}
	}
	rec := models.MediationRecord{
		CaseID:     c.ID,
		Stage:      models.MediationStageInTrial,
		Result:     models.MediationResultFailed,
		Conclusion: conclusion,
		MediatedAt: mediatedAt,
		CreatedBy:  userID,
	}
	if err := tx.Create(&rec).Error; err != nil {
		return err
	}
	if err := s.transitionStatus(tx, c, models.CaseStatusAwaitingJudgment, userID); err != nil {
		return err
	}
	return s.logCaseEvent(tx, c.ID, models.EventTypeMediation, "??????", &conclusion, userID, time.Now())
}

func (s *Service) handleCreateRepaymentPlanTransition(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	if req.RepaymentPlan == nil {
		return apperr.ErrBadRequest
	}
	_, err := s.createRepaymentPlanTx(tx, c.ID, *req.RepaymentPlan, userID)
	if err != nil {
		return err
	}
	return s.transitionStatus(tx, c, models.CaseStatusRepaymentMonitoring, userID)
}

func (s *Service) handleCompleteRepayment(tx *gorm.DB, c *models.Case, userID int64) error {
	var plan models.RepaymentPlan
	err := tx.Where("case_id = ? AND status = ?", c.ID, models.RepaymentPlanActive).First(&plan).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err == nil {
		var unpaid int64
		tx.Model(&models.RepaymentInstallment{}).
			Where("plan_id = ? AND status != ?", plan.ID, models.InstallmentPaid).
			Count(&unpaid)
		if unpaid > 0 {
			return apperr.ErrBadRequest
		}
	}
	return s.transitionStatus(tx, c, models.CaseStatusClosed, userID)
}

func (s *Service) handleEnforcementFiled(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	rec := models.EnforcementRecord{
		CaseID:    c.ID,
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	if req.Enforcement != nil {
		rec.EnforcementCourtCaseNo = req.Enforcement.EnforcementCourtCaseNo
		rec.JudgeName = req.Enforcement.JudgeName
	}
	if err := tx.Create(&rec).Error; err != nil {
		return err
	}
	return s.transitionStatus(tx, c, models.CaseStatusEnforcementFiled, userID)
}

func (s *Service) handleEnforcementClose(tx *gorm.DB, c *models.Case, req TransitionRequest, userID int64) error {
	var rec models.EnforcementRecord
	if err := tx.Where("case_id = ?", c.ID).Order("created_at DESC").First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			rec = models.EnforcementRecord{CaseID: c.ID, CreatedBy: userID, UpdatedBy: userID}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	}
	updates := map[string]any{"updated_by": userID}
	if req.Enforcement != nil {
		if req.Enforcement.Measure != nil {
			updates["measure"] = req.Enforcement.Measure
			if *req.Enforcement.Measure == models.EnforcementMeasureDishonestList {
				if err := s.markOpponentDishonest(tx, c.ID, userID); err != nil {
					return err
				}
			}
		}
		if req.Enforcement.Conclusion != nil {
			updates["conclusion"] = req.Enforcement.Conclusion
		}
	}
	now := time.Now()
	updates["closed_at"] = now
	if err := tx.Model(&rec).Updates(updates).Error; err != nil {
		return err
	}
	return s.transitionStatus(tx, c, models.CaseStatusClosed, userID)
}

func (s *Service) markOpponentDishonest(tx *gorm.DB, caseID, userID int64) error {
	var c models.Case
	if err := tx.Select("debtor_id").First(&c, caseID).Error; err != nil {
		return err
	}
	if c.DebtorID == nil {
		return fmt.Errorf("case has no linked debtor")
	}
	if err := tx.Model(&models.Debtor{}).Where("id = ?", *c.DebtorID).Updates(map[string]any{
		"credit_status": models.DebtorCreditDishonest,
		"updated_by":    userID,
	}).Error; err != nil {
		return err
	}
	content := "债务人已标记为失信"
	return s.logCaseEvent(tx, caseID, models.EventTypeEnforcement, "标记失信", &content, userID, time.Now())
}

func (s *Service) upsertMember(tx *gorm.DB, caseID, memberUserID int64, role string, userID int64) error {
	var existing models.CaseMember
	err := tx.Where("case_id = ? AND user_id = ?", caseID, memberUserID).First(&existing).Error
	if err == nil {
		return tx.Model(&existing).Update("role", role).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return tx.Create(&models.CaseMember{
		CaseID:    caseID,
		UserID:    memberUserID,
		Role:      role,
		CreatedBy: userID,
	}).Error
}

func parseDateRequired(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, fmt.Errorf("date required")
	}
	return parseDate(s)
}

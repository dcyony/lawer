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

func (s *Service) ListMediations(caseID, userID int64, roles []string) ([]MediationItem, error) {
	if _, err := s.getCaseByIDScoped(caseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	var rows []models.MediationRecord
	if err := s.db.Preload("Creator").Where("case_id = ?", caseID).
		Order("mediated_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]MediationItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toMediationItem(&r))
	}
	return items, nil
}

func toMediationItem(r *models.MediationRecord) MediationItem {
	item := MediationItem{
		ID:         r.ID,
		CaseID:     r.CaseID,
		Stage:      r.Stage,
		Result:     r.Result,
		Conclusion: r.Conclusion,
		MediatedAt: r.MediatedAt.Format("2006-01-02"),
		PlanID:     r.PlanID,
		CreatedAt:  r.CreatedAt.Format(time.RFC3339),
	}
	if r.Creator != nil {
		item.CreatedBy = &UserBrief{ID: r.Creator.ID, Name: r.Creator.Name}
	}
	return item
}

func (s *Service) createRepaymentPlanTx(tx *gorm.DB, caseID int64, req CreateRepaymentPlanRequest, userID int64) (*models.RepaymentPlan, error) {
	if len(req.Installments) == 0 {
		return nil, fmt.Errorf("installments required")
	}
	startDate, err := parseDateRequired(&req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date")
	}
	source := req.Source
	if source == "" {
		source = models.RepaymentSourceMediation
	}
	plan := models.RepaymentPlan{
		CaseID:      caseID,
		Source:      source,
		TotalAmount: req.TotalAmount,
		StartDate:   *startDate,
		Status:      models.RepaymentPlanActive,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	}
	if err := tx.Create(&plan).Error; err != nil {
		return nil, err
	}
	for _, inst := range req.Installments {
		dueDate, err := parseDateRequired(&inst.DueDate)
		if err != nil {
			return nil, fmt.Errorf("invalid installment due_date")
		}
		row := models.RepaymentInstallment{
			PlanID:   plan.ID,
			PeriodNo: inst.PeriodNo,
			DueDate:  *dueDate,
			Amount:   inst.Amount,
			Status:   models.InstallmentPending,
		}
		if err := tx.Create(&row).Error; err != nil {
			return nil, err
		}
	}
	content := fmt.Sprintf("还款计划共 %.2f 元，%d 期", req.TotalAmount, len(req.Installments))
	_ = s.logCaseEvent(tx, caseID, models.EventTypeRepayment, "创建还款计划", &content, userID, time.Now())
	return &plan, nil
}

func (s *Service) ListRepaymentPlans(caseID, userID int64, roles []string) ([]RepaymentPlanItem, error) {
	if _, err := s.getCaseByIDScoped(caseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	s.syncInstallmentOverdue(caseID)
	var plans []models.RepaymentPlan
	if err := s.db.Preload("Installments", func(db *gorm.DB) *gorm.DB {
		return db.Order("period_no ASC")
	}).Where("case_id = ?", caseID).Order("created_at DESC").Find(&plans).Error; err != nil {
		return nil, err
	}
	items := make([]RepaymentPlanItem, 0, len(plans))
	for i := range plans {
		items = append(items, toRepaymentPlanItem(&plans[i]))
	}
	return items, nil
}

func (s *Service) CreateRepaymentPlan(ctx *gin.Context, caseID int64, req CreateRepaymentPlanRequest, userID int64, roles []string) (*RepaymentPlanItem, error) {
	caseItem, err := s.getCaseByIDScoped(caseID, userID, roles)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	if caseItem.Status != models.CaseStatusMediationSuccess && caseItem.Status != models.CaseStatusJudgment &&
		caseItem.Status != models.CaseStatusRepaymentMonitoring {
		return nil, apperr.ErrBadRequest
	}
	var plan *models.RepaymentPlan
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		plan, err = s.createRepaymentPlanTx(tx, caseID, req, userID)
		if err != nil {
			return err
		}
		if caseItem.Status != models.CaseStatusRepaymentMonitoring {
			return s.transitionStatus(tx, caseItem, models.CaseStatusRepaymentMonitoring, userID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	rid := caseID
	_ = s.audit.Log(ctx, &userID, "case.repayment_plan.create", "case", &rid, nil)
	var loaded models.RepaymentPlan
	_ = s.db.Preload("Installments", func(db *gorm.DB) *gorm.DB {
		return db.Order("period_no ASC")
	}).First(&loaded, plan.ID)
	item := toRepaymentPlanItem(&loaded)
	return &item, nil
}

func (s *Service) RecordInstallmentPayment(c *gin.Context, installmentID int64, req RecordPaymentRequest, userID int64, roles []string) (*InstallmentItem, error) {
	var inst models.RepaymentInstallment
	if err := s.db.First(&inst, installmentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	var plan models.RepaymentPlan
	if err := s.db.First(&plan, inst.PlanID).Error; err != nil {
		return nil, err
	}
	if _, err := s.getCaseByIDScoped(plan.CaseID, userID, roles); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	if !models.UserHasRole(roles, models.RoleAdmin) && !models.UserHasRole(roles, models.RoleAssistant) && !models.UserHasRole(roles, models.RoleLawyer) {
		return nil, apperr.ErrForbidden
	}
	paidAmount := req.PaidAmount
	if paidAmount <= 0 {
		paidAmount = inst.Amount
	}
	now := time.Now()
	status := models.InstallmentPaid
	if paidAmount < inst.Amount {
		status = models.InstallmentPending
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&inst).Updates(map[string]any{
			"paid_amount": paidAmount,
			"status":      status,
			"paid_at":     now,
		}).Error; err != nil {
			return err
		}
		content := fmt.Sprintf("第 %d 期还款 %.2f 元", inst.PeriodNo, paidAmount)
		return s.logCaseEvent(tx, plan.CaseID, models.EventTypeRepayment, "登记还款", &content, userID, now)
	})
	if err != nil {
		return nil, err
	}
	_ = s.db.First(&inst, installmentID)
	s.syncInstallmentOverdue(plan.CaseID)
	rid := plan.CaseID
	_ = s.audit.Log(c, &userID, "case.repayment.record", "case", &rid, map[string]any{
		"installment_id": installmentID,
		"paid_amount":    paidAmount,
	})
	item := toInstallmentItem(&inst)
	return &item, nil
}

func (s *Service) syncInstallmentOverdue(caseID int64) {
	today := time.Now().Truncate(24 * time.Hour)
	var plans []models.RepaymentPlan
	s.db.Where("case_id = ? AND status = ?", caseID, models.RepaymentPlanActive).Find(&plans)
	for _, plan := range plans {
		s.db.Model(&models.RepaymentInstallment{}).
			Where("plan_id = ? AND status = ? AND due_date < ?", plan.ID, models.InstallmentPending, today).
			Update("status", models.InstallmentOverdue)
		var unpaid int64
		s.db.Model(&models.RepaymentInstallment{}).
			Where("plan_id = ? AND status != ?", plan.ID, models.InstallmentPaid).Count(&unpaid)
		if unpaid == 0 {
			s.db.Model(&plan).Update("status", models.RepaymentPlanCompleted)
		}
	}
}

func toRepaymentPlanItem(p *models.RepaymentPlan) RepaymentPlanItem {
	item := RepaymentPlanItem{
		ID:          p.ID,
		CaseID:      p.CaseID,
		Source:      p.Source,
		TotalAmount: p.TotalAmount,
		StartDate:   p.StartDate.Format("2006-01-02"),
		Status:      p.Status,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	}
	for _, inst := range p.Installments {
		item.Installments = append(item.Installments, toInstallmentItem(&inst))
	}
	return item
}

func toInstallmentItem(i *models.RepaymentInstallment) InstallmentItem {
	item := InstallmentItem{
		ID:         i.ID,
		PlanID:     i.PlanID,
		PeriodNo:   i.PeriodNo,
		DueDate:    i.DueDate.Format("2006-01-02"),
		Amount:     i.Amount,
		PaidAmount: i.PaidAmount,
		Status:     i.Status,
	}
	if i.PaidAt != nil {
		s := i.PaidAt.Format(time.RFC3339)
		item.PaidAt = &s
	}
	return item
}

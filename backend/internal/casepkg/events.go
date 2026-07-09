package casepkg

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
)

func (s *Service) logCaseEvent(tx *gorm.DB, caseID int64, eventType, title string, content *string, userID int64, occurredAt time.Time) error {
	ev := models.CaseEvent{
		CaseID:     caseID,
		EventType:  eventType,
		Title:      title,
		Content:    content,
		OccurredAt: occurredAt,
		CreatedBy:  userID,
	}
	return tx.Create(&ev).Error
}

func statusChangeTitle(from, to string) string {
	return "状态变更：" + caseStatusLabel(from) + " → " + caseStatusLabel(to)
}

func caseStatusLabel(status string) string {
	labels := map[string]string{
		models.CaseStatusPendingAssignment:   "待分配",
		models.CaseStatusAssigned:            "已分配",
		models.CaseStatusCommunicating:       "沟通中",
		models.CaseStatusMediationSuccess:    "调解成功",
		models.CaseStatusLitigation:          "起诉中",
		models.CaseStatusFiled:               "立案成功",
		models.CaseStatusTrial:               "开庭",
		models.CaseStatusAwaitingJudgment:    "待判决",
		models.CaseStatusJudgment:            "判决",
		models.CaseStatusRepaymentMonitoring: "还款监控",
		models.CaseStatusEnforcementPending:  "待申请执行",
		models.CaseStatusEnforcementFiled:    "执行立案",
		models.CaseStatusEnforcing:           "执行中",
		models.CaseStatusClosed:              "结案",
		models.CaseStatusArchived:            "归档",
	}
	if l, ok := labels[status]; ok {
		return l
	}
	return status
}

func (s *Service) transitionStatus(tx *gorm.DB, c *models.Case, toStatus string, userID int64) error {
	from := c.Status
	if err := models.ValidateCaseStatusTransition(from, toStatus); err != nil {
		return apperr.ErrBadRequest
	}
	updates := map[string]any{
		"status":     toStatus,
		"updated_by": userID,
	}
	if toStatus == models.CaseStatusClosed {
		now := time.Now()
		updates["closed_at"] = now
	}
	if err := tx.Model(c).Updates(updates).Error; err != nil {
		return err
	}
	c.Status = toStatus
	title := statusChangeTitle(from, toStatus)
	detail, _ := json.Marshal(map[string]string{"from": from, "to": toStatus})
	content := string(detail)
	return s.logCaseEvent(tx, c.ID, models.EventTypeStatusChanged, title, &content, userID, time.Now())
}

func availableTransitions(status string, roles []string) []string {
	isAdmin := models.UserHasRole(roles, models.RoleAdmin)
	isAssistant := models.UserHasRole(roles, models.RoleAssistant)
	isLawyer := models.UserHasRole(roles, models.RoleLawyer)

	var actions []string
	switch status {
	case models.CaseStatusAssigned:
		if isAdmin || isAssistant {
			actions = append(actions, "start_communicating")
		}
	case models.CaseStatusCommunicating:
		if isAdmin || isAssistant || isLawyer {
			actions = append(actions, "mediation_success", "start_litigation")
		}
	case models.CaseStatusMediationSuccess:
		if isAdmin || isAssistant || isLawyer {
			actions = append(actions, "create_repayment_plan")
		}
	case models.CaseStatusLitigation:
		if isAdmin || isLawyer {
			actions = append(actions, "filing_approved")
		}
	case models.CaseStatusFiled:
		if isAdmin || isLawyer {
			actions = append(actions, "start_trial")
		}
	case models.CaseStatusTrial:
		if isAdmin || isLawyer {
			actions = append(actions, "trial_mediation_success", "trial_mediation_failed")
		}
	case models.CaseStatusAwaitingJudgment:
		if isAdmin || isLawyer {
			actions = append(actions, "record_judgment")
		}
	case models.CaseStatusJudgment:
		if isAdmin || isLawyer {
			actions = append(actions, "create_repayment_plan", "close_case")
		}
	case models.CaseStatusRepaymentMonitoring:
		if isAdmin || isAssistant || isLawyer {
			actions = append(actions, "complete_repayment", "start_enforcement")
		}
	case models.CaseStatusEnforcementPending:
		if isAdmin || isLawyer {
			actions = append(actions, "enforcement_filed")
		}
	case models.CaseStatusEnforcementFiled:
		if isAdmin || isLawyer {
			actions = append(actions, "start_enforcing")
		}
	case models.CaseStatusEnforcing:
		if isAdmin || isLawyer {
			actions = append(actions, "enforcement_close")
		}
	case models.CaseStatusClosed:
		if isAdmin {
			actions = append(actions, "archive")
		}
	}
	return actions
}

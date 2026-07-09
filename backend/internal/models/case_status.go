package models

import "fmt"

const (
	CaseStatusPendingAssignment   = "pending_assignment"
	CaseStatusAssigned            = "assigned"
	CaseStatusCommunicating       = "communicating"
	CaseStatusMediationSuccess    = "mediation_success"
	CaseStatusLitigation          = "litigation"
	CaseStatusFiled               = "filed"
	CaseStatusTrial               = "trial"
	CaseStatusAwaitingJudgment    = "awaiting_judgment"
	CaseStatusJudgment            = "judgment"
	CaseStatusRepaymentMonitoring = "repayment_monitoring"
	CaseStatusEnforcementPending  = "enforcement_pending"
	CaseStatusEnforcementFiled    = "enforcement_filed"
	CaseStatusEnforcing           = "enforcing"
	CaseStatusClosed              = "closed"
	CaseStatusArchived            = "archived"

	CaseSourceManual = "manual"
	CaseSourceImport = "import"

	CaseMemberRoleLeadLawyer   = "lead_lawyer"
	CaseMemberRoleMemberLawyer = "member_lawyer"
	CaseMemberRoleAssistant    = "assistant"
	CaseMemberRoleViewer       = "viewer"
)

var ValidCaseStatuses = []string{
	CaseStatusPendingAssignment, CaseStatusAssigned, CaseStatusCommunicating,
	CaseStatusMediationSuccess, CaseStatusLitigation, CaseStatusFiled, CaseStatusTrial,
	CaseStatusAwaitingJudgment, CaseStatusJudgment, CaseStatusRepaymentMonitoring,
	CaseStatusEnforcementPending, CaseStatusEnforcementFiled, CaseStatusEnforcing,
	CaseStatusClosed, CaseStatusArchived,
}

var caseStatusTransitions = map[string][]string{
	CaseStatusPendingAssignment:   {CaseStatusAssigned},
	CaseStatusAssigned:            {CaseStatusCommunicating},
	CaseStatusCommunicating:       {CaseStatusMediationSuccess, CaseStatusLitigation},
	CaseStatusMediationSuccess:    {CaseStatusRepaymentMonitoring},
	CaseStatusLitigation:          {CaseStatusFiled},
	CaseStatusFiled:               {CaseStatusTrial},
	CaseStatusTrial:               {CaseStatusMediationSuccess, CaseStatusAwaitingJudgment},
	CaseStatusAwaitingJudgment:    {CaseStatusJudgment},
	CaseStatusJudgment:            {CaseStatusRepaymentMonitoring, CaseStatusClosed},
	CaseStatusRepaymentMonitoring: {CaseStatusClosed, CaseStatusEnforcementPending},
	CaseStatusEnforcementPending:  {CaseStatusEnforcementFiled},
	CaseStatusEnforcementFiled:    {CaseStatusEnforcing},
	CaseStatusEnforcing:           {CaseStatusClosed},
	CaseStatusClosed:              {CaseStatusArchived},
}

var LegacyStatusMap = map[string]string{
	"consulting":  CaseStatusPendingAssignment,
	"filing":      CaseStatusLitigation,
	"mediation":   CaseStatusMediationSuccess,
	"enforcement": CaseStatusEnforcing,
}

func IsValidCaseStatus(status string) bool {
	for _, s := range ValidCaseStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func CanTransitionCaseStatus(from, to string) bool {
	if from == to {
		return true
	}
	from = NormalizeCaseStatus(from)
	to = NormalizeCaseStatus(to)
	allowed, ok := caseStatusTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

func ValidateCaseStatusTransition(from, to string) error {
	to = NormalizeCaseStatus(to)
	if !IsValidCaseStatus(to) {
		return fmt.Errorf("invalid target status: %s", to)
	}
	if !CanTransitionCaseStatus(from, to) {
		return fmt.Errorf("cannot transition from %s to %s", from, to)
	}
	return nil
}

func NormalizeCaseStatus(status string) string {
	if mapped, ok := LegacyStatusMap[status]; ok {
		return mapped
	}
	return status
}

func IsClosedCaseStatus(status string) bool {
	return status == CaseStatusClosed || status == CaseStatusArchived
}

func CanTransitionToClosed(status string) bool {
	return !IsClosedCaseStatus(status)
}

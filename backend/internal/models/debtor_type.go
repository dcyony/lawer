package models

import "strings"

const (
	DebtorTypeIndividual = "individual"
	DebtorTypeCompany    = "company"

	DebtorCreditNormal    = "normal"
	DebtorCreditDishonest = "dishonest"

	DebtorActionCreated             = "created"
	DebtorActionLinked              = "linked"
	DebtorActionLinkedWithWarning   = "linked_with_warning"
	DebtorActionWouldCreate         = "would_create"
	DebtorActionWouldLink           = "would_link"
	DebtorActionWouldLinkWithWarning = "would_link_with_warning"
)

// NormalizeDebtorNo trims and uppercases debtor numbers for consistent uniqueness.
func NormalizeDebtorNo(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func NormalizeDebtorType(raw string) string {
	s := strings.TrimSpace(raw)
	switch s {
	case DebtorTypeIndividual, "个人":
		return DebtorTypeIndividual
	case DebtorTypeCompany, "公司", "企业":
		return DebtorTypeCompany
	default:
		return s
	}
}

func IsValidDebtorType(t string) bool {
	return t == DebtorTypeIndividual || t == DebtorTypeCompany
}

func DebtorEntityType(debtorType string) string {
	if debtorType == DebtorTypeCompany {
		return "company"
	}
	return "individual"
}

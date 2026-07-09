package casepkg

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"lawer/backend/internal/models"
)

type importRowFields struct {
	RowNum         int
	DebtorNo       string
	DebtorNoRaw    string
	DebtorName     string
	DebtorType     string
	DebtorTypeRaw  string
	CaseType       string
	ProxyStage     string
	EntrustedStr   string
	OverdueStr     string
	BaseFeeStr     string
	RateStr        string
	LawyerName     string
	LawyerPhone    string
}

type debtorResolveOutcome struct {
	DebtorID     *int64
	ExistingName *string
	Action       string
	Warnings     []string
	Err          error
}

func parseImportRowFields(rowNum int, row []string, header map[string]int) importRowFields {
	debtorNoRaw := importCellAny(row, header, "债务人编号", "客户号")
	debtorName := importCellAny(row, header, "债务人名称", "客户名称", "对方当事人姓名（名称）")
	debtorTypeRaw := importCellAny(row, header, "债务人类型", "客户类型")
	debtorNo := models.NormalizeDebtorNo(debtorNoRaw)
	if debtorName == "" && debtorNo != "" {
		debtorName = fmt.Sprintf("债务人-%s", debtorNo)
	}
	debtorType := models.NormalizeDebtorType(debtorTypeRaw)
	if debtorType == "" {
		debtorType = models.DebtorTypeIndividual
	}
	return importRowFields{
		RowNum:        rowNum,
		DebtorNo:      debtorNo,
		DebtorNoRaw:   strings.TrimSpace(debtorNoRaw),
		DebtorName:    strings.TrimSpace(debtorName),
		DebtorType:    debtorType,
		DebtorTypeRaw: strings.TrimSpace(debtorTypeRaw),
		CaseType:      importCell(row, header, "案件类型"),
		ProxyStage:    importCell(row, header, "案件代理阶段"),
		EntrustedStr:  importCell(row, header, "委案时间"),
		OverdueStr:    importCell(row, header, "逾期天数"),
		BaseFeeStr:    importCell(row, header, "基础代理费"),
		RateStr:       importCell(row, header, "代理费费率"),
		LawyerName:    importCell(row, header, "代理律师"),
		LawyerPhone:   importCell(row, header, "代理律师联系方式"),
	}
}

func validateImportRowFields(f importRowFields) error {
	if f.DebtorNo == "" {
		return fmt.Errorf("债务人编号不能为空")
	}
	if f.CaseType == "" {
		return fmt.Errorf("案件类型不能为空")
	}
	if !models.IsValidDebtorType(f.DebtorType) {
		return fmt.Errorf("债务人类型无效，请填写「个人」或「公司」")
	}
	return nil
}

func importPlaceholderName(debtorNo string) string {
	return fmt.Sprintf("债务人-%s", debtorNo)
}

func isImportPlaceholderName(debtorNo, name string) bool {
	return strings.TrimSpace(name) == importPlaceholderName(debtorNo)
}

func appendPlaceholderWarning(warnings []string, debtorNo, name string) []string {
	if isImportPlaceholderName(debtorNo, name) {
		return append(warnings, "债务人名称为空，将使用占位名称 "+importPlaceholderName(debtorNo))
	}
	return warnings
}

func appendNameMismatchWarning(warnings []string, debtorNo, existingName, importName string) []string {
	if !strings.EqualFold(strings.TrimSpace(existingName), strings.TrimSpace(importName)) {
		return append(warnings, fmt.Sprintf(
			"债务人编号 %s 已存在，名称不一致（库：%s / 导入：%s）",
			debtorNo, strings.TrimSpace(existingName), strings.TrimSpace(importName),
		))
	}
	return warnings
}

func (s *Service) previewDebtorResolve(f importRowFields) debtorResolveOutcome {
	if err := validateImportRowFields(f); err != nil {
		return debtorResolveOutcome{Err: err}
	}
	warnings := appendPlaceholderWarning(nil, f.DebtorNo, f.DebtorName)

	var debtor models.Debtor
	err := s.db.Where("debtor_no = ?", f.DebtorNo).First(&debtor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return debtorResolveOutcome{
			Action:   models.DebtorActionWouldCreate,
			Warnings: warnings,
		}
	}
	if err != nil {
		return debtorResolveOutcome{Err: err}
	}

	id := debtor.ID
	name := debtor.Name
	out := debtorResolveOutcome{
		DebtorID:     &id,
		ExistingName: &name,
		Action:       models.DebtorActionWouldLink,
		Warnings:     warnings,
	}
	out.Warnings = appendNameMismatchWarning(out.Warnings, f.DebtorNo, debtor.Name, f.DebtorName)
	if len(out.Warnings) > len(warnings) {
		out.Action = models.DebtorActionWouldLinkWithWarning
	}
	return out
}

func (s *Service) resolveDebtorForImport(tx *gorm.DB, f importRowFields, userID int64) (models.Debtor, debtorResolveOutcome) {
	if err := validateImportRowFields(f); err != nil {
		return models.Debtor{}, debtorResolveOutcome{Err: err}
	}
	warnings := appendPlaceholderWarning(nil, f.DebtorNo, f.DebtorName)

	debtor, err := s.findDebtorByNo(tx, f.DebtorNo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			created, createErr := s.createDebtor(tx, f.DebtorNo, f.DebtorName, f.DebtorType, userID)
			if createErr != nil {
				return models.Debtor{}, debtorResolveOutcome{Err: createErr}
			}
			id := created.ID
			return *created, debtorResolveOutcome{
				DebtorID: &id,
				Action:   models.DebtorActionCreated,
				Warnings: warnings,
			}
		}
		return models.Debtor{}, debtorResolveOutcome{Err: err}
	}

	id := debtor.ID
	name := debtor.Name
	out := debtorResolveOutcome{
		DebtorID:     &id,
		ExistingName: &name,
		Action:       models.DebtorActionLinked,
		Warnings:     warnings,
	}
	out.Warnings = appendNameMismatchWarning(out.Warnings, f.DebtorNo, debtor.Name, f.DebtorName)
	if len(out.Warnings) > len(warnings) {
		out.Action = models.DebtorActionLinkedWithWarning
	}
	return *debtor, out
}

func accumulateDebtorSummary(summary *ImportDebtorSummary, action string, warnings []string) {
	switch action {
	case models.DebtorActionCreated, models.DebtorActionWouldCreate:
		summary.Created++
	case models.DebtorActionLinked, models.DebtorActionWouldLink:
		summary.Linked++
	case models.DebtorActionLinkedWithWarning, models.DebtorActionWouldLinkWithWarning:
		summary.Linked++
		summary.NameMismatchWarnings++
	}
	for _, w := range warnings {
		if strings.Contains(w, "占位名称") {
			summary.PlaceholderNames++
			break
		}
	}
}

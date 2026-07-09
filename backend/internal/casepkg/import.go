package casepkg

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/pagination"
)

var importHeaders = []string{
	"序号",
	"债务人编号",
	"债务人名称",
	"债务人类型",
	"案件类型",
	"案件代理阶段",
	"委案时间",
	"逾期天数",
	"基础代理费",
	"代理费费率",
	"代理律师",
	"代理律师联系方式",
}

var importRequiredHeaders = []string{
	"债务人编号",
	"案件类型",
}

// Legacy Excel column names mapped to canonical headers.
var importHeaderAliases = map[string]string{
	"客户号":         "债务人编号",
	"客户名称":        "债务人名称",
	"客户类型":        "债务人类型",
	"对方当事人姓名（名称）": "债务人名称",
}

func (s *Service) ImportFromExcel(c *gin.Context, data []byte, fileName string, userID int64) (*ImportResult, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid xlsx file")
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("empty or invalid sheet")
	}

	headerMap, err := parseImportHeader(rows[0])
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var result ImportResult
	result.Results = make([]ImportRowResult, 0)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		year := now.Year()
		batchNo, err := s.nextBatchNo(tx, year)
		if err != nil {
			return err
		}

		batch := models.CaseImportBatch{
			BatchNo:    batchNo,
			FileName:   fileName,
			ImportedAt: now,
			TotalRows:  len(rows) - 1,
			ImportedBy: userID,
		}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}

		result.BatchID = batch.ID
		result.BatchNo = batch.BatchNo
		result.ImportedAt = batch.ImportedAt.Format(time.RFC3339)
		result.TotalRows = batch.TotalRows

		for i := 1; i < len(rows); i++ {
			rowNum := i + 1
			row := rows[i]
			if isEmptyRow(row) {
				continue
			}
			caseID, rowResult := s.importRow(tx, rowNum, row, headerMap, &batch, userID, year)
			result.Results = append(result.Results, rowResult)
			if rowResult.Success {
				result.Success++
				accumulateDebtorSummary(&result.DebtorSummary, rowResult.DebtorAction, rowResult.Warnings)
			} else {
				result.Fail++
			}
			_ = caseID
		}

		batch.SuccessCount = result.Success
		batch.FailCount = result.Fail
		return tx.Save(&batch).Error
	})
	if err != nil {
		return nil, err
	}

	rid := result.BatchID
	_ = s.audit.Log(c, &userID, "case.import", "case_import_batch", &rid, map[string]any{
		"batch_no": result.BatchNo,
		"success":  result.Success,
		"fail":     result.Fail,
	})

	return &result, nil
}

func (s *Service) PreviewImportFromExcel(data []byte) (*ImportPreviewResult, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid xlsx file")
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("empty or invalid sheet")
	}

	headerMap, err := parseImportHeader(rows[0])
	if err != nil {
		return nil, err
	}

	result := &ImportPreviewResult{
		TotalRows: len(rows) - 1,
		Results:   make([]ImportPreviewRowResult, 0),
	}

	for i := 1; i < len(rows); i++ {
		rowNum := i + 1
		row := rows[i]
		if isEmptyRow(row) {
			continue
		}
		fields := parseImportRowFields(rowNum, row, headerMap)
		preview := ImportPreviewRowResult{
			Row:        rowNum,
			DebtorNo:   fields.DebtorNo,
			DebtorName: fields.DebtorName,
			CaseType:   fields.CaseType,
		}
		outcome := s.previewDebtorResolve(fields)
		if outcome.Err != nil {
			msg := outcome.Err.Error()
			preview.Error = &msg
			preview.Valid = false
			result.InvalidRows++
		} else {
			preview.Valid = true
			preview.DebtorAction = outcome.Action
			preview.ExistingName = outcome.ExistingName
			preview.Warnings = outcome.Warnings
			result.ValidRows++
			accumulateDebtorSummary(&result.DebtorSummary, outcome.Action, outcome.Warnings)
		}
		result.Results = append(result.Results, preview)
	}

	return result, nil
}

func (s *Service) importRow(tx *gorm.DB, rowNum int, row []string, header map[string]int, batch *models.CaseImportBatch, userID int64, year int) (int64, ImportRowResult) {
	res := ImportRowResult{Row: rowNum}
	fields := parseImportRowFields(rowNum, row, header)
	res.DebtorNo = fields.DebtorNo
	res.DebtorName = fields.DebtorName

	debtor, outcome := s.resolveDebtorForImport(tx, fields, userID)
	if outcome.Err != nil {
		msg := outcome.Err.Error()
		res.Error = &msg
		return 0, res
	}
	res.DebtorID = outcome.DebtorID
	res.DebtorAction = outcome.Action
	res.Warnings = outcome.Warnings

	entrustedStr := fields.EntrustedStr
	overdueStr := fields.OverdueStr
	baseFeeStr := fields.BaseFeeStr
	rateStr := fields.RateStr

	var entrustedAt *time.Time
	if entrustedStr != "" {
		t, err := parseFlexibleDate(entrustedStr)
		if err != nil {
			msg := "委案时间格式无效"
			res.Error = &msg
			return 0, res
		}
		entrustedAt = t
	}

	var overdueDays *int
	if overdueStr != "" {
		n, err := strconv.Atoi(overdueStr)
		if err != nil {
			msg := "逾期天数格式无效"
			res.Error = &msg
			return 0, res
		}
		overdueDays = &n
	}

	var baseFee, rate *float64
	if baseFeeStr != "" {
		v, err := strconv.ParseFloat(baseFeeStr, 64)
		if err != nil {
			msg := "基础代理费格式无效"
			res.Error = &msg
			return 0, res
		}
		baseFee = &v
	}
	if rateStr != "" {
		v, err := parseAgencyFeeRate(rateStr)
		if err != nil {
			msg := "代理费费率格式无效"
			res.Error = &msg
			return 0, res
		}
		rate = &v
	}

	caseNo, err := s.nextCaseNo(tx, year)
	if err != nil {
		msg := err.Error()
		res.Error = &msg
		return 0, res
	}

	title := fmt.Sprintf("%s - %s", fields.DebtorName, fields.CaseType)
	batchID := batch.ID
	var proxyStagePtr, lawyerNamePtr, lawyerPhonePtr *string
	if fields.ProxyStage != "" {
		proxyStagePtr = &fields.ProxyStage
	}
	if fields.LawyerName != "" {
		lawyerNamePtr = &fields.LawyerName
	}
	if fields.LawyerPhone != "" {
		lawyerPhonePtr = &fields.LawyerPhone
	}

	c := models.Case{
		CaseNo:           caseNo,
		Title:            title,
		CaseType:         fields.CaseType,
		Status:           models.CaseStatusPendingAssignment,
		DebtorID:         &debtor.ID,
		ImportBatchID:    &batchID,
		Source:           models.CaseSourceImport,
		ProxyStage:       proxyStagePtr,
		EntrustedAt:      entrustedAt,
		OverdueDays:      overdueDays,
		BaseAgencyFee:    baseFee,
		AgencyFeeRate:    rate,
		ProxyLawyerName:  lawyerNamePtr,
		ProxyLawyerPhone: lawyerPhonePtr,
		CreatedBy:        userID,
		UpdatedBy:        userID,
	}
	if err := tx.Create(&c).Error; err != nil {
		msg := err.Error()
		res.Error = &msg
		return 0, res
	}

	res.Success = true
	res.CaseID = &c.ID
	return c.ID, res
}

func parseImportHeader(header []string) (map[string]int, error) {
	m := make(map[string]int)
	for i, h := range header {
		key := strings.TrimSpace(h)
		if key == "" {
			continue
		}
		if canonical, ok := importHeaderAliases[key]; ok {
			key = canonical
		}
		m[key] = i
	}
	for _, required := range importRequiredHeaders {
		if _, ok := m[required]; !ok {
			return nil, fmt.Errorf("缺少必需列: %s", required)
		}
	}
	return m, nil
}

func cell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func importCell(row []string, header map[string]int, key string) string {
	idx, ok := header[key]
	if !ok {
		return ""
	}
	return cell(row, idx)
}

func isEmptyRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func importCellAny(row []string, header map[string]int, keys ...string) string {
	for _, key := range keys {
		if v := importCell(row, header, key); v != "" {
			return v
		}
	}
	return ""
}

func parseFlexibleDate(s string) (*time.Time, error) {
	formats := []string{"2006-01-02", "2006/01/02", "01-02-06", "2006-1-2", "2006/1/2"}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return &t, nil
		}
	}
	if excelDate, err := strconv.ParseFloat(s, 64); err == nil {
		t, err := excelize.ExcelDateToTime(excelDate, false)
		if err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid date")
}

func (s *Service) GenerateImportTemplate() ([]byte, error) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	for i, h := range importHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) ListImportBatches(page, pageSize int) ([]ImportBatchItem, int64, error) {
	p := pagination.Normalize(page, pageSize)
	var total int64
	if err := s.db.Model(&models.CaseImportBatch{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var batches []models.CaseImportBatch
	if err := s.db.Order("imported_at DESC").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&batches).Error; err != nil {
		return nil, 0, err
	}
	items := make([]ImportBatchItem, 0, len(batches))
	for _, b := range batches {
		items = append(items, ImportBatchItem{
			ID:           b.ID,
			BatchNo:      b.BatchNo,
			FileName:     b.FileName,
			ImportedAt:   b.ImportedAt.Format(time.RFC3339),
			TotalRows:    b.TotalRows,
			SuccessCount: b.SuccessCount,
			FailCount:    b.FailCount,
			ImportedBy:   s.getUserName(b.ImportedBy),
		})
	}
	return items, total, nil
}

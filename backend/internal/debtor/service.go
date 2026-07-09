package debtor

import (
	"errors"
	"sort"
	"strings"

	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
	"lawer/backend/pkg/pagination"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type ListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	DebtorType string
}

type UpsertRequest struct {
	DebtorNo   string  `json:"debtor_no" binding:"required,min=1,max=64"`
	Name       string  `json:"name" binding:"required,min=1,max=128"`
	DebtorType string  `json:"debtor_type" binding:"required"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	IDNumber   *string `json:"id_number"`
	Address    *string `json:"address"`
	Notes      *string `json:"notes"`
}

type UpdateRequest struct {
	Name       string  `json:"name" binding:"required,min=1,max=128"`
	DebtorType string  `json:"debtor_type" binding:"required"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	IDNumber   *string `json:"id_number"`
	Address    *string `json:"address"`
	Notes      *string `json:"notes"`
}

type DebtorItem struct {
	ID         int64   `json:"id"`
	DebtorNo   *string `json:"debtor_no,omitempty"`
	Name       string  `json:"name"`
	DebtorType string  `json:"debtor_type"`
	Phone      *string `json:"phone,omitempty"`
	Email      *string `json:"email,omitempty"`
	IDNumber   *string `json:"id_number,omitempty"`
	Address    *string `json:"address,omitempty"`
	Notes      *string `json:"notes,omitempty"`
	CreditStatus string  `json:"credit_status,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

type DebtorDetail struct {
	DebtorItem
	CaseCount      int                    `json:"case_count"`
	Cases          []CaseSummary          `json:"cases"`
	ImportBatches  []ImportBatchSummary   `json:"import_batches"`
}

type CaseSummary struct {
	ID          int64              `json:"id"`
	CaseNo      string             `json:"case_no"`
	Title       string             `json:"title"`
	CaseType    string             `json:"case_type"`
	Status      string             `json:"status"`
	Source      string             `json:"source"`
	CreatedAt   string             `json:"created_at"`
	ImportBatch *ImportBatchBrief  `json:"import_batch,omitempty"`
}

type ImportBatchBrief struct {
	ID         int64  `json:"id"`
	BatchNo    string `json:"batch_no"`
	FileName   string `json:"file_name"`
	ImportedAt string `json:"imported_at"`
}

type ImportBatchSummary struct {
	ImportBatchBrief
	CaseCount int `json:"case_count"`
}

func (s *Service) List(q ListQuery) (pagination.Result[DebtorItem], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.Debtor{})
	if q.Keyword != "" {
		kw := "%" + strings.TrimSpace(q.Keyword) + "%"
		query = query.Where("name ilike ? or debtor_no ilike ? or phone ilike ? or email ilike ?", kw, kw, kw, kw)
	}
	if q.DebtorType != "" {
		query = query.Where("debtor_type = ?", models.NormalizeDebtorType(q.DebtorType))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[DebtorItem]{}, err
	}
	var debtors []models.Debtor
	if err := query.Order("id desc").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&debtors).Error; err != nil {
		return pagination.Result[DebtorItem]{}, err
	}
	items := make([]DebtorItem, 0, len(debtors))
	for _, d := range debtors {
		items = append(items, toDebtorItem(d))
	}
	return pagination.Result[DebtorItem]{Items: items, Page: p.Page, PageSize: p.PageSize, Total: int(total)}, nil
}

func (s *Service) Get(id int64) (*DebtorDetail, error) {
	var debtor models.Debtor
	if err := s.db.First(&debtor, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	detail := &DebtorDetail{DebtorItem: toDebtorItem(debtor)}

	var totalCases int64
	if err := s.db.Model(&models.Case{}).Where("debtor_id = ?", id).Count(&totalCases).Error; err != nil {
		return nil, err
	}
	detail.CaseCount = int(totalCases)

	var cases []models.Case
	if err := s.db.Preload("ImportBatch").Where("debtor_id = ?", id).Order("created_at desc").Limit(100).Find(&cases).Error; err != nil {
		return nil, err
	}
	detail.Cases = make([]CaseSummary, 0, len(cases))
	batchCounts := make(map[int64]*ImportBatchSummary)
	for _, c := range cases {
		item := CaseSummary{
			ID: c.ID, CaseNo: c.CaseNo, Title: c.Title, CaseType: c.CaseType,
			Status: c.Status, Source: c.Source,
			CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if c.ImportBatch != nil {
			brief := ImportBatchBrief{
				ID: c.ImportBatch.ID, BatchNo: c.ImportBatch.BatchNo,
				FileName: c.ImportBatch.FileName,
				ImportedAt: c.ImportBatch.ImportedAt.Format("2006-01-02T15:04:05Z07:00"),
			}
			item.ImportBatch = &brief
			if existing, ok := batchCounts[brief.ID]; ok {
				existing.CaseCount++
			} else {
				batchCounts[brief.ID] = &ImportBatchSummary{ImportBatchBrief: brief, CaseCount: 1}
			}
		}
		detail.Cases = append(detail.Cases, item)
	}
	detail.ImportBatches = make([]ImportBatchSummary, 0, len(batchCounts))
	for _, b := range batchCounts {
		detail.ImportBatches = append(detail.ImportBatches, *b)
	}
	sortImportBatches(detail.ImportBatches)
	return detail, nil
}

func (s *Service) Create(userID int64, req UpsertRequest) (*DebtorItem, error) {
	debtorNo := models.NormalizeDebtorNo(req.DebtorNo)
	debtorType := models.NormalizeDebtorType(req.DebtorType)
	if !models.IsValidDebtorType(debtorType) {
		return nil, apperr.ErrBadRequest
	}
	if err := s.ensureDebtorNoUnique(debtorNo, 0); err != nil {
		return nil, err
	}

	debtor := models.Debtor{
		DebtorNo:   &debtorNo,
		Name:       strings.TrimSpace(req.Name),
		DebtorType: debtorType,
		Phone:      req.Phone,
		Email:      req.Email,
		IDNumber:   req.IDNumber,
		Address:    req.Address,
		Notes:      req.Notes,
		CreatedBy:  userID,
		UpdatedBy:  userID,
	}
	if err := s.db.Create(&debtor).Error; err != nil {
		return nil, err
	}
	item := toDebtorItem(debtor)
	return &item, nil
}

func (s *Service) Update(userID, id int64, req UpdateRequest) (*DebtorItem, error) {
	var debtor models.Debtor
	if err := s.db.First(&debtor, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	debtorType := models.NormalizeDebtorType(req.DebtorType)
	if !models.IsValidDebtorType(debtorType) {
		return nil, apperr.ErrBadRequest
	}

	debtor.Name = strings.TrimSpace(req.Name)
	debtor.DebtorType = debtorType
	debtor.Phone = req.Phone
	debtor.Email = req.Email
	debtor.IDNumber = req.IDNumber
	debtor.Address = req.Address
	debtor.Notes = req.Notes
	debtor.UpdatedBy = userID
	if err := s.db.Save(&debtor).Error; err != nil {
		return nil, err
	}
	item := toDebtorItem(debtor)
	return &item, nil
}

func (s *Service) Delete(id int64) error {
	var openCount int64
	if err := s.db.Model(&models.Case{}).
		Where("debtor_id = ? and status not in ?", id, []string{models.CaseStatusClosed, models.CaseStatusArchived}).
		Count(&openCount).Error; err != nil {
		return err
	}
	if openCount > 0 {
		return apperr.ErrConflict
	}
	result := s.db.Delete(&models.Debtor{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (s *Service) ensureDebtorNoUnique(debtorNo string, excludeID int64) error {
	if debtorNo == "" {
		return apperr.ErrBadRequest
	}
	q := s.db.Model(&models.Debtor{}).Where("debtor_no = ?", models.NormalizeDebtorNo(debtorNo))
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return apperr.ErrConflict
	}
	return nil
}

func sortImportBatches(batches []ImportBatchSummary) {
	sort.Slice(batches, func(i, j int) bool {
		return batches[i].ImportedAt > batches[j].ImportedAt
	})
}

func toDebtorItem(d models.Debtor) DebtorItem {
	return DebtorItem{
		ID: d.ID, DebtorNo: d.DebtorNo, Name: d.Name, DebtorType: d.DebtorType,
		Phone: d.Phone, Email: d.Email, IDNumber: d.IDNumber, Address: d.Address, Notes: d.Notes,
		CreditStatus: d.CreditStatus,
		CreatedAt: d.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

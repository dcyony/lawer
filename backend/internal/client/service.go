package client

import (
	"errors"
	"strings"

	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/pagination"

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
	ClientType string
}

type UpsertRequest struct {
	Name       string  `json:"name" binding:"required,min=1,max=128"`
	ClientType string  `json:"client_type" binding:"required"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	IDNumber   *string `json:"id_number"`
	Address    *string `json:"address"`
	Notes      *string `json:"notes"`
}

type ClientItem struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	ClientType string  `json:"client_type"`
	Phone      *string `json:"phone,omitempty"`
	Email      *string `json:"email,omitempty"`
	IDNumber   *string `json:"id_number,omitempty"`
	Address    *string `json:"address,omitempty"`
	Notes      *string `json:"notes,omitempty"`
	CreatedAt  string  `json:"created_at"`
}

type ClientDetail struct {
	ClientItem
	Cases []CaseSummary `json:"cases"`
}

type CaseSummary struct {
	ID     int64  `json:"id"`
	CaseNo string `json:"case_no"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

func (s *Service) List(q ListQuery) (pagination.Result[ClientItem], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.Client{})
	if q.Keyword != "" {
		kw := "%" + strings.TrimSpace(q.Keyword) + "%"
		query = query.Where("name ilike ? or phone ilike ? or email ilike ?", kw, kw, kw)
	}
	if q.ClientType != "" {
		query = query.Where("client_type = ?", q.ClientType)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[ClientItem]{}, err
	}
	var clients []models.Client
	if err := query.Order("id desc").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&clients).Error; err != nil {
		return pagination.Result[ClientItem]{}, err
	}
	items := make([]ClientItem, 0, len(clients))
	for _, c := range clients {
		items = append(items, toClientItem(c))
	}
	return pagination.Result[ClientItem]{Items: items, Page: p.Page, PageSize: p.PageSize, Total: int(total)}, nil
}

func (s *Service) Get(id int64) (*ClientDetail, error) {
	var client models.Client
	if err := s.db.First(&client, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	detail := &ClientDetail{ClientItem: toClientItem(client)}
	var cases []models.Case
	if err := s.db.Where("client_id = ?", id).Order("created_at desc").Limit(20).Find(&cases).Error; err != nil {
		return nil, err
	}
	detail.Cases = make([]CaseSummary, 0, len(cases))
	for _, c := range cases {
		detail.Cases = append(detail.Cases, CaseSummary{ID: c.ID, CaseNo: c.CaseNo, Title: c.Title, Status: c.Status})
	}
	return detail, nil
}

func (s *Service) Create(userID int64, req UpsertRequest) (*ClientItem, error) {
	client := models.Client{
		Name: req.Name, ClientType: req.ClientType, Phone: req.Phone, Email: req.Email,
		IDNumber: req.IDNumber, Address: req.Address, Notes: req.Notes,
		CreatedBy: userID, UpdatedBy: userID,
	}
	if err := s.db.Create(&client).Error; err != nil {
		return nil, err
	}
	item := toClientItem(client)
	return &item, nil
}

func (s *Service) Update(userID, id int64, req UpsertRequest) (*ClientItem, error) {
	var client models.Client
	if err := s.db.First(&client, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	client.Name = req.Name
	client.ClientType = req.ClientType
	client.Phone = req.Phone
	client.Email = req.Email
	client.IDNumber = req.IDNumber
	client.Address = req.Address
	client.Notes = req.Notes
	client.UpdatedBy = userID
	if err := s.db.Save(&client).Error; err != nil {
		return nil, err
	}
	item := toClientItem(client)
	return &item, nil
}

func (s *Service) Delete(id int64) error {
	var openCount int64
	if err := s.db.Model(&models.Case{}).
		Where("client_id = ? and status not in ?", id, []string{models.CaseStatusClosed, models.CaseStatusArchived}).
		Count(&openCount).Error; err != nil {
		return err
	}
	if openCount > 0 {
		return apperr.ErrConflict
	}
	result := s.db.Delete(&models.Client{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func toClientItem(c models.Client) ClientItem {
	return ClientItem{
		ID: c.ID, Name: c.Name, ClientType: c.ClientType, Phone: c.Phone, Email: c.Email,
		IDNumber: c.IDNumber, Address: c.Address, Notes: c.Notes,
		CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

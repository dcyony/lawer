package party

import (
	"errors"
	"time"

	"law-project/backend/internal/access"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type UpsertRequest struct {
	Name           string  `json:"name" binding:"required"`
	PartyType      string  `json:"party_type" binding:"required"`
	EntityType     string  `json:"entity_type" binding:"required"`
	Phone          *string `json:"phone"`
	Email          *string `json:"email"`
	IDNumber       *string `json:"id_number"`
	Address        *string `json:"address"`
	Representative *string `json:"representative"`
	Notes          *string `json:"notes"`
}

type Item struct {
	ID             int64   `json:"id"`
	CaseID         int64   `json:"case_id"`
	Name           string  `json:"name"`
	PartyType      string  `json:"party_type"`
	EntityType     string  `json:"entity_type"`
	Phone          *string `json:"phone,omitempty"`
	Email          *string `json:"email,omitempty"`
	IDNumber       *string `json:"id_number,omitempty"`
	Address        *string `json:"address,omitempty"`
	Representative *string `json:"representative,omitempty"`
	Notes          *string `json:"notes,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

func (s *Service) List(caseID, userID int64, roles []string) ([]Item, error) {
	if err := access.EnsureCaseAccess(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	var parties []models.Party
	if err := s.db.Where("case_id = ?", caseID).Order("id asc").Find(&parties).Error; err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(parties))
	for _, p := range parties {
		items = append(items, toItem(p))
	}
	return items, nil
}

func (s *Service) Create(caseID, userID int64, roles []string, req UpsertRequest) (*Item, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	p := models.Party{
		CaseID: caseID, Name: req.Name, PartyType: req.PartyType, EntityType: req.EntityType,
		Phone: req.Phone, Email: req.Email, IDNumber: req.IDNumber, Address: req.Address,
		Representative: req.Representative, Notes: req.Notes, CreatedBy: userID, UpdatedBy: userID,
	}
	if err := s.db.Create(&p).Error; err != nil {
		return nil, err
	}
	item := toItem(p)
	return &item, nil
}

func (s *Service) Update(id, userID int64, roles []string, req UpsertRequest) (*Item, error) {
	var p models.Party
	if err := s.db.First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	if err := access.EnsureCaseWrite(s.db, p.CaseID, userID, roles); err != nil {
		return nil, err
	}
	p.Name = req.Name
	p.PartyType = req.PartyType
	p.EntityType = req.EntityType
	p.Phone = req.Phone
	p.Email = req.Email
	p.IDNumber = req.IDNumber
	p.Address = req.Address
	p.Representative = req.Representative
	p.Notes = req.Notes
	p.UpdatedBy = userID
	if err := s.db.Save(&p).Error; err != nil {
		return nil, err
	}
	item := toItem(p)
	return &item, nil
}

func (s *Service) Delete(id, userID int64, roles []string) error {
	var p models.Party
	if err := s.db.First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.ErrNotFound
		}
		return err
	}
	if err := access.EnsureCaseWrite(s.db, p.CaseID, userID, roles); err != nil {
		return err
	}
	return s.db.Delete(&p).Error
}

func toItem(p models.Party) Item {
	return Item{
		ID: p.ID, CaseID: p.CaseID, Name: p.Name, PartyType: p.PartyType, EntityType: p.EntityType,
		Phone: p.Phone, Email: p.Email, IDNumber: p.IDNumber, Address: p.Address,
		Representative: p.Representative, Notes: p.Notes,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
	}
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context)    { h.withCaseID(c, h.service.List) }
func (h *Handler) Create(c *gin.Context)  { h.withCaseBody(c, h.service.Create) }
func (h *Handler) Update(c *gin.Context)  { h.withIDBody(c, h.service.Update) }
func (h *Handler) Delete(c *gin.Context)  { h.withID(c, h.service.Delete) }

func (h *Handler) withCaseID(c *gin.Context, fn func(int64, int64, []string) ([]Item, error)) {
	caseID, uid, roles, ok := parseCase(c)
	if !ok {
		return
	}
	result, err := fn(caseID, uid, roles)
	if err != nil {
		handleErr(c, err)
		return
	}
	okResp(c, result)
}

func (h *Handler) withCaseBody(c *gin.Context, fn func(int64, int64, []string, UpsertRequest) (*Item, error)) {
	caseID, uid, roles, ok := parseCase(c)
	if !ok {
		return
	}
	var req UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badReq(c)
		return
	}
	result, err := fn(caseID, uid, roles, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	okResp(c, result)
}

func (h *Handler) withIDBody(c *gin.Context, fn func(int64, int64, []string, UpsertRequest) (*Item, error)) {
	id, uid, roles, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badReq(c)
		return
	}
	result, err := fn(id, uid, roles, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	okResp(c, result)
}

func (h *Handler) withID(c *gin.Context, fn func(int64, int64, []string) error) {
	id, uid, roles, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := fn(id, uid, roles); err != nil {
		handleErr(c, err)
		return
	}
	okResp(c, gin.H{"status": "ok"})
}

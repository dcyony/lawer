package user

import (
	"errors"
	"strings"

	"lawer/backend/internal/audit"
	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
	"lawer/backend/pkg/pagination"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db    *gorm.DB
	audit *audit.Service
}

func NewService(db *gorm.DB, auditService *audit.Service) *Service {
	return &Service{db: db, audit: auditService}
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   string
	Role     string
}

type CreateRequest struct {
	Name     string   `json:"name" binding:"required,min=1,max=64"`
	Email    string   `json:"email" binding:"required,email"`
	Phone    *string  `json:"phone"`
	Password string   `json:"password" binding:"required,min=8"`
	Roles    []string `json:"roles" binding:"required,min=1"`
}

type UpdateRequest struct {
	Name   string   `json:"name" binding:"required,min=1,max=64"`
	Phone  *string  `json:"phone"`
	Status string   `json:"status" binding:"required,oneof=active disabled"`
	Roles  []string `json:"roles" binding:"required,min=1"`
}

type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type UserItem struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Phone       *string  `json:"phone,omitempty"`
	Status      string   `json:"status"`
	Roles       []string `json:"roles"`
	LastLoginAt *string  `json:"last_login_at,omitempty"`
	CreatedAt   string   `json:"created_at"`
}

func (s *Service) List(q ListQuery) (pagination.Result[UserItem], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.User{}).Preload("Roles")
	if q.Keyword != "" {
		kw := "%" + strings.TrimSpace(q.Keyword) + "%"
		query = query.Where("name ilike ? or email ilike ?", kw, kw)
	}
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}
	if q.Role != "" {
		query = query.Joins("join user_roles ur on ur.user_id = users.id").
			Joins("join roles r on r.id = ur.role_id").
			Where("r.code = ?", q.Role)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[UserItem]{}, err
	}

	var users []models.User
	if err := query.Order("id desc").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&users).Error; err != nil {
		return pagination.Result[UserItem]{}, err
	}

	items := make([]UserItem, 0, len(users))
	for _, user := range users {
		items = append(items, toUserItem(user))
	}
	return pagination.Result[UserItem]{
		Items:    items,
		Page:     p.Page,
		PageSize: p.PageSize,
		Total:    int(total),
	}, nil
}

func (s *Service) Get(id int64) (*UserItem, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	item := toUserItem(user)
	return &item, nil
}

func (s *Service) Create(c *gin.Context, actorID int64, req CreateRequest) (*UserItem, error) {
	var existing int64
	if err := s.db.Model(&models.User{}).Where("email = ?", req.Email).Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, apperr.ErrConflict
	}

	roles, err := s.loadRoles(req.Roles)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: string(hash),
		Status:       models.UserStatusActive,
		Roles:        roles,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	uid := user.ID
	if err := s.audit.Log(c, &actorID, "user.create", "user", &uid, map[string]any{"email": user.Email}); err != nil {
		return nil, err
	}
	item := toUserItem(user)
	return &item, nil
}

func (s *Service) Update(c *gin.Context, actorID, id int64, req UpdateRequest) (*UserItem, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}

	if req.Status == models.UserStatusDisabled && id == actorID {
		return nil, apperr.ErrBadRequest
	}

	wasAdmin := userHasRole(user.Roles, models.RoleAdmin)
	willBeAdmin := containsRole(req.Roles, models.RoleAdmin) && req.Status == models.UserStatusActive
	if wasAdmin && id == actorID && !containsRole(req.Roles, models.RoleAdmin) {
		return nil, apperr.ErrBadRequest
	}
	if wasAdmin && !willBeAdmin {
		count, err := s.countActiveAdmins(id)
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, apperr.ErrBadRequest
		}
	}

	roles, err := s.loadRoles(req.Roles)
	if err != nil {
		return nil, err
	}

	user.Name = req.Name
	user.Phone = req.Phone
	user.Status = req.Status
	if err := s.db.Model(&user).Updates(map[string]any{
		"name":   user.Name,
		"phone":  user.Phone,
		"status": user.Status,
	}).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&user).Association("Roles").Replace(roles); err != nil {
		return nil, err
	}
	user.Roles = roles

	uid := user.ID
	action := "user.update"
	if req.Status == models.UserStatusDisabled {
		action = "user.disable"
	}
	if err := s.audit.Log(c, &actorID, action, "user", &uid, map[string]any{"status": req.Status}); err != nil {
		return nil, err
	}

	item := toUserItem(user)
	return &item, nil
}

func (s *Service) ResetPassword(c *gin.Context, actorID, id int64, req ResetPasswordRequest) error {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.ErrNotFound
		}
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.db.Model(&user).Update("password_hash", string(hash)).Error; err != nil {
		return err
	}
	uid := user.ID
	return s.audit.Log(c, &actorID, "user.reset_password", "user", &uid, nil)
}

func (s *Service) loadRoles(codes []string) ([]models.Role, error) {
	allowed := map[string]struct{}{
		models.RoleAdmin:         {},
		models.RoleLawyer:        {},
		models.RoleAssistant:     {},
		models.RolePartnerLawyer: {},
	}
	for _, code := range codes {
		if _, ok := allowed[code]; !ok {
			return nil, apperr.ErrBadRequest
		}
	}
	var roles []models.Role
	if err := s.db.Where("code in ?", codes).Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) != len(codes) {
		return nil, apperr.ErrBadRequest
	}
	return roles, nil
}

func (s *Service) countActiveAdmins(excludeID int64) (int64, error) {
	var count int64
	q := s.db.Model(&models.User{}).
		Joins("join user_roles ur on ur.user_id = users.id").
		Joins("join roles r on r.id = ur.role_id").
		Where("r.code = ? and users.status = ?", models.RoleAdmin, models.UserStatusActive)
	if excludeID > 0 {
		q = q.Where("users.id <> ?", excludeID)
	}
	err := q.Count(&count).Error
	return count, err
}

func userHasRole(roles []models.Role, code string) bool {
	for _, role := range roles {
		if role.Code == code {
			return true
		}
	}
	return false
}

func containsRole(codes []string, code string) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

func toUserItem(user models.User) UserItem {
	item := UserItem{
		ID:     user.ID,
		Name:   user.Name,
		Email:  user.Email,
		Phone:  user.Phone,
		Status: user.Status,
		Roles:  roleCodes(user.Roles),
	}
	if user.LastLoginAt != nil {
		formatted := user.LastLoginAt.Format(timeRFC3339)
		item.LastLoginAt = &formatted
	}
	item.CreatedAt = user.CreatedAt.Format(timeRFC3339)
	return item
}

func roleCodes(roles []models.Role) []string {
	codes := make([]string, 0, len(roles))
	for _, role := range roles {
		codes = append(codes, role.Code)
	}
	return codes
}

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"

package auth

import (
	"errors"
	"time"

	"law-project/backend/internal/audit"
	"law-project/backend/internal/models"
	jwtpkg "law-project/backend/pkg/jwt"
	"law-project/backend/pkg/apperr"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db         *gorm.DB
	jwtManager *jwtpkg.Manager
	audit      *audit.Service
}

func NewService(db *gorm.DB, jwtManager *jwtpkg.Manager, auditService *audit.Service) *Service {
	return &Service{db: db, jwtManager: jwtManager, audit: auditService}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LoginResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         UserProfile `json:"user"`
}

type UserProfile struct {
	ID    int64    `json:"id"`
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Roles []string `json:"roles"`
}

func (s *Service) Login(c *gin.Context, req LoginRequest) (*LoginResponse, error) {
	var user models.User
	if err := s.db.Preload("Roles").Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrUnauthorized
		}
		return nil, err
	}
	if user.Status == models.UserStatusDisabled {
		return nil, apperr.ErrForbidden
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperr.ErrUnauthorized
	}

	roles := roleCodes(user.Roles)
	accessToken, expiresIn, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, roles)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Email, roles)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user.LastLoginAt = &now
	if err := s.db.Model(&user).Update("last_login_at", now).Error; err != nil {
		return nil, err
	}

	uid := user.ID
	if err := s.audit.Log(c, &uid, "auth.login", "user", &uid, map[string]string{"email": user.Email}); err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: UserProfile{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Roles: roles,
		},
	}, nil
}

func (s *Service) Refresh(req RefreshRequest) (*LoginResponse, error) {
	claims, err := s.jwtManager.Parse(req.RefreshToken)
	if err != nil {
		return nil, apperr.ErrUnauthorized
	}

	var user models.User
	if err := s.db.Preload("Roles").First(&user, claims.UserID).Error; err != nil {
		return nil, apperr.ErrUnauthorized
	}
	if user.Status == models.UserStatusDisabled {
		return nil, apperr.ErrForbidden
	}

	roles := roleCodes(user.Roles)
	accessToken, expiresIn, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, roles)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Email, roles)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: UserProfile{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Roles: roles,
		},
	}, nil
}

func (s *Service) Logout(c *gin.Context, userID int64) error {
	uid := userID
	return s.audit.Log(c, &uid, "auth.logout", "user", &uid, nil)
}

func (s *Service) Me(userID int64) (*UserProfile, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	return &UserProfile{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Roles: roleCodes(user.Roles),
	}, nil
}

func roleCodes(roles []models.Role) []string {
	codes := make([]string, 0, len(roles))
	for _, role := range roles {
		codes = append(codes, role.Code)
	}
	return codes
}

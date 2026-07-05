package audit

import (
	"encoding/json"

	"law-project/backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Log(c *gin.Context, userID *int64, action, resourceType string, resourceID *int64, detail any) error {
	var detailBytes []byte
	if detail != nil {
		var err error
		detailBytes, err = json.Marshal(detail)
		if err != nil {
			return err
		}
	}

	var ip, ua *string
	if c != nil {
		clientIP := c.ClientIP()
		ip = &clientIP
		userAgent := c.GetHeader("User-Agent")
		ua = &userAgent
	}

	entry := models.AuditLog{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IP:           ip,
		UserAgent:    ua,
		Detail:       detailBytes,
	}
	return s.db.Create(&entry).Error
}

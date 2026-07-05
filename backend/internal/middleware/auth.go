package middleware

import (
	"strings"

	"law-project/backend/internal/models"
	jwtpkg "law-project/backend/pkg/jwt"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey    = "userID"
	ContextUserEmailKey = "userEmail"
	ContextUserRolesKey = "userRoles"
)

func Auth(jwtManager *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apperr.HTTPStatus(apperr.CodeUnauthorized), apperr.CodeUnauthorized, "missing token", nil)
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := jwtManager.Parse(token)
		if err != nil {
			response.Error(c, apperr.HTTPStatus(apperr.CodeUnauthorized), apperr.CodeUnauthorized, "invalid token", nil)
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUserEmailKey, claims.Email)
		c.Set(ContextUserRolesKey, claims.Roles)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		userRoles, ok := c.Get(ContextUserRolesKey)
		if !ok {
			response.Error(c, apperr.HTTPStatus(apperr.CodeForbidden), apperr.CodeForbidden, "forbidden", nil)
			c.Abort()
			return
		}
		roleList, ok := userRoles.([]string)
		if !ok {
			response.Error(c, apperr.HTTPStatus(apperr.CodeForbidden), apperr.CodeForbidden, "forbidden", nil)
			c.Abort()
			return
		}
		for _, role := range roleList {
			if _, exists := allowed[role]; exists {
				c.Next()
				return
			}
		}
		response.Error(c, apperr.HTTPStatus(apperr.CodeForbidden), apperr.CodeForbidden, "forbidden", nil)
		c.Abort()
	}
}

func GetUserID(c *gin.Context) int64 {
	value, _ := c.Get(ContextUserIDKey)
	id, _ := value.(int64)
	return id
}

func GetUserRoles(c *gin.Context) []string {
	value, _ := c.Get(ContextUserRolesKey)
	roles, _ := value.([]string)
	return roles
}

func IsAdmin(c *gin.Context) bool {
	return models.UserIsAdmin(GetUserRoles(c))
}

func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	code := apperr.CodeFromError(err)
	response.Error(c, apperr.HTTPStatus(code), code, apperr.MessageFromError(err), nil)
}

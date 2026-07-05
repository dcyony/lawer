package document

import (
	"law-project/backend/internal/middleware"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func uid(c *gin.Context) int64              { return middleware.GetUserID(c) }
func roles(c *gin.Context) []string          { return middleware.GetUserRoles(c) }
func handle(c *gin.Context, err error)       { middleware.HandleError(c, err) }
func bad(c *gin.Context)                     { response.Error(c, 400, apperr.CodeBadRequest, "invalid request", nil) }
func ok(c *gin.Context, data any)            { response.OK(c, data) }

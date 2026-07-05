package party

import (
	"strconv"

	"law-project/backend/internal/middleware"
	"law-project/backend/pkg/apperr"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func parseCase(c *gin.Context) (int64, int64, []string, bool) {
	caseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, 40001, "invalid case id", nil)
		return 0, 0, nil, false
	}
	return caseID, middleware.GetUserID(c), middleware.GetUserRoles(c), true
}

func parseIDParam(c *gin.Context, key string) (int64, int64, []string, bool) {
	id, err := strconv.ParseInt(c.Param(key), 10, 64)
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return 0, 0, nil, false
	}
	return id, middleware.GetUserID(c), middleware.GetUserRoles(c), true
}

func handleErr(c *gin.Context, err error) {
	if err != nil {
		middleware.HandleError(c, err)
	}
}

func badReq(c *gin.Context) { response.Error(c, 400, apperr.CodeBadRequest, "invalid request", nil) }
func okResp(c *gin.Context, data any) { response.OK(c, data) }

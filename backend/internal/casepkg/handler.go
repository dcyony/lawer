package casepkg

import (
	"strconv"

	"law-project/backend/internal/middleware"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	leadLawyerID, _ := strconv.ParseInt(c.Query("lead_lawyer_id"), 10, 64)
	clientID, _ := strconv.ParseInt(c.Query("client_id"), 10, 64)
	result, err := h.service.List(ListQuery{
		Page: page, PageSize: pageSize, Keyword: c.Query("keyword"), Status: c.Query("status"),
		CaseType: c.Query("case_type"), LeadLawyerID: leadLawyerID, ClientID: clientID,
		TrialDateFrom: c.Query("trial_date_from"), TrialDateTo: c.Query("trial_date_to"),
		UserID: middleware.GetUserID(c), Roles: middleware.GetUserRoles(c),
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Get(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.GetDetail(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Create(c, middleware.GetUserID(c), req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Update(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Update(c, caseID, middleware.GetUserID(c), middleware.GetUserRoles(c), req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Delete(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	if err := h.service.Delete(c, caseID, middleware.GetUserID(c), middleware.GetUserRoles(c)); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func (h *Handler) ListMembers(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.ListMembers(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) AddMember(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req MemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.AddMember(c, caseID, middleware.GetUserID(c), middleware.GetUserRoles(c), req)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) UpdateMember(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	memberUserID, err := parseID(c.Param("userId"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid user id", nil)
		return
	}
	var req MemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	if err := h.service.UpdateMember(c, caseID, memberUserID, middleware.GetUserID(c), middleware.GetUserRoles(c), req); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func (h *Handler) RemoveMember(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	memberUserID, err := parseID(c.Param("userId"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid user id", nil)
		return
	}
	if err := h.service.RemoveMember(c, caseID, memberUserID, middleware.GetUserID(c), middleware.GetUserRoles(c)); err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}

func parseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

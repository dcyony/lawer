package casepkg

import (
	"io"
	"net/http"
	"strconv"

	"lawer/backend/internal/middleware"
	"lawer/backend/pkg/response"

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
	debtorID, _ := strconv.ParseInt(c.Query("debtor_id"), 10, 64)
	importBatchID, _ := strconv.ParseInt(c.Query("import_batch_id"), 10, 64)
	result, err := h.service.List(ListQuery{
		Page: page, PageSize: pageSize, Keyword: c.Query("keyword"), Status: c.Query("status"),
		CaseType: c.Query("case_type"), LeadLawyerID: leadLawyerID, DebtorID: debtorID,
		ImportBatchID: importBatchID, Source: c.Query("source"),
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

func (h *Handler) ImportPreview(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, 400, 40001, "file required", nil)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		response.Error(c, 400, 40001, "read file failed", nil)
		return
	}
	result, err := h.service.PreviewImportFromExcel(data)
	if err != nil {
		response.Error(c, 400, 40001, err.Error(), nil)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Import(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, 400, 40001, "file required", nil)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		response.Error(c, 400, 40001, "read file failed", nil)
		return
	}
	result, err := h.service.ImportFromExcel(c, data, header.Filename, middleware.GetUserID(c))
	if err != nil {
		response.Error(c, 400, 40001, err.Error(), nil)
		return
	}
	response.OK(c, result)
}

func (h *Handler) ImportTemplate(c *gin.Context) {
	data, err := h.service.GenerateImportTemplate()
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="case-import-template.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (h *Handler) ListImportBatches(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, total, err := h.service.ListImportBatches(page, pageSize)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"items": items, "page": page, "page_size": pageSize, "total": total})
}

func (h *Handler) BatchClose(c *gin.Context) {
	var req BatchCloseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.BatchClose(c, req.CaseIDs, middleware.GetUserID(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) BatchAssign(c *gin.Context) {
	var req BatchAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.BatchAssign(c, req.CaseIDs, req.AssistantID, req.LeadLawyerID, middleware.GetUserID(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Transition(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req TransitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.Transition(c, caseID, req, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) ListCommunications(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.ListCommunications(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"items": result})
}

func (h *Handler) CreateCommunication(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req CreateCommunicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.CreateCommunication(c, caseID, req, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) ListMediations(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.ListMediations(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"items": result})
}

func (h *Handler) ListRepaymentPlans(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.ListRepaymentPlans(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"items": result})
}

func (h *Handler) CreateRepaymentPlan(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req CreateRepaymentPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.CreateRepaymentPlan(c, caseID, req, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) RecordInstallmentPayment(c *gin.Context) {
	installmentID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	var req RecordPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, 40001, "invalid request", nil)
		return
	}
	result, err := h.service.RecordInstallmentPayment(c, installmentID, req, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) ListEnforcements(c *gin.Context) {
	caseID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, 400, 40001, "invalid id", nil)
		return
	}
	result, err := h.service.ListEnforcements(caseID, middleware.GetUserID(c), middleware.GetUserRoles(c))
	if err != nil {
		middleware.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"items": result})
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

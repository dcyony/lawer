package casepkg

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"lawer/backend/internal/access"
	"lawer/backend/internal/audit"
	"lawer/backend/internal/models"
	"lawer/backend/pkg/apperr"
	"lawer/backend/pkg/pagination"

	"github.com/gin-gonic/gin"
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
	Page          int
	PageSize      int
	Keyword       string
	Status        string
	CaseType      string
	LeadLawyerID  int64
	DebtorID      int64
	ImportBatchID int64
	Source        string
	TrialDateFrom string
	TrialDateTo   string
	UserID        int64
	Roles         []string
}

type CreateRequest struct {
	CaseNo           string             `json:"case_no"`
	CourtCaseNo      *string            `json:"court_case_no"`
	Title            string             `json:"title" binding:"required,min=1,max=255"`
	CaseType         string             `json:"case_type" binding:"required"`
	CauseOfAction    *string            `json:"cause_of_action"`
	Status           string             `json:"status"`
	CourtName        *string            `json:"court_name"`
	JudgeName        *string            `json:"judge_name"`
	FilingDate       *string            `json:"filing_date"`
	TrialDate        *string            `json:"trial_date"`
	LeadLawyerID     *int64             `json:"lead_lawyer_id"`
	DebtorID         *int64             `json:"debtor_id"`
	DebtorNo         *string            `json:"debtor_no"`
	DebtorName       string             `json:"debtor_name"`
	ProxyStage       *string            `json:"proxy_stage"`
	EntrustedAt      *string            `json:"entrusted_at"`
	OverdueDays      *int               `json:"overdue_days"`
	BaseAgencyFee    *float64           `json:"base_agency_fee"`
	AgencyFeeRate    *AgencyFeeRateInput `json:"agency_fee_rate"`
	ProxyLawyerName  *string            `json:"proxy_lawyer_name"`
	ProxyLawyerPhone *string            `json:"proxy_lawyer_phone"`
	Description      *string            `json:"description"`
}

type UpdateRequest struct {
	CourtCaseNo   *string `json:"court_case_no"`
	Title         string  `json:"title" binding:"required,min=1,max=255"`
	CaseType      string  `json:"case_type" binding:"required"`
	CauseOfAction *string `json:"cause_of_action"`
	Status        string  `json:"status"`
	CourtName     *string `json:"court_name"`
	JudgeName     *string `json:"judge_name"`
	FilingDate    *string `json:"filing_date"`
	TrialDate     *string `json:"trial_date"`
	LeadLawyerID  *int64  `json:"lead_lawyer_id"`
	DebtorID      *int64  `json:"debtor_id"`
	Description   *string `json:"description"`
}

type MemberRequest struct {
	UserID int64  `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

type MemberRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

type CaseItem struct {
	ID                int64             `json:"id"`
	CaseNo            string            `json:"case_no"`
	CourtCaseNo       *string           `json:"court_case_no,omitempty"`
	Title             string            `json:"title"`
	CaseType          string            `json:"case_type"`
	CauseOfAction     *string           `json:"cause_of_action,omitempty"`
	Status            string            `json:"status"`
	Source            string            `json:"source"`
	ProxyStage        *string           `json:"proxy_stage,omitempty"`
	EntrustedAt       *string           `json:"entrusted_at,omitempty"`
	OverdueDays       *int              `json:"overdue_days,omitempty"`
	BaseAgencyFee     *float64          `json:"base_agency_fee,omitempty"`
	AgencyFeeRate     *float64          `json:"agency_fee_rate,omitempty"`
	ProxyLawyerName   *string           `json:"proxy_lawyer_name,omitempty"`
	ProxyLawyerPhone  *string           `json:"proxy_lawyer_phone,omitempty"`
	Debtor            *DebtorBrief      `json:"debtor,omitempty"`
	CourtName         *string           `json:"court_name,omitempty"`
	JudgeName         *string           `json:"judge_name,omitempty"`
	FilingDate        *string           `json:"filing_date,omitempty"`
	TrialDate         *string           `json:"trial_date,omitempty"`
	ClosedAt          *string           `json:"closed_at,omitempty"`
	LeadLawyer        *UserBrief        `json:"lead_lawyer,omitempty"`
	ImportBatch       *ImportBatchBrief `json:"import_batch,omitempty"`
	AssignedAssistant *UserBrief        `json:"assigned_assistant,omitempty"`
	Description       *string           `json:"description,omitempty"`
	CreatedAt         string            `json:"created_at"`
}

type SimpleUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SimpleDebtor struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CaseDetail struct {
	CaseItem
	AvailableActions []string       `json:"available_actions"`
	Members          []MemberItem   `json:"members"`
	Parties          []PartyItem    `json:"parties"`
	Tasks            []TaskSummary  `json:"recent_tasks"`
	Documents        []DocumentItem `json:"recent_documents"`
	Events           []EventItem    `json:"recent_events"`
}

type MemberItem struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Role      string      `json:"role"`
	CreatedAt string      `json:"created_at"`
	User      *SimpleUser `json:"user,omitempty"`
}

type PartyItem struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	PartyType    string  `json:"party_type"`
	EntityType   string  `json:"entity_type"`
	Phone        *string `json:"phone,omitempty"`
	CreditStatus string  `json:"credit_status"`
}

type TaskSummary struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Status   string  `json:"status"`
	Priority string  `json:"priority"`
	DueAt    *string `json:"due_at,omitempty"`
}

type DocumentItem struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	DocumentType string `json:"document_type"`
	OriginalName string `json:"original_name"`
	SizeBytes    int64  `json:"size_bytes"`
	CreatedAt    string `json:"created_at"`
}

type EventItem struct {
	ID         int64   `json:"id"`
	EventType  string  `json:"event_type"`
	Title      string  `json:"title"`
	Content    *string `json:"content,omitempty"`
	OccurredAt string  `json:"occurred_at"`
}

func (s *Service) List(q ListQuery) (pagination.Result[CaseItem], error) {
	p := pagination.Normalize(q.Page, q.PageSize)
	query := s.db.Model(&models.Case{}).
		Preload("LeadLawyer").
		Preload("Debtor").
		Preload("ImportBatch").
		Preload("Parties").
		Preload("Members", func(tx *gorm.DB) *gorm.DB {
			return tx.Preload("User")
		})
	query = applyCaseScope(query, q.UserID, q.Roles)
	if q.Keyword != "" {
		kw := "%" + strings.TrimSpace(q.Keyword) + "%"
		query = query.Where("title ilike ? or case_no ilike ? or court_case_no ilike ?", kw, kw, kw)
	}
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}
	if q.CaseType != "" {
		query = query.Where("case_type = ?", q.CaseType)
	}
	if q.LeadLawyerID > 0 {
		query = query.Where("lead_lawyer_id = ?", q.LeadLawyerID)
	}
	if q.DebtorID > 0 {
		query = query.Where("debtor_id = ?", q.DebtorID)
	}
	if q.ImportBatchID > 0 {
		query = query.Where("import_batch_id = ?", q.ImportBatchID)
	}
	if q.Source != "" {
		query = query.Where("source = ?", q.Source)
	}
	if q.TrialDateFrom != "" {
		query = query.Where("trial_date >= ?", q.TrialDateFrom)
	}
	if q.TrialDateTo != "" {
		query = query.Where("trial_date <= ?", q.TrialDateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return pagination.Result[CaseItem]{}, err
	}

	var cases []models.Case
	if err := query.Order("created_at desc").Offset(pagination.Offset(p)).Limit(p.PageSize).Find(&cases).Error; err != nil {
		return pagination.Result[CaseItem]{}, err
	}

	items := make([]CaseItem, 0, len(cases))
	for _, item := range cases {
		items = append(items, toCaseItem(item))
	}
	return pagination.Result[CaseItem]{
		Items:    items,
		Page:     p.Page,
		PageSize: p.PageSize,
		Total:    int(total),
	}, nil
}

func (s *Service) GetDetail(caseID, userID int64, roles []string) (*CaseDetail, error) {
	if err := s.ensureCaseAccess(caseID, userID, roles); err != nil {
		return nil, err
	}
	var c models.Case
	if err := s.db.Preload("LeadLawyer").Preload("Debtor").Preload("ImportBatch").
		Preload("Parties").Preload("Members.User").First(&c, caseID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}

	s.syncInstallmentOverdue(caseID)
	detail := &CaseDetail{
		CaseItem:         toCaseItem(c),
		AvailableActions: availableTransitions(c.Status, roles),
	}

	var members []models.CaseMember
	if err := s.db.Preload("User").Where("case_id = ?", caseID).Find(&members).Error; err != nil {
		return nil, err
	}
	detail.Members = make([]MemberItem, 0, len(members))
	for _, m := range members {
		item := MemberItem{
			ID:        m.ID,
			UserID:    m.UserID,
			Role:      m.Role,
			CreatedAt: m.CreatedAt.Format(timeRFC3339),
		}
		if m.User != nil {
			item.User = &SimpleUser{ID: m.User.ID, Name: m.User.Name}
		}
		detail.Members = append(detail.Members, item)
	}

	var parties []models.Party
	if c.Debtor != nil {
		credit := c.Debtor.CreditStatus
		if credit == "" {
			credit = models.DebtorCreditNormal
		}
		detail.Parties = []PartyItem{{
			ID:           c.Debtor.ID,
			Name:         c.Debtor.Name,
			PartyType:    "defendant",
			EntityType:   models.DebtorEntityType(c.Debtor.DebtorType),
			Phone:        c.Debtor.Phone,
			CreditStatus: credit,
		}}
	} else if err := s.db.Where("case_id = ?", caseID).Order("id asc").Limit(10).Find(&parties).Error; err != nil {
		return nil, err
	} else {
		detail.Parties = make([]PartyItem, 0, len(parties))
		for _, p := range parties {
			credit := p.CreditStatus
			if credit == "" {
				credit = models.PartyCreditNormal
			}
			detail.Parties = append(detail.Parties, PartyItem{
				ID: p.ID, Name: p.Name, PartyType: p.PartyType, EntityType: p.EntityType,
				Phone: p.Phone, CreditStatus: credit,
			})
		}
	}

	var tasks []models.Task
	if err := s.db.Where("case_id = ?", caseID).Order("due_at asc nulls last").Limit(5).Find(&tasks).Error; err != nil {
		return nil, err
	}
	detail.Tasks = make([]TaskSummary, 0, len(tasks))
	for _, t := range tasks {
		item := TaskSummary{ID: t.ID, Title: t.Title, Status: t.Status, Priority: t.Priority}
		if t.DueAt != nil {
			formatted := t.DueAt.Format(timeRFC3339)
			item.DueAt = &formatted
		}
		detail.Tasks = append(detail.Tasks, item)
	}

	var docs []models.Document
	if err := s.db.Where("case_id = ?", caseID).Order("created_at desc").Limit(5).Find(&docs).Error; err != nil {
		return nil, err
	}
	detail.Documents = make([]DocumentItem, 0, len(docs))
	for _, d := range docs {
		detail.Documents = append(detail.Documents, DocumentItem{
			ID: d.ID, Title: d.Title, DocumentType: d.DocumentType,
			OriginalName: d.OriginalName, SizeBytes: d.SizeBytes,
			CreatedAt: d.CreatedAt.Format(timeRFC3339),
		})
	}

	var events []models.CaseEvent
	if err := s.db.Where("case_id = ?", caseID).Order("occurred_at desc").Limit(10).Find(&events).Error; err != nil {
		return nil, err
	}
	detail.Events = make([]EventItem, 0, len(events))
	for _, e := range events {
		detail.Events = append(detail.Events, EventItem{
			ID: e.ID, EventType: e.EventType, Title: e.Title,
			Content: e.Content, OccurredAt: e.OccurredAt.Format(timeRFC3339),
		})
	}

	return detail, nil
}

func (s *Service) Create(c *gin.Context, userID int64, req CreateRequest) (*CaseItem, error) {
	caseNo := strings.TrimSpace(req.CaseNo)
	if caseNo == "" {
		generated, err := s.generateCaseNo()
		if err != nil {
			return nil, err
		}
		caseNo = generated
	}

	filingDate, err := parseDate(req.FilingDate)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	trialDate, err := parseDateTime(req.TrialDate)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	entrustedAt, err := parseDate(req.EntrustedAt)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}

	status := models.CaseStatusPendingAssignment
	if strings.TrimSpace(req.Status) != "" {
		status = models.NormalizeCaseStatus(req.Status)
		if !models.IsValidCaseStatus(status) {
			return nil, apperr.ErrBadRequest
		}
	}

	item := models.Case{
		CaseNo:           caseNo,
		CourtCaseNo:      req.CourtCaseNo,
		Title:            req.Title,
		CaseType:         req.CaseType,
		CauseOfAction:    req.CauseOfAction,
		Status:           status,
		Source:           models.CaseSourceManual,
		CourtName:        req.CourtName,
		JudgeName:        req.JudgeName,
		FilingDate:       filingDate,
		TrialDate:        trialDate,
		LeadLawyerID:     req.LeadLawyerID,
		DebtorID:         req.DebtorID,
		ProxyStage:       req.ProxyStage,
		EntrustedAt:      entrustedAt,
		OverdueDays:      req.OverdueDays,
		BaseAgencyFee:    req.BaseAgencyFee,
		ProxyLawyerName:  req.ProxyLawyerName,
		ProxyLawyerPhone: req.ProxyLawyerPhone,
		Description:      req.Description,
		CreatedBy:        userID,
		UpdatedBy:        userID,
	}
	if req.AgencyFeeRate != nil {
		item.AgencyFeeRate = req.AgencyFeeRate.Value
	}

	debtorName := strings.TrimSpace(req.DebtorName)
	debtorNo := ""
	if req.DebtorNo != nil {
		debtorNo = models.NormalizeDebtorNo(*req.DebtorNo)
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if debtorNo != "" && item.DebtorID == nil {
			debtor, err := s.findDebtorByNo(tx, debtorNo)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					name := debtorName
					if name == "" {
						name = fmt.Sprintf("债务人-%s", debtorNo)
					}
					debtor, err = s.createDebtor(tx, debtorNo, name, models.DebtorTypeIndividual, userID)
					if err != nil {
						return err
					}
				} else {
					return err
				}
			}
			item.DebtorID = &debtor.ID
			if debtorName == "" {
				debtorName = debtor.Name
			}
		}

		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		member := models.CaseMember{
			CaseID: item.ID, UserID: userID, Role: "lead_lawyer", CreatedBy: userID,
		}
		if req.LeadLawyerID != nil && *req.LeadLawyerID != userID {
			member.UserID = *req.LeadLawyerID
			member.Role = "lead_lawyer"
			if err := tx.Create(&member).Error; err != nil {
				return err
			}
			assistant := models.CaseMember{CaseID: item.ID, UserID: userID, Role: "member_lawyer", CreatedBy: userID}
			return tx.Create(&assistant).Error
		}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}
		event := models.CaseEvent{
			CaseID: item.ID, EventType: "case.created", Title: "????",
			Content: strPtr(fmt.Sprintf("?????%s", item.Title)), OccurredAt: time.Now(), CreatedBy: userID,
		}
		return tx.Create(&event).Error
	})
	if err != nil {
		return nil, err
	}

	rid := item.ID
	if err := s.audit.Log(c, &userID, "case.create", "case", &rid, map[string]any{"case_no": item.CaseNo}); err != nil {
		return nil, err
	}

	if err := s.db.Preload("LeadLawyer").Preload("Debtor").First(&item, item.ID).Error; err != nil {
		return nil, err
	}
	result := toCaseItem(item)
	return &result, nil
}

func (s *Service) Update(c *gin.Context, caseID, userID int64, roles []string, req UpdateRequest) (*CaseItem, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}

	var item models.Case
	if err := s.db.First(&item, caseID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}

	targetStatus := models.NormalizeCaseStatus(req.Status)
	if err := models.ValidateCaseStatusTransition(item.Status, targetStatus); err != nil {
		return nil, apperr.ErrBadRequest
	}

	filingDate, err := parseDate(req.FilingDate)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}
	trialDate, err := parseDateTime(req.TrialDate)
	if err != nil {
		return nil, apperr.ErrBadRequest
	}

	oldStatus := item.Status
	item.CourtCaseNo = req.CourtCaseNo
	item.Title = req.Title
	item.CaseType = req.CaseType
	item.CauseOfAction = req.CauseOfAction
	item.Status = targetStatus
	item.CourtName = req.CourtName
	item.JudgeName = req.JudgeName
	item.FilingDate = filingDate
	item.TrialDate = trialDate
	item.LeadLawyerID = req.LeadLawyerID
	item.DebtorID = req.DebtorID
	item.Description = req.Description
	item.UpdatedBy = userID
	if models.IsClosedCaseStatus(targetStatus) {
		now := time.Now()
		item.ClosedAt = &now
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&item).Error; err != nil {
			return err
		}
		if oldStatus != targetStatus {
			event := models.CaseEvent{
				CaseID: item.ID, EventType: "case.status_change",
				Title: fmt.Sprintf("?????%s -> %s", oldStatus, targetStatus),
				Content: strPtr(fmt.Sprintf("????? %s ??? %s", oldStatus, targetStatus)),
				OccurredAt: time.Now(), CreatedBy: userID,
			}
			if err := tx.Create(&event).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	rid := item.ID
	action := "case.update"
	if oldStatus != targetStatus {
		action = "case.status_change"
	}
	if err := s.audit.Log(c, &userID, action, "case", &rid, map[string]any{"status": targetStatus}); err != nil {
		return nil, err
	}

	if err := s.db.Preload("LeadLawyer").Preload("Debtor").Preload("ImportBatch").
		Preload("Parties").Preload("Members.User").First(&item, item.ID).Error; err != nil {
		return nil, err
	}
	result := toCaseItem(item)
	return &result, nil
}

func (s *Service) Delete(c *gin.Context, caseID, userID int64, roles []string) error {
	if !models.UserIsAdmin(roles) {
		ok, err := access.CanWriteCase(s.db, caseID, userID, roles)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.ErrForbidden
		}
	}
	result := s.db.Delete(&models.Case{}, caseID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	rid := caseID
	return s.audit.Log(c, &userID, "case.delete", "case", &rid, nil)
}

func (s *Service) ListMembers(caseID, userID int64, roles []string) ([]MemberItem, error) {
	if err := access.EnsureCaseAccess(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	var members []models.CaseMember
	if err := s.db.Preload("User").Where("case_id = ?", caseID).Find(&members).Error; err != nil {
		return nil, err
	}
	items := make([]MemberItem, 0, len(members))
	for _, m := range members {
		item := MemberItem{ID: m.ID, UserID: m.UserID, Role: m.Role, CreatedAt: m.CreatedAt.Format(timeRFC3339)}
		if m.User != nil {
			item.User = &SimpleUser{ID: m.User.ID, Name: m.User.Name}
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) AddMember(c *gin.Context, caseID, userID int64, roles []string, req MemberRequest) (*MemberItem, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	member := models.CaseMember{CaseID: caseID, UserID: req.UserID, Role: req.Role, CreatedBy: userID}
	if err := s.db.Create(&member).Error; err != nil {
		return nil, err
	}
	rid := caseID
	if err := s.audit.Log(c, &userID, "case.member_add", "case", &rid, map[string]any{"member_user_id": req.UserID}); err != nil {
		return nil, err
	}
	return &MemberItem{ID: member.ID, UserID: member.UserID, Role: member.Role, CreatedAt: member.CreatedAt.Format(timeRFC3339)}, nil
}

func (s *Service) UpdateMember(c *gin.Context, caseID, memberUserID, userID int64, roles []string, req MemberRoleRequest) error {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return err
	}
	result := s.db.Model(&models.CaseMember{}).
		Where("case_id = ? and user_id = ?", caseID, memberUserID).
		Update("role", req.Role)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	rid := caseID
	return s.audit.Log(c, &userID, "case.member_update", "case", &rid, map[string]any{"member_user_id": memberUserID, "role": req.Role})
}

func (s *Service) RemoveMember(c *gin.Context, caseID, memberUserID, userID int64, roles []string) error {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return err
	}
	result := s.db.Where("case_id = ? and user_id = ?", caseID, memberUserID).Delete(&models.CaseMember{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	rid := caseID
	return s.audit.Log(c, &userID, "case.member_remove", "case", &rid, map[string]any{"member_user_id": memberUserID})
}

func (s *Service) generateCaseNo() (string, error) {
	year := time.Now().Year()
	prefix := fmt.Sprintf("CASE-%d-", year)
	var count int64
	if err := s.db.Model(&models.Case{}).Where("case_no like ?", prefix+"%").Count(&count).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", prefix, count+1), nil
}

func toCaseItem(c models.Case) CaseItem {
	item := CaseItem{
		ID: c.ID, CaseNo: c.CaseNo, CourtCaseNo: c.CourtCaseNo, Title: c.Title,
		CaseType: c.CaseType, CauseOfAction: c.CauseOfAction, Status: c.Status,
		Source: c.Source, ProxyStage: c.ProxyStage, OverdueDays: c.OverdueDays,
		BaseAgencyFee: c.BaseAgencyFee, AgencyFeeRate: c.AgencyFeeRate,
		ProxyLawyerName: c.ProxyLawyerName, ProxyLawyerPhone: c.ProxyLawyerPhone,
		CourtName: c.CourtName, JudgeName: c.JudgeName, Description: c.Description,
		CreatedAt: c.CreatedAt.Format(timeRFC3339),
	}
	if c.EntrustedAt != nil {
		formatted := c.EntrustedAt.Format("2006-01-02")
		item.EntrustedAt = &formatted
	}
	if c.FilingDate != nil {
		formatted := c.FilingDate.Format("2006-01-02")
		item.FilingDate = &formatted
	}
	if c.TrialDate != nil {
		formatted := c.TrialDate.Format(timeRFC3339)
		item.TrialDate = &formatted
	}
	if c.ClosedAt != nil {
		formatted := c.ClosedAt.Format(timeRFC3339)
		item.ClosedAt = &formatted
	}
	if c.LeadLawyer != nil {
		item.LeadLawyer = &UserBrief{ID: c.LeadLawyer.ID, Name: c.LeadLawyer.Name}
	}
	if c.Debtor != nil {
		credit := c.Debtor.CreditStatus
		if credit == "" {
			credit = models.DebtorCreditNormal
		}
		item.Debtor = &DebtorBrief{
			ID: c.Debtor.ID, Name: c.Debtor.Name, DebtorNo: c.Debtor.DebtorNo,
			DebtorType: c.Debtor.DebtorType, CreditStatus: credit,
		}
	}
	if c.ImportBatch != nil {
		item.ImportBatch = &ImportBatchBrief{
			ID:         c.ImportBatch.ID,
			BatchNo:    c.ImportBatch.BatchNo,
			ImportedAt: c.ImportBatch.ImportedAt.Format(timeRFC3339),
		}
	}
	for _, m := range c.Members {
		if m.Role == models.CaseMemberRoleAssistant && m.User != nil {
			item.AssignedAssistant = &UserBrief{ID: m.User.ID, Name: m.User.Name}
		}
		if m.Role == models.CaseMemberRoleLeadLawyer && m.User != nil && item.LeadLawyer == nil {
			item.LeadLawyer = &UserBrief{ID: m.User.ID, Name: m.User.Name}
		}
	}
	return item
}

func parseDate(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func parseDateTime(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func strPtr(v string) *string { return &v }

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"

package casepkg

type UserBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type DebtorBrief struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	DebtorNo     *string `json:"debtor_no,omitempty"`
	DebtorType   string  `json:"debtor_type,omitempty"`
	CreditStatus string  `json:"credit_status,omitempty"`
}

type ImportBatchBrief struct {
	ID         int64  `json:"id"`
	BatchNo    string `json:"batch_no"`
	ImportedAt string `json:"imported_at"`
}

type BatchCloseRequest struct {
	CaseIDs []int64 `json:"case_ids" binding:"required,min=1"`
}

type BatchAssignRequest struct {
	CaseIDs      []int64 `json:"case_ids" binding:"required,min=1"`
	AssistantID  int64   `json:"assistant_id" binding:"required"`
	LeadLawyerID *int64  `json:"lead_lawyer_id"`
}

type BatchResult struct {
	Updated int      `json:"updated_count"`
	Errors  []string `json:"errors,omitempty"`
}

type TransitionRequest struct {
	Action          string                      `json:"action" binding:"required"`
	CourtCaseNo     *string                     `json:"court_case_no"`
	CourtName       *string                     `json:"court_name"`
	FilingDate      *string                     `json:"filing_date"`
	JudgeName       *string                     `json:"judge_name"`
	TrialDate       *string                     `json:"trial_date"`
	PartnerLawyerID *int64                      `json:"partner_lawyer_id"`
	Mediation       *MediationPayload           `json:"mediation"`
	RepaymentPlan   *CreateRepaymentPlanRequest `json:"repayment_plan"`
	Enforcement     *EnforcementPayload         `json:"enforcement"`
}

type MediationPayload struct {
	Conclusion string  `json:"conclusion"`
	MediatedAt *string `json:"mediated_at"`
}

type EnforcementPayload struct {
	EnforcementCourtCaseNo *string `json:"enforcement_court_case_no"`
	JudgeName              *string `json:"judge_name"`
	Measure                *string `json:"measure"`
	Conclusion             *string `json:"conclusion"`
}

type CreateCommunicationRequest struct {
	ContactTarget  string  `json:"contact_target" binding:"required"`
	ContactMethod  string  `json:"contact_method" binding:"required"`
	CommunicatedAt string  `json:"communicated_at" binding:"required"`
	Summary        string  `json:"summary" binding:"required"`
	Notes          *string `json:"notes"`
	Result         string  `json:"result"`
}

type CommunicationItem struct {
	ID             int64      `json:"id"`
	CaseID         int64      `json:"case_id"`
	ContactTarget  string     `json:"contact_target"`
	ContactMethod  string     `json:"contact_method"`
	CommunicatedAt string     `json:"communicated_at"`
	Summary        string     `json:"summary"`
	Notes          *string    `json:"notes,omitempty"`
	Result         string     `json:"result"`
	CreatedBy      *UserBrief `json:"created_by,omitempty"`
	CreatedAt      string     `json:"created_at"`
}

type MediationItem struct {
	ID         int64      `json:"id"`
	CaseID     int64      `json:"case_id"`
	Stage      string     `json:"stage"`
	Result     string     `json:"result"`
	Conclusion string     `json:"conclusion"`
	MediatedAt string     `json:"mediated_at"`
	PlanID     *int64     `json:"plan_id,omitempty"`
	CreatedBy  *UserBrief `json:"created_by,omitempty"`
	CreatedAt  string     `json:"created_at"`
}

type CreateRepaymentPlanRequest struct {
	Source       string                     `json:"source"`
	TotalAmount  float64                    `json:"total_amount" binding:"required"`
	StartDate    string                     `json:"start_date" binding:"required"`
	Installments []CreateInstallmentRequest `json:"installments" binding:"required,min=1"`
}

type CreateInstallmentRequest struct {
	PeriodNo int     `json:"period_no" binding:"required"`
	DueDate  string  `json:"due_date" binding:"required"`
	Amount   float64 `json:"amount" binding:"required"`
}

type RepaymentPlanItem struct {
	ID           int64             `json:"id"`
	CaseID       int64             `json:"case_id"`
	Source       string            `json:"source"`
	TotalAmount  float64           `json:"total_amount"`
	StartDate    string            `json:"start_date"`
	Status       string            `json:"status"`
	Installments []InstallmentItem `json:"installments"`
	CreatedAt    string            `json:"created_at"`
}

type InstallmentItem struct {
	ID         int64   `json:"id"`
	PlanID     int64   `json:"plan_id"`
	PeriodNo   int     `json:"period_no"`
	DueDate    string  `json:"due_date"`
	Amount     float64 `json:"amount"`
	PaidAmount float64 `json:"paid_amount"`
	Status     string  `json:"status"`
	PaidAt     *string `json:"paid_at,omitempty"`
}

type RecordPaymentRequest struct {
	PaidAmount float64 `json:"paid_amount"`
}

type EnforcementItem struct {
	ID                     int64   `json:"id"`
	CaseID                 int64   `json:"case_id"`
	EnforcementCourtCaseNo *string `json:"enforcement_court_case_no,omitempty"`
	JudgeName              *string `json:"judge_name,omitempty"`
	Measure                *string `json:"measure,omitempty"`
	Conclusion             *string `json:"conclusion,omitempty"`
	ClosedAt               *string `json:"closed_at,omitempty"`
	CreatedAt              string  `json:"created_at"`
}

type ImportDebtorSummary struct {
	Created              int `json:"debtors_created"`
	Linked               int `json:"debtors_linked"`
	NameMismatchWarnings int `json:"name_mismatch_warnings"`
	PlaceholderNames     int `json:"placeholder_names"`
}

type ImportRowResult struct {
	Row          int      `json:"row"`
	Success      bool     `json:"success"`
	CaseID       *int64   `json:"case_id,omitempty"`
	DebtorID     *int64   `json:"debtor_id,omitempty"`
	DebtorNo     string   `json:"debtor_no,omitempty"`
	DebtorName   string   `json:"debtor_name,omitempty"`
	DebtorAction string   `json:"debtor_action,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
	Error        *string  `json:"error,omitempty"`
}

type ImportPreviewRowResult struct {
	Row            int      `json:"row"`
	Valid          bool     `json:"valid"`
	DebtorNo       string   `json:"debtor_no,omitempty"`
	DebtorName     string   `json:"debtor_name,omitempty"`
	CaseType       string   `json:"case_type,omitempty"`
	DebtorAction   string   `json:"debtor_action,omitempty"`
	ExistingName   *string  `json:"existing_debtor_name,omitempty"`
	Warnings       []string `json:"warnings,omitempty"`
	Error          *string  `json:"error,omitempty"`
}

type ImportPreviewResult struct {
	TotalRows    int                      `json:"total_rows"`
	ValidRows    int                      `json:"valid_rows"`
	InvalidRows  int                      `json:"invalid_rows"`
	DebtorSummary ImportDebtorSummary     `json:"debtor_summary"`
	Results      []ImportPreviewRowResult `json:"results"`
}

type ImportResult struct {
	BatchID       int64               `json:"batch_id"`
	BatchNo       string              `json:"batch_no"`
	ImportedAt    string              `json:"imported_at"`
	TotalRows     int                 `json:"total_rows"`
	Success       int                 `json:"success_count"`
	Fail          int                 `json:"fail_count"`
	DebtorSummary ImportDebtorSummary `json:"debtor_summary"`
	Results       []ImportRowResult   `json:"results"`
}

type ImportBatchItem struct {
	ID           int64  `json:"id"`
	BatchNo      string `json:"batch_no"`
	FileName     string `json:"file_name"`
	ImportedAt   string `json:"imported_at"`
	TotalRows    int    `json:"total_rows"`
	SuccessCount int    `json:"success_count"`
	FailCount    int    `json:"fail_count"`
	ImportedBy   string `json:"imported_by_name"`
}

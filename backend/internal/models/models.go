package models

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:32;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:64" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Role) TableName() string { return "roles" }

type User struct {
	ID           int64          `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:64" json:"name"`
	Email        string         `gorm:"size:128" json:"email"`
	Phone        *string        `gorm:"size:32" json:"phone,omitempty"`
	PasswordHash string         `gorm:"size:255" json:"-"`
	Status       string         `gorm:"size:32" json:"status"`
	LastLoginAt  *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Roles        []Role         `gorm:"many2many:user_roles;joinForeignKey:UserID;joinReferences:RoleID" json:"roles,omitempty"`
}

func (User) TableName() string { return "users" }

type Debtor struct {
	ID         int64          `gorm:"primaryKey" json:"id"`
	Name       string         `gorm:"size:128" json:"name"`
	DebtorType string         `gorm:"size:32" json:"debtor_type"`
	DebtorNo   *string        `gorm:"size:64" json:"debtor_no,omitempty"`
	Phone      *string        `gorm:"size:32" json:"phone,omitempty"`
	Email      *string        `gorm:"size:128" json:"email,omitempty"`
	IDNumber   *string        `gorm:"size:64" json:"id_number,omitempty"`
	Address      *string        `gorm:"size:255" json:"address,omitempty"`
	Notes        *string        `json:"notes,omitempty"`
	CreditStatus string         `gorm:"size:32;not null;default:normal" json:"credit_status"`
	CreatedBy    int64          `json:"created_by"`
	UpdatedBy  int64          `json:"updated_by"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Debtor) TableName() string { return "debtors" }

type Case struct {
	ID               int64            `gorm:"primaryKey" json:"id"`
	CaseNo           string           `gorm:"size:64" json:"case_no"`
	CourtCaseNo      *string          `gorm:"size:128" json:"court_case_no,omitempty"`
	Title            string           `gorm:"size:255" json:"title"`
	CaseType         string           `gorm:"size:64" json:"case_type"`
	CauseOfAction    *string          `gorm:"size:128" json:"cause_of_action,omitempty"`
	Status           string           `gorm:"size:32" json:"status"`
	CourtName        *string          `gorm:"size:128" json:"court_name,omitempty"`
	JudgeName        *string          `gorm:"size:64" json:"judge_name,omitempty"`
	FilingDate       *time.Time       `gorm:"type:date" json:"filing_date,omitempty"`
	TrialDate        *time.Time       `json:"trial_date,omitempty"`
	ClosedAt         *time.Time       `json:"closed_at,omitempty"`
	LeadLawyerID     *int64           `json:"lead_lawyer_id,omitempty"`
	DebtorID         *int64           `json:"debtor_id,omitempty"`
	ImportBatchID    *int64           `json:"import_batch_id,omitempty"`
	Source           string           `gorm:"size:16;not null;default:manual" json:"source"`
	ProxyStage       *string          `gorm:"size:64" json:"proxy_stage,omitempty"`
	EntrustedAt      *time.Time       `gorm:"type:date" json:"entrusted_at,omitempty"`
	OverdueDays      *int             `json:"overdue_days,omitempty"`
	BaseAgencyFee    *float64         `gorm:"type:numeric(12,2)" json:"base_agency_fee,omitempty"`
	AgencyFeeRate    *float64         `gorm:"type:numeric(8,4)" json:"agency_fee_rate,omitempty"`
	ProxyLawyerName  *string          `gorm:"size:64" json:"proxy_lawyer_name,omitempty"`
	ProxyLawyerPhone *string          `gorm:"size:32" json:"proxy_lawyer_phone,omitempty"`
	Description      *string          `json:"description,omitempty"`
	CreatedBy        int64            `json:"created_by"`
	UpdatedBy        int64            `json:"updated_by"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	DeletedAt        gorm.DeletedAt   `gorm:"index" json:"-"`
	LeadLawyer       *User            `gorm:"foreignKey:LeadLawyerID" json:"lead_lawyer,omitempty"`
	Debtor           *Debtor          `gorm:"foreignKey:DebtorID" json:"debtor,omitempty"`
	ImportBatch      *CaseImportBatch `gorm:"foreignKey:ImportBatchID" json:"import_batch,omitempty"`
	Parties          []Party          `gorm:"foreignKey:CaseID" json:"parties,omitempty"`
	Members          []CaseMember     `gorm:"foreignKey:CaseID" json:"members,omitempty"`
}

func (Case) TableName() string { return "cases" }

type CaseMember struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	CaseID    int64     `json:"case_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `gorm:"size:32" json:"role"`
	CreatedBy int64     `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (CaseMember) TableName() string { return "case_members" }

type Party struct {
	ID             int64          `gorm:"primaryKey" json:"id"`
	CaseID         int64          `json:"case_id"`
	Name           string         `gorm:"size:128" json:"name"`
	PartyType      string         `gorm:"size:32" json:"party_type"`
	EntityType     string         `gorm:"size:32" json:"entity_type"`
	Phone          *string        `gorm:"size:32" json:"phone,omitempty"`
	Email          *string        `gorm:"size:128" json:"email,omitempty"`
	IDNumber       *string        `gorm:"size:64" json:"id_number,omitempty"`
	Address        *string        `gorm:"size:255" json:"address,omitempty"`
	Representative *string        `gorm:"size:128" json:"representative,omitempty"`
	CreditStatus   string         `gorm:"size:32;not null;default:normal" json:"credit_status"`
	Notes          *string        `json:"notes,omitempty"`
	CreatedBy      int64          `json:"created_by"`
	UpdatedBy      int64          `json:"updated_by"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Party) TableName() string { return "parties" }

type Task struct {
	ID          int64          `gorm:"primaryKey" json:"id"`
	CaseID      int64          `json:"case_id"`
	Title       string         `gorm:"size:255" json:"title"`
	Description *string        `json:"description,omitempty"`
	Status      string         `gorm:"size:32" json:"status"`
	Priority    string         `gorm:"size:32" json:"priority"`
	AssigneeID  *int64         `json:"assignee_id,omitempty"`
	DueAt       *time.Time     `json:"due_at,omitempty"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	CreatedBy   int64          `json:"created_by"`
	UpdatedBy   int64          `json:"updated_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Assignee    *User          `gorm:"foreignKey:AssigneeID" json:"assignee,omitempty"`
	Case        *Case          `gorm:"foreignKey:CaseID" json:"case,omitempty"`
}

func (Task) TableName() string { return "tasks" }

type CaseEvent struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	CaseID     int64     `json:"case_id"`
	EventType  string    `gorm:"size:64" json:"event_type"`
	Title      string    `gorm:"size:255" json:"title"`
	Content    *string   `json:"content,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
	CreatedBy  int64     `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func (CaseEvent) TableName() string { return "case_events" }

type Document struct {
	ID              int64          `gorm:"primaryKey" json:"id"`
	CaseID          int64          `json:"case_id"`
	Title           string         `gorm:"size:255" json:"title"`
	DocumentType    string         `gorm:"size:64" json:"document_type"`
	OriginalName    string         `gorm:"size:255" json:"original_name"`
	StoragePath     string         `gorm:"size:512" json:"-"`
	MimeType        string         `gorm:"size:128" json:"mime_type"`
	SizeBytes       int64          `json:"size_bytes"`
	SHA256          string         `gorm:"size:64" json:"sha256"`
	UploadedBy      int64          `json:"uploaded_by"`
	DownloadedCount int            `json:"downloaded_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Document) TableName() string { return "documents" }

type AuditLog struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	UserID       *int64    `json:"user_id,omitempty"`
	Action       string    `gorm:"size:64" json:"action"`
	ResourceType string    `gorm:"size:64" json:"resource_type"`
	ResourceID   *int64    `json:"resource_id,omitempty"`
	IP           *string   `gorm:"size:64" json:"ip,omitempty"`
	UserAgent    *string   `json:"user_agent,omitempty"`
	Detail       []byte    `gorm:"type:jsonb" json:"detail,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }

const (
	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"

	RoleAdmin         = "admin"
	RoleLawyer        = "lawyer"
	RoleAssistant     = "assistant"
	RolePartnerLawyer = "partner_lawyer"

	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusDone       = "done"
	TaskStatusCancelled  = "cancelled"
)

func UserHasRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

func UserIsAdmin(roles []string) bool {
	return UserHasRole(roles, RoleAdmin)
}

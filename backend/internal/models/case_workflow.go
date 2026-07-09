package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	EventTypeCreated       = "created"
	EventTypeStatusChanged = "status_changed"
	EventTypeCommunication = "communication"
	EventTypeMediation     = "mediation"
	EventTypeRepayment     = "repayment"
	EventTypeDocument      = "document_uploaded"
	EventTypeEnforcement   = "enforcement"
	EventTypeManual        = "manual"

	ContactTargetDebtor   = "debtor"
	ContactTargetOpponent = "opponent"
	CommResultNone        = "none"

	MediationStagePreLitigation = "pre_litigation"
	MediationStageInTrial       = "in_trial"
	MediationResultSuccess      = "success"
	MediationResultFailed       = "failed"

	RepaymentSourceMediation = "mediation"
	RepaymentSourceJudgment  = "judgment"
	RepaymentPlanActive      = "active"
	RepaymentPlanCompleted   = "completed"
	InstallmentPending       = "pending"
	InstallmentPaid          = "paid"
	InstallmentOverdue       = "overdue"

	EnforcementMeasureDishonestList = "dishonest_list"
	PartyCreditNormal               = "normal"
	PartyCreditDishonest            = "dishonest"
)

type CaseImportBatch struct {
	ID           int64     `gorm:"primaryKey"`
	BatchNo      string    `gorm:"size:32;not null;unique"`
	FileName     string    `gorm:"size:255;not null"`
	ImportedAt   time.Time `gorm:"not null"`
	TotalRows    int       `gorm:"not null"`
	SuccessCount int       `gorm:"not null"`
	FailCount    int       `gorm:"not null"`
	ImportedBy   int64     `gorm:"not null"`
	CreatedAt    time.Time
}

func (CaseImportBatch) TableName() string { return "case_import_batches" }

type CaseCommunication struct {
	ID             int64     `gorm:"primaryKey"`
	CaseID         int64     `gorm:"not null;index"`
	ContactTarget  string    `gorm:"size:32;not null"`
	ContactMethod  string    `gorm:"size:32;not null"`
	CommunicatedAt time.Time `gorm:"not null"`
	Summary        string    `gorm:"type:text;not null"`
	Notes          *string   `gorm:"type:text"`
	Result         string    `gorm:"size:32;not null;default:none"`
	CreatedBy      int64     `gorm:"not null"`
	CreatedAt      time.Time
	Creator        *User `gorm:"foreignKey:CreatedBy"`
}

func (CaseCommunication) TableName() string { return "case_communications" }

type MediationRecord struct {
	ID         int64     `gorm:"primaryKey"`
	CaseID     int64     `gorm:"not null;index"`
	Stage      string    `gorm:"size:32;not null"`
	Result     string    `gorm:"size:32;not null"`
	Conclusion string    `gorm:"type:text;not null"`
	MediatedAt time.Time `gorm:"type:date;not null"`
	PlanID     *int64
	CreatedBy  int64     `gorm:"not null"`
	CreatedAt  time.Time
	Creator    *User `gorm:"foreignKey:CreatedBy"`
}

func (MediationRecord) TableName() string { return "mediation_records" }

type RepaymentPlan struct {
	ID           int64                  `gorm:"primaryKey"`
	CaseID       int64                  `gorm:"not null;index"`
	Source       string                 `gorm:"size:32;not null"`
	TotalAmount  float64                `gorm:"type:numeric(14,2);not null"`
	StartDate    time.Time              `gorm:"type:date;not null"`
	Status       string                 `gorm:"size:32;not null;default:active"`
	CreatedBy    int64                  `gorm:"not null"`
	UpdatedBy    int64                  `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt         `gorm:"index"`
	Installments []RepaymentInstallment `gorm:"foreignKey:PlanID"`
}

func (RepaymentPlan) TableName() string { return "repayment_plans" }

type RepaymentInstallment struct {
	ID         int64      `gorm:"primaryKey"`
	PlanID     int64      `gorm:"not null;index"`
	PeriodNo   int        `gorm:"not null"`
	DueDate    time.Time  `gorm:"type:date;not null"`
	Amount     float64    `gorm:"type:numeric(14,2);not null"`
	PaidAmount float64    `gorm:"type:numeric(14,2);not null;default:0"`
	Status     string     `gorm:"size:32;not null;default:pending"`
	PaidAt     *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (RepaymentInstallment) TableName() string { return "repayment_installments" }

type EnforcementRecord struct {
	ID                     int64      `gorm:"primaryKey"`
	CaseID                 int64      `gorm:"not null;index"`
	EnforcementCourtCaseNo *string    `gorm:"size:128"`
	JudgeName              *string    `gorm:"size:64"`
	Measure                *string    `gorm:"size:64"`
	Conclusion             *string    `gorm:"type:text"`
	ClosedAt               *time.Time
	CreatedBy              int64      `gorm:"not null"`
	UpdatedBy              int64      `gorm:"not null"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (EnforcementRecord) TableName() string { return "enforcement_records" }

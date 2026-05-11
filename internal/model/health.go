package model

import (
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

type UserPhoneProfile struct {
	Base
	UserID      string     `gorm:"size:64;not null;uniqueIndex" json:"user_id"`
	Phone       string     `gorm:"size:32;not null;uniqueIndex" json:"phone"`
	Nickname    string     `gorm:"size:120;not null;default:''" json:"nickname"`
	AvatarURL   string     `gorm:"type:text;not null;default:''" json:"avatar_url"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

func (UserPhoneProfile) TableName() string { return "user_phone_profiles" }

type FamilyMember struct {
	Base
	UserID       string     `gorm:"size:64;not null;index" json:"user_id"`
	Name         string     `gorm:"size:120;not null" json:"name"`
	Relationship string     `gorm:"size:60;not null;default:'self'" json:"relationship"`
	Gender       string     `gorm:"size:20;not null;default:''" json:"gender"`
	BirthDate    *time.Time `gorm:"type:date" json:"birth_date,omitempty"`
	Phone        string     `gorm:"size:32;not null;default:''" json:"phone"`
	Note         string     `gorm:"type:text;not null;default:''" json:"note"`
	IsDefault    bool       `gorm:"not null;default:false" json:"is_default"`
}

func (FamilyMember) TableName() string { return "family_members" }

type HealthSourceMaterial struct {
	Base
	UserID           string     `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID   string     `gorm:"size:64;index" json:"family_member_id,omitempty"`
	SourceType       string     `gorm:"size:30;not null" json:"source_type"`
	Title            string     `gorm:"size:200;not null;default:''" json:"title"`
	TextContent      string     `gorm:"type:text;not null;default:''" json:"text_content"`
	StorageDisk      string     `gorm:"size:60;not null;default:''" json:"storage_disk"`
	StoragePath      string     `gorm:"type:text;not null;default:''" json:"storage_path"`
	StorageURL       string     `gorm:"type:text;not null;default:''" json:"storage_url"`
	OriginalFilename string     `gorm:"size:255;not null;default:''" json:"original_filename"`
	ContentType      string     `gorm:"size:120;not null;default:''" json:"content_type"`
	FileSize         int64      `gorm:"not null;default:0" json:"file_size"`
	ParseStatus      string     `gorm:"size:30;not null;default:'pending';index" json:"parse_status"`
	ParseError       string     `gorm:"type:text;not null;default:''" json:"parse_error"`
	ParsedAt         *time.Time `json:"parsed_at,omitempty"`
}

func (HealthSourceMaterial) TableName() string { return "health_source_materials" }

type MaterialParseResult struct {
	Base
	MaterialID     string           `gorm:"size:64;not null;index" json:"material_id"`
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	PromptVersion  string           `gorm:"size:60;not null" json:"prompt_version"`
	Provider       string           `gorm:"size:60;not null" json:"provider"`
	Model          string           `gorm:"size:120;not null" json:"model"`
	Status         string           `gorm:"size:30;not null" json:"status"`
	Summary        string           `gorm:"type:text;not null;default:''" json:"summary"`
	ExtractedJSON  datatype.JSONMap `gorm:"type:jsonb;not null" json:"extracted_json"`
	RawOutput      string           `gorm:"type:text;not null;default:''" json:"raw_output"`
	Error          string           `gorm:"type:text;not null;default:''" json:"error"`
}

func (MaterialParseResult) TableName() string { return "material_parse_results" }

type MedicalDocument struct {
	Base
	UserID         string     `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string     `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MaterialID     string     `gorm:"size:64;index" json:"material_id,omitempty"`
	DocumentType   string     `gorm:"size:60;not null;default:'report'" json:"document_type"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	DocumentDate   *time.Time `gorm:"type:date" json:"document_date,omitempty"`
	Issuer         string     `gorm:"size:200;not null;default:''" json:"issuer"`
	StorageDisk    string     `gorm:"size:60;not null;default:''" json:"storage_disk"`
	StoragePath    string     `gorm:"type:text;not null;default:''" json:"storage_path"`
	StorageURL     string     `gorm:"type:text;not null;default:''" json:"storage_url"`
}

func (MedicalDocument) TableName() string { return "medical_documents" }

type AITaskLog struct {
	Base
	UserID         string     `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string     `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MaterialID     string     `gorm:"size:64;index" json:"material_id,omitempty"`
	TaskType       string     `gorm:"size:60;not null" json:"task_type"`
	PromptVersion  string     `gorm:"size:60;not null" json:"prompt_version"`
	Provider       string     `gorm:"size:60;not null" json:"provider"`
	Model          string     `gorm:"size:120;not null" json:"model"`
	Status         string     `gorm:"size:30;not null" json:"status"`
	Input          string     `gorm:"type:text;not null;default:''" json:"input"`
	Output         string     `gorm:"type:text;not null;default:''" json:"output"`
	Error          string     `gorm:"type:text;not null;default:''" json:"error"`
	StartedAt      time.Time  `gorm:"not null" json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
}

func (AITaskLog) TableName() string { return "ai_task_logs" }

type HealthSemanticSummary struct {
	Base
	UserID         string             `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string             `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MaterialID     string             `gorm:"size:64;index" json:"material_id,omitempty"`
	Summary        string             `gorm:"type:text;not null" json:"summary"`
	Tags           datatype.JSONSlice `gorm:"type:jsonb;not null" json:"tags"`
}

func (HealthSemanticSummary) TableName() string { return "health_semantic_summaries" }

type HealthConcernItem struct {
	Base
	UserID         string `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MaterialID     string `gorm:"size:64;index" json:"material_id,omitempty"`
	ConcernType    string `gorm:"size:60;not null" json:"concern_type"`
	Title          string `gorm:"size:200;not null" json:"title"`
	Severity       string `gorm:"size:20;not null;default:'info'" json:"severity"`
	Description    string `gorm:"type:text;not null;default:''" json:"description"`
	Status         string `gorm:"size:30;not null;default:'open'" json:"status"`
}

func (HealthConcernItem) TableName() string { return "health_concern_items" }

type ArchiveDraft struct {
	Base
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MaterialID     string           `gorm:"size:64;index" json:"material_id,omitempty"`
	ParseResultID  string           `gorm:"size:64;index" json:"parse_result_id,omitempty"`
	Status         string           `gorm:"size:30;not null;default:'pending';index" json:"status"`
	Title          string           `gorm:"size:200;not null" json:"title"`
	Category       string           `gorm:"size:60;not null;default:'lab_report'" json:"category"`
	OccurredAt     *time.Time       `json:"occurred_at,omitempty"`
	Summary        string           `gorm:"type:text;not null;default:''" json:"summary"`
	DraftData      datatype.JSONMap `gorm:"type:jsonb;not null" json:"draft_data"`
	EditedData     datatype.JSONMap `gorm:"type:jsonb;not null" json:"edited_data"`
	IgnoredReason  string           `gorm:"type:text;not null;default:''" json:"ignored_reason"`
	ConfirmedAt    *time.Time       `json:"confirmed_at,omitempty"`
	IgnoredAt      *time.Time       `json:"ignored_at,omitempty"`
}

func (ArchiveDraft) TableName() string { return "archive_drafts" }

type ArchiveConfirmation struct {
	Base
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	DraftID        string           `gorm:"size:64;not null;index" json:"draft_id"`
	Action         string           `gorm:"size:30;not null" json:"action"`
	ConfirmedData  datatype.JSONMap `gorm:"type:jsonb;not null" json:"confirmed_data"`
	HealthRecordID string           `gorm:"size:64;not null;default:''" json:"health_record_id"`
}

func (ArchiveConfirmation) TableName() string { return "archive_confirmations" }

type HealthRecord struct {
	Base
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	DraftID        string           `gorm:"size:64;index" json:"draft_id,omitempty"`
	MaterialID     string           `gorm:"size:64;index" json:"material_id,omitempty"`
	Title          string           `gorm:"size:200;not null" json:"title"`
	Category       string           `gorm:"size:60;not null" json:"category"`
	OccurredAt     time.Time        `gorm:"not null;index" json:"occurred_at"`
	Summary        string           `gorm:"type:text;not null;default:''" json:"summary"`
	Data           datatype.JSONMap `gorm:"type:jsonb;not null" json:"data"`
}

func (HealthRecord) TableName() string { return "health_records" }

type HealthMetricRecord struct {
	Base
	UserID         string    `gorm:"size:64;not null;index:idx_health_metric_records_user_metric,priority:1" json:"user_id"`
	FamilyMemberID string    `gorm:"size:64;index:idx_health_metric_records_family_metric,priority:1" json:"family_member_id,omitempty"`
	HealthRecordID string    `gorm:"size:64;index" json:"health_record_id,omitempty"`
	MetricCode     string    `gorm:"size:80;not null;index:idx_health_metric_records_user_metric,priority:2;index:idx_health_metric_records_family_metric,priority:2" json:"metric_code"`
	MetricName     string    `gorm:"size:120;not null" json:"metric_name"`
	Value          float64   `gorm:"not null" json:"value"`
	Unit           string    `gorm:"size:40;not null;default:''" json:"unit"`
	ReferenceLow   *float64  `json:"reference_low,omitempty"`
	ReferenceHigh  *float64  `json:"reference_high,omitempty"`
	Status         string    `gorm:"size:30;not null;default:'unknown'" json:"status"`
	MeasuredAt     time.Time `gorm:"not null;index:idx_health_metric_records_user_metric,priority:3;index:idx_health_metric_records_family_metric,priority:3" json:"measured_at"`
}

func (HealthMetricRecord) TableName() string { return "health_metric_records" }

type HealthTimelineEvent struct {
	Base
	UserID         string    `gorm:"size:64;not null;index:idx_health_timeline_events_user_time,priority:1" json:"user_id"`
	FamilyMemberID string    `gorm:"size:64;index:idx_health_timeline_events_family_time,priority:1" json:"family_member_id,omitempty"`
	HealthRecordID string    `gorm:"size:64;index" json:"health_record_id,omitempty"`
	EventType      string    `gorm:"size:60;not null" json:"event_type"`
	Title          string    `gorm:"size:200;not null" json:"title"`
	Summary        string    `gorm:"type:text;not null;default:''" json:"summary"`
	OccurredAt     time.Time `gorm:"not null;index:idx_health_timeline_events_user_time,priority:2;index:idx_health_timeline_events_family_time,priority:2" json:"occurred_at"`
}

func (HealthTimelineEvent) TableName() string { return "health_timeline_events" }

type RiskAlert struct {
	Base
	UserID         string     `gorm:"size:64;not null;index:idx_risk_alerts_user_status,priority:1" json:"user_id"`
	FamilyMemberID string     `gorm:"size:64;index:idx_risk_alerts_family_status,priority:1" json:"family_member_id,omitempty"`
	HealthRecordID string     `gorm:"size:64;index" json:"health_record_id,omitempty"`
	MetricRecordID string     `gorm:"size:64;index" json:"metric_record_id,omitempty"`
	RiskType       string     `gorm:"size:80;not null" json:"risk_type"`
	Severity       string     `gorm:"size:20;not null" json:"severity"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	Description    string     `gorm:"type:text;not null;default:''" json:"description"`
	Status         string     `gorm:"size:30;not null;default:'open';index:idx_risk_alerts_user_status,priority:2;index:idx_risk_alerts_family_status,priority:2" json:"status"`
	TriggeredAt    time.Time  `gorm:"not null;index:idx_risk_alerts_user_status,priority:3;index:idx_risk_alerts_family_status,priority:3" json:"triggered_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

func (RiskAlert) TableName() string { return "risk_alerts" }

type Reminder struct {
	Base
	UserID         string     `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string     `gorm:"size:64;index" json:"family_member_id,omitempty"`
	ReminderType   string     `gorm:"size:60;not null" json:"reminder_type"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	Description    string     `gorm:"type:text;not null;default:''" json:"description"`
	ScheduledAt    time.Time  `gorm:"not null;index" json:"scheduled_at"`
	Frequency      string     `gorm:"size:30;not null;default:'once'" json:"frequency"`
	Status         string     `gorm:"size:30;not null;default:'pending';index" json:"status"`
	RelatedID      string     `gorm:"size:64;index" json:"related_id,omitempty"`
	RelatedType    string     `gorm:"size:60" json:"related_type,omitempty"`
	LastSentAt     *time.Time `json:"last_sent_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

func (Reminder) TableName() string { return "reminders" }

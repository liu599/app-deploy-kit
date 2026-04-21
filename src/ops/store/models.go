package store

import (
	"time"

	"gorm.io/gorm"
)

const (
	ExecutionStatusRunning = "RUNNING"
	ExecutionStatusDone    = "DONE"
	ExecutionStatusFail    = "FAIL"
)

type Template struct {
	ID        uint64         `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null;index"`
	Type      string         `json:"type" gorm:"not null;index"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Task struct {
	ID              uint64         `json:"id" gorm:"primaryKey"`
	TemplateID      uint64         `json:"template_id" gorm:"not null;index"`
	CronExpr        string         `json:"cron_expr" gorm:"index"`
	IsActive        bool           `json:"is_active" gorm:"not null;default:true;index"`
	ParamsOverride  string         `json:"params_override" gorm:"type:text"`
	TriggerMode     string         `json:"trigger_mode" gorm:"not null;default:'manual'"`
	LastTriggeredAt *time.Time     `json:"last_triggered_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
	Template        Template       `json:"template,omitempty" gorm:"foreignKey:TemplateID"`
}

type Execution struct {
	ID            uint64         `json:"id" gorm:"primaryKey"`
	TaskID        uint64         `json:"task_id" gorm:"not null;index"`
	Status        string         `json:"status" gorm:"not null;index"`
	LogPath       string         `json:"log_path"`
	StartAt       time.Time      `json:"start_at" gorm:"index"`
	EndAt         *time.Time     `json:"end_at"`
	TriggerSource string         `json:"trigger_source" gorm:"not null"`
	ErrorMessage  string         `json:"error_message"`
	Snapshot      string         `json:"snapshot"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	Task          Task           `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

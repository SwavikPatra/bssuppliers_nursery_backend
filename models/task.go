package models

import (
	"time"

	"github.com/google/uuid"
)

// Task represents a task in the tasks table
type Task struct {
	ID          uuid.UUID  `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"not null;size:255" json:"title"`
	Description string     `gorm:"not null;type:text" json:"description"`
	Priority    string     `gorm:"not null;size:20;default:Medium" json:"priority"`
	Status      string     `gorm:"not null;size:20;default:Pending" json:"status"`
	DueDate     time.Time  `gorm:"not null" json:"due_date"`
	AssigneeID  *uuid.UUID `gorm:"index" json:"assignee_id,omitempty"`
	SupplierID  *uuid.UUID `gorm:"index" json:"supplier_id,omitempty"`
	Category    string     `gorm:"not null;size:100" json:"category"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Assignee *AdminUser `gorm:"foreignKey:AssigneeID" json:"assignee,omitempty"`
	Supplier *Supplier  `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
}

// TableName specifies the table name for GORM
func (Task) TableName() string {
	return "tasks"
}

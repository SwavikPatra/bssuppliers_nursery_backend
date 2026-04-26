package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

// Permission represents a permission in the permissions table
type Permission struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"uniqueIndex;not null;size:100" json:"name"` // e.g., "users:create"
	Resource  string         `gorm:"not null;size:100;index" json:"resource"`   // e.g., "users"
	Action    string         `gorm:"not null;size:50;index" json:"action"`      // e.g., "create"
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Roles []Role `gorm:"many2many:role_permissions;joinForeignKey:PermissionID;joinReferences:RoleID" json:"roles,omitempty"`
}

// TableName specifies the table name for GORM
func (Permission) TableName() string {
	return "permissions"
}

// BeforeCreate hook - runs before creating a new permission
func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	// Generate UUID if not provided
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	// Auto-generate Name if not provided (Resource:Action format)
	if p.Name == "" && p.Resource != "" && p.Action != "" {
		p.Name = p.Resource + ":" + p.Action
	}
	return nil
}

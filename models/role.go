package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

// Role represents a role in the roles table
type Role struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"uniqueIndex;not null;size:100" json:"name"`
	Description string         `gorm:"size:255" json:"description,omitempty"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID" json:"permissions,omitempty"`
	Users       []AdminUser  `gorm:"foreignKey:RoleID" json:"users,omitempty"`
}

// TableName specifies the table name for GORM
func (Role) TableName() string {
	return "roles"
}

// BeforeCreate hook - runs before creating a new role
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	// Generate UUID if not provided
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	// You can add validation or default values here
	return nil
}

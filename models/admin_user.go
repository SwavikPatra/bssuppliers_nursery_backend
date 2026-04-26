package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminUser represents a user in the admin_users table
type AdminUser struct {
	ID                uuid.UUID  `gorm:"primaryKey" json:"id"`
	Email             string     `gorm:"uniqueIndex;not null;size:255" json:"email"`
	PasswordHash      string     `gorm:"not null;size:255" json:"-"`
	Name              string     `gorm:"not null;size:255" json:"name"`
	IsSuperAdmin      bool       `gorm:"default:false;column:is_superadmin" json:"is_superadmin"`
	RoleID            *int64     `gorm:"index;column:role_id" json:"role_id,omitempty"`
	IsActive          bool       `gorm:"default:true;column:is_active" json:"is_active"`
	ProfilePictureURL *string    `gorm:"size:500;column:profile_picture_url" json:"profile_picture_url,omitempty"`
	CoverPictureURL   *string    `gorm:"size:500;column:cover_picture_url" json:"cover_picture_url,omitempty"`
	ProfilePictureKey *string    `gorm:"size:255;column:profile_picture_key" json:"profile_picture_key,omitempty"`
	CoverPictureKey   *string    `gorm:"size:255;column:cover_picture_key" json:"cover_picture_key,omitempty"`
	CreatedAt         time.Time  `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`
	LastLogin         *time.Time `gorm:"column:last_login" json:"last_login,omitempty"`

	// Relationships
	Blogs []Blog `gorm:"foreignKey:UserID" json:"blogs,omitempty"`
	Tasks []Task `gorm:"foreignKey:AssigneeID" json:"tasks,omitempty"`
}

// TableName specifies the table name for GORM
func (AdminUser) TableName() string {
	return "admin_users"
}

// BeforeCreate hook - runs before creating a new user
func (u *AdminUser) BeforeCreate(tx *gorm.DB) error {
	if u.IsActive == false {
		u.IsActive = true
	}
	return nil
}

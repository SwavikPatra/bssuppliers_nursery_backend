package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// BlogStatus defines allowed status values
type BlogStatus string

const (
	BlogStatusPublished BlogStatus = "published"
	BlogStatusDraft     BlogStatus = "draft"
	BlogStatusArchive   BlogStatus = "archive"
)

// Blog represents a blog post
type Blog struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Title     string         `gorm:"type:text;not null" json:"title"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	ImageURLs pq.StringArray `gorm:"type:text[]" json:"image_urls"`
	Status    BlogStatus     `gorm:"type:blog_status;not null;default:'published'" json:"status"`
	Likes     int            `gorm:"default:0;check:likes >= 0" json:"likes"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationship
	User AdminUser `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

// TableName specifies the table name for GORM
func (Blog) TableName() string {
	return "blogs"
}

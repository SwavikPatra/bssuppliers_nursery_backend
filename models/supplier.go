package models

import (
	"time"

	"github.com/google/uuid"
)

// Supplier represents a supplier in the suppliers table
type Supplier struct {
	ID           uuid.UUID `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"not null;size:255" json:"name"`
	Phone        *string   `gorm:"size:20" json:"phone,omitempty"`
	Email        *string   `gorm:"uniqueIndex;size:255" json:"email,omitempty"`
	Bio          *string   `gorm:"type:text" json:"bio,omitempty"`
	Company      *string   `gorm:"size:255" json:"company,omitempty"`
	Address      *string   `gorm:"type:text" json:"address,omitempty"`
	Website      *string   `gorm:"size:255" json:"website,omitempty"`
	SupplierType string    `gorm:"size:20;default:retail" json:"supplier_type"`
	IsActive     bool      `gorm:"default:true;column:is_active" json:"is_active"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName specifies the table name for GORM
func (Supplier) TableName() string {
	return "suppliers"
}

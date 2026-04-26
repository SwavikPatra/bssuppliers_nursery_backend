package models

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"time"
)

type Item struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name           string         `gorm:"type:text;not null" json:"name"`
	ScientificName string         `gorm:"type:text" json:"scientific_name,omitempty"`
	Description    string         `gorm:"type:text" json:"description,omitempty"`
	CategoryID     uuid.UUID      `gorm:"type:uuid;not null" json:"category_id"`
	Category       Category       `gorm:"foreignKey:CategoryID" json:"category"`
	Stock          int            `gorm:"type:int;not null;default:0" json:"stock"`
	Price          float64        `gorm:"type:numeric(12,2);not null;default:0.00" json:"price"`
	Image          string         `gorm:"type:text" json:"image,omitempty"`
	Requirements   datatypes.JSON `gorm:"type:jsonb" json:"requirements,omitempty"`
	Tags           []Tag          `gorm:"many2many:item_tags" json:"tags"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Item) TableName() string {
	return "items"
}

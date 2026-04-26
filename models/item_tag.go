package models

import "github.com/google/uuid"

type ItemTag struct {
	ItemID uuid.UUID `gorm:"type:uuid;not null" json:"item_id"`
	TagID  uuid.UUID `gorm:"type:uuid;not null" json:"tag_id"`
}

func (ItemTag) TableName() string {
	return "item_tags"
}

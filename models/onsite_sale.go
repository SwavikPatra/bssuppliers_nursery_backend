package models

import (
	"time"

	"github.com/google/uuid"
)

type OnSiteSale struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CustomerName     string        `gorm:"type:text;not null" json:"customer_name"`
	CustomerContact  string        `gorm:"type:text" json:"customer_contact,omitempty"`
	CustomerEmail   string        `gorm:"type:text" json:"customer_email,omitempty"`
	Company         string        `gorm:"type:text" json:"company,omitempty"`
	ServiceAddress  string        `gorm:"type:text" json:"service_address,omitempty"`
	SaleDatetime    time.Time     `gorm:"type:timestamptz;not null" json:"sale_datetime"`
	Subtotal        float64       `gorm:"type:numeric(12,2);not null;default:0.00" json:"subtotal"`
	DiscountPercent float64       `gorm:"type:numeric(5,2);not null;default:0.00" json:"discount_percent"`
	DiscountAmount  float64       `gorm:"type:numeric(12,2);not null;default:0.00" json:"discount_amount"`
	Total           float64       `gorm:"type:numeric(12,2);not null;default:0.00" json:"total"`
	Notes           string        `gorm:"type:text" json:"notes,omitempty"`
	Items           []OnSiteSaleItem `gorm:"foreignKey:OnSiteSaleID" json:"items"`
	CreatedAt       time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
}

func (OnSiteSale) TableName() string {
	return "onsite_sales"
}

type OnSiteSaleItem struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OnSiteSaleID uuid.UUID `gorm:"type:uuid;not null;column:onsite_sale_id;index" json:"onsite_sale_id"`
	OnSiteSale   OnSiteSale `gorm:"foreignKey:OnSiteSaleID" json:"-"`
	ItemID       uuid.UUID  `gorm:"type:uuid;not null" json:"item_id"`
	Item         Item      `gorm:"foreignKey:ItemID" json:"item"`
	Quantity     int       `gorm:"type:int;not null;default:1" json:"quantity"`
	UnitPrice    float64   `gorm:"type:numeric(12,2);not null;default:0.00" json:"unit_price"`
	LineTotal    float64   `gorm:"type:numeric(12,2);not null;default:0.00" json:"line_total"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (OnSiteSaleItem) TableName() string {
	return "onsite_sale_items"
}
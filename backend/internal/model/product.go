package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	SKU         string    `json:"sku" gorm:"unique;not null"`
	Name        string    `json:"name" gorm:"not null"`
	Category    string    `json:"category"` // makanan, minuman, snack
	Description string    `json:"description"`
	Price       float64   `json:"price" gorm:"not null"`
	Cost        float64   `json:"cost" gorm:"default:0"` // harga modal
	ImageURL    string    `json:"image_url"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Inventory   Inventory `json:"inventory,omitempty" gorm:"foreignKey:ProductID"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	if p.SKU == "" {
		p.SKU = "SKU-" + p.ID.String()[:8]
	}
	return nil
}

type ProductRequest struct {
	SKU         string  `json:"sku" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Cost        float64 `json:"cost"`
	ImageURL    string  `json:"image_url"`
	Stock       int     `json:"stock"` // for initial stock
}
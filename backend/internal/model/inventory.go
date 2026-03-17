package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Inventory struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	ProductID uuid.UUID `json:"product_id" gorm:"not null;index"`
	Quantity  int       `json:"quantity" gorm:"default:0"`
	MinStock  int       `json:"min_stock" gorm:"default:10"` // alert threshold
	MaxStock  int       `json:"max_stock" gorm:"default:100"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (i *Inventory) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

type InventoryAdjustment struct {
	Quantity    int    `json:"quantity" binding:"required"` // positive = add, negative = subtract
	Reason      string `json:"reason"`
	ReferenceID string `json:"reference_id"`
}

type InventoryLog struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	InventoryID   uuid.UUID `json:"inventory_id"`
	ProductID     uuid.UUID `json:"product_id"`
	OldQuantity   int       `json:"old_quantity"`
	NewQuantity   int       `json:"new_quantity"`
	ChangeAmount  int       `json:"change_amount"`
	Reason        string    `json:"reason"`
	ReferenceType string    `json:"reference_type"` // order, adjustment, manual
	ReferenceID   string    `json:"reference_id"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}
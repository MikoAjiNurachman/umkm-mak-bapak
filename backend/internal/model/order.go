package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID            uuid.UUID   `json:"id" gorm:"type:uuid;primary_key"`
	OrderNumber   string      `json:"order_number" gorm:"unique;not null"`
	Status        OrderStatus `json:"status" gorm:"default:'pending'"`
	TotalAmount   float64     `json:"total_amount" gorm:"default:0"`
	TotalCost     float64     `json:"total_cost" gorm:"default:0"`
	Profit        float64     `json:"profit" gorm:"default:0"`
	PaymentMethod string      `json:"payment_method"` // cash, qris, transfer
	Notes         string      `json:"notes"`
	Items         []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	CreatedBy     uuid.UUID   `json:"created_by"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	if o.OrderNumber == "" {
		o.OrderNumber = "ORD-" + time.Now().Format("20060102") + "-" + o.ID.String()[:6]
	}
	return nil
}

func (o *Order) CalculateTotals() {
	o.TotalAmount = 0
	o.TotalCost = 0
	for _, item := range o.Items {
		o.TotalAmount += item.Subtotal
		o.TotalCost += item.Cost * float64(item.Quantity)
	}
	o.Profit = o.TotalAmount - o.TotalCost
}

type OrderItem struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	OrderID     uuid.UUID `json:"order_id" gorm:"not null;index"`
	ProductID   uuid.UUID `json:"product_id" gorm:"not null"`
	Product     Product   `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Quantity    int       `json:"quantity" gorm:"not null"`
	UnitPrice   float64   `json:"unit_price" gorm:"not null"`
	Cost        float64   `json:"cost" gorm:"default:0"`
	Subtotal    float64   `json:"subtotal" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
}

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID == uuid.Nil {
		oi.ID = uuid.New()
	}
	oi.Subtotal = oi.UnitPrice * float64(oi.Quantity)
	return nil
}

type CreateOrderRequest struct {
	Items         []OrderItemRequest `json:"items" binding:"required,min=1"`
	PaymentMethod string             `json:"payment_method" binding:"required"`
	Notes         string             `json:"notes"`
}

type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

type UpdateStatusRequest struct {
	Status OrderStatus `json:"status" binding:"required"`
}
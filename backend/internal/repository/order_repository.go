package repository

import (
	"time"
	"umkm-erp/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepository interface {
	Create(order *model.Order) error
	FindByID(id uuid.UUID) (*model.Order, error)
	FindAll(startDate, endDate *time.Time, status string) ([]model.Order, error)
	Update(order *model.Order) error
	GetDailySales(date time.Time) (float64, int, error)
	GetSalesByDateRange(startDate, endDate time.Time) ([]SalesData, error)
	GetProductSales(startDate, endDate time.Time) ([]ProductSales, error)
}

type SalesData struct {
	Date        string  `json:"date"`
	TotalSales  float64 `json:"total_sales"`
	OrderCount  int     `json:"order_count"`
	TotalProfit float64 `json:"total_profit"`
}

type ProductSales struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	TotalSales  float64   `json:"total_sales"`
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) FindByID(id uuid.UUID) (*model.Order, error) {
	var order model.Order
	err := r.db.Preload("Items.Product").First(&order, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindAll(startDate, endDate *time.Time, status string) ([]model.Order, error) {
	var orders []model.Order
	query := r.db.Preload("Items.Product")

	if startDate != nil {
		query = query.Where("created_at >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", *endDate)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&orders).Error
	return orders, err
}

func (r *orderRepository) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

func (r *orderRepository) GetDailySales(date time.Time) (float64, int, error) {
	var result struct {
		TotalSales float64
		OrderCount int
	}
	
	// Parse date in Asia/Jakarta timezone
	loc, _ := time.LoadLocation("Asia/Jakarta")
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.Model(&model.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.OrderStatusPaid, startOfDay, endOfDay).
		Select("COALESCE(SUM(total_amount), 0) as total_sales, COUNT(*) as order_count").
		Scan(&result).Error

	return result.TotalSales, result.OrderCount, err
}

func (r *orderRepository) GetSalesByDateRange(startDate, endDate time.Time) ([]SalesData, error) {
	var results []SalesData
	
	// Adjust endDate to end of day in Asia/Jakarta
	loc, _ := time.LoadLocation("Asia/Jakarta")
	endOfDay := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, loc)
	
	err := r.db.Model(&model.Order{}).
		Where("status = ? AND created_at >= ? AND created_at <= ?", model.OrderStatusPaid, startDate, endOfDay).
		Select("DATE(created_at) as date, SUM(total_amount) as total_sales, COUNT(*) as order_count, SUM(profit) as total_profit").
		Group("DATE(created_at)").
		Order("date").
		Scan(&results).Error
	return results, err
}

func (r *orderRepository) GetProductSales(startDate, endDate time.Time) ([]ProductSales, error) {
	var results []ProductSales
	
	// Adjust endDate to end of day in Asia/Jakarta
	loc, _ := time.LoadLocation("Asia/Jakarta")
	endOfDay := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, loc)
	
	err := r.db.Model(&model.OrderItem{}).
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Joins("JOIN products ON products.id = order_items.product_id").
		Where("orders.status = ? AND orders.created_at >= ? AND orders.created_at <= ?", model.OrderStatusPaid, startDate, endOfDay).
		Select("products.id as product_id, products.name as product_name, SUM(order_items.quantity) as quantity, SUM(order_items.subtotal) as total_sales").
		Group("products.id, products.name").
		Order("quantity DESC").
		Scan(&results).Error
	return results, err
}
package repository

import (
	"umkm-erp/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InventoryRepository interface {
	Create(inventory *model.Inventory) error
	FindByProductID(productID uuid.UUID) (*model.Inventory, error)
	FindAll() ([]model.Inventory, error)
	FindLowStock() ([]model.Inventory, error)
	Update(inventory *model.Inventory) error
	AdjustStock(productID uuid.UUID, quantity int) error
}

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) Create(inventory *model.Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *inventoryRepository) FindByProductID(productID uuid.UUID) (*model.Inventory, error) {
	var inventory model.Inventory
	err := r.db.Where("product_id = ?", productID).First(&inventory).Error
	if err != nil {
		return nil, err
	}
	return &inventory, nil
}

func (r *inventoryRepository) FindAll() ([]model.Inventory, error) {
	var inventories []model.Inventory
	err := r.db.Preload("Product").Find(&inventories).Error
	return inventories, err
}

func (r *inventoryRepository) FindLowStock() ([]model.Inventory, error) {
	var inventories []model.Inventory
	err := r.db.Preload("Product").
		Where("quantity <= min_stock").
		Find(&inventories).Error
	return inventories, err
}

func (r *inventoryRepository) Update(inventory *model.Inventory) error {
	return r.db.Save(inventory).Error
}

func (r *inventoryRepository) AdjustStock(productID uuid.UUID, quantity int) error {
	return r.db.Model(&model.Inventory{}).
		Where("product_id = ?", productID).
		Update("quantity", gorm.Expr("quantity + ?", quantity)).Error
}
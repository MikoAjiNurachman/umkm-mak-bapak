package service

import (
	"errors"
	"umkm-erp/internal/model"
	"umkm-erp/internal/repository"

	"github.com/google/uuid"
)

type InventoryService interface {
	GetAll() ([]model.Inventory, error)
	GetLowStock() ([]model.Inventory, error)
	AdjustStock(productID uuid.UUID, quantity int, reason string) error
	CheckAvailability(productID uuid.UUID, requestedQty int) bool
}

type inventoryService struct {
	inventoryRepo repository.InventoryRepository
	productRepo   repository.ProductRepository
}

func NewInventoryService(inventoryRepo repository.InventoryRepository, productRepo repository.ProductRepository) InventoryService {
	return &inventoryService{
		inventoryRepo: inventoryRepo,
		productRepo:   productRepo,
	}
}

func (s *inventoryService) GetAll() ([]model.Inventory, error) {
	return s.inventoryRepo.FindAll()
}

func (s *inventoryService) GetLowStock() ([]model.Inventory, error) {
	return s.inventoryRepo.FindLowStock()
}

func (s *inventoryService) AdjustStock(productID uuid.UUID, quantity int, reason string) error {
	inventory, err := s.inventoryRepo.FindByProductID(productID)
	if err != nil {
		return errors.New("inventory not found for product")
	}

	newQuantity := inventory.Quantity + quantity
	if newQuantity < 0 {
		return errors.New("insufficient stock")
	}

	inventory.Quantity = newQuantity
	return s.inventoryRepo.Update(inventory)
}

func (s *inventoryService) CheckAvailability(productID uuid.UUID, requestedQty int) bool {
	inventory, err := s.inventoryRepo.FindByProductID(productID)
	if err != nil {
		return false
	}
	return inventory.Quantity >= requestedQty
}
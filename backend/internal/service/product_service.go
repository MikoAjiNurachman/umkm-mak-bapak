package service

import (
	"errors"
	"umkm-erp/internal/model"
	"umkm-erp/internal/repository"

	"github.com/google/uuid"
)

type ProductService interface {
	Create(req *model.ProductRequest) (*model.Product, error)
	GetByID(id uuid.UUID) (*model.Product, error)
	GetAll(category string, activeOnly bool) ([]model.Product, error)
	Update(id uuid.UUID, req *model.ProductRequest) (*model.Product, error)
	Delete(id uuid.UUID) error
}

type productService struct {
	productRepo   repository.ProductRepository
	inventoryRepo repository.InventoryRepository
}

func NewProductService(productRepo repository.ProductRepository, inventoryRepo repository.InventoryRepository) ProductService {
	return &productService{productRepo: productRepo, inventoryRepo: inventoryRepo}
}

func (s *productService) Create(req *model.ProductRequest) (*model.Product, error) {
	product := &model.Product{
		SKU:         req.SKU,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		Price:       req.Price,
		Cost:        req.Cost,
		ImageURL:    req.ImageURL,
		IsActive:    true,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	// Create initial inventory
	if s.inventoryRepo != nil {
		inventory := &model.Inventory{
			ProductID: product.ID,
			Quantity:  req.Stock,
			MinStock:  10,
			MaxStock:  100,
		}
		s.inventoryRepo.Create(inventory)
	}

	return product, nil
}

func (s *productService) GetByID(id uuid.UUID) (*model.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) GetAll(category string, activeOnly bool) ([]model.Product, error) {
	return s.productRepo.FindAll(category, activeOnly)
}

func (s *productService) Update(id uuid.UUID, req *model.ProductRequest) (*model.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("product not found")
	}

	product.SKU = req.SKU
	product.Name = req.Name
	product.Category = req.Category
	product.Description = req.Description
	product.Price = req.Price
	product.Cost = req.Cost
	product.ImageURL = req.ImageURL

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	// Update stock if provided
	if s.inventoryRepo != nil && req.Stock >= 0 {
		inventory, err := s.inventoryRepo.FindByProductID(id)
		if err == nil && inventory != nil {
			inventory.Quantity = req.Stock
			s.inventoryRepo.Update(inventory)
		}
	}

	return product, nil
}

func (s *productService) Delete(id uuid.UUID) error {
	return s.productRepo.Delete(id)
}
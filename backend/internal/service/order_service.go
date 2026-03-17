package service

import (
	"errors"
	"umkm-erp/internal/model"
	"umkm-erp/internal/repository"

	"github.com/google/uuid"
)

type OrderService interface {
	Create(req *model.CreateOrderRequest, userID uuid.UUID) (*model.Order, error)
	GetByID(id uuid.UUID) (*model.Order, error)
	GetAll(startDate, endDate, status string) ([]model.Order, error)
	UpdateStatus(id uuid.UUID, status model.OrderStatus) error
}

type orderService struct {
	orderRepo     repository.OrderRepository
	productRepo   repository.ProductRepository
	inventoryRepo repository.InventoryRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository, inventoryRepo repository.InventoryRepository) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		productRepo:   productRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *orderService) Create(req *model.CreateOrderRequest, userID uuid.UUID) (*model.Order, error) {
	order := &model.Order{
		Status:        model.OrderStatusPending,
		PaymentMethod: req.PaymentMethod,
		Notes:         req.Notes,
		CreatedBy:     userID,
	}

	// Process items
	for _, itemReq := range req.Items {
		product, err := s.productRepo.FindByID(itemReq.ProductID)
		if err != nil {
			return nil, errors.New("product not found: " + itemReq.ProductID.String())
		}

		if !product.IsActive {
			return nil, errors.New("product is not active: " + product.Name)
		}

		// Check stock
		inventory, err := s.inventoryRepo.FindByProductID(product.ID)
		if err != nil {
			return nil, errors.New("inventory not found for: " + product.Name)
		}

		if inventory.Quantity < itemReq.Quantity {
			return nil, errors.New("insufficient stock for: " + product.Name + " (available: " + string(rune(inventory.Quantity)) + ")")
		}

		item := model.OrderItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: product.Price,
			Cost:      product.Cost,
		}
		item.Subtotal = item.UnitPrice * float64(item.Quantity)
		order.Items = append(order.Items, item)

		// Deduct stock
		if err := s.inventoryRepo.AdjustStock(product.ID, -itemReq.Quantity); err != nil {
			return nil, err
		}
	}

	order.CalculateTotals()
	order.Status = model.OrderStatusPaid // Auto-confirm for now

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	return order, nil
}

func (s *orderService) GetByID(id uuid.UUID) (*model.Order, error) {
	return s.orderRepo.FindByID(id)
}

func (s *orderService) GetAll(startDate, endDate, status string) ([]model.Order, error) {
	var start, end *string
	if startDate != "" {
		start = &startDate
	}
	if endDate != "" {
		end = &endDate
	}
	_ = start
	_ = end
	// Parse dates properly in real implementation
	return s.orderRepo.FindAll(nil, nil, status)
}

func (s *orderService) UpdateStatus(id uuid.UUID, status model.OrderStatus) error {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	order.Status = status
	return s.orderRepo.Update(order)
}
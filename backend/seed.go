package main

import (
	"fmt"
	"umkm-erp/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seedDatabase(db *gorm.DB) error {
	// Create admin user
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	admin := &model.User{
		Name:     "Admin",
		Email:    "admin@warung.com",
		Password: string(hashedPassword),
		Role:     "admin",
		IsActive: true,
	}

	var existingUser model.User
	if err := db.Where("email = ?", admin.Email).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
		if err := db.Create(admin).Error; err != nil {
			return err
		}
		fmt.Println("✅ Admin user created: admin@warung.com / password")
	}

	// Create sample products
	products := []struct {
		SKU      string
		Name     string
		Category string
		Price    float64
		Cost     float64
		Stock    int
	}{
		// Makanan
		{"MK001", "Nasi Rames Komplit", "makanan", 15000, 8000, 50},
		{"MK002", "Nasi Goreng Spesial", "makanan", 18000, 10000, 40},
		{"MK003", "Mie Goreng", "makanan", 15000, 8000, 35},
		{"MK004", "Ayam Goreng", "makanan", 12000, 7000, 30},
		{"MK005", "Nasi Uduk", "makanan", 10000, 5000, 45},

		// Minuman
		{"MN001", "Es Teh Manis", "minuman", 5000, 1500, 100},
		{"MN002", "Es Teh Tawar", "minuman", 4000, 1000, 100},
		{"MN003", "Es Kopi Susu", "minuman", 8000, 3000, 60},
		{"MN004", "Es Jeruk", "minuman", 7000, 2500, 50},
		{"MN005", "Air Mineral", "minuman", 4000, 2000, 80},

		// Snack/Gorengan
		{"SN001", "Tempe Goreng", "snack", 2000, 800, 100},
		{"SN002", "Tahu Goreng", "snack", 2000, 800, 100},
		{"SN003", "Bakwan", "snack", 2500, 1000, 80},
		{"SN004", "Pisang Goreng", "snack", 3000, 1200, 60},
		{"SN005", "Cireng", "snack", 3000, 1200, 70},
	}

	for _, p := range products {
		var existing model.Product
		if err := db.Where("sku = ?", p.SKU).First(&existing).Error; err == gorm.ErrRecordNotFound {
			product := &model.Product{
				SKU:      p.SKU,
				Name:     p.Name,
				Category: p.Category,
				Price:    p.Price,
				Cost:     p.Cost,
				IsActive: true,
			}
			if err := db.Create(product).Error; err != nil {
				return err
			}

			// Create inventory
			inventory := &model.Inventory{
				ProductID: product.ID,
				Quantity:  p.Stock,
				MinStock:  10,
				MaxStock:  200,
			}
			if err := db.Create(inventory).Error; err != nil {
				return err
			}
		}
	}

	fmt.Println("✅ Sample products created")
	return nil
}
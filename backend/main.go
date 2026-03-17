package main

import (
	"log"
	"umkm-erp/config"
	"umkm-erp/internal/handler"
	"umkm-erp/internal/repository"
	"umkm-erp/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate models
	if err := config.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Seed database with sample data
	if err := seedDatabase(db); err != nil {
		log.Println("Warning: Failed to seed database:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	inventoryRepo := repository.NewInventoryRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo)
	productService := service.NewProductService(productRepo, inventoryRepo)
	inventoryService := service.NewInventoryService(inventoryRepo, productRepo)
	orderService := service.NewOrderService(orderRepo, productRepo, inventoryRepo)
	reportService := service.NewReportService(orderRepo)
	financialService := service.NewFinancialService(orderRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	orderHandler := handler.NewOrderHandler(orderService)
	reportHandler := handler.NewReportHandler(reportService)
	financialHandler := handler.NewFinancialHandler(financialService)

	// Setup router
	r := gin.Default()

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Public routes
	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(handler.AuthMiddleware())
	{
		// Products
		protected.GET("/products", productHandler.GetAll)
		protected.GET("/products/:id", productHandler.GetByID)
		protected.POST("/products", productHandler.Create)
		protected.PUT("/products/:id", productHandler.Update)
		protected.DELETE("/products/:id", productHandler.Delete)

		// Inventory
		protected.GET("/inventory", inventoryHandler.GetAll)
		protected.GET("/inventory/low-stock", inventoryHandler.GetLowStock)
		protected.POST("/inventory/adjust/:product_id", inventoryHandler.AdjustStock)

		// Orders/POS
		protected.GET("/orders", orderHandler.GetAll)
		protected.GET("/orders/:id", orderHandler.GetByID)
		protected.POST("/orders", orderHandler.Create)
		protected.PUT("/orders/:id/status", orderHandler.UpdateStatus)

		// Reports
		protected.GET("/reports/daily", reportHandler.DailyReport)
		protected.GET("/reports/sales", reportHandler.SalesReport)
		protected.GET("/reports/products", reportHandler.ProductReport)

		// Financial Reports (COGS, BEP, ROI)
		protected.GET("/financial/cogs", financialHandler.GetCOGS)
		protected.GET("/financial/bep", financialHandler.GetBEP)
		protected.GET("/financial/roi", financialHandler.GetROI)
		protected.GET("/financial/summary", financialHandler.GetFinancialSummary)
	}

	log.Println("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
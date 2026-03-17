package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"umkm-erp/config"
	"umkm-erp/internal/handler"
	"umkm-erp/internal/repository"
	"umkm-erp/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

//go:embed all:static
var staticFiles embed.FS

func main1() {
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
	productService := service.NewProductService(productRepo)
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

	// CORS - allow all origins for embedded mode
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API routes
	api := r.Group("/api/v1")
	{
		// Public routes
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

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
	}

	// Serve static files (embedded frontend)
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal("Failed to create sub filesystem:", err)
	}

	// Serve static files
	staticServer := http.FileServer(http.FS(staticFS))
	r.GET("/*filepath", func(c *gin.Context) {
		path := c.Param("filepath")
		
		// Try to open the file
		file, err := staticFS.Open(path)
		if err != nil {
			// File not found, serve index.html (for SPA routing)
			c.FileFromFS("index.html", http.FS(staticFS))
			return
		}
		file.Close()
		
		// File exists, serve it
		staticServer.ServeHTTP(c.Writer, c.Request)
	})

	// Get port from env or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("╔════════════════════════════════════════════════╗")
	log.Println("║     UMKM ERP - Warung Digital                  ║")
	log.Println("╠════════════════════════════════════════════════╣")
	log.Printf("║  Server running on: http://localhost:%s       ║\n", port)
	log.Println("║                                                ║")
	log.Println("║  Buka browser dan akses URL di atas           ║")
	log.Println("║  Login: admin@warung.com / password           ║")
	log.Println("╚════════════════════════════════════════════════╝")
	
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

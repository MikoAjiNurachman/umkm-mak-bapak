package service

import (
	"time"
	"umkm-erp/internal/repository"
)

type ReportService interface {
	GetDailyReport(date time.Time) (*DailyReport, error)
	GetSalesReport(startDate, endDate time.Time) (*SalesReport, error)
	GetProductReport(startDate, endDate time.Time) (*ProductReport, error)
}

type DailyReport struct {
	Date        string  `json:"date"`
	TotalSales  float64 `json:"total_sales"`
	OrderCount  int     `json:"order_count"`
	AverageOrder float64 `json:"average_order"`
}

type SalesReport struct {
	StartDate   string                `json:"start_date"`
	EndDate     string                `json:"end_date"`
	TotalSales  float64               `json:"total_sales"`
	TotalProfit float64               `json:"total_profit"`
	OrderCount  int                   `json:"order_count"`
	DailyData   []repository.SalesData `json:"daily_data"`
}

type ProductReport struct {
	StartDate    string                   `json:"start_date"`
	EndDate      string                   `json:"end_date"`
	TopProducts  []repository.ProductSales `json:"top_products"`
}

type reportService struct {
	orderRepo repository.OrderRepository
}

func NewReportService(orderRepo repository.OrderRepository) ReportService {
	return &reportService{orderRepo: orderRepo}
}

func (s *reportService) GetDailyReport(date time.Time) (*DailyReport, error) {
	totalSales, orderCount, err := s.orderRepo.GetDailySales(date)
	if err != nil {
		return nil, err
	}

	avgOrder := float64(0)
	if orderCount > 0 {
		avgOrder = totalSales / float64(orderCount)
	}

	return &DailyReport{
		Date:         date.Format("2006-01-02"),
		TotalSales:   totalSales,
		OrderCount:   orderCount,
		AverageOrder: avgOrder,
	}, nil
}

func (s *reportService) GetSalesReport(startDate, endDate time.Time) (*SalesReport, error) {
	dailyData, err := s.orderRepo.GetSalesByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalSales, totalProfit float64
	var totalOrders int
	for _, d := range dailyData {
		totalSales += d.TotalSales
		totalProfit += d.TotalProfit
		totalOrders += d.OrderCount
	}

	return &SalesReport{
		StartDate:   startDate.Format("2006-01-02"),
		EndDate:     endDate.Format("2006-01-02"),
		TotalSales:  totalSales,
		TotalProfit: totalProfit,
		OrderCount:  totalOrders,
		DailyData:   dailyData,
	}, nil
}

func (s *reportService) GetProductReport(startDate, endDate time.Time) (*ProductReport, error) {
	productSales, err := s.orderRepo.GetProductSales(startDate, endDate)
	if err != nil {
		return nil, err
	}

	return &ProductReport{
		StartDate:   startDate.Format("2006-01-02"),
		EndDate:     endDate.Format("2006-01-02"),
		TopProducts: productSales,
	}, nil
}
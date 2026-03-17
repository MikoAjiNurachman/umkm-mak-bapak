package service

import (
	"time"
	"umkm-erp/internal/repository"
)

type FinancialService interface {
	GetCOGS(startDate, endDate time.Time) (*COGSReport, error)
	GetBEPAnalysis(startDate, endDate time.Time) (*BEPReport, error)
	GetROIAnalysis(startDate, endDate time.Time) (*ROIReport, error)
	GetFinancialSummary(startDate, endDate time.Time) (*FinancialSummary, error)
}

type COGSReport struct {
	StartDate        string  `json:"start_date"`
	EndDate          string  `json:"end_date"`
	TotalCOGS        float64 `json:"total_cogs"`         // Total Cost of Goods Sold
	TotalRevenue     float64 `json:"total_revenue"`      // Total Sales
	GrossProfit      float64 `json:"gross_profit"`       // Revenue - COGS
	GrossProfitMargin float64 `json:"gross_profit_margin"` // (Gross Profit / Revenue) * 100
	AverageCOGSPerOrder float64 `json:"avg_cogs_per_order"`
}

type BEPReport struct {
	StartDate           string  `json:"start_date"`
	EndDate             string  `json:"end_date"`
	FixedCosts          float64 `json:"fixed_costs"`          // Biaya tetap (sewa, gaji, listrik, dll)
	VariableCostPerUnit float64 `json:"variable_cost_per_unit"` // Biaya variabel per unit
	SellingPricePerUnit float64 `json:"selling_price_per_unit"` // Harga jual rata-rata
	BEPUnits            float64 `json:"bep_units"`              // Break Even Point dalam unit
	BEPRevenue          float64 `json:"bep_revenue"`            // Break Even Point dalam rupiah
	CurrentSales        float64 `json:"current_sales"`          // Penjualan saat ini
	CurrentUnits        int     `json:"current_units"`          // Unit terjual saat ini
	IsProfitable        bool    `json:"is_profitable"`          // Apakah sudah melewati BEP
	MarginOfSafety      float64 `json:"margin_of_safety"`       // Margin of safety (%)
}

type ROIReport struct {
	StartDate       string  `json:"start_date"`
	EndDate         string  `json:"end_date"`
	Investment      float64 `json:"investment"`       // Total investasi/modal
	NetProfit       float64 `json:"net_profit"`       // Keuntungan bersih
	ROI             float64 `json:"roi"`              // Return on Investment (%)
	ROIPerDay       float64 `json:"roi_per_day"`      // ROI per hari
	PaybackPeriod   float64 `json:"payback_period"`   // Periode pengembalian (hari)
}

type FinancialSummary struct {
	Period          string  `json:"period"`
	TotalRevenue    float64 `json:"total_revenue"`
	TotalCOGS       float64 `json:"total_cogs"`
	GrossProfit     float64 `json:"gross_profit"`
	OperatingCosts  float64 `json:"operating_costs"`  // Biaya operasional
	NetProfit       float64 `json:"net_profit"`
	ProfitMargin    float64 `json:"profit_margin"`
	AverageOrderValue float64 `json:"average_order_value"`
	TotalOrders     int     `json:"total_orders"`
}

type financialService struct {
	orderRepo repository.OrderRepository
}

func NewFinancialService(orderRepo repository.OrderRepository) FinancialService {
	return &financialService{orderRepo: orderRepo}
}

// GetCOGS - Calculate Cost of Goods Sold
func (s *financialService) GetCOGS(startDate, endDate time.Time) (*COGSReport, error) {
	dailyData, err := s.orderRepo.GetSalesByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue, totalCOGS float64
	var totalOrders int

	for _, d := range dailyData {
		totalRevenue += d.TotalSales
		totalCOGS += d.TotalSales - d.TotalProfit // COGS = Revenue - Profit
		totalOrders += d.OrderCount
	}

	grossProfit := totalRevenue - totalCOGS
	grossProfitMargin := float64(0)
	if totalRevenue > 0 {
		grossProfitMargin = (grossProfit / totalRevenue) * 100
	}

	avgCOGSPerOrder := float64(0)
	if totalOrders > 0 {
		avgCOGSPerOrder = totalCOGS / float64(totalOrders)
	}

	return &COGSReport{
		StartDate:           startDate.Format("2006-01-02"),
		EndDate:             endDate.Format("2006-01-02"),
		TotalCOGS:           totalCOGS,
		TotalRevenue:        totalRevenue,
		GrossProfit:         grossProfit,
		GrossProfitMargin:   grossProfitMargin,
		AverageCOGSPerOrder: avgCOGSPerOrder,
	}, nil
}

// GetBEPAnalysis - Break Even Point Analysis
func (s *financialService) GetBEPAnalysis(startDate, endDate time.Time) (*BEPReport, error) {
	dailyData, err := s.orderRepo.GetSalesByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue, totalCOGS float64
	var totalOrders int

	for _, d := range dailyData {
		totalRevenue += d.TotalSales
		totalCOGS += d.TotalSales - d.TotalProfit
		totalOrders += d.OrderCount
	}

	// Asumsi biaya tetap (bisa disesuaikan)
	fixedCosts := float64(0) // User bisa input ini nanti

	// Hitung rata-rata
	avgSellingPrice := float64(0)
	avgVariableCost := float64(0)
	if totalOrders > 0 {
		avgSellingPrice = totalRevenue / float64(totalOrders)
		avgVariableCost = totalCOGS / float64(totalOrders)
	}

	// BEP Calculation
	contributionMargin := avgSellingPrice - avgVariableCost
	bepUnits := float64(0)
	bepRevenue := float64(0)
	if contributionMargin > 0 {
		bepUnits = fixedCosts / contributionMargin
		bepRevenue = bepUnits * avgSellingPrice
	}

	isProfitable := totalRevenue > bepRevenue
	marginOfSafety := float64(0)
	if totalRevenue > 0 {
		marginOfSafety = ((totalRevenue - bepRevenue) / totalRevenue) * 100
	}

	return &BEPReport{
		StartDate:           startDate.Format("2006-01-02"),
		EndDate:             endDate.Format("2006-01-02"),
		FixedCosts:          fixedCosts,
		VariableCostPerUnit: avgVariableCost,
		SellingPricePerUnit: avgSellingPrice,
		BEPUnits:            bepUnits,
		BEPRevenue:          bepRevenue,
		CurrentSales:        totalRevenue,
		CurrentUnits:        totalOrders,
		IsProfitable:        isProfitable,
		MarginOfSafety:      marginOfSafety,
	}, nil
}

// GetROIAnalysis - Return on Investment Analysis
func (s *financialService) GetROIAnalysis(startDate, endDate time.Time) (*ROIReport, error) {
	dailyData, err := s.orderRepo.GetSalesByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue, totalProfit float64

	for _, d := range dailyData {
		totalRevenue += d.TotalSales
		totalProfit += d.TotalProfit
	}

	// Asumsi investasi awal (bisa disesuaikan)
	investment := totalRevenue * 0.3 // Asumsi 30% dari revenue sebagai investasi

	// ROI Calculation
	roi := float64(0)
	if investment > 0 {
		roi = (totalProfit / investment) * 100
	}

	days := endDate.Sub(startDate).Hours() / 24
	roiPerDay := float64(0)
	if days > 0 {
		roiPerDay = roi / days
	}

	paybackPeriod := float64(0)
	if totalProfit > 0 {
		paybackPeriod = (investment / totalProfit) * days
	}

	return &ROIReport{
		StartDate:     startDate.Format("2006-01-02"),
		EndDate:       endDate.Format("2006-01-02"),
		Investment:    investment,
		NetProfit:     totalProfit,
		ROI:           roi,
		ROIPerDay:     roiPerDay,
		PaybackPeriod: paybackPeriod,
	}, nil
}

// GetFinancialSummary - Complete financial summary
func (s *financialService) GetFinancialSummary(startDate, endDate time.Time) (*FinancialSummary, error) {
	dailyData, err := s.orderRepo.GetSalesByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue, totalCOGS, totalProfit float64
	var totalOrders int

	for _, d := range dailyData {
		totalRevenue += d.TotalSales
		totalCOGS += d.TotalSales - d.TotalProfit
		totalProfit += d.TotalProfit
		totalOrders += d.OrderCount
	}

	// Asumsi biaya operasional 20% dari gross profit
	operatingCosts := totalProfit * 0.2
	netProfit := totalProfit - operatingCosts

	profitMargin := float64(0)
	if totalRevenue > 0 {
		profitMargin = (netProfit / totalRevenue) * 100
	}

	avgOrderValue := float64(0)
	if totalOrders > 0 {
		avgOrderValue = totalRevenue / float64(totalOrders)
	}

	return &FinancialSummary{
		Period:            startDate.Format("2006-01-02") + " to " + endDate.Format("2006-01-02"),
		TotalRevenue:      totalRevenue,
		TotalCOGS:         totalCOGS,
		GrossProfit:       totalProfit,
		OperatingCosts:    operatingCosts,
		NetProfit:         netProfit,
		ProfitMargin:      profitMargin,
		AverageOrderValue: avgOrderValue,
		TotalOrders:       totalOrders,
	}, nil
}

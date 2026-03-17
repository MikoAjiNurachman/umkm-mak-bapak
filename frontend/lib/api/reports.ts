import apiClient from './client';

export interface DailyReport {
  date: string;
  total_sales: number;
  order_count: number;
  average_order: number;
}

export interface SalesData {
  date: string;
  total_sales: number;
  order_count: number;
  total_profit: number;
}

export interface SalesReport {
  start_date: string;
  end_date: string;
  total_sales: number;
  total_profit: number;
  order_count: number;
  daily_data: SalesData[];
}

export interface ProductSales {
  product_id: string;
  product_name: string;
  quantity: number;
  total_sales: number;
}

export interface ProductReport {
  start_date: string;
  end_date: string;
  top_products: ProductSales[];
}

export const reportsApi = {
  getDailyReport: async (date?: string) => {
    const params = date ? { date } : {};
    const response = await apiClient.get('/reports/daily', { params });
    return response.data.data as DailyReport;
  },

  getSalesReport: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/reports/sales', { params });
    return response.data.data as SalesReport;
  },

  getProductReport: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/reports/products', { params });
    return response.data.data as ProductReport;
  },
};
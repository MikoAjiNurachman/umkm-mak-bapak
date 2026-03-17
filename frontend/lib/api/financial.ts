import apiClient from './client';

export interface COGSReport {
  start_date: string;
  end_date: string;
  total_cogs: number;
  total_revenue: number;
  gross_profit: number;
  gross_profit_margin: number;
  avg_cogs_per_order: number;
}

export interface BEPReport {
  start_date: string;
  end_date: string;
  fixed_costs: number;
  variable_cost_per_unit: number;
  selling_price_per_unit: number;
  bep_units: number;
  bep_revenue: number;
  current_sales: number;
  current_units: number;
  is_profitable: boolean;
  margin_of_safety: number;
}

export interface ROIReport {
  start_date: string;
  end_date: string;
  investment: number;
  net_profit: number;
  roi: number;
  roi_per_day: number;
  payback_period: number;
}

export interface FinancialSummary {
  period: string;
  total_revenue: number;
  total_cogs: number;
  gross_profit: number;
  operating_costs: number;
  net_profit: number;
  profit_margin: number;
  average_order_value: number;
  total_orders: number;
}

export const financialApi = {
  getCOGS: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/financial/cogs', { params });
    return response.data.data as COGSReport;
  },

  getBEP: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/financial/bep', { params });
    return response.data.data as BEPReport;
  },

  getROI: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/financial/roi', { params });
    return response.data.data as ROIReport;
  },

  getFinancialSummary: async (startDate?: string, endDate?: string) => {
    const params: { start_date?: string; end_date?: string } = {};
    if (startDate) params.start_date = startDate;
    if (endDate) params.end_date = endDate;
    const response = await apiClient.get('/financial/summary', { params });
    return response.data.data as FinancialSummary;
  },
};

import apiClient from './client';

export interface OrderItem {
  product_id: string;
  quantity: number;
}

export interface OrderItemResponse {
  id: string;
  product_id: string;
  product: {
    name: string;
    price: number;
  };
  quantity: number;
  unit_price: number;
  subtotal: number;
}

export interface Order {
  id: string;
  order_number: string;
  status: string;
  total_amount: number;
  total_cost: number;
  profit: number;
  payment_method: string;
  notes: string;
  items: OrderItemResponse[];
  created_at: string;
}

export interface CreateOrderRequest {
  items: { product_id: string; quantity: number }[];
  payment_method: string;
  notes?: string;
}

export const ordersApi = {
  getAll: async (params?: { start_date?: string; end_date?: string; status?: string }) => {
    const response = await apiClient.get('/orders', { params });
    return response.data.data as Order[];
  },

  getById: async (id: string) => {
    const response = await apiClient.get(`/orders/${id}`);
    return response.data.data as Order;
  },

  create: async (data: CreateOrderRequest) => {
    const response = await apiClient.post('/orders', data);
    return response.data.data as Order;
  },

  updateStatus: async (id: string, status: string) => {
    const response = await apiClient.put(`/orders/${id}/status`, { status });
    return response.data;
  },
};
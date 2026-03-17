import apiClient from './client';

export interface Product {
  id: string;
  sku: string;
  name: string;
  category: string;
  description: string;
  price: number;
  cost: number;
  image_url: string;
  is_active: boolean;
  inventory?: {
    quantity: number;
    min_stock: number;
  };
}

export interface ProductRequest {
  sku: string;
  name: string;
  category: string;
  description: string;
  price: number;
  cost: number;
  image_url: string;
  stock: number;
}

export const productsApi = {
  getAll: async (category?: string, activeOnly?: boolean) => {
    const params = new URLSearchParams();
    if (category) params.append('category', category);
    if (activeOnly) params.append('active_only', 'true');
    const response = await apiClient.get(`/products?${params}`);
    return response.data.data as Product[];
  },

  getById: async (id: string) => {
    const response = await apiClient.get(`/products/${id}`);
    return response.data.data as Product;
  },

  create: async (data: ProductRequest) => {
    const response = await apiClient.post('/products', data);
    return response.data;
  },

  update: async (id: string, data: ProductRequest) => {
    const response = await apiClient.put(`/products/${id}`, data);
    return response.data;
  },

  delete: async (id: string) => {
    const response = await apiClient.delete(`/products/${id}`);
    return response.data;
  },
};
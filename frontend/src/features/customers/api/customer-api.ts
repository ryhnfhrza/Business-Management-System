import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface CustomerDTO {
  id: string;
  business_id: string;
  customer_code: string;
  name: string;
  phone: string | null;
  email: string | null;
  address: string | null;
  notes: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface POSCustomerDTO {
  id: string;
  customer_code: string;
  name: string;
  phone: string | null;
  email: string | null;
}

export interface CustomerSaleItemDTO {
  id: string;
  transaction_number: string;
  created_at: string;
  grand_total: number;
  status: 'COMPLETED' | 'VOIDED';
  cashier_name: string;
  item_count: number;
}

export interface CustomerSummaryDTO {
  customer_id: string;
  active_transactions_count: number;
  voided_transactions_count: number;
  total_active_spent: number;
  last_transaction_at: string | null;
}

export interface CustomerPayload {
  name: string;
  phone?: string;
  email?: string;
  address?: string;
  notes?: string;
}

export interface CustomerListParams {
  search?: string;
  status?: string;
  sort_by?: string;
  page?: number;
  limit?: number;
}

export const customerApi = {
  list: async (params: CustomerListParams = {}) => {
    const res = await apiClient.get<{ data: CustomerDTO[]; meta: PaginationMeta }>('/customers', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  listForPOS: async (search = '') => {
    const res = await apiClient.get<{ data: POSCustomerDTO[] }>('/pos/customers', {
      params: search ? { search } : undefined,
    });
    return res.data.data;
  },
  getById: async (id: string) => {
    const res = await apiClient.get<{ data: CustomerDTO }>(`/customers/${id}`);
    return res.data.data;
  },
  create: async (payload: CustomerPayload) => {
    const res = await apiClient.post<{ data: CustomerDTO }>('/customers', payload);
    return res.data.data;
  },
  update: async (id: string, payload: CustomerPayload) => {
    const res = await apiClient.put<{ data: CustomerDTO }>(`/customers/${id}`, payload);
    return res.data.data;
  },
  updateStatus: async (id: string, is_active: boolean) => {
    const res = await apiClient.patch<{ data: CustomerDTO }>(`/customers/${id}/status`, { is_active });
    return res.data.data;
  },
  getSummary: async (id: string) => {
    const res = await apiClient.get<{ data: CustomerSummaryDTO }>(`/customers/${id}/summary`);
    return res.data.data;
  },
  getSalesHistory: async (id: string, page = 1, limit = 15) => {
    const res = await apiClient.get<{ data: CustomerSaleItemDTO[]; meta: PaginationMeta }>(`/customers/${id}/sales`, {
      params: { page, limit },
    });
    return { items: res.data.data, meta: res.data.meta };
  },
};

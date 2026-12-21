import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface SupplierDTO {
  id: string;
  business_id: string;
  supplier_code: string;
  name: string;
  contact_person: string | null;
  phone: string | null;
  email: string | null;
  address: string | null;
  notes: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface SupplierPayload {
  name: string;
  contact_person?: string;
  phone?: string;
  email?: string;
  address?: string;
  notes?: string;
}

export interface SupplierListParams {
  search?: string;
  status?: string;
  sort_by?: string;
  page?: number;
  limit?: number;
}

export const supplierApi = {
  list: async (params: SupplierListParams = {}) => {
    const res = await apiClient.get<{ data: SupplierDTO[]; meta: PaginationMeta }>('/suppliers', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  getById: async (id: string) => {
    const res = await apiClient.get<{ data: SupplierDTO }>(`/suppliers/${id}`);
    return res.data.data;
  },
  create: async (payload: SupplierPayload) => {
    const res = await apiClient.post<{ data: SupplierDTO }>('/suppliers', payload);
    return res.data.data;
  },
  update: async (id: string, payload: SupplierPayload) => {
    const res = await apiClient.put<{ data: SupplierDTO }>(`/suppliers/${id}`, payload);
    return res.data.data;
  },
  updateStatus: async (id: string, is_active: boolean) => {
    const res = await apiClient.patch<{ data: SupplierDTO }>(`/suppliers/${id}/status`, { is_active });
    return res.data.data;
  },
};

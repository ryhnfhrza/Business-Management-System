import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface TransferItemDTO {
  id: string;
  transfer_id: string;
  product_id: string;
  product_name: string;
  sku: string | null;
  unit: string;
  quantity: string;
}

export interface TransferListItemDTO {
  id: string;
  business_id: string;
  from_store_id: string;
  from_store_name: string;
  to_store_id: string;
  to_store_name: string;
  transfer_number: string;
  transfer_date: string;
  status: 'DRAFT' | 'IN_TRANSIT' | 'COMPLETED' | 'CANCELLED';
  notes: string | null;
  item_count: number;
  created_by_name: string;
  created_at: string;
}

export interface TransferDetailDTO {
  id: string;
  business_id: string;
  from_store_id: string;
  from_store_name: string;
  to_store_id: string;
  to_store_name: string;
  transfer_number: string;
  transfer_date: string;
  status: 'DRAFT' | 'IN_TRANSIT' | 'COMPLETED' | 'CANCELLED';
  notes: string | null;
  created_by_name: string;
  dispatched_at?: string | null;
  received_at?: string | null;
  cancelled_at?: string | null;
  cancel_reason?: string | null;
  items: TransferItemDTO[];
  created_at: string;
  updated_at: string;
}

export interface CreateTransferPayload {
  from_store_id: string;
  to_store_id: string;
  transfer_date: string;
  notes?: string;
  items: { product_id: string; quantity: string }[];
}

export const transferApi = {
  list: async (params: { store_id?: string; status?: string; search?: string; page?: number; limit?: number } = {}) => {
    const res = await apiClient.get<{ data: TransferListItemDTO[]; meta: PaginationMeta }>('/stock-transfers', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  getById: async (id: string) => {
    const res = await apiClient.get<{ data: TransferDetailDTO }>(`/stock-transfers/${id}`);
    return res.data.data;
  },
  create: async (payload: CreateTransferPayload) => {
    const res = await apiClient.post<{ data: TransferDetailDTO }>('/stock-transfers', payload);
    return res.data.data;
  },
  dispatch: async (id: string) => {
    const res = await apiClient.post<{ data: TransferDetailDTO }>(`/stock-transfers/${id}/dispatch`);
    return res.data.data;
  },
  receive: async (id: string) => {
    const res = await apiClient.post<{ data: TransferDetailDTO }>(`/stock-transfers/${id}/receive`);
    return res.data.data;
  },
  cancel: async (id: string, reason: string) => {
    const res = await apiClient.post<{ data: TransferDetailDTO }>(`/stock-transfers/${id}/cancel`, { reason });
    return res.data.data;
  },
};

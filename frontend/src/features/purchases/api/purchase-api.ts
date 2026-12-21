import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface PurchaseItemDTO {
  id: string;
  purchase_id: string;
  product_id: string;
  product_name: string;
  sku: string | null;
  unit: string;
  quantity: string;
  received_quantity: string;
  remaining_quantity: string;
  unit_cost: number;
  subtotal: number;
}

export interface PurchaseReceiptItemDTO {
  id: string;
  purchase_item_id: string;
  product_id: string;
  product_name: string;
  sku: string | null;
  unit: string;
  quantity_received: string;
}

export interface PurchaseReceiptDTO {
  id: string;
  purchase_id: string;
  receipt_number: string;
  received_at: string;
  notes: string | null;
  received_by_name: string;
  items: PurchaseReceiptItemDTO[];
}

export interface PurchasePaymentDTO {
  id: string;
  purchase_id: string;
  payment_date: string;
  amount: number;
  payment_method: string;
  reference_number: string | null;
  notes: string | null;
  created_by_name: string;
  created_at: string;
}

export interface PurchaseListItemDTO {
  id: string;
  business_id: string;
  supplier_id: string;
  supplier_name: string;
  purchase_number: string;
  purchase_date: string;
  status: 'DRAFT' | 'PARTIALLY_RECEIVED' | 'RECEIVED' | 'CANCELLED';
  payment_status: 'UNPAID' | 'PARTIALLY_PAID' | 'PAID';
  subtotal: number;
  grand_total: number;
  paid_amount: number;
  remaining_amount: number;
  item_count: number;
  created_by_name: string;
  created_at: string;
}

export interface PurchaseDetailDTO {
  id: string;
  business_id: string;
  store_id: string;
  supplier_id: string;
  supplier_name: string;
  supplier_code: string;
  supplier_phone: string | null;
  purchase_number: string;
  purchase_date: string;
  status: 'DRAFT' | 'PARTIALLY_RECEIVED' | 'RECEIVED' | 'CANCELLED';
  payment_status: 'UNPAID' | 'PARTIALLY_PAID' | 'PAID';
  subtotal: number;
  grand_total: number;
  paid_amount: number;
  remaining_amount: number;
  notes: string | null;
  created_by_name: string;
  cancelled_at?: string | null;
  cancel_reason?: string | null;
  items: PurchaseItemDTO[];
  receipts: PurchaseReceiptDTO[];
  payments: PurchasePaymentDTO[];
  created_at: string;
  updated_at: string;
}

export interface SupplierPurchasesResponse {
  summary: {
    total_purchases_count: number;
    total_purchase_amount: number;
    total_paid_amount: number;
  };
  items: PurchaseListItemDTO[];
  meta: PaginationMeta;
}

export interface PurchaseListParams {
  store_id?: string;
  supplier_id?: string;
  status?: string;
  start_date?: string;
  end_date?: string;
  search?: string;
  page?: number;
  limit?: number;
}

export interface CreatePurchasePayload {
  supplier_id: string;
  purchase_date: string;
  notes?: string;
  items: {
    product_id: string;
    quantity: string;
    unit_cost: number;
  }[];
}

export const purchaseApi = {
  list: async (params: PurchaseListParams = {}) => {
    const res = await apiClient.get<{ data: PurchaseListItemDTO[]; meta: PaginationMeta }>('/purchases', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  getById: async (id: string) => {
    const res = await apiClient.get<{ data: PurchaseDetailDTO }>(`/purchases/${id}`);
    return res.data.data;
  },
  create: async (payload: CreatePurchasePayload) => {
    const res = await apiClient.post<{ data: PurchaseDetailDTO }>('/purchases', payload);
    return res.data.data;
  },
  cancel: async (id: string, reason: string) => {
    const res = await apiClient.post<{ data: PurchaseDetailDTO }>(`/purchases/${id}/cancel`, { reason });
    return res.data.data;
  },
  receive: async (
    id: string,
    payload: { notes?: string; items: { purchase_item_id: string; quantity_received: string }[] },
  ) => {
    const res = await apiClient.post<{ data: PurchaseDetailDTO }>(`/purchases/${id}/receive`, payload);
    return res.data.data;
  },
  recordPayment: async (
    id: string,
    payload: {
      payment_date: string;
      amount: number;
      payment_method: string;
      reference_number?: string;
      notes?: string;
    },
  ) => {
    const res = await apiClient.post<{ data: PurchaseDetailDTO }>(`/purchases/${id}/payments`, payload);
    return res.data.data;
  },
  listBySupplier: async (supplierId: string, page = 1, limit = 10) => {
    const res = await apiClient.get<{ data: SupplierPurchasesResponse }>(`/suppliers/${supplierId}/purchases`, {
      params: { page, limit },
    });
    return res.data.data;
  },
};

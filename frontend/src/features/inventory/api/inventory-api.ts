import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface InventorySummaryDTO {
  total_products: number;
  in_stock_count: number;
  low_stock_count: number;
  out_of_stock_count: number;
}

export interface InventoryItemDTO {
  id: string;
  business_id: string;
  store_id: string;
  product_id: string;
  product_name: string;
  sku: string | null;
  barcode: string | null;
  unit: string;
  minimum_stock: string;
  quantity: string;
  is_low_stock: boolean;
  is_out_of_stock: boolean;
  product_status: string;
  updated_at: string;
}

export interface StockMovementDTO {
  id: string;
  business_id: string;
  store_id: string;
  product_id: string;
  product_name: string;
  sku: string | null;
  unit: string;
  movement_type: 'STOCK_IN' | 'STOCK_OUT' | 'SALE' | 'SALE_VOID' | 'ADJUSTMENT';
  quantity: string;
  quantity_before: string;
  quantity_after: string;
  difference: string;
  notes?: string;
  created_by: string;
  created_by_name: string;
  created_at: string;
}

export interface InventoryListResponse {
  success: boolean;
  data: InventoryItemDTO[];
  meta: PaginationMeta;
}

export interface MovementListResponse {
  success: boolean;
  data: StockMovementDTO[];
  meta: PaginationMeta;
}

export async function getInventorySummaryApi(): Promise<InventorySummaryDTO> {
  const res = await apiClient.get<{ data: InventorySummaryDTO }>('/inventory/summary');
  return res.data.data;
}

export async function listInventoryApi(params: {
  search?: string;
  low_stock_only?: boolean;
  page?: number;
  limit?: number;
}): Promise<InventoryListResponse> {
  const res = await apiClient.get<InventoryListResponse>('/inventory', { params });
  return res.data;
}

export async function listLowStockApi(params: {
  search?: string;
  page?: number;
  limit?: number;
}): Promise<InventoryListResponse> {
  const res = await apiClient.get<InventoryListResponse>('/inventory/low-stock', { params });
  return res.data;
}

export async function stockInApi(payload: {
  product_id: string;
  quantity: string;
  notes?: string;
}): Promise<InventoryItemDTO> {
  const res = await apiClient.post<{ data: InventoryItemDTO }>('/inventory/stock-in', payload);
  return res.data.data;
}

export async function stockOutApi(payload: {
  product_id: string;
  quantity: string;
  notes: string;
}): Promise<InventoryItemDTO> {
  const res = await apiClient.post<{ data: InventoryItemDTO }>('/inventory/stock-out', payload);
  return res.data.data;
}

export async function adjustStockApi(payload: {
  product_id: string;
  actual_quantity: string;
  notes: string;
}): Promise<InventoryItemDTO> {
  const res = await apiClient.post<{ data: InventoryItemDTO }>('/inventory/adjustments', payload);
  return res.data.data;
}

export async function listMovementsApi(params: {
  product_id?: string;
  movement_type?: string;
  start_date?: string;
  end_date?: string;
  search?: string;
  sort_dir?: string;
  page?: number;
  limit?: number;
}): Promise<MovementListResponse> {
  const res = await apiClient.get<MovementListResponse>('/inventory/movements', { params });
  return res.data;
}

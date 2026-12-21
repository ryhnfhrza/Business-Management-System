import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface ProductDTO {
  id: string;
  business_id: string;
  category_id: string | null;
  category_name?: string | null;
  name: string;
  sku: string | null;
  barcode: string | null;
  description?: string;
  image_url: string | null;
  purchase_price: number;
  selling_price: number;
  unit: string;
  minimum_stock: string;
  stock_quantity: string;
  status: 'ACTIVE' | 'INACTIVE';
  created_at: string;
  updated_at: string;
}

export interface ProductListResponse {
  success: boolean;
  data: ProductDTO[];
  meta: PaginationMeta;
}

export interface CreateProductPayload {
  category_id?: string | null;
  name: string;
  sku?: string | null;
  barcode?: string | null;
  description?: string;
  image_url?: string | null;
  purchase_price: number;
  selling_price: number;
  unit: string;
  minimum_stock?: string;
}

export interface UpdateProductPayload extends CreateProductPayload {
  status: 'ACTIVE' | 'INACTIVE';
}

export async function listProductsApi(params: {
  search?: string;
  category_id?: string;
  status?: string;
  sort_by?: string;
  page?: number;
  limit?: number;
}): Promise<ProductListResponse> {
  const res = await apiClient.get<ProductListResponse>('/products', { params });
  return res.data;
}

export async function getProductApi(id: string): Promise<ProductDTO> {
  const res = await apiClient.get<{ data: ProductDTO }>(`/products/${id}`);
  return res.data.data;
}

export async function createProductApi(payload: CreateProductPayload): Promise<ProductDTO> {
  const res = await apiClient.post<{ data: ProductDTO }>('/products', payload);
  return res.data.data;
}

export async function updateProductApi(
  id: string,
  payload: UpdateProductPayload,
): Promise<ProductDTO> {
  const res = await apiClient.patch<{ data: ProductDTO }>(`/products/${id}`, payload);
  return res.data.data;
}

export async function deleteProductApi(id: string): Promise<void> {
  await apiClient.delete(`/products/${id}`);
}

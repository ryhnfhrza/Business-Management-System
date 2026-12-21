import { apiClient } from '@/lib/api-client';

export interface CategoryDTO {
  id: string;
  business_id: string;
  name: string;
  description?: string;
  status: 'ACTIVE' | 'INACTIVE';
  product_count: number;
  created_at: string;
  updated_at: string;
}

export interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface CategoryListResponse {
  success: boolean;
  data: CategoryDTO[];
  meta: PaginationMeta;
}

export interface CreateCategoryPayload {
  name: string;
  description?: string;
}

export interface UpdateCategoryPayload {
  name: string;
  description?: string;
  status: 'ACTIVE' | 'INACTIVE';
}

export async function listCategoriesApi(params: {
  search?: string;
  status?: string;
  page?: number;
  limit?: number;
}): Promise<CategoryListResponse> {
  const res = await apiClient.get<CategoryListResponse>('/categories', { params });
  return res.data;
}

export async function createCategoryApi(payload: CreateCategoryPayload): Promise<CategoryDTO> {
  const res = await apiClient.post<{ data: CategoryDTO }>('/categories', payload);
  return res.data.data;
}

export async function updateCategoryApi(
  id: string,
  payload: UpdateCategoryPayload,
): Promise<CategoryDTO> {
  const res = await apiClient.patch<{ data: CategoryDTO }>(`/categories/${id}`, payload);
  return res.data.data;
}

export async function deleteCategoryApi(id: string): Promise<void> {
  await apiClient.delete(`/categories/${id}`);
}

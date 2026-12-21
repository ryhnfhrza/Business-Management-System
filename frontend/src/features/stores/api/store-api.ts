import { apiClient } from '@/lib/api-client';

export interface StoreDTO {
  id: string;
  business_id: string;
  name: string;
  code: string;
  address?: string;
  phone?: string;
  timezone: string;
  is_primary: boolean;
  status: 'ACTIVE' | 'INACTIVE';
}

export interface CreateStorePayload {
  name: string;
  code: string;
  address?: string;
  phone?: string;
  timezone?: string;
}

export interface UpdateStorePayload {
  name: string;
  address?: string;
  phone?: string;
}

export const storeApi = {
  list: async () => {
    const res = await apiClient.get<{ data: StoreDTO[] }>('/stores');
    return res.data.data;
  },
  create: async (payload: CreateStorePayload) => {
    const res = await apiClient.post<{ data: StoreDTO }>('/stores', payload);
    return res.data.data;
  },
  update: async (id: string, payload: UpdateStorePayload) => {
    const res = await apiClient.patch<{ data: StoreDTO }>(`/stores/${id}`, payload);
    return res.data.data;
  },
  updateStatus: async (id: string, status: 'ACTIVE' | 'INACTIVE') => {
    const res = await apiClient.patch<{ data: StoreDTO }>(`/stores/${id}/status`, { status });
    return res.data.data;
  },
  setMain: async (id: string) => {
    const res = await apiClient.patch<{ data: StoreDTO }>(`/stores/${id}/main`);
    return res.data.data;
  },
};

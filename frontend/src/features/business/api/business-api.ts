import { apiClient } from '@/lib/api-client';

export interface BusinessDTO {
  id: string;
  tenant_id: string;
  name: string;
  category?: string;
  business_model?: string;
  enable_consignment?: boolean;
  enable_batch_expiry?: boolean;
  auto_open_cash_drawer?: boolean;
  description?: string;
  phone?: string;
  email?: string;
  address?: string;
  logo_url?: string | null;
  currency: string;
  timezone: string;
  tax_percentage: string;
  status: string;
}

export interface StoreDTO {
  id: string;
  business_id: string;
  name: string;
  code: string;
  address?: string;
  phone?: string;
  timezone: string;
  is_primary: boolean;
  status: string;
}

export interface UpdateBusinessPayload {
  name: string;
  category: string;
  business_model?: string;
  enable_consignment?: boolean;
  enable_batch_expiry?: boolean;
  auto_open_cash_drawer?: boolean;
  description?: string;
  phone?: string;
  email?: string;
  address?: string;
  tax_percentage: string;
}

export interface CreateBusinessPayload {
  name: string;
  category: string;
  phone?: string;
  address?: string;
}

export async function getBusinessApi(businessId: string): Promise<BusinessDTO> {
  const res = await apiClient.get<{ data: BusinessDTO }>(`/businesses/${businessId}`);
  return res.data.data;
}

export async function updateBusinessApi(
  businessId: string,
  payload: UpdateBusinessPayload,
): Promise<BusinessDTO> {
  const res = await apiClient.patch<{ data: BusinessDTO }>(`/businesses/${businessId}`, payload);
  return res.data.data;
}

export async function createBusinessApi(payload: CreateBusinessPayload): Promise<BusinessDTO> {
  const res = await apiClient.post<{ data: BusinessDTO }>('/businesses', payload);
  return res.data.data;
}

export async function listStoresApi(): Promise<StoreDTO[]> {
  const res = await apiClient.get<{ data: StoreDTO[] }>('/stores');
  return res.data.data;
}

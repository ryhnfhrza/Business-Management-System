import { apiClient } from '@/lib/api-client';

export interface UserDTO {
  id: string;
  name: string;
  email: string;
  avatar_url?: string | null;
  status: string;
  must_change_password: boolean;
}

export interface BusinessSummaryDTO {
  id: string;
  tenant_id: string;
  name: string;
  category?: string;
  business_model?: string;
  enable_consignment?: boolean;
  enable_batch_expiry?: boolean;
  auto_open_cash_drawer?: boolean;
  currency: string;
  timezone: string;
  tax_percentage: string;
  role: string;
  primary_store_id: string;
  primary_store_name: string;
}

export interface MeResponse {
  user: UserDTO;
  businesses: BusinessSummaryDTO[];
  active_business_id?: string;
  active_role?: string;
  active_permissions?: string[];
}

export interface AuthResponse {
  user: UserDTO;
  active_business_id?: string;
  csrf_token: string;
}

export interface RegisterPayload {
  name: string;
  email: string;
  password: string;
  password_confirmation: string;
  business_name: string;
  business_category: string;
  phone?: string;
  address?: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface UpdateProfilePayload {
  name: string;
  avatar_url?: string | null;
}

export interface ChangePasswordPayload {
  old_password: string;
  new_password: string;
  new_password_confirmation: string;
}

export async function registerApi(payload: RegisterPayload): Promise<AuthResponse> {
  const res = await apiClient.post<{ data: AuthResponse }>('/auth/register', payload);
  return res.data.data;
}

export async function loginApi(payload: LoginPayload): Promise<AuthResponse> {
  const res = await apiClient.post<{ data: AuthResponse }>('/auth/login', payload);
  return res.data.data;
}

export async function logoutApi(): Promise<void> {
  await apiClient.post('/auth/logout');
}

export async function fetchMeApi(): Promise<MeResponse> {
  const res = await apiClient.get<{ data: MeResponse }>('/auth/me');
  return res.data.data;
}

export async function updateProfileApi(payload: UpdateProfilePayload): Promise<UserDTO> {
  const res = await apiClient.patch<{ data: UserDTO }>('/auth/profile', payload);
  return res.data.data;
}

export async function changePasswordApi(payload: ChangePasswordPayload): Promise<void> {
  await apiClient.post('/auth/change-password', payload);
}

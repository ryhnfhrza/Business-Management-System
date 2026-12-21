import { apiClient } from '@/lib/api-client';

export interface MemberDTO {
  membership_id: string;
  business_id: string;
  user_id: string;
  name: string;
  email: string;
  role: string;
  status: string;
  must_change_password: boolean;
}

export interface CreateCashierPayload {
  name: string;
  email: string;
  temporary_password: string;
  role?: 'CASHIER' | 'WAREHOUSE' | 'FINANCE' | 'STORE_MANAGER';
  store_id?: string;
}

export interface PermissionItemDTO {
  code: string;
  description: string;
}

export interface MemberPermissionsDTO {
  membership_id: string;
  role: string;
  role_permissions: string[];
  effective_permissions: string[];
  all_permissions: PermissionItemDTO[];
}

export async function listMembersApi(businessId: string): Promise<MemberDTO[]> {
  const res = await apiClient.get<{ data: MemberDTO[] }>(`/businesses/${businessId}/members`);
  return res.data.data;
}

export async function createCashierApi(
  businessId: string,
  payload: CreateCashierPayload,
): Promise<MemberDTO> {
  const res = await apiClient.post<{ data: MemberDTO }>(
    `/businesses/${businessId}/members`,
    payload,
  );
  return res.data.data;
}

export async function updateMemberStatusApi(
  businessId: string,
  memberId: string,
  status: 'ACTIVE' | 'INACTIVE',
): Promise<MemberDTO> {
  const res = await apiClient.patch<{ data: MemberDTO }>(
    `/businesses/${businessId}/members/${memberId}`,
    { status },
  );
  return res.data.data;
}

export async function getMemberPermissionsApi(
  businessId: string,
  memberId: string,
): Promise<MemberPermissionsDTO> {
  const res = await apiClient.get<{ data: MemberPermissionsDTO }>(
    `/businesses/${businessId}/members/${memberId}/permissions`,
  );
  return res.data.data;
}

export async function updateMemberPermissionsApi(
  businessId: string,
  memberId: string,
  permissions: string[],
): Promise<MemberPermissionsDTO> {
  const res = await apiClient.put<{ data: MemberPermissionsDTO }>(
    `/businesses/${businessId}/members/${memberId}/permissions`,
    { permissions },
  );
  return res.data.data;
}

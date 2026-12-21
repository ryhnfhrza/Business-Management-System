import { apiClient } from '@/lib/api-client';

export interface CashAccountDTO {
  id: string;
  business_id: string;
  store_id?: string | null;
  store_name: string;
  name: string;
  account_type: 'CASH' | 'BANK' | 'E_WALLET' | 'QRIS';
  account_number: string;
  current_balance: number;
  is_active: boolean;
  created_at: string;
}

export interface AccountMutationDTO {
  id: string;
  account_id: string;
  mutation_type: string;
  amount: number;
  balance_before: number;
  balance_after: number;
  reference_type: string;
  notes: string;
  created_by_name: string;
  created_at: string;
}

export interface StoreBudgetDTO {
  id: string;
  store_id: string;
  store_name: string;
  store_code: string;
  budget_month: string;
  revenue_target: number;
  expense_budget: number;
  actual_revenue: number;
  actual_expense: number;
  revenue_achieve_pct: number;
  expense_usage_pct: number;
  notes: string;
}

export interface CashierShiftDTO {
  id: string;
  store_id: string;
  store_name: string;
  cashier_id: string;
  cashier_name: string;
  status: 'OPEN' | 'CLOSED';
  opening_cash: number;
  expected_cash: number;
  actual_cash?: number | null;
  cash_difference?: number | null;
  total_cash_sales: number;
  total_non_cash_sales: number;
  total_cash_in?: number;
  total_cash_drop?: number;
  total_cash_out?: number;
  transaction_count: number;
  deposit_account_id?: string | null;
  notes: string;
  opened_at: string;
  closed_at?: string | null;
}

export interface ShiftCashMovementDTO {
  id: string;
  shift_id: string;
  movement_type: 'CASH_DROP' | 'CASH_IN' | 'CASH_OUT';
  amount: number;
  target_account_id?: string | null;
  target_account_name?: string;
  notes: string;
  created_by_name: string;
  created_at: string;
}

export interface ConsignmentItemDTO {
  id: string;
  product_id: string;
  product_name: string;
  sku: string;
  unit: string;
  qty_received: string;
  qty_sold: string;
  qty_returned: string;
  unit_cost: number;
  subtotal_settled: number;
}

export interface ConsignmentDTO {
  id: string;
  store_id: string;
  store_name: string;
  supplier_id: string;
  supplier_name: string;
  consignment_number: string;
  status: 'ACTIVE' | 'SETTLED' | 'RETURNED';
  notes: string;
  created_by_name: string;
  created_at: string;
  items: ConsignmentItemDTO[];
}

export interface PromotionDTO {
  id: string;
  store_id?: string | null;
  store_name?: string;
  code?: string | null;
  name: string;
  promo_type: 'PERCENTAGE' | 'FIXED' | 'BUNDLE';
  discount_value: number;
  min_purchase: number;
  max_discount?: number | null;
  applicable_days: string;
  start_date: string;
  end_date: string;
  usage_limit?: number | null;
  used_count: number;
  is_active: boolean;
}

export interface LoyaltySettingsDTO {
  business_id: string;
  is_enabled: boolean;
  earn_amount_per_point: number;
  redeem_value_per_point: number;
  silver_min_points: number;
  gold_min_points: number;
  platinum_min_points: number;
}

export interface CustomerLoyaltyDTO {
  customer_id: string;
  customer_name: string;
  phone: string;
  loyalty_points: number;
  lifetime_points: number;
  loyalty_tier: string;
}

export interface InventoryBatchDTO {
  id: string;
  store_id: string;
  store_name: string;
  product_id: string;
  product_name: string;
  sku: string;
  unit: string;
  batch_number: string;
  expiry_date: string;
  quantity: string;
  days_to_expiry: number;
  expiry_status: 'EXPIRED' | 'EXPIRING_SOON' | 'SAFE';
  notes: string;
}

export interface BranchStaffDTO {
  membership_id: string;
  user_id: string;
  name: string;
  email: string;
  role: string;
  status: 'ACTIVE' | 'INACTIVE';
}

export interface CashierScheduleDTO {
  id: string;
  store_id: string;
  store_name: string;
  user_id: string;
  user_name: string;
  shift_date: string;
  shift_name: string;
  start_time: string;
  end_time: string;
  status: 'SCHEDULED' | 'COMPLETED' | 'ABSENT';
  notes: string;
}

export const enterpriseApi = {
  // Cash & Bank Accounts
  listAccounts: async () => (await apiClient.get<{ data: CashAccountDTO[] }>('/cash-accounts')).data.data,
  createAccount: async (payload: {
    store_id?: string;
    name: string;
    account_type: string;
    account_number?: string;
    opening_balance: number;
  }) => (await apiClient.post<{ data: CashAccountDTO }>('/cash-accounts', payload)).data.data,
  transferAccounts: async (payload: {
    from_account_id: string;
    to_account_id: string;
    amount: number;
    notes?: string;
  }) => apiClient.post('/cash-accounts/transfer', payload),
  listMutations: async (accountId: string) =>
    (await apiClient.get<{ data: AccountMutationDTO[] }>(`/cash-accounts/${accountId}/mutations`)).data.data,

  // Store Budgets
  listBudgets: async (month: string, storeId?: string) =>
    (await apiClient.get<{ data: StoreBudgetDTO[] }>('/budgets', { params: { month, store_id: storeId } })).data.data,
  upsertBudget: async (payload: {
    store_id: string;
    budget_month: string;
    revenue_target: number;
    expense_budget: number;
    notes?: string;
  }) => apiClient.put('/budgets', payload),

  // Cashier Shifts
  getActiveShift: async () => (await apiClient.get<{ data: CashierShiftDTO | null }>('/shifts/active')).data.data,
  openShift: async (payload: { store_id?: string; opening_cash: number; notes?: string }) =>
    (await apiClient.post<{ data: CashierShiftDTO }>('/shifts/open', payload)).data.data,
  closeShift: async (shiftId: string, payload: { actual_cash: number; deposit_account_id?: string; notes?: string }) =>
    (await apiClient.post<{ data: CashierShiftDTO }>(`/shifts/${shiftId}/close`, payload)).data.data,
  listShifts: async (storeId?: string) =>
    (await apiClient.get<{ data: CashierShiftDTO[] }>('/shifts', { params: { store_id: storeId } })).data.data,
  listShiftCashMovements: async (shiftId: string) =>
    (await apiClient.get<{ data: ShiftCashMovementDTO[] }>(`/shifts/${shiftId}/cash-movements`)).data.data,
  recordShiftCashMovement: async (
    shiftId: string,
    payload: { movement_type: 'CASH_DROP' | 'CASH_IN' | 'CASH_OUT'; amount: number; target_account_id?: string; notes?: string },
  ) => (await apiClient.post<{ data: ShiftCashMovementDTO }>(`/shifts/${shiftId}/cash-movements`, payload)).data.data,

  // Consignments
  listConsignments: async (storeId?: string) =>
    (await apiClient.get<{ data: ConsignmentDTO[] }>('/consignments', { params: { store_id: storeId } })).data.data,
  createConsignment: async (payload: {
    store_id?: string;
    supplier_id: string;
    notes?: string;
    items: { product_id: string; quantity: string; unit_cost: number }[];
  }) => (await apiClient.post<{ data: ConsignmentDTO }>('/consignments', payload)).data.data,
  settleConsignment: async (
    consignmentId: string,
    payload: {
      items: { item_id: string; qty_sold: string; qty_returned: string }[];
      cash_account_id?: string;
      notes?: string;
    },
  ) => (await apiClient.post<{ data: ConsignmentDTO }>(`/consignments/${consignmentId}/settle`, payload)).data.data,

  // Promotions & Vouchers
  listPromotions: async (activeOnly = false) =>
    (await apiClient.get<{ data: PromotionDTO[] }>('/promotions', { params: { active_only: activeOnly } })).data.data,
  createPromotion: async (payload: {
    store_id?: string;
    code?: string;
    name: string;
    promo_type: string;
    discount_value: number;
    min_purchase: number;
    max_discount?: number;
    applicable_days?: string;
    start_date: string;
    end_date: string;
    usage_limit?: number;
  }) => (await apiClient.post<{ data: PromotionDTO }>('/promotions', payload)).data.data,
  togglePromotion: async (promoId: string, is_active: boolean) =>
    apiClient.patch(`/promotions/${promoId}/status`, { is_active }),
  validatePromo: async (code: string, subtotal: number, storeId?: string) =>
    (
      await apiClient.post<{
        data: { promotion_id: string; code: string; name: string; promo_type: string; discount_amount: number };
      }>('/pos/validate-promo', { code, subtotal, store_id: storeId })
    ).data.data,

  // Loyalty
  getLoyaltySettings: async () =>
    (await apiClient.get<{ data: LoyaltySettingsDTO }>('/loyalty/settings')).data.data,
  updateLoyaltySettings: async (payload: LoyaltySettingsDTO) =>
    (await apiClient.put<{ data: LoyaltySettingsDTO }>('/loyalty/settings', payload)).data.data,
  listLoyaltyMembers: async () =>
    (await apiClient.get<{ data: CustomerLoyaltyDTO[] }>('/loyalty/members')).data.data,

  // Inventory Batches
  listBatches: async (storeId?: string) =>
    (await apiClient.get<{ data: InventoryBatchDTO[] }>('/inventory/batches', { params: { store_id: storeId } })).data.data,
  createBatch: async (payload: {
    store_id?: string;
    product_id: string;
    batch_number: string;
    expiry_date: string;
    quantity: string;
    notes?: string;
  }) => (await apiClient.post<{ data: InventoryBatchDTO }>('/inventory/batches', payload)).data.data,

  // Branch Staff & Schedules
  listBranchStaff: async () =>
    (await apiClient.get<{ data: BranchStaffDTO[] }>('/branch-staff')).data.data,
  updateBranchCashierStatus: async (membershipId: string, status: 'ACTIVE' | 'INACTIVE') =>
    apiClient.patch(`/branch-staff/${membershipId}/status`, { status }),
  listSchedules: async (storeId?: string) =>
    (await apiClient.get<{ data: CashierScheduleDTO[] }>('/branch-schedules', { params: { store_id: storeId } })).data.data,
  createSchedule: async (payload: {
    store_id?: string;
    user_id: string;
    shift_date: string;
    shift_name: string;
    start_time: string;
    end_time: string;
    notes?: string;
  }) => (await apiClient.post<{ data: CashierScheduleDTO }>('/branch-schedules', payload)).data.data,
  updateScheduleStatus: async (scheduleId: string, status: 'SCHEDULED' | 'COMPLETED' | 'ABSENT') =>
    apiClient.patch(`/branch-schedules/${scheduleId}/status`, { status }),

  // Upload Receipt
  uploadReceipt: async (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    const res = await apiClient.post<{ data: { url: string } }>('/uploads/receipts', fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return res.data.data.url;
  },
};

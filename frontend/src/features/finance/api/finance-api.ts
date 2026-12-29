import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface FinanceCategoryDTO {
  id: string;
  business_id: string;
  name: string;
  description: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface IncomeDTO {
  id: string;
  business_id: string;
  store_id: string | null;
  category_id: string | null;
  category_name: string | null;
  income_number: string;
  source_type: string;
  amount: number;
  description: string;
  income_date: string;
  payment_method: string | null;
  cash_account_id?: string | null;
  status: 'ACTIVE' | 'VOIDED';
  created_by: string;
  created_by_name: string;
  created_at: string;
  updated_at: string;
}

export interface ExpenseDTO {
  id: string;
  business_id: string;
  store_id: string | null;
  category_id: string;
  category_name: string;
  expense_number: string;
  amount: number;
  description: string;
  expense_date: string;
  payment_method: string | null;
  cash_account_id?: string | null;
  attachment_url: string | null;
  status: 'ACTIVE' | 'VOIDED';
  created_by: string;
  created_by_name: string;
  created_at: string;
  updated_at: string;
}

export interface AuditLogDTO {
  id: string;
  business_id: string;
  user_id: string;
  user_name: string;
  action: string;
  entity_type: string;
  entity_id: string | null;
  old_value: unknown;
  new_value: unknown;
  ip_address: string | null;
  created_at: string;
}

export interface FinanceListParams {
  store_id?: string;
  category_id?: string;
  status?: string;
  start_date?: string;
  end_date?: string;
  search?: string;
  page?: number;
  limit?: number;
}

export interface CreateIncomePayload {
  store_id?: string | null;
  category_id?: string | null;
  amount: number;
  description: string;
  income_date: string;
  payment_method?: string;
  cash_account_id?: string | null;
}

export interface CreateExpensePayload {
  store_id?: string | null;
  category_id: string;
  amount: number;
  description: string;
  expense_date: string;
  payment_method?: string;
  cash_account_id?: string | null;
  attachment_url?: string;
}

export const financeApi = {
  listIncomeCategories: async () => {
    const res = await apiClient.get<{ data: FinanceCategoryDTO[] }>('/income-categories');
    return res.data.data;
  },
  createIncomeCategory: async (payload: { name: string; description?: string }) => {
    const res = await apiClient.post<{ data: FinanceCategoryDTO }>('/income-categories', payload);
    return res.data.data;
  },
  updateIncomeCategory: async (id: string, payload: { name?: string; description?: string; is_active?: boolean }) => {
    const res = await apiClient.patch<{ data: FinanceCategoryDTO }>(`/income-categories/${id}`, payload);
    return res.data.data;
  },

  listExpenseCategories: async () => {
    const res = await apiClient.get<{ data: FinanceCategoryDTO[] }>('/expense-categories');
    return res.data.data;
  },
  createExpenseCategory: async (payload: { name: string; description?: string }) => {
    const res = await apiClient.post<{ data: FinanceCategoryDTO }>('/expense-categories', payload);
    return res.data.data;
  },
  updateExpenseCategory: async (id: string, payload: { name?: string; description?: string; is_active?: boolean }) => {
    const res = await apiClient.patch<{ data: FinanceCategoryDTO }>(`/expense-categories/${id}`, payload);
    return res.data.data;
  },

  listIncomes: async (params: FinanceListParams = {}) => {
    const res = await apiClient.get<{ data: IncomeDTO[]; meta: PaginationMeta }>('/incomes', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  createIncome: async (payload: CreateIncomePayload) => {
    const res = await apiClient.post<{ data: IncomeDTO }>('/incomes', payload);
    return res.data.data;
  },
  updateIncome: async (id: string, payload: Partial<CreateIncomePayload>) => {
    const res = await apiClient.patch<{ data: IncomeDTO }>(`/incomes/${id}`, payload);
    return res.data.data;
  },
  voidIncome: async (id: string) => {
    const res = await apiClient.post<{ data: IncomeDTO }>(`/incomes/${id}/void`);
    return res.data.data;
  },

  listExpenses: async (params: FinanceListParams = {}) => {
    const res = await apiClient.get<{ data: ExpenseDTO[]; meta: PaginationMeta }>('/expenses', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
  createExpense: async (payload: CreateExpensePayload) => {
    const res = await apiClient.post<{ data: ExpenseDTO }>('/expenses', payload);
    return res.data.data;
  },
  updateExpense: async (id: string, payload: Partial<CreateExpensePayload>) => {
    const res = await apiClient.patch<{ data: ExpenseDTO }>(`/expenses/${id}`, payload);
    return res.data.data;
  },
  voidExpense: async (id: string) => {
    const res = await apiClient.post<{ data: ExpenseDTO }>(`/expenses/${id}/void`);
    return res.data.data;
  },

  listAuditLogs: async (params: { action?: string; entity_type?: string; page?: number; per_page?: number } = {}) => {
    const res = await apiClient.get<{ data: AuditLogDTO[]; meta: PaginationMeta }>('/audit-logs', { params });
    return { items: res.data.data, meta: res.data.meta };
  },
};

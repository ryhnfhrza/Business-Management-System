import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  financeApi,
  type CreateExpensePayload,
  type CreateIncomePayload,
  type FinanceListParams,
} from '../api/finance-api';

export function useIncomeCategories() {
  return useQuery({
    queryKey: ['income-categories'],
    queryFn: financeApi.listIncomeCategories,
  });
}

export function useCreateIncomeCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: financeApi.createIncomeCategory,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['income-categories'] });
    },
  });
}

export function useExpenseCategories() {
  return useQuery({
    queryKey: ['expense-categories'],
    queryFn: financeApi.listExpenseCategories,
  });
}

export function useCreateExpenseCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: financeApi.createExpenseCategory,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['expense-categories'] });
    },
  });
}

export function useIncomes(params: FinanceListParams) {
  return useQuery({
    queryKey: ['incomes', params],
    queryFn: () => financeApi.listIncomes(params),
  });
}

export function useCreateIncome() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateIncomePayload) => financeApi.createIncome(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['incomes'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useUpdateIncome() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<CreateIncomePayload> }) =>
      financeApi.updateIncome(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['incomes'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useVoidIncome() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => financeApi.voidIncome(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['incomes'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useExpenses(params: FinanceListParams) {
  return useQuery({
    queryKey: ['expenses', params],
    queryFn: () => financeApi.listExpenses(params),
  });
}

export function useCreateExpense() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateExpensePayload) => financeApi.createExpense(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['expenses'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useUpdateExpense() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<CreateExpensePayload> }) =>
      financeApi.updateExpense(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['expenses'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useVoidExpense() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => financeApi.voidExpense(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['expenses'] });
      void qc.invalidateQueries({ queryKey: ['dashboard-summary'] });
      void qc.invalidateQueries({ queryKey: ['reports'] });
    },
  });
}

export function useAuditLogs(params: { action?: string; entity_type?: string; page?: number; per_page?: number }) {
  return useQuery({
    queryKey: ['audit-logs', params],
    queryFn: () => financeApi.listAuditLogs(params),
  });
}

import { useQuery } from '@tanstack/react-query';
import { reportApi, type PeriodFilter } from '../api/report-api';

function isValidFilter(params: PeriodFilter) {
  return params.period !== 'custom' || Boolean(params.start_date && params.end_date);
}

export function useDashboardSummary(params: PeriodFilter) {
  return useQuery({
    queryKey: ['dashboard-summary', params],
    queryFn: () => reportApi.getDashboardSummary(params),
    enabled: isValidFilter(params),
  });
}

export function useSalesReport(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'sales', params],
    queryFn: () => reportApi.getSalesReport(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useIncomeReport(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'income', params],
    queryFn: () => reportApi.getIncomeReport(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useExpenseReport(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'expenses', params],
    queryFn: () => reportApi.getExpenseReport(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useProfitLossReport(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'profit-loss', params],
    queryFn: () => reportApi.getProfitLossReport(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useProductPerformance(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'products', params],
    queryFn: () => reportApi.getProductPerformance(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useInventoryAnalytics(storeId?: string, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'inventory', storeId || 'ALL'],
    queryFn: () => reportApi.getInventoryAnalytics(storeId),
    enabled,
  });
}

export function usePurchaseAnalytics(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'purchases', params],
    queryFn: () => reportApi.getPurchaseAnalytics(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useCustomerAnalytics(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'customers', params],
    queryFn: () => reportApi.getCustomerAnalytics(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useStoreComparison(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'stores', params],
    queryFn: () => reportApi.getStoreComparison(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useCashierPerformance(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'cashiers', params],
    queryFn: () => reportApi.getCashierPerformance(params),
    enabled: enabled && isValidFilter(params),
  });
}

export function useCashFlowReport(params: PeriodFilter, enabled = true) {
  return useQuery({
    queryKey: ['reports', 'cash-flow', params],
    queryFn: () => reportApi.getCashFlowReport(params),
    enabled: enabled && isValidFilter(params),
  });
}

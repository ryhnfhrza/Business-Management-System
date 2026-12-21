import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useBusinessStore } from '@/stores/business-store';
import {
  adjustStockApi,
  getInventorySummaryApi,
  listInventoryApi,
  listLowStockApi,
  listMovementsApi,
  stockInApi,
  stockOutApi,
} from '../api/inventory-api';

export function useInventorySummary() {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['inventory', 'summary', activeBusinessId],
    queryFn: getInventorySummaryApi,
    enabled: Boolean(activeBusinessId),
  });
}

export function useInventoryList(params: {
  search?: string;
  low_stock_only?: boolean;
  page?: number;
  limit?: number;
}) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['inventory', 'list', activeBusinessId, params],
    queryFn: () => listInventoryApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useLowStockList(params: { search?: string; page?: number; limit?: number }) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['inventory', 'low-stock', activeBusinessId, params],
    queryFn: () => listLowStockApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useStockMovements(params: {
  product_id?: string;
  movement_type?: string;
  start_date?: string;
  end_date?: string;
  search?: string;
  sort_dir?: string;
  page?: number;
  limit?: number;
}) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['inventory', 'movements', activeBusinessId, params],
    queryFn: () => listMovementsApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useStockIn() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: stockInApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
    },
  });
}

export function useStockOut() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: stockOutApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
    },
  });
}

export function useAdjustStock() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: adjustStockApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
    },
  });
}

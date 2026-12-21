import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  purchaseApi,
  type CreatePurchasePayload,
  type PurchaseListParams,
} from '../api/purchase-api';

export function usePurchases(params: PurchaseListParams) {
  return useQuery({
    queryKey: ['purchases', params],
    queryFn: () => purchaseApi.list(params),
  });
}

export function usePurchase(id: string) {
  return useQuery({
    queryKey: ['purchases', id],
    queryFn: () => purchaseApi.getById(id),
    enabled: Boolean(id),
  });
}

export function useSupplierPurchases(supplierId: string, page = 1) {
  return useQuery({
    queryKey: ['suppliers', supplierId, 'purchases', page],
    queryFn: () => purchaseApi.listBySupplier(supplierId, page),
    enabled: Boolean(supplierId),
  });
}

export function useCreatePurchase() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreatePurchasePayload) => purchaseApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['purchases'] });
    },
  });
}

export function useCancelPurchase(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (reason: string) => purchaseApi.cancel(id, reason),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['purchases'] });
      void qc.invalidateQueries({ queryKey: ['purchases', id] });
    },
  });
}

export function useReceivePurchase(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: { notes?: string; items: { purchase_item_id: string; quantity_received: string }[] }) =>
      purchaseApi.receive(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['purchases'] });
      void qc.invalidateQueries({ queryKey: ['purchases', id] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['pos-products'] });
    },
  });
}

export function useRecordPurchasePayment(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      payment_date: string;
      amount: number;
      payment_method: string;
      reference_number?: string;
      notes?: string;
    }) => purchaseApi.recordPayment(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['purchases'] });
      void qc.invalidateQueries({ queryKey: ['purchases', id] });
    },
  });
}

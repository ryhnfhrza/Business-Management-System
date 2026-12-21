import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useBusinessStore } from '@/stores/business-store';
import {
  checkoutApi,
  getTransactionApi,
  listPaymentMethodsApi,
  listPOSProductsApi,
  listTransactionsApi,
  voidTransactionApi,
  type CheckoutPayload,
  type VoidSalePayload,
} from '../api/pos-api';

export function usePaymentMethods() {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['payment-methods', activeBusinessId],
    queryFn: listPaymentMethodsApi,
    enabled: Boolean(activeBusinessId),
  });
}

export function usePOSProducts(params: { search?: string; category_id?: string }) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['pos', 'products', activeBusinessId, params],
    queryFn: () => listPOSProductsApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useCheckout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      payload,
      idempotencyKey,
    }: {
      payload: CheckoutPayload;
      idempotencyKey: string;
    }) => checkoutApi(payload, idempotencyKey),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['pos'] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
      void qc.invalidateQueries({ queryKey: ['transactions'] });
    },
  });
}

export function useTransactions(params: {
  search?: string;
  cashier_id?: string;
  status?: string;
  start_date?: string;
  end_date?: string;
  sort_dir?: string;
  page?: number;
  limit?: number;
}) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['transactions', activeBusinessId, params],
    queryFn: () => listTransactionsApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useTransaction(id: string | undefined) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['transaction', activeBusinessId, id],
    queryFn: () => getTransactionApi(id!),
    enabled: Boolean(activeBusinessId && id),
  });
}

export function useVoidTransaction() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: VoidSalePayload }) =>
      voidTransactionApi(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['transactions'] });
      void qc.invalidateQueries({ queryKey: ['transaction'] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
      void qc.invalidateQueries({ queryKey: ['pos'] });
    },
  });
}

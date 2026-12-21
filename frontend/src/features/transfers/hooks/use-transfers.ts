import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { transferApi, type CreateTransferPayload } from '../api/transfer-api';

export function useTransfers(params: { store_id?: string; status?: string; search?: string; page?: number; limit?: number }) {
  return useQuery({
    queryKey: ['stock-transfers', params],
    queryFn: () => transferApi.list(params),
  });
}

export function useTransfer(id: string) {
  return useQuery({
    queryKey: ['stock-transfers', id],
    queryFn: () => transferApi.getById(id),
    enabled: Boolean(id),
  });
}

export function useCreateTransfer() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateTransferPayload) => transferApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stock-transfers'] });
    },
  });
}

export function useDispatchTransfer(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => transferApi.dispatch(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stock-transfers'] });
      void qc.invalidateQueries({ queryKey: ['stock-transfers', id] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
    },
  });
}

export function useReceiveTransfer(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => transferApi.receive(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stock-transfers'] });
      void qc.invalidateQueries({ queryKey: ['stock-transfers', id] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
    },
  });
}

export function useCancelTransfer(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (reason: string) => transferApi.cancel(id, reason),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stock-transfers'] });
      void qc.invalidateQueries({ queryKey: ['stock-transfers', id] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
    },
  });
}

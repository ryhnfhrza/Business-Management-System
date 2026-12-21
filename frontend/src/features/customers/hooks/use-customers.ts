import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { customerApi, type CustomerListParams, type CustomerPayload } from '../api/customer-api';

export function useCustomers(params: CustomerListParams) {
  return useQuery({
    queryKey: ['customers', params],
    queryFn: () => customerApi.list(params),
  });
}

export function usePOSCustomers(search: string) {
  return useQuery({
    queryKey: ['pos-customers', search],
    queryFn: () => customerApi.listForPOS(search),
  });
}

export function useCustomer(id: string) {
  return useQuery({
    queryKey: ['customers', id],
    queryFn: () => customerApi.getById(id),
    enabled: Boolean(id),
  });
}

export function useCustomerSummary(id: string) {
  return useQuery({
    queryKey: ['customers', id, 'summary'],
    queryFn: () => customerApi.getSummary(id),
    enabled: Boolean(id),
  });
}

export function useCustomerSales(id: string, page: number) {
  return useQuery({
    queryKey: ['customers', id, 'sales', page],
    queryFn: () => customerApi.getSalesHistory(id, page),
    enabled: Boolean(id),
  });
}

export function useCreateCustomer() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CustomerPayload) => customerApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['customers'] });
      void qc.invalidateQueries({ queryKey: ['pos-customers'] });
    },
  });
}

export function useUpdateCustomer() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: CustomerPayload }) => customerApi.update(id, payload),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ['customers'] });
      void qc.invalidateQueries({ queryKey: ['customers', vars.id] });
      void qc.invalidateQueries({ queryKey: ['pos-customers'] });
    },
  });
}

export function useUpdateCustomerStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, is_active }: { id: string; is_active: boolean }) => customerApi.updateStatus(id, is_active),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ['customers'] });
      void qc.invalidateQueries({ queryKey: ['customers', vars.id] });
      void qc.invalidateQueries({ queryKey: ['pos-customers'] });
    },
  });
}

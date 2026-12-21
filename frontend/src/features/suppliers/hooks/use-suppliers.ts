import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { supplierApi, type SupplierListParams, type SupplierPayload } from '../api/supplier-api';

export function useSuppliers(params: SupplierListParams) {
  return useQuery({
    queryKey: ['suppliers', params],
    queryFn: () => supplierApi.list(params),
  });
}

export function useSupplier(id: string) {
  return useQuery({
    queryKey: ['suppliers', id],
    queryFn: () => supplierApi.getById(id),
    enabled: Boolean(id),
  });
}

export function useCreateSupplier() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: SupplierPayload) => supplierApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['suppliers'] });
    },
  });
}

export function useUpdateSupplier() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: SupplierPayload }) => supplierApi.update(id, payload),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ['suppliers'] });
      void qc.invalidateQueries({ queryKey: ['suppliers', vars.id] });
    },
  });
}

export function useUpdateSupplierStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, is_active }: { id: string; is_active: boolean }) => supplierApi.updateStatus(id, is_active),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ['suppliers'] });
      void qc.invalidateQueries({ queryKey: ['suppliers', vars.id] });
    },
  });
}

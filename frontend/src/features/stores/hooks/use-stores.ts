import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { storeApi, type CreateStorePayload, type UpdateStorePayload } from '../api/store-api';

export function useStores() {
  return useQuery({
    queryKey: ['stores'],
    queryFn: storeApi.list,
  });
}

export function useCreateStore() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateStorePayload) => storeApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stores'] });
      void qc.invalidateQueries({ queryKey: ['inventory'] });
    },
  });
}

export function useUpdateStore() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpdateStorePayload }) => storeApi.update(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stores'] });
    },
  });
}

export function useUpdateStoreStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'ACTIVE' | 'INACTIVE' }) => storeApi.updateStatus(id, status),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stores'] });
    },
  });
}

export function useSetMainStore() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => storeApi.setMain(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['stores'] });
    },
  });
}

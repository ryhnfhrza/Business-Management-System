import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useBusinessStore } from '@/stores/business-store';
import {
  createProductApi,
  deleteProductApi,
  getProductApi,
  listProductsApi,
  updateProductApi,
  type UpdateProductPayload,
} from '../api/product-api';

export function useProducts(params: {
  search?: string;
  category_id?: string;
  status?: string;
  sort_by?: string;
  page?: number;
  limit?: number;
}) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['products', activeBusinessId, params],
    queryFn: () => listProductsApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useProduct(id: string | undefined) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['product', activeBusinessId, id],
    queryFn: () => getProductApi(id!),
    enabled: Boolean(activeBusinessId && id),
  });
}

export function useCreateProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: createProductApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['products'] });
      void qc.invalidateQueries({ queryKey: ['categories'] });
    },
  });
}

export function useUpdateProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpdateProductPayload }) =>
      updateProductApi(id, payload),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ['products'] });
      void qc.invalidateQueries({ queryKey: ['product'] });
      void qc.invalidateQueries({ queryKey: ['categories'] });
      void vars;
    },
  });
}

export function useDeleteProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: deleteProductApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['products'] });
      void qc.invalidateQueries({ queryKey: ['categories'] });
    },
  });
}

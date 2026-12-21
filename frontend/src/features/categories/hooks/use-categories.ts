import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useBusinessStore } from '@/stores/business-store';
import {
  createCategoryApi,
  deleteCategoryApi,
  listCategoriesApi,
  updateCategoryApi,
  type UpdateCategoryPayload,
} from '../api/category-api';

export function useCategories(params: {
  search?: string;
  status?: string;
  page?: number;
  limit?: number;
}) {
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  return useQuery({
    queryKey: ['categories', activeBusinessId, params],
    queryFn: () => listCategoriesApi(params),
    enabled: Boolean(activeBusinessId),
  });
}

export function useCreateCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: createCategoryApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['categories'] });
    },
  });
}

export function useUpdateCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpdateCategoryPayload }) =>
      updateCategoryApi(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['categories'] });
      void qc.invalidateQueries({ queryKey: ['products'] });
    },
  });
}

export function useDeleteCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: deleteCategoryApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['categories'] });
    },
  });
}

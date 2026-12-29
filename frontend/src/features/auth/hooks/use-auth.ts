import { useEffect } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useBusinessStore } from '@/stores/business-store';
import {
  changePasswordApi,
  fetchMeApi,
  loginApi,
  logoutApi,
  registerApi,
  updateProfileApi,
} from '../api/auth-api';

export const AUTH_ME_QUERY_KEY = ['auth', 'me'] as const;

export function useMe() {
  const setActiveBusinessId = useBusinessStore((s) => s.setActiveBusinessId);
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);

  const query = useQuery({
    queryKey: [...AUTH_ME_QUERY_KEY, activeBusinessId],
    queryFn: fetchMeApi,
    retry: false,
  });

  useEffect(() => {
    if (!query.data) return;
    const validIds = new Set(query.data.businesses.map((b) => b.id));
    if ((!activeBusinessId || !validIds.has(activeBusinessId)) && query.data.active_business_id) {
      setActiveBusinessId(query.data.active_business_id);
    }
  }, [query.data, activeBusinessId, setActiveBusinessId]);

  return query;
}

export function useLogin() {
  const qc = useQueryClient();
  const setActiveBusinessId = useBusinessStore((s) => s.setActiveBusinessId);

  return useMutation({
    mutationFn: loginApi,
    onSuccess: (data) => {
      if (data.active_business_id) {
        setActiveBusinessId(data.active_business_id);
      }
      void qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
    },
  });
}

export function useRegister() {
  const qc = useQueryClient();
  const setActiveBusinessId = useBusinessStore((s) => s.setActiveBusinessId);

  return useMutation({
    mutationFn: registerApi,
    onSuccess: (data) => {
      if (data.active_business_id) {
        setActiveBusinessId(data.active_business_id);
      }
      void qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
    },
  });
}

export function useLogout() {
  const qc = useQueryClient();
  const setActiveBusinessId = useBusinessStore((s) => s.setActiveBusinessId);

  return useMutation({
    mutationFn: logoutApi,
    onSettled: () => {
      setActiveBusinessId(null);
      qc.clear();
    },
  });
}

export function useUpdateProfile() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: updateProfileApi,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
    },
  });
}

export function useChangePassword() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: changePasswordApi,
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
    },
  });
}

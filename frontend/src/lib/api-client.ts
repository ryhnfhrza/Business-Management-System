import axios, { AxiosError } from 'axios';
import { useBusinessStore } from '@/stores/business-store';

export interface ApiFieldError {
  field: string;
  message: string;
}

export interface ApiErrorResponse {
  success: false;
  message: string;
  error: {
    code: string;
    details?: ApiFieldError[];
  };
}

export class ApiClientError extends Error {
  status: number;
  code: string;
  details?: ApiFieldError[];

  constructor(status: number, code: string, message: string, details?: ApiFieldError[]) {
    super(message);
    this.name = 'ApiClientError';
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

export function getApiErrorMessage(err: unknown): string {
  if (err instanceof ApiClientError) {
    if (err.details && err.details.length > 0) {
      return `${err.message}: ${err.details.map((d) => d.message).join(', ')}`;
    }
    return err.message;
  }
  if (err instanceof Error) {
    return err.message;
  }
  return 'Terjadi kesalahan yang tidak diketahui.';
}

function getCookie(name: string): string | null {
  if (typeof document === 'undefined') return null;
  const match = document.cookie.match(new RegExp('(^|;\\s*)' + name + '=([^;]*)'));
  return match ? decodeURIComponent(match[2]) : null;
}

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 15000,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
  },
});

apiClient.interceptors.request.use((config) => {
  const method = (config.method || 'get').toUpperCase();
  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
    const csrfToken = getCookie('csrf_token');
    if (csrfToken) {
      config.headers['X-CSRF-Token'] = csrfToken;
    }
  }

  const { activeBusinessId, activeStoreId } = useBusinessStore.getState();
  if (activeBusinessId) {
    config.headers['X-Business-ID'] = activeBusinessId;
  }
  if (activeStoreId) {
    config.headers['X-Store-ID'] = activeStoreId;
  }

  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiErrorResponse>) => {
    if (error.response) {
      const payload = error.response.data;
      return Promise.reject(
        new ApiClientError(
          error.response.status,
          payload?.error?.code || 'API_ERROR',
          payload?.message || error.message,
          payload?.error?.details,
        ),
      );
    }

    return Promise.reject(
      new ApiClientError(0, 'NETWORK_ERROR', 'Tidak dapat terhubung ke server backend.'),
    );
  },
);

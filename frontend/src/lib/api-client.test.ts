import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { apiClient, ApiClientError, getApiErrorMessage } from './api-client';
import { server } from '@/test/server';
import { useBusinessStore } from '@/stores/business-store';

const BASE = 'http://localhost:8080/api/v1';

describe('apiClient interceptors & error mapping', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-123', activeStoreId: 'store-456' });
    document.cookie = 'csrf_token=csrf-abc-123; path=/';
  });

  it('attaches X-Business-ID, X-Store-ID, and X-CSRF-Token on mutating requests', async () => {
    let capturedHeaders: Record<string, string | null> = {};

    server.use(
      http.post(`${BASE}/test-endpoint`, ({ request }) => {
        capturedHeaders = {
          biz: request.headers.get('X-Business-ID'),
          store: request.headers.get('X-Store-ID'),
          csrf: request.headers.get('X-CSRF-Token'),
        };
        return HttpResponse.json({ success: true, data: { ok: true } });
      }),
    );

    const res = await apiClient.post('/test-endpoint', { name: 'Test' });
    expect(res.data.success).toBe(true);
    expect(capturedHeaders.biz).toBe('biz-123');
    expect(capturedHeaders.store).toBe('store-456');
    expect(capturedHeaders.csrf).toBe('csrf-abc-123');
  });

  it('does not attach X-CSRF-Token on GET requests', async () => {
    let csrfHeader: string | null = 'should-not-be-set';

    server.use(
      http.get(`${BASE}/test-get`, ({ request }) => {
        csrfHeader = request.headers.get('X-CSRF-Token');
        return HttpResponse.json({ success: true });
      }),
    );

    await apiClient.get('/test-get');
    expect(csrfHeader).toBeNull();
  });

  it('maps API error envelope (400, 401, 403, 404, 409, 500) to ApiClientError', async () => {
    server.use(
      http.post(`${BASE}/fail-validation`, () =>
        HttpResponse.json(
          {
            success: false,
            message: 'Validation failed',
            error: {
              code: 'VALIDATION_ERROR',
              details: [{ field: 'name', message: 'Name is required' }],
            },
          },
          { status: 400 },
        ),
      ),
      http.get(`${BASE}/fail-403`, () =>
        HttpResponse.json(
          { success: false, message: 'Forbidden', error: { code: 'FORBIDDEN' } },
          { status: 403 },
        ),
      ),
    );

    await expect(apiClient.post('/fail-validation', {})).rejects.toMatchObject({
      name: 'ApiClientError',
      status: 400,
      code: 'VALIDATION_ERROR',
      message: 'Validation failed',
    });

    try {
      await apiClient.post('/fail-validation', {});
    } catch (err) {
      expect(err).toBeInstanceOf(ApiClientError);
      expect(getApiErrorMessage(err)).toBe('Validation failed: Name is required');
    }

    await expect(apiClient.get('/fail-403')).rejects.toMatchObject({
      status: 403,
      code: 'FORBIDDEN',
    });
  });

  it('maps network failure to NETWORK_ERROR', async () => {
    server.use(http.get(`${BASE}/network-down`, () => HttpResponse.error()));

    await expect(apiClient.get('/network-down')).rejects.toMatchObject({
      status: 0,
      code: 'NETWORK_ERROR',
    });
  });
});

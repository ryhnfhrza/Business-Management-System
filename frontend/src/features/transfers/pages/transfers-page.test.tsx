import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { TransfersPage } from './transfers-page';

const BASE = 'http://localhost:8080/api/v1';

describe('TransfersPage (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
  });

  it('renders stock transfer list and statuses', async () => {
    server.use(
      http.get(`${BASE}/stores`, () =>
        HttpResponse.json({
          success: true,
          data: [
            { id: 'st-1', name: 'Toko Pusat', code: 'MAIN', is_primary: true, status: 'ACTIVE' },
            { id: 'st-2', name: 'Cabang Kemang', code: 'KMG', is_primary: false, status: 'ACTIVE' },
          ],
        }),
      ),
      http.get(`${BASE}/stock-transfers`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'trf-1',
              transfer_number: 'TRF-20261222-0001',
              from_store_id: 'st-1',
              from_store_name: 'Toko Pusat',
              to_store_id: 'st-2',
              to_store_name: 'Cabang Kemang',
              transfer_date: '2026-12-22',
              status: 'IN_TRANSIT',
              item_count: 3,
              created_by_name: 'Andi Pratama',
              created_at: '2026-12-22T09:00:00Z',
            },
          ],
          meta: { page: 1, limit: 15, total: 1, total_pages: 1 },
        }),
      ),
    );

    renderWithProviders(<TransfersPage />);
    expect(await screen.findByText('TRF-20261222-0001')).toBeInTheDocument();
    expect(screen.getAllByText('IN_TRANSIT').length).toBeGreaterThanOrEqual(2);
  });

  it('renders empty state when no transfers exist', async () => {
    server.use(
      http.get(`${BASE}/stores`, () => HttpResponse.json({ success: true, data: [] })),
      http.get(`${BASE}/stock-transfers`, () =>
        HttpResponse.json({ success: true, data: [], meta: { page: 1, limit: 15, total: 0, total_pages: 1 } }),
      ),
    );

    renderWithProviders(<TransfersPage />);
    expect(await screen.findByText(/belum ada transfer/i)).toBeInTheDocument();
  });
});

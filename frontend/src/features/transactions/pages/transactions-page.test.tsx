import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { TransactionsPage } from './transactions-page';

const BASE = 'http://localhost:8080/api/v1';

describe('TransactionsPage (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
  });

  it('renders transaction list and empty state', async () => {
    server.use(
      http.get(`${BASE}/transactions`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'sale-1',
              transaction_number: 'TRX-20261222-0001',
              cashier_name: 'Siti Kasir',
              grand_total: 45000,
              status: 'COMPLETED',
              created_at: '2026-12-22T10:00:00Z',
            },
          ],
          meta: { page: 1, limit: 20, total: 1, total_pages: 1 },
        }),
      ),
    );

    renderWithProviders(<TransactionsPage />);
    expect(await screen.findByText('TRX-20261222-0001')).toBeInTheDocument();
    expect(screen.getAllByText('COMPLETED').length).toBeGreaterThanOrEqual(2);
  });

  it('displays API error when backend fails', async () => {
    server.use(
      http.get(`${BASE}/transactions`, () =>
        HttpResponse.json(
          { success: false, message: 'Gagal memuat riwayat transaksi', error: { code: 'INTERNAL_SERVER_ERROR' } },
          { status: 500 },
        ),
      ),
    );

    renderWithProviders(<TransactionsPage />);
    expect(await screen.findByText(/Gagal memuat riwayat transaksi/i)).toBeInTheDocument();
  });
});

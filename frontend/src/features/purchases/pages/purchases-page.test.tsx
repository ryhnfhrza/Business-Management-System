import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { PurchasesPage } from './purchases-page';

const BASE = 'http://localhost:8080/api/v1';

describe('PurchasesPage (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
  });

  it('renders purchase orders with supplier and payment status', async () => {
    server.use(
      http.get(`${BASE}/stores`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'store-1', name: 'Toko Pusat', code: 'MAIN', is_primary: true, status: 'ACTIVE' }],
        }),
      ),
      http.get(`${BASE}/suppliers`, () =>
        HttpResponse.json({ success: true, data: [], meta: { page: 1, limit: 100, total: 0, total_pages: 1 } }),
      ),
      http.get(`${BASE}/purchases`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'pur-1',
              business_id: 'biz-1',
              store_id: 'store-1',
              supplier_id: 'sup-1',
              supplier_name: 'PT Roastery Nusantara',
              supplier_code: 'SUP-0001',
              purchase_number: 'PUR-20261222-0001',
              purchase_date: '2026-12-22',
              status: 'PARTIALLY_RECEIVED',
              payment_status: 'UNPAID',
              subtotal: 1200000,
              grand_total: 1200000,
              paid_amount: 0,
              remaining_amount: 1200000,
              item_count: 2,
              created_by_name: 'Andi Pratama',
              created_at: '2026-12-22T08:00:00Z',
            },
          ],
          meta: { page: 1, limit: 15, total: 1, total_pages: 1 },
        }),
      ),
    );

    renderWithProviders(<PurchasesPage />);
    expect(await screen.findByText('PUR-20261222-0001')).toBeInTheDocument();
    expect(screen.getByText('PT Roastery Nusantara')).toBeInTheDocument();
    expect(screen.getAllByText('PARTIALLY_RECEIVED').length).toBeGreaterThanOrEqual(2);
    expect(screen.getAllByText('UNPAID').length).toBeGreaterThanOrEqual(1);
  });
});

import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { ReportsPage } from './reports-page';

const BASE = 'http://localhost:8080/api/v1';

describe('ReportsPage (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: null });
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-1', name: 'Owner', email: 'o@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['report.view'],
            businesses: [{ id: 'biz-1', name: 'Kopi Nusantara' }],
          },
        }),
      ),
      http.get(`${BASE}/stores`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'st-1', name: 'Toko Pusat', code: 'MAIN', is_primary: true, status: 'ACTIVE' }],
        }),
      ),
      http.get(`${BASE}/reports/profit-loss`, () =>
        HttpResponse.json({
          success: true,
          data: {
            revenue: {
              gross_sales: 5200000,
              total_discount: 200000,
              net_sales: 5000000,
              tax_collected: 500000,
              other_income: 250000,
              total_revenue: 5250000,
            },
            cogs: 2000000,
            gross_profit: 3000000,
            gross_margin_pct: 60,
            expenses: {
              total_expenses: 750000,
              by_category: [],
            },
            estimated_net_profit: 2500000,
            daily_trend: [],
          },
        }),
      ),
      http.get(`${BASE}/reports/sales`, () =>
        HttpResponse.json({
          success: true,
          data: {
            gross_subtotal: 5200000,
            total_discount: 200000,
            net_sales: 5000000,
            total_tax: 500000,
            grand_total: 5500000,
            completed_count: 40,
            voided_count: 1,
            total_items_sold: '85.000',
            average_transaction_value: 137500,
            daily_trend: [],
            sales_by_payment_method: [],
            best_selling_products: [],
          },
        }),
      ),
    );
  });

  it('renders Profit & Loss report and switches to Sales tab', async () => {
    const user = userEvent.setup();
    renderWithProviders(<ReportsPage />);

    const revMatches = await screen.findAllByText(/5\.000\.000/);
    expect(revMatches.length).toBeGreaterThanOrEqual(1);
    expect(screen.getByRole('button', { name: /export csv/i })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /^penjualan$/i }));
    expect(await screen.findByText('Laporan Penjualan')).toBeInTheDocument();
    const salesMatches = await screen.findAllByText(/5\.000\.000/);
    expect(salesMatches.length).toBeGreaterThanOrEqual(1);
  });
});

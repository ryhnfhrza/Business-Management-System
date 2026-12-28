import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { ShiftsPage } from './shifts-page';
import { CashAccountsPage } from './cash-accounts-page';
import { BudgetsPage } from './budgets-page';
import { PromosLoyaltyPage } from './promos-loyalty-page';
import { BatchesPage } from './batches-page';
import { ConsignmentsPage } from './consignments-page';

const BASE = 'http://localhost:8080/api/v1';

describe('Enterprise Pages (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-1', name: 'Owner', email: 'o@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['shift.manage', 'account.view', 'account.manage', 'budget.view', 'promo.view', 'batch.view', 'consignment.view'],
            businesses: [{ id: 'biz-1', name: 'Kopi Nusantara' }],
          },
        }),
      ),
      http.get(`${BASE}/stores`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'store-1', name: 'Toko Pusat', code: 'MAIN', is_primary: true, status: 'ACTIVE' }],
        }),
      ),
      http.get(`${BASE}/products`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'p-1', name: 'Kopi Susu', sku: 'KOP-001', unit: 'cup', status: 'ACTIVE' }],
          meta: { page: 1, limit: 100, total: 1 },
        }),
      ),
      http.get(`${BASE}/suppliers`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'sup-1', name: 'Supplier Kopi', supplier_code: 'SUP-0001', status: 'ACTIVE', is_active: true }],
          meta: { page: 1, limit: 100, total: 1 },
        }),
      ),
      http.get(`${BASE}/cash-accounts`, () => HttpResponse.json({ success: true, data: [] })),
    );
  });

  it('ShiftsPage renders closed state and opens a cashier shift', async () => {
    let openedCash = 0;
    server.use(
      http.get(`${BASE}/shifts/active`, () => HttpResponse.json({ success: true, data: null })),
      http.get(`${BASE}/shifts`, () => HttpResponse.json({ success: true, data: [] })),
      http.get(`${BASE}/cash-accounts`, () => HttpResponse.json({ success: true, data: [] })),
      http.post(`${BASE}/shifts/open`, async ({ request }) => {
        const body = (await request.json()) as { opening_cash: number };
        openedCash = body.opening_cash;
        return HttpResponse.json({ success: true, data: { id: 'sh-1', status: 'OPEN', opening_cash: openedCash } }, { status: 201 });
      }),
    );

    const user = userEvent.setup();
    renderWithProviders(<ShiftsPage />);

    const openBtn = await screen.findByRole('button', { name: /buka shift/i });
    await user.click(openBtn);
    await waitFor(() => expect(openedCash).toBe(300000));
  });

  it('CashAccountsPage renders account balance', async () => {
    server.use(
      http.get(`${BASE}/cash-accounts`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'acc-1',
              name: 'Kas Laci Pusat',
              account_type: 'CASH',
              current_balance: 1500000,
              store_name: 'Toko Pusat',
              is_active: true,
            },
          ],
        }),
      ),
    );

    renderWithProviders(<CashAccountsPage />);
    const matches = await screen.findAllByText('Kas Laci Pusat');
    expect(matches.length).toBeGreaterThanOrEqual(1);
    expect(screen.getAllByText(/1\.500\.000/).length).toBeGreaterThanOrEqual(1);
  });

  it('BudgetsPage renders store revenue target', async () => {
    server.use(
      http.get(`${BASE}/budgets`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              store_id: 'store-1',
              store_name: 'Toko Pusat',
              store_code: 'MAIN',
              budget_month: '2026-12',
              revenue_target: 50000000,
              expense_budget: 10000000,
              actual_revenue: 25000000,
              actual_expense: 4000000,
              revenue_achieve_pct: 50,
              expense_usage_pct: 40,
            },
          ],
        }),
      ),
    );

    renderWithProviders(<BudgetsPage />);
    expect(await screen.findByText('Toko Pusat')).toBeInTheDocument();
    expect(screen.getByText(/50\.000\.000/)).toBeInTheDocument();
  });

  it('PromosLoyaltyPage renders active promotions and loyalty config', async () => {
    server.use(
      http.get(`${BASE}/promotions`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'pr-1',
              code: 'JUMATBERKAH',
              name: 'Promo Jumat',
              promo_type: 'PERCENTAGE',
              discount_value: 10,
              is_active: true,
              start_date: '2026-12-01',
              end_date: '2026-12-31',
              used_count: 2,
            },
          ],
        }),
      ),
      http.get(`${BASE}/loyalty/settings`, () =>
        HttpResponse.json({
          success: true,
          data: { is_enabled: true, earn_amount_per_point: 10000, redeem_value_per_point: 100 },
        }),
      ),
      http.get(`${BASE}/loyalty/members`, () => HttpResponse.json({ success: true, data: [] })),
    );

    renderWithProviders(<PromosLoyaltyPage />);
    expect(await screen.findByText('Promo Jumat')).toBeInTheDocument();
    expect(screen.getByText('JUMATBERKAH')).toBeInTheDocument();
  });

  it('BatchesPage renders expiry batches', async () => {
    server.use(
      http.get(`${BASE}/inventory/batches`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'b-1',
              product_id: 'p-1',
              product_name: 'Susu Segar',
              batch_number: 'BATCH-2026-01',
              expiry_date: '2027-03-01',
              quantity: '24.000',
              days_to_expiry: 68,
            },
          ],
        }),
      ),
    );

    renderWithProviders(<BatchesPage />);
    expect(await screen.findByText('BATCH-2026-01')).toBeInTheDocument();
    expect(screen.getByText('Susu Segar')).toBeInTheDocument();
  });

  it('ConsignmentsPage renders consignment records', async () => {
    server.use(
      http.get(`${BASE}/consignments`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'con-1',
              consignment_number: 'CNS-20261222-0001',
              store_name: 'Toko Pusat',
              supplier_name: 'Supplier Kopi',
              status: 'ACTIVE',
              items: [],
            },
          ],
        }),
      ),
    );

    renderWithProviders(<ConsignmentsPage />);
    expect(await screen.findByText('CNS-20261222-0001')).toBeInTheDocument();
    expect(screen.getAllByText('Supplier Kopi').length).toBeGreaterThanOrEqual(1);
  });
});

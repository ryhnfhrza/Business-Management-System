import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { IncomesPage } from './incomes-page';

const BASE = 'http://localhost:8080/api/v1';

const STORES = [
  { id: 'store-a', name: 'Cabang Kemang', code: 'KMG', is_primary: true },
  { id: 'store-b', name: 'Cabang Bandung', code: 'BDG', is_primary: false },
];

const ACCOUNTS = [
  { id: 'acc-pusat', business_id: 'biz-1', store_id: null, store_name: 'Pusat', name: 'Kas Pusat', account_type: 'CASH', current_balance: 500000, is_active: true },
  { id: 'acc-a', business_id: 'biz-1', store_id: 'store-a', store_name: 'Cabang Kemang', name: 'Kas Kemang', account_type: 'CASH', current_balance: 200000, is_active: true },
  { id: 'acc-b', business_id: 'biz-1', store_id: 'store-b', store_name: 'Cabang Bandung', name: 'Kas Bandung', account_type: 'CASH', current_balance: 100000, is_active: true },
  { id: 'acc-inactive', business_id: 'biz-1', store_id: 'store-a', store_name: 'Cabang Kemang', name: 'Kas Nonaktif', account_type: 'CASH', current_balance: 0, is_active: false },
];

function setupCommonHandlers(role: 'OWNER' | 'FINANCE' | 'STORE_MANAGER', assignedStores = STORES) {
  const recordedPayloads: Array<Record<string, unknown>> = [];
  const listRequests: string[] = [];

  server.use(
    http.get(`${BASE}/auth/me`, () =>
      HttpResponse.json({
        success: true,
        data: {
          id: 'user-1',
          active_business_id: 'biz-1',
          active_role: role,
          businesses: [{ id: 'biz-1', name: 'Kopi Nusantara' }],
        },
      }),
    ),
    http.get(`${BASE}/stores`, () =>
      HttpResponse.json({ success: true, data: assignedStores }),
    ),
    http.get(`${BASE}/cash-accounts`, () =>
      HttpResponse.json({ success: true, data: ACCOUNTS }),
    ),
    http.get(`${BASE}/income-categories`, () =>
      HttpResponse.json({
        success: true,
        data: [{ id: 'ic-1', name: 'Modal & Investasi', is_active: true }],
      }),
    ),
    http.get(`${BASE}/incomes`, ({ request }) => {
      const url = new URL(request.url);
      const storeParam = url.searchParams.get('store_id') || '';
      listRequests.push(storeParam);

      const allItems = [
        {
          id: 'inc-biz',
          business_id: 'biz-1',
          store_id: null,
          category_id: 'ic-1',
          category_name: 'Modal & Investasi',
          income_number: 'INC-20261229-0001',
          source_type: 'MANUAL',
          amount: 500000,
          description: 'Setoran Modal Pusat',
          income_date: '2026-12-29',
          payment_method: 'CASH',
          cash_account_id: 'acc-pusat',
          status: 'ACTIVE',
          created_by: 'user-1',
          created_by_name: 'Owner',
          created_at: '2026-12-29T00:00:00Z',
          updated_at: '2026-12-29T00:00:00Z',
        },
        {
          id: 'inc-a',
          business_id: 'biz-1',
          store_id: 'store-a',
          category_id: 'ic-1',
          category_name: 'Modal & Investasi',
          income_number: 'INC-20261229-0002',
          source_type: 'MANUAL',
          amount: 150000,
          description: 'Pemasukan Sewa Kemang',
          income_date: '2026-12-29',
          payment_method: 'CASH',
          cash_account_id: 'acc-a',
          status: 'ACTIVE',
          created_by: 'user-1',
          created_by_name: 'Owner',
          created_at: '2026-12-29T00:00:00Z',
          updated_at: '2026-12-29T00:00:00Z',
        },
      ];

      const filtered =
        role === 'STORE_MANAGER'
          ? allItems.filter((i) => i.store_id === 'store-a')
          : storeParam
            ? allItems.filter((i) => i.store_id === storeParam)
            : allItems;

      return HttpResponse.json({
        success: true,
        data: filtered,
        meta: { page: 1, limit: 15, total: filtered.length },
      });
    }),
    http.post(`${BASE}/incomes`, async ({ request }) => {
      const body = (await request.json()) as Record<string, unknown>;
      recordedPayloads.push(body);
      return HttpResponse.json(
        {
          success: true,
          data: {
            id: 'inc-new',
            business_id: 'biz-1',
            store_id: body.store_id ?? null,
            category_id: body.category_id ?? null,
            income_number: 'INC-20261229-0003',
            source_type: 'MANUAL',
            amount: body.amount,
            description: body.description,
            income_date: body.income_date,
            payment_method: body.payment_method,
            cash_account_id: body.cash_account_id ?? null,
            status: 'ACTIVE',
            created_by: 'user-1',
            created_by_name: 'Tester',
            created_at: '2026-12-29T00:00:00Z',
            updated_at: '2026-12-29T00:00:00Z',
          },
        },
        { status: 201 },
      );
    }),
  );

  return { recordedPayloads, listRequests };
}

describe('IncomesPage (MSW)', () => {
  it('OWNER defaults to Business-Level, filters active cash accounts by store, sends store_id & cash_account_id, and filters list', async () => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-a' });
    const { recordedPayloads, listRequests } = setupCommonHandlers('OWNER');

    const user = userEvent.setup();
    renderWithProviders(<IncomesPage />);

    // Both Business-Level and Store-Level incomes render with correct scope labels
    expect(await screen.findByText('Setoran Modal Pusat')).toBeInTheDocument();
    expect(screen.getByText('Pemasukan Sewa Kemang')).toBeInTheDocument();
    const table = screen.getByRole('table');
    expect(within(table).getByText('Pusat / Level Bisnis')).toBeInTheDocument();
    expect(within(table).getByText('Cabang Kemang')).toBeInTheDocument();

    // Filter list by Cabang Kemang
    const filterSelect = screen.getByDisplayValue('Semua Cabang (ALL)');
    await user.selectOptions(filterSelect, 'store-a');
    await waitFor(() => {
      expect(listRequests).toContain('store-a');
      expect(screen.queryByText('Setoran Modal Pusat')).not.toBeInTheDocument();
      expect(screen.getByText('Pemasukan Sewa Kemang')).toBeInTheDocument();
    });

    // Open create form -> default is Business-Level ('')
    await user.click(screen.getByRole('button', { name: /catat pemasukan/i }));
    const scopeSelect = screen.getByDisplayValue('Pusat / Level Bisnis');
    expect(scopeSelect).toBeInTheDocument();

    // In Business-Level scope, only Kas Pusat is listed (not Kas Kemang, Kas Bandung, or Kas Nonaktif)
    expect(screen.getByRole('option', { name: /Kas Pusat/i })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: /Kas Kemang/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('option', { name: /Kas Bandung/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('option', { name: /Kas Nonaktif/i })).not.toBeInTheDocument();

    // Switch scope to Cabang Kemang -> Kas Pusat + Kas Kemang appear, Kas Bandung still excluded
    await user.selectOptions(scopeSelect, 'store-a');
    expect(screen.getByRole('option', { name: /Kas Pusat/i })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: /Kas Kemang/i })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: /Kas Bandung/i })).not.toBeInTheDocument();

    const acctSelect = screen.getByDisplayValue('-- Tidak dihubungkan ke akun kas --');
    await user.selectOptions(acctSelect, 'acc-a');

    const amountInput = screen.getByRole('spinbutton');
    await user.clear(amountInput);
    await user.type(amountInput, '75000');
    await user.type(screen.getByPlaceholderText(/setoran modal tambahan/i), 'Jasa Titip Kemang');
    await user.click(screen.getByRole('button', { name: /simpan pemasukan/i }));

    await waitFor(() => {
      expect(recordedPayloads).toHaveLength(1);
      expect(recordedPayloads[0]).toMatchObject({
        store_id: 'store-a',
        cash_account_id: 'acc-a',
        amount: 75000,
        description: 'Jasa Titip Kemang',
      });
    });
  });

  it('FINANCE has the same Business-Level and branch selection behavior as OWNER', async () => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-a' });
    const { recordedPayloads } = setupCommonHandlers('FINANCE');

    const user = userEvent.setup();
    renderWithProviders(<IncomesPage />);

    expect(await screen.findByText('Setoran Modal Pusat')).toBeInTheDocument();
    expect(screen.getByDisplayValue('Semua Cabang (ALL)')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /catat pemasukan/i }));
    expect(screen.getByDisplayValue('Pusat / Level Bisnis')).toBeInTheDocument();

    const amountInput = screen.getByRole('spinbutton');
    await user.clear(amountInput);
    await user.type(amountInput, '125000');
    await user.type(screen.getByPlaceholderText(/setoran modal tambahan/i), 'Bunga Bank Pusat');
    await user.click(screen.getByRole('button', { name: /simpan pemasukan/i }));

    await waitFor(() => {
      expect(recordedPayloads).toHaveLength(1);
      expect(recordedPayloads[0]).toMatchObject({
        store_id: null,
        cash_account_id: null,
        amount: 125000,
      });
    });
  });

  it('STORE_MANAGER is locked to authorized store, hides ALL/Business-Level options, and displays API validation/auth errors', async () => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-a' });
    setupCommonHandlers('STORE_MANAGER', [STORES[0]]);

    server.use(
      http.post(`${BASE}/incomes`, () =>
        HttpResponse.json(
          { success: false, message: 'STORE_ACCESS_DENIED: Akun tidak berhak mengakses cakupan ini', error: { code: 'STORE_ACCESS_DENIED' } },
          { status: 403 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(<IncomesPage />);

    expect(await screen.findByText('Pemasukan Sewa Kemang')).toBeInTheDocument();
    expect(screen.queryByText('Setoran Modal Pusat')).not.toBeInTheDocument();
    expect(screen.queryByDisplayValue('Semua Cabang (ALL)')).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /catat pemasukan/i }));
    // Locked input showing authorized store, no Business-Level or store-b option
    const lockedStoreInput = screen.getByDisplayValue('Cabang Kemang');
    expect(lockedStoreInput).toBeDisabled();
    expect(screen.queryByRole('option', { name: /Pusat \/ Level Bisnis/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('option', { name: /Cabang Bandung/i })).not.toBeInTheDocument();

    // Validation error when description is empty
    const amountInput = screen.getByRole('spinbutton');
    await user.clear(amountInput);
    await user.type(amountInput, '25000');
    await user.click(screen.getByRole('button', { name: /simpan pemasukan/i }));
    expect(await screen.findByText('Deskripsi wajib diisi')).toBeInTheDocument();

    // API 403 authorization error displayed
    await user.type(screen.getByPlaceholderText(/setoran modal tambahan/i), 'Test Auth Error');
    await user.click(screen.getByRole('button', { name: /simpan pemasukan/i }));
    expect(await screen.findByText(/STORE_ACCESS_DENIED/i)).toBeInTheDocument();
  });
});

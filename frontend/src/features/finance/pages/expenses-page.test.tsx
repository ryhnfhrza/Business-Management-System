import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { ExpensesPage } from './expenses-page';

const BASE = 'http://localhost:8080/api/v1';

describe('ExpensesPage (MSW)', () => {
  it('renders expenses, validates form, and displays API error on failed submission', async () => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            id: 'user-1',
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            businesses: [{ id: 'biz-1', name: 'Bisnis Test' }],
          },
        }),
      ),
      http.get(`${BASE}/stores`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'store-1', name: 'Toko Utama', code: 'MAIN', is_primary: true }],
        }),
      ),
      http.get(`${BASE}/cash-accounts`, () =>
        HttpResponse.json({
          success: true,
          data: [],
        }),
      ),
      http.get(`${BASE}/expense-categories`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'ec-1', name: 'Listrik & Air', is_active: true }],
        }),
      ),
      http.get(`${BASE}/expenses`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'exp-1',
              expense_number: 'EXP-20261222-0001',
              category_id: 'ec-1',
              category_name: 'Listrik & Air',
              amount: 250000,
              description: 'Tagihan listrik Desember',
              expense_date: '2026-12-22',
              payment_method: 'BANK_TRANSFER',
              status: 'ACTIVE',
            },
          ],
          meta: { page: 1, limit: 15, total: 1 },
        }),
      ),
      http.post(`${BASE}/expenses`, () =>
        HttpResponse.json(
          { success: false, message: 'Nominal pengeluaran melebihi batas saldo', error: { code: 'VALIDATION_ERROR' } },
          { status: 400 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(<ExpensesPage />);

    expect(await screen.findByText('EXP-20261222-0001')).toBeInTheDocument();
    expect(screen.getByText('Tagihan listrik Desember')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /catat pengeluaran|tambah pengeluaran/i }));

    // Fill amount=50000 with empty description -> Zod error on description
    const amountInput = screen.getByRole('spinbutton');
    await user.clear(amountInput);
    await user.type(amountInput, '50000');
    await user.click(screen.getByRole('button', { name: /simpan/i }));
    expect(await screen.findByText('Deskripsi wajib diisi')).toBeInTheDocument();

    // Fill description -> trigger backend 400 error
    await user.type(screen.getByPlaceholderText('Contoh: Pembayaran tagihan listrik PLN bulan ini'), 'Beli token listrik');
    await user.click(screen.getByRole('button', { name: /simpan/i }));

    await waitFor(() => {
      expect(screen.getByText('Nominal pengeluaran melebihi batas saldo')).toBeInTheDocument();
    });
  });
});

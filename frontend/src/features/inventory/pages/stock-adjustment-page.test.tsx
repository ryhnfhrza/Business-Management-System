import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { StockAdjustmentPage } from './stock-adjustment-page';

const BASE = 'http://localhost:8080/api/v1';

describe('StockAdjustmentPage (MSW)', () => {
  it('validates fields, shows diff, opens confirmation modal, and submits adjustment', async () => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
    let submittedPayload: Record<string, unknown> | null = null;

    server.use(
      http.get(`${BASE}/inventory`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'inv-1',
              product_id: 'prod-1',
              product_name: 'Kopi Susu',
              sku: 'KOP-001',
              unit: 'cup',
              quantity: '20.000',
              minimum_stock: '5.000',
              is_low_stock: false,
            },
          ],
          meta: { page: 1, limit: 100, total: 1 },
        }),
      ),
      http.post(`${BASE}/inventory/adjustments`, async ({ request }) => {
        submittedPayload = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          success: true,
          data: { id: 'mov-1', movement_type: 'ADJUSTMENT', quantity_change: '-3.000' },
        });
      }),
    );

    const user = userEvent.setup();
    renderWithProviders(<StockAdjustmentPage />);

    // Wait for inventory item option to load
    expect(await screen.findByText(/Kopi Susu/)).toBeInTheDocument();

    // Submit empty -> Zod validation errors
    await user.click(screen.getByRole('button', { name: 'Simpan Adjustment' }));
    expect(await screen.findByText('Produk wajib dipilih')).toBeInTheDocument();
    expect(await screen.findByText('Alasan adjustment wajib diisi')).toBeInTheDocument();

    // Select product, enter actual quantity 17, enter notes
    await user.selectOptions(screen.getByRole('combobox'), 'prod-1');
    await user.type(screen.getByPlaceholderText('Contoh: 17'), '17');
    await user.type(screen.getByPlaceholderText('Contoh: Hasil stok opname bulanan'), 'Opname mingguan');

    await user.click(screen.getByRole('button', { name: 'Simpan Adjustment' }));
    expect(await screen.findByText('Konfirmasi Stock Adjustment')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Ya, Sesuaikan' }));

    await waitFor(() => {
      expect(submittedPayload).toEqual({
        product_id: 'prod-1',
        actual_quantity: '17',
        notes: 'Opname mingguan',
      });
    });
  });
});

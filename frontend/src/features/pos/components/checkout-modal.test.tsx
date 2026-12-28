import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useCartStore } from '../stores/cart-store';
import { CheckoutModal } from './checkout-modal';

const BASE = 'http://localhost:8080/api/v1';

describe('CheckoutModal (MSW)', () => {
  beforeEach(() => {
    useCartStore.setState({
      items: [
        {
          productId: 'p-1',
          name: 'Americano Iced',
          unit: 'cup',
          sellingPrice: 18000,
          maxStock: 10,
          quantity: 2,
          discountAmount: 0,
        },
      ],
      discountType: 'NONE',
      discountValue: '0',
      notes: '',
      heldCarts: [],
    });

    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-1', name: 'Owner', email: 'o@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['pos.create'],
            businesses: [{ id: 'biz-1', name: 'Kopi Nusantara', auto_open_cash_drawer: false }],
          },
        }),
      ),
      http.get(`${BASE}/payment-methods`, () =>
        HttpResponse.json({
          success: true,
          data: [
            { id: 'pm-cash', name: 'Tunai', code: 'CASH' },
            { id: 'pm-qris', name: 'QRIS', code: 'QRIS' },
          ],
        }),
      ),
    );
  });

  it('submits checkout with Idempotency-Key, clears cart, and calls onSuccess', async () => {
    let idempKey: string | null = null;
    const onSuccess = vi.fn();

    server.use(
      http.post(`${BASE}/pos/checkout`, ({ request }) => {
        idempKey = request.headers.get('Idempotency-Key');
        return HttpResponse.json(
          {
            success: true,
            data: {
              id: 'sale-1',
              transaction_number: 'TRX-20261222-0001',
              subtotal: 36000,
              discount_amount: 0,
              tax_amount: 0,
              grand_total: 36000,
              status: 'COMPLETED',
              items: [],
              payments: [],
            },
          },
          { status: 201 },
        );
      }),
    );

    const user = userEvent.setup();
    renderWithProviders(
      <CheckoutModal
        open={true}
        onClose={vi.fn()}
        subtotal={36000}
        discountAmount={0}
        taxAmount={0}
        grandTotal={36000}
        onSuccess={onSuccess}
      />,
    );

    const confirmBtn = await screen.findByRole('button', { name: /konfirmasi/i });
    await waitFor(() => expect(confirmBtn).toBeEnabled());
    await user.click(confirmBtn);

    await waitFor(() => expect(onSuccess).toHaveBeenCalledTimes(1));
    expect(idempKey).toBeTruthy();
    expect(useCartStore.getState().items).toHaveLength(0);
  });

  it('displays backend INSUFFICIENT_STOCK error and preserves cart', async () => {
    server.use(
      http.post(`${BASE}/pos/checkout`, () =>
        HttpResponse.json(
          { success: false, message: 'Stok Americano Iced tidak mencukupi', error: { code: 'INSUFFICIENT_STOCK' } },
          { status: 422 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(
      <CheckoutModal
        open={true}
        onClose={vi.fn()}
        subtotal={36000}
        discountAmount={0}
        taxAmount={0}
        grandTotal={36000}
        onSuccess={vi.fn()}
      />,
    );

    const confirmBtn = await screen.findByRole('button', { name: /konfirmasi/i });
    await waitFor(() => expect(confirmBtn).toBeEnabled());
    await user.click(confirmBtn);

    expect(await screen.findByText(/Stok Americano Iced tidak mencukupi/i)).toBeInTheDocument();
    expect(useCartStore.getState().items).toHaveLength(1);
  });
});

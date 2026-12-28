import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { useCartStore } from '../stores/cart-store';
import { POSPage } from './pos-page';

const BASE = 'http://localhost:8080/api/v1';

describe('POSPage (MSW)', () => {
  beforeEach(() => {
    useBusinessStore.setState({ activeBusinessId: 'biz-1', activeStoreId: 'store-1' });
    useCartStore.setState({
      items: [],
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
            user: { id: 'u-1', name: 'Kasir 1', email: 'k@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['pos.create'],
            businesses: [{ id: 'biz-1', name: 'Kopi Nusantara', tax_percentage: '10.00' }],
          },
        }),
      ),
      http.get(`${BASE}/shifts/active`, () => HttpResponse.json({ success: true, data: null })),
      http.get(`${BASE}/loyalty/settings`, () =>
        HttpResponse.json({ success: true, data: { is_enabled: false } }),
      ),
      http.get(`${BASE}/categories`, () =>
        HttpResponse.json({ success: true, data: [{ id: 'cat-1', name: 'Kopi', status: 'ACTIVE', product_count: 2 }], meta: { page: 1, limit: 100, total: 1 } }),
      ),
      http.get(`${BASE}/pos/customers`, () => HttpResponse.json({ success: true, data: [] })),
      http.get(`${BASE}/payment-methods`, () =>
        HttpResponse.json({ success: true, data: [{ id: 'pm-1', name: 'Tunai', code: 'CASH' }] }),
      ),
      http.get(`${BASE}/pos/products`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'p-1',
              business_id: 'biz-1',
              category_id: 'cat-1',
              category_name: 'Kopi',
              name: 'Americano Iced',
              sku: 'KOP-001',
              barcode: null,
              image_url: null,
              selling_price: 20000,
              unit: 'cup',
              minimum_stock: '5.000',
              stock_quantity: '10.000',
            },
            {
              id: 'p-2',
              business_id: 'biz-1',
              category_id: 'cat-1',
              category_name: 'Kopi',
              name: 'Matcha Habis',
              sku: 'NON-001',
              barcode: null,
              image_url: null,
              selling_price: 25000,
              unit: 'cup',
              minimum_stock: '5.000',
              stock_quantity: '0.000',
            },
          ],
          meta: { page: 1, limit: 50, total: 2 },
        }),
      ),
    );
  });

  it('adds available product to cart, ignores out-of-stock product, and opens checkout modal', async () => {
    const user = userEvent.setup();
    renderWithProviders(<POSPage />);

    const availableItem = await screen.findByText('Americano Iced');
    expect(screen.getByText('Matcha Habis')).toBeInTheDocument();

    // Clicking out-of-stock item should not add to cart
    await user.click(screen.getByText('Matcha Habis'));
    expect(useCartStore.getState().items).toHaveLength(0);

    // Clicking available item adds it to cart
    await user.click(availableItem);
    await waitFor(() => expect(useCartStore.getState().items).toHaveLength(1));

    // Grand total reflects 20.000 + 10% tax = 22.000
    const checkoutBtn = screen.getByRole('button', { name: /checkout/i });
    expect(checkoutBtn).toHaveTextContent('22.000');

    await user.click(checkoutBtn);
    expect(await screen.findByRole('button', { name: /konfirmasi/i })).toBeInTheDocument();
  });
});

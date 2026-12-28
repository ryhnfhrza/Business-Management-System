import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { ProductListPage } from './product-list-page';

const BASE = 'http://localhost:8080/api/v1';

describe('ProductListPage (MSW)', () => {
  it('renders products, hides create button for non-privileged role, and handles deactivate confirmation', async () => {
    let deletedId = '';

    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-1', name: 'Owner', email: 'o@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['product.view', 'product.create', 'product.delete'],
            businesses: [],
          },
        }),
      ),
      http.get(`${BASE}/categories`, () =>
        HttpResponse.json({ success: true, data: [{ id: 'c-1', name: 'Kopi', status: 'ACTIVE', product_count: 1 }], meta: { page: 1, limit: 100, total: 1 } }),
      ),
      http.get(`${BASE}/products`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'p-1',
              name: 'Kopi Tubruk',
              sku: 'KOP-010',
              category_name: 'Kopi',
              selling_price: 15000,
              purchase_price: 7000,
              stock_quantity: '20.000',
              unit: 'cup',
              status: 'ACTIVE',
            },
          ],
          meta: { page: 1, limit: 20, total: 1 },
        }),
      ),
      http.delete(`${BASE}/products/:id`, ({ params }) => {
        deletedId = String(params.id);
        return HttpResponse.json({ success: true, message: 'Product deactivated' });
      }),
    );

    const user = userEvent.setup();
    renderWithProviders(<ProductListPage />);

    expect(await screen.findByText('Kopi Tubruk')).toBeInTheDocument();
    expect(screen.getByText('KOP-010')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /tambah produk/i })).toBeInTheDocument();

    // Open deactivate confirmation and confirm
    const deleteBtns = screen.getAllByRole('button').filter((b) => b.getAttribute('title')?.toLowerCase().includes('nonaktif') || b.innerHTML.includes('lucide-trash'));
    expect(deleteBtns.length).toBeGreaterThan(0);
    await user.click(deleteBtns[0]);

    const confirmBtn = await screen.findByRole('button', { name: 'Ya, Nonaktifkan' });
    await user.click(confirmBtn);

    await waitFor(() => expect(deletedId).toBe('p-1'));
  });

  it('renders empty state when no products match', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-2', name: 'Kasir', email: 'k@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'CASHIER',
            active_permissions: ['product.view'],
            businesses: [],
          },
        }),
      ),
      http.get(`${BASE}/categories`, () => HttpResponse.json({ success: true, data: [], meta: { page: 1, limit: 100, total: 0 } })),
      http.get(`${BASE}/products`, () => HttpResponse.json({ success: true, data: [], meta: { page: 1, limit: 20, total: 0 } })),
    );

    renderWithProviders(<ProductListPage />);

    await waitFor(() => {
      expect(screen.queryByRole('link', { name: /tambah produk/i })).not.toBeInTheDocument();
    });
    expect(await screen.findByText(/belum ada produk|tidak ada produk/i)).toBeInTheDocument();
  });
});

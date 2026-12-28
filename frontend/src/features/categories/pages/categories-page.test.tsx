import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { CategoriesPage } from './categories-page';

const BASE = 'http://localhost:8080/api/v1';

describe('CategoriesPage (MSW)', () => {
  it('validates empty name and handles duplicate 409 API error', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-1', name: 'Owner', email: 'o@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['product.view', 'product.create', 'product.update', 'product.delete'],
            businesses: [],
          },
        }),
      ),
      http.get(`${BASE}/categories`, () =>
        HttpResponse.json({
          success: true,
          data: [{ id: 'c-1', name: 'Minuman', description: 'Dingin & Panas', status: 'ACTIVE', product_count: 5 }],
          meta: { page: 1, limit: 20, total: 1 },
        }),
      ),
      http.post(`${BASE}/categories`, () =>
        HttpResponse.json(
          { success: false, message: 'Category name already exists in this business', error: { code: 'DUPLICATE_RESOURCE' } },
          { status: 409 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(<CategoriesPage />);

    expect(await screen.findByText('Minuman')).toBeInTheDocument();

    // Submit empty form -> Zod error
    await user.click(screen.getByRole('button', { name: /simpan|tambah kategori/i }));
    expect(await screen.findByText('Nama kategori wajib diisi')).toBeInTheDocument();

    // Submit duplicate name -> 409 error from API
    await user.type(screen.getByPlaceholderText('Contoh: Minuman'), 'Minuman');
    await user.click(screen.getByRole('button', { name: /simpan|tambah kategori/i }));

    await waitFor(() => {
      expect(screen.getByText(/Category name already exists/i)).toBeInTheDocument();
    });
  });
});

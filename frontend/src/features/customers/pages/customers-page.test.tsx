import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { CustomersPage } from './customers-page';

const BASE = 'http://localhost:8080/api/v1';

describe('CustomersPage (MSW)', () => {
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
            active_permissions: ['customer.view', 'customer.create', 'customer.update', 'customer.manage_status'],
            businesses: [],
          },
        }),
      ),
      http.get(`${BASE}/customers`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'cust-1',
              customer_code: 'CUST-0001',
              name: 'Budi Pelanggan',
              phone: '08123456789',
              email: 'budi@example.com',
              status: 'ACTIVE',
              is_active: true,
              created_at: '2026-12-22T08:00:00Z',
            },
          ],
          meta: { page: 1, limit: 15, total: 1, total_pages: 1 },
        }),
      ),
    );
  });

  it('renders customer list and validates required name on create', async () => {
    let createdName = '';
    server.use(
      http.post(`${BASE}/customers`, async ({ request }) => {
        const body = (await request.json()) as { name: string };
        createdName = body.name;
        return HttpResponse.json({ success: true, data: { id: 'cust-2', name: body.name } }, { status: 201 });
      }),
    );

    const user = userEvent.setup();
    renderWithProviders(<CustomersPage />);

    expect(await screen.findByText('Budi Pelanggan')).toBeInTheDocument();
    expect(screen.getByText('CUST-0001')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /tambah pelanggan/i }));
    await user.click(screen.getByRole('button', { name: /simpan/i }));
    expect(await screen.findByText('Nama pelanggan wajib diisi')).toBeInTheDocument();

    const nameInput = screen.getByPlaceholderText('Contoh: Budi Santoso');
    await user.type(nameInput, 'Sari Pelanggan');
    await user.click(screen.getByRole('button', { name: /simpan/i }));

    await waitFor(() => expect(createdName).toBe('Sari Pelanggan'));
  });
});

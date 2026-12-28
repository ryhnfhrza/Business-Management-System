import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { useBusinessStore } from '@/stores/business-store';
import { SuppliersPage } from './suppliers-page';

const BASE = 'http://localhost:8080/api/v1';

describe('SuppliersPage (MSW)', () => {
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
            active_permissions: ['supplier.view', 'supplier.create', 'supplier.update', 'supplier.manage_status'],
            businesses: [],
          },
        }),
      ),
      http.get(`${BASE}/suppliers`, () =>
        HttpResponse.json({
          success: true,
          data: [
            {
              id: 'sup-1',
              supplier_code: 'SUP-0001',
              name: 'CV Kopi Jaya',
              contact_person: 'Pak Hendra',
              phone: '08111222333',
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

  it('renders suppliers and validates required supplier name', async () => {
    const user = userEvent.setup();
    renderWithProviders(<SuppliersPage />);

    expect(await screen.findByText('CV Kopi Jaya')).toBeInTheDocument();
    expect(screen.getByText('SUP-0001')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /tambah supplier|tambah pemasok/i }));
    await user.click(screen.getByRole('button', { name: /simpan/i }));
    expect(await screen.findByText('Nama supplier wajib diisi')).toBeInTheDocument();
  });
});

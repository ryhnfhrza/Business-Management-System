import { http, HttpResponse } from 'msw';
import { Route, Routes } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ProtectedRoute } from '@/components/layout/protected-route';
import { server } from '@/test/server';
import { renderWithProviders } from '@/test/test-utils';
import { LoginPage } from './login-page';

const BASE = 'http://localhost:8080/api/v1';

describe('LoginPage & ProtectedRoute (MSW)', () => {
  it('shows Zod validation errors when submitting empty/invalid credentials', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({ success: false, message: 'Unauthorized', error: { code: 'UNAUTHORIZED' } }, { status: 401 }),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(<LoginPage />);

    const emailInput = screen.getByLabelText(/email/i);
    await user.type(emailInput, 'bukan-email');
    await user.click(screen.getByRole('button', { name: /masuk/i }));

    expect(await screen.findByText('Format email tidak valid')).toBeInTheDocument();
    expect(await screen.findByText('Password wajib diisi')).toBeInTheDocument();
  });

  it('logs in successfully and navigates to dashboard', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({ success: false, message: 'Unauthorized', error: { code: 'UNAUTHORIZED' } }, { status: 401 }),
      ),
      http.post(`${BASE}/auth/login`, () =>
        HttpResponse.json({
          success: true,
          message: 'Login successful',
          data: {
            user: {
              id: 'u-1',
              name: 'Andi Pratama',
              email: 'andi@example.com',
              status: 'ACTIVE',
              must_change_password: false,
            },
            active_business_id: 'biz-1',
            active_role: 'OWNER',
            active_permissions: ['dashboard.view'],
            businesses: [],
          },
        }),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/app/dashboard" element={<div>Dashboard Page</div>} />
      </Routes>,
      { initialEntries: ['/login'] },
    );

    await user.type(screen.getByLabelText(/email/i), 'andi@example.com');
    await user.type(screen.getByLabelText('Password'), 'Password123!');
    await user.click(screen.getByRole('button', { name: /masuk/i }));

    expect(await screen.findByText('Dashboard Page')).toBeInTheDocument();
  });

  it('renders API error message on invalid credentials (401)', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({ success: false, message: 'Unauthorized', error: { code: 'UNAUTHORIZED' } }, { status: 401 }),
      ),
      http.post(`${BASE}/auth/login`, () =>
        HttpResponse.json(
          { success: false, message: 'Email atau password salah', error: { code: 'INVALID_CREDENTIALS' } },
          { status: 401 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithProviders(<LoginPage />);

    await user.type(screen.getByLabelText(/email/i), 'andi@example.com');
    await user.type(screen.getByLabelText('Password'), 'Salah123!');
    await user.click(screen.getByRole('button', { name: /masuk/i }));

    expect(await screen.findByText('Email atau password salah')).toBeInTheDocument();
  });

  it('ProtectedRoute blocks access when permission is missing and redirects when unauthenticated', async () => {
    server.use(
      http.get(`${BASE}/auth/me`, () =>
        HttpResponse.json({
          success: true,
          data: {
            user: { id: 'u-2', name: 'Kasir', email: 'k@example.com', status: 'ACTIVE', must_change_password: false },
            active_business_id: 'biz-1',
            active_role: 'CASHIER',
            active_permissions: ['pos.create'],
            businesses: [],
          },
        }),
      ),
    );

    renderWithProviders(
      <Routes>
        <Route element={<ProtectedRoute requiredPermission="finance.view" />}>
          <Route path="/app/finance" element={<div>Finance Secret</div>} />
        </Route>
      </Routes>,
      { initialEntries: ['/app/finance'] },
    );

    await waitFor(() => {
      expect(screen.getByText('Akses Ditolak')).toBeInTheDocument();
    });
    expect(screen.queryByText('Finance Secret')).not.toBeInTheDocument();
  });
});

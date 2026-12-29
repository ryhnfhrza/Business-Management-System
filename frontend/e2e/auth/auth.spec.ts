import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI, registerViaUI } from '../helpers/auth';

test.describe('Authentication, Session & CSRF E2E', () => {
  test('unauthenticated user is redirected from /app/dashboard to /login', async ({ page }) => {
    const mon = attachRuntimeMonitors(page);
    await page.goto('/app/dashboard');
    await expect(page).toHaveURL(/\/login/);
    expect(mon.pageErrors).toEqual([]);
  });

  test('register business, verify HttpOnly/SameSite cookies, session persistence, and logout revocation', async ({ page, context }) => {
    const mon = attachRuntimeMonitors(page);
    const tag = uniqueId('e2e_reg');
    const email = `${tag}@example.com`;
    const password = 'E2ERegisterPass123!';

    // Validation check on empty submit
    await page.goto('/register');
    await page.getByRole('button', { name: /daftar/i }).click();
    await expect(page.getByText(/nama minimal 2 karakter/i)).toBeVisible();

    await registerViaUI(page, {
      name: `Owner ${tag}`,
      email,
      password,
      businessName: `Toko ${tag}`,
    });

    // Verify cookies in browser context (do NOT log token values)
    const cookies = await context.cookies();
    const sessionCookie = cookies.find((c) => c.name === 'session_id');
    const csrfCookie = cookies.find((c) => c.name === 'csrf_token');
    expect(sessionCookie).toBeDefined();
    expect(sessionCookie?.httpOnly).toBe(true);
    expect(sessionCookie?.sameSite).toBe('Lax');
    expect(csrfCookie).toBeDefined();
    expect(csrfCookie?.httpOnly).toBe(false);
    expect(csrfCookie?.sameSite).toBe('Lax');

    // session_id must NOT be readable from JavaScript document.cookie
    const docCookie = await page.evaluate(() => document.cookie);
    expect(docCookie).not.toContain('session_id=');
    expect(docCookie).toContain('csrf_token=');

    // Session persists across reload
    await page.reload();
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // Capture session cookie string before logout to verify server-side revocation
    const oldCookieHeader = `session_id=${sessionCookie!.value}; csrf_token=${csrfCookie!.value}`;

    // Logout via UI
    await page.getByRole('button', { name: /keluar|logout/i }).click();
    await expect(page).toHaveURL(/\/login/);

    // Revoked session cannot access /auth/me
    const meAfterLogout = await page.request.get(`${API_BASE}/auth/me`, {
      headers: { Cookie: oldCookieHeader },
    });
    expect(meAfterLogout.status()).toBe(401);
    expect(mon.pageErrors).toEqual([]);
  });

  test('invalid login shows error and valid login succeeds', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_login');

    await loginViaUI(page, tenant.email, 'WrongPassword123!');
    await expect(page.getByRole('alert')).toBeVisible();
    await expect(page).toHaveURL(/\/login/);

    await loginViaUI(page, tenant.email, tenant.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);
    expect(mon.pageErrors).toEqual([]);
  });

  test('must_change_password enforces password change before accessing operational pages', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_chpwd');
    const cashierEmail = `${uniqueId('cashier')}@example.com`;
    const tempPwd = 'TempCashier123!';
    const newPwd = 'NewCashierPass123!';

    const createRes = await request.post(`${API_BASE}/businesses/${tenant.businessId}/members`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        name: 'Kasir E2E',
        email: cashierEmail,
        temporary_password: tempPwd,
        role: 'CASHIER',
        store_id: tenant.storeId,
      },
    });
    expect(createRes.status()).toBe(201);

    // Login in browser as new cashier -> forced to /change-password
    await loginViaUI(page, cashierEmail, tempPwd);
    await expect(page).toHaveURL(/\/change-password/);

    // Trying to navigate directly to /app/pos is blocked back to /change-password
    await page.goto('/app/pos');
    await expect(page).toHaveURL(/\/change-password/);

    // Complete password change via UI
    await page.locator('#old_password').fill(tempPwd);
    await page.locator('#new_password').fill(newPwd);
    await page.locator('#new_password_confirmation').fill(newPwd);
    await page.getByRole('button', { name: /simpan|ubah|ganti/i }).click();

    await expect(page).toHaveURL(/\/app\/pos/);
    expect(mon.pageErrors).toEqual([]);
  });

  test('CSRF token missing or invalid is rejected with 403', async ({ request }) => {
    const tenant = await registerBusinessViaAPI(request, 'e2e_csrf');

    const missingCsrf = await request.post(`${API_BASE}/categories`, {
      headers: { 'X-Business-ID': tenant.businessId },
      data: { name: 'NoCSRF' },
    });
    expect(missingCsrf.status()).toBe(403);
    const missingBody = await missingCsrf.json();
    expect(missingBody.error?.code).toBe('CSRF_TOKEN_INVALID');

    const invalidCsrf = await request.post(`${API_BASE}/categories`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': 'invalid-csrf-token-value',
      },
      data: { name: 'BadCSRF' },
    });
    expect(invalidCsrf.status()).toBe(403);
    const invalidBody = await invalidCsrf.json();
    expect(invalidBody.error?.code).toBe('CSRF_TOKEN_INVALID');
  });
});

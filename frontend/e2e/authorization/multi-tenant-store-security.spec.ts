import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI } from '../helpers/auth';

test.describe('Authorization, Multi-Tenancy, Multi-Store & Browser Security E2E', () => {
  test('Business A cannot read or mutate Business B data', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenantA = await registerBusinessViaAPI(request, 'e2e_iso_a');
    const tenantB = await registerBusinessViaAPI(request, 'e2e_iso_b');

    // Create a secret product in Business B
    const secretProdName = `SecretProdB_${uniqueId('b')}`;
    const prodBRes = await request.post(`${API_BASE}/products`, {
      headers: {
        'X-Business-ID': tenantB.businessId,
        'X-CSRF-Token': tenantB.csrfToken,
      },
      data: {
        name: secretProdName,
        purchase_price: 1000,
        selling_price: 2000,
        unit: 'pcs',
      },
    });
    expect(prodBRes.status()).toBe(201);
    const prodBJson = (await prodBRes.json()) as { data: { id: string } };

    // Login as Business A Owner in browser
    await loginViaUI(page, tenantA.email, tenantA.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // Business A browser session must NOT see Business B's product
    await page.goto('/app/products');
    await expect(page.getByText(secretProdName)).toHaveCount(0);

    // Direct cross-tenant API attempt using Business A's browser session against Business B's header/resource
    const crossListRes = await page.request.get(`${API_BASE}/products`, {
      headers: { 'X-Business-ID': tenantB.businessId },
    });
    expect(crossListRes.status()).toBe(403);
    const crossListBody = await crossListRes.text();
    expect(crossListBody).not.toMatch(/SELECT |FROM |INSERT |goroutine|panic/i);

    const browserCsrf = (await page.context().cookies()).find((c) => c.name === 'csrf_token')?.value || '';
    const crossMutateRes = await page.request.patch(`${API_BASE}/products/${prodBJson.data.id}`, {
      headers: {
        'X-Business-ID': tenantA.businessId,
        'X-CSRF-Token': browserCsrf,
      },
      data: {
        name: 'Hacked',
        purchase_price: 1000,
        selling_price: 2000,
        unit: 'pcs',
      },
    });
    expect(crossMutateRes.status()).toBe(404);

    expect(mon.pageErrors).toEqual([]);
  });

  test('Cashier cannot access Owner pages and Store Manager is isolated to authorized store', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_rbac');

    // Create second store (Branch 2)
    const branch2Res = await request.post(`${API_BASE}/stores`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: { name: 'Cabang Kedua E2E', code: uniqueId('BR2') },
    });
    expect(branch2Res.status()).toBe(201);
    const branch2Json = (await branch2Res.json()) as { data: { id: string } };
    const store2Id = branch2Json.data.id;

    // Create Cashier and Store Manager assigned ONLY to Store 1
    const cashierEmail = `${uniqueId('cashier_rbac')}@example.com`;
    const mgrEmail = `${uniqueId('mgr_rbac')}@example.com`;
    const tempPwd = 'TempStaffPass123!';
    const finalPwd = 'FinalStaffPass123!';

    for (const staff of [
      { name: 'Cashier RBAC', email: cashierEmail, role: 'CASHIER' },
      { name: 'Manager RBAC', email: mgrEmail, role: 'STORE_MANAGER' },
    ]) {
      const mRes = await request.post(`${API_BASE}/businesses/${tenant.businessId}/members`, {
        headers: {
          'X-Business-ID': tenant.businessId,
          'X-CSRF-Token': tenant.csrfToken,
        },
        data: {
          name: staff.name,
          email: staff.email,
          temporary_password: tempPwd,
          role: staff.role,
          store_id: tenant.storeId,
        },
      });
      expect(mRes.status()).toBe(201);
    }

    // 1. Login as Cashier, complete password change, verify Owner routes blocked
    await loginViaUI(page, cashierEmail, tempPwd);
    await expect(page).toHaveURL(/\/change-password/);
    await page.locator('#old_password').fill(tempPwd);
    await page.locator('#new_password').fill(finalPwd);
    await page.locator('#new_password_confirmation').fill(finalPwd);
    await page.getByRole('button', { name: /simpan password/i }).click();
    await expect(page).toHaveURL(/\/app\/(pos|dashboard)/);

    await page.goto('/app/stores');
    await expect(page.getByText(/Akses Ditolak/i)).toBeVisible();
    await page.goto('/app/settings/members');
    await expect(page.getByText(/Akses Ditolak/i)).toBeVisible();

    // Logout Cashier
    await page.getByRole('button', { name: /keluar|logout/i }).click();
    await expect(page).toHaveURL(/\/login/);

    // 2. Login as Store Manager (assigned to Store 1), complete password change
    await loginViaUI(page, mgrEmail, tempPwd);
    await expect(page).toHaveURL(/\/change-password/);
    await page.locator('#old_password').fill(tempPwd);
    await page.locator('#new_password').fill(finalPwd);
    await page.locator('#new_password_confirmation').fill(finalPwd);
    await page.getByRole('button', { name: /simpan password/i }).click();
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // Store Manager can view authorized Store 1 report (200), but Store 2 is denied (403 STORE_ACCESS_DENIED)
    const allowedReport = await page.request.get(`${API_BASE}/reports/sales?period=today&store_id=${tenant.storeId}`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(allowedReport.status()).toBe(200);

    const deniedReport = await page.request.get(`${API_BASE}/reports/sales?period=today&store_id=${store2Id}`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(deniedReport.status()).toBe(403);
    const deniedJson = await deniedJsonSafe(deniedReport);
    expect(deniedJson?.error?.code).toBe('STORE_ACCESS_DENIED');

    // Browser Security Checks: zero CSP violations, zero pageerrors, no session_id in document.cookie
    const cspViolations = await page.evaluate(
      () => (window as unknown as { __cspViolations?: string[] }).__cspViolations || [],
    );
    expect(cspViolations).toEqual([]);
    expect(mon.pageErrors).toEqual([]);
    const docCookie = await page.evaluate(() => document.cookie);
    expect(docCookie).not.toContain('session_id=');
  });
});

async function deniedJsonSafe(res: { json: () => Promise<unknown> }) {
  return (await res.json()) as { error?: { code?: string } };
}

import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI } from '../helpers/auth';

test.describe('Finance & Reports E2E', () => {
  test('cash account, income, expense, balance consistency, insufficient balance void, reports & CSV export', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_fin');

    await loginViaUI(page, tenant.email, tenant.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // 1. Create Cash Account via UI (/app/cash-accounts)
    const acctName = `Kas E2E ${uniqueId('a')}`;
    await page.goto('/app/cash-accounts');
    await page.getByPlaceholder(/Nama Akun/i).fill(acctName);
    await page.getByPlaceholder(/Saldo Awal/i).fill('100000');
    await page.getByRole('button', { name: /buat akun|tambah|simpan/i }).click();
    await expect(page.getByRole('heading', { name: acctName })).toBeVisible();

    // Fetch cash account ID
    const acctsRes = await request.get(`${API_BASE}/cash-accounts`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(acctsRes.status()).toBe(200);
    const acctsJson = (await acctsRes.json()) as { data: Array<{ id: string; name: string; current_balance: number }> };
    const acct = acctsJson.data.find((a) => a.name === acctName)!;
    expect(acct.current_balance).toBe(100000);

    // 2. Create Income via API (with cash_account_id) & verify on UI (/app/incomes): 100000 + 250000 = 350000
    const incRes = await request.post(`${API_BASE}/incomes`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        amount: 250000,
        description: 'Pemasukan Modal E2E',
        income_date: new Date().toISOString().slice(0, 10),
        cash_account_id: acct.id,
      },
    });
    expect(incRes.status()).toBe(201);
    const incJson = (await incRes.json()) as { data: { id: string } };

    await page.goto('/app/incomes');
    await expect(page.getByText('Pemasukan Modal E2E')).toBeVisible();

    // 3. Create Expense via UI (/app/expenses) -> verify list
    await page.goto('/app/expenses');
    await page.getByRole('button', { name: /catat pengeluaran|tambah pengeluaran/i }).click();
    await page.locator('input[name="amount"]').fill('50000');
    await page.getByPlaceholder(/Pembayaran tagihan/i).fill('Biaya Listrik E2E');
    await page.getByRole('button', { name: /simpan/i }).click();
    await expect(page.getByText('Biaya Listrik E2E')).toBeVisible();

    // 4. Test Insufficient Balance on VoidIncome:
    // Current acct balance is 350000. Spend 200000 so balance becomes 150000 (< 250000).
    const expCatRes = await request.get(`${API_BASE}/expense-categories`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(expCatRes.status()).toBe(200);
    const expCatJson = (await expCatRes.json()) as { data: Array<{ id: string }> };

    const expRes = await request.post(`${API_BASE}/expenses`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        category_id: expCatJson.data[0].id,
        amount: 200000,
        description: 'Belanja Besar E2E',
        expense_date: new Date().toISOString().slice(0, 10),
        cash_account_id: acct.id,
      },
    });
    expect(expRes.status()).toBe(201);
    const expJson = (await expRes.json()) as { data: { id: string } };

    // VoidIncome must fail with 422 INSUFFICIENT_BALANCE
    const voidIncFail = await request.post(`${API_BASE}/incomes/${incJson.data.id}/void`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: { reason: 'Test insufficient balance' },
    });
    expect(voidIncFail.status()).toBe(422);
    const voidIncFailBody = await voidIncFail.json();
    expect(voidIncFailBody.error?.code).toBe('INSUFFICIENT_BALANCE');

    // VoidExpense restores 200000 (150000 -> 350000), then VoidIncome succeeds (350000 -> 100000)
    const voidExpOK = await request.post(`${API_BASE}/expenses/${expJson.data.id}/void`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: { reason: 'Batal belanja E2E' },
    });
    expect(voidExpOK.status()).toBe(200);

    const voidIncOK = await request.post(`${API_BASE}/incomes/${incJson.data.id}/void`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: { reason: 'Batal pemasukan E2E' },
    });
    expect(voidIncOK.status()).toBe(200);

    const acctsAfterRes = await request.get(`${API_BASE}/cash-accounts`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    const acctsAfter = (await acctsAfterRes.json()) as { data: Array<{ id: string; current_balance: number }> };
    expect(acctsAfter.data.find((a) => a.id === acct.id)?.current_balance).toBe(100000);

    // 5. Dashboard & Reports tabs + CSV Export
    await page.goto('/app/dashboard');
    await expect(page.getByText(/Ringkasan|Dashboard/i).first()).toBeVisible();

    await page.goto('/app/reports');
    await expect(page.getByRole('button', { name: /Laba Rugi|Profit/i }).first()).toBeVisible();

    await page.getByRole('button', { name: /Penjualan|Sales/i }).first().click();
    await page.getByRole('button', { name: /Analitik Stok|Inventory Analytics/i }).first().click();

    const downloadPromise = page.waitForEvent('download');
    await page.getByRole('button', { name: /Export CSV|Ekspor CSV/i }).click();
    const download = await downloadPromise;
    expect(download.suggestedFilename()).toMatch(/\.csv$/i);

    expect(mon.pageErrors).toEqual([]);
  });
});

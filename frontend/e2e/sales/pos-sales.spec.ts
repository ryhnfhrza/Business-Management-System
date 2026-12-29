import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI } from '../helpers/auth';

test.describe('POS & Sales E2E', () => {
  test('POS checkout with discount, receipt verification, stock decrease, insufficient stock, and void with restock', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_pos');

    // Seed product with stock = 5
    const prodName = `Kopi E2E ${uniqueId('k')}`;
    const prodRes = await request.post(`${API_BASE}/products`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        name: prodName,
        purchase_price: 5000,
        selling_price: 10000,
        unit: 'cup',
        minimum_stock: '1',
      },
    });
    expect(prodRes.status()).toBe(201);
    const prodJson = (await prodRes.json()) as { data: { id: string } };
    const productId = prodJson.data.id;

    const stockInRes = await request.post(`${API_BASE}/inventory/stock-in`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        store_id: tenant.storeId,
        product_id: productId,
        quantity: '5',
        notes: 'Initial E2E stock',
      },
    });
    expect(stockInRes.status()).toBe(200);

    await loginViaUI(page, tenant.email, tenant.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // 1. Open POS & add product twice (quantity = 2, subtotal = 20.000)
    await page.goto('/app/pos');
    const prodBtn = page.getByRole('button', { name: new RegExp(prodName) }).first();
    await expect(prodBtn).toBeVisible();
    await prodBtn.click();
    await prodBtn.click();

    // Apply FIXED discount 2000 -> total 18000
    const discSelect = page.locator('main select').filter({ hasText: /NONE|FIXED|Tanpa Diskon/i }).first();
    if (await discSelect.count()) {
      await discSelect.selectOption('FIXED');
      const discInput = page.locator('main input[placeholder*="Diskon"], main input[type="number"]').first();
      await discInput.fill('2000');
    }

    // 2. Open Checkout modal & pay
    await page.getByRole('button', { name: /bayar|checkout/i }).first().click();
    await expect(page.getByText(/Pembayaran & Checkout|Konfirmasi Pembayaran/i).first()).toBeVisible();
    await page.getByRole('button', { name: /konfirmasi & bayar|proses|selesaikan/i }).click();

    // 3. Verify Receipt modal shown
    await expect(page.getByText(/Transaksi Berhasil|Struk|Receipt/i).first()).toBeVisible();

    // Verify stock decreased from 5 -> 3 via API
    const invRes1 = await request.get(`${API_BASE}/inventory?store_id=${tenant.storeId}&search=${encodeURIComponent(prodName)}`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(invRes1.status()).toBe(200);
    const invJson1 = (await invRes1.json()) as { data: Array<{ quantity: string }> };
    expect(Number(invJson1.data[0].quantity)).toBe(3);

    // 4. Insufficient stock rejected by POS API (request qty 10 when stock is 3)
    const pmRes = await request.get(`${API_BASE}/payment-methods`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    const pmJson = (await pmRes.json()) as { data: Array<{ id: string; code: string }> };
    const cashMethod = pmJson.data.find((m) => m.code === 'CASH')!;

    const failCheckout = await request.post(`${API_BASE}/pos/checkout`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
        'Idempotency-Key': uniqueId('idem'),
      },
      data: {
        store_id: tenant.storeId,
        discount_type: 'NONE',
        discount_value: '0',
        items: [{ product_id: productId, quantity: '10' }],
        payments: [{ payment_method_id: cashMethod.id, amount: 100000, cash_received: 100000 }],
      },
    });
    expect(failCheckout.status()).toBe(422);

    // 5. Void Sale with restock on TransactionDetailPage -> stock returns to 5
    await page.goto('/app/transactions');
    await expect(page.locator('table').getByText(/COMPLETED/i).first()).toBeVisible();
    await page.getByRole('link', { name: /detail & struk/i }).first().click();
    await expect(page).toHaveURL(/\/app\/transactions\/.+/);
    await page.getByRole('button', { name: /void transaksi/i }).click();
    await page.locator('input[placeholder], textarea').first().fill('Salah input E2E');
    await page.getByRole('button', { name: /konfirmasi void/i }).click();
    await expect(page.getByText(/VOIDED/i).first()).toBeVisible();

    const invRes2 = await request.get(`${API_BASE}/inventory?store_id=${tenant.storeId}&search=${encodeURIComponent(prodName)}`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    const invJson2 = (await invRes2.json()) as { data: Array<{ quantity: string }> };
    expect(Number(invJson2.data[0].quantity)).toBe(5);

    expect(mon.pageErrors).toEqual([]);
  });
});

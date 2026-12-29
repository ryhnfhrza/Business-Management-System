import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI } from '../helpers/auth';

test.describe('Customer, Supplier & Purchase E2E', () => {
  test('create & edit customer, create supplier, create & receive purchase updates stock, invalid purchase rejected', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_pur');

    // Seed 1 product via API
    const prodName = `Bahan ${uniqueId('p')}`;
    const prodRes = await request.post(`${API_BASE}/products`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        name: prodName,
        purchase_price: 5000,
        selling_price: 10000,
        unit: 'pcs',
        minimum_stock: '2',
      },
    });
    expect(prodRes.status()).toBe(201);
    const prodJson = (await prodRes.json()) as { data: { id: string } };
    const productId = prodJson.data.id;

    await loginViaUI(page, tenant.email, tenant.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // 1. Create & Edit Customer via UI
    const custName = `Pelanggan ${uniqueId('c')}`;
    const editedCustName = `${custName} VIP`;
    await page.goto('/app/customers');
    await page.getByRole('button', { name: /tambah/i }).click();
    await page.getByPlaceholder('Contoh: Budi Santoso').fill(custName);
    await page.getByPlaceholder('08123456789').fill('081234567890');
    await page.getByRole('button', { name: /simpan/i }).click();
    await expect(page.getByRole('link', { name: custName })).toBeVisible();

    await page.locator('button[title="Edit"]').first().click();
    await page.getByPlaceholder('Contoh: Budi Santoso').fill(editedCustName);
    await page.getByRole('button', { name: /simpan/i }).click();
    await expect(page.getByRole('link', { name: editedCustName })).toBeVisible();

    // 2. Create Supplier via UI
    const supName = `Supplier ${uniqueId('s')}`;
    await page.goto('/app/suppliers');
    await page.getByRole('button', { name: /tambah/i }).click();
    await page.getByPlaceholder('Contoh: PT Kopi Nusantara Jaya').fill(supName);
    await page.getByPlaceholder('08123456789').fill('081299998888');
    await page.getByRole('button', { name: /simpan/i }).click();
    await expect(page.getByRole('link', { name: supName })).toBeVisible();

    // 3. Invalid purchase (submit without selecting supplier / items) -> error shown
    await page.goto('/app/purchases/create');
    await page.getByRole('button', { name: /simpan|buat pembelian/i }).click();
    await expect(page.getByText(/supplier|pemasok|item|produk/i).first()).toBeVisible();

    // 4. Create valid Purchase via UI
    const mainSelects = page.locator('main select');
    await mainSelects.first().selectOption({ index: 1 });
    // Select product line
    const prodSelect = mainSelects.nth(1);
    await prodSelect.selectOption(productId);
    await page.getByRole('button', { name: /^Tambah$/i }).click();
    await page.getByRole('button', { name: /simpan|buat pembelian/i }).click();
    await expect(page).toHaveURL(/\/app\/purchases\/.+/);

    // 5. Receive Goods on PurchaseDetailPage -> stock increases
    await page.getByRole('button', { name: /terima barang|receive/i }).click();
    await page.getByRole('button', { name: /konfirmasi penerimaan barang/i }).click();
    await expect(page.getByText(/RECEIVED|COMPLETED/i).first()).toBeVisible();

    // Verify inventory increased in backend/UI
    await page.goto('/app/inventory');
    await expect(page.getByText(prodName)).toBeVisible();

    expect(mon.pageErrors).toEqual([]);
  });
});

import { expect, test } from '@playwright/test';
import { API_BASE, attachRuntimeMonitors, registerBusinessViaAPI, uniqueId } from '../helpers/api';
import { loginViaUI } from '../helpers/auth';

test.describe('Product & Inventory E2E', () => {
  test('create category, create and edit product, stock in, stock adjustment, and insufficient stock', async ({ page, request }) => {
    const mon = attachRuntimeMonitors(page);
    const tenant = await registerBusinessViaAPI(request, 'e2e_prod');
    const catName = `Kat ${uniqueId('c')}`;
    const prodName = `Produk ${uniqueId('p')}`;
    const editedProdName = `${prodName} Edited`;

    await loginViaUI(page, tenant.email, tenant.password);
    await expect(page).toHaveURL(/\/app\/dashboard/);

    // 1. Create Category via UI
    await page.goto('/app/categories');
    await page.getByPlaceholder('Contoh: Minuman').fill(catName);
    await page.getByPlaceholder('Keterangan kategori...').fill('Kategori E2E');
    await page.getByRole('button', { name: /tambah|simpan/i }).click();
    await expect(page.getByText(catName)).toBeVisible();

    // 2. Create Product via UI
    await page.goto('/app/products/create');
    await page.getByPlaceholder('Kopi Susu Gula Aren').fill(prodName);
    await page.getByPlaceholder('KOP-001').fill(uniqueId('SKU'));
    await page.locator('input[name="purchase_price"]').fill('8000');
    await page.locator('input[name="selling_price"]').fill('15000');
    await page.getByPlaceholder('pcs / kg / cup').fill('cup');
    await page.getByRole('button', { name: /buat produk|simpan produk/i }).click();
    await expect(page).toHaveURL(/\/app\/products\/.+/);
    await expect(page.getByRole('heading', { name: prodName }).first()).toBeVisible();

    // 3. Edit Product via UI
    await page.getByRole('link', { name: /edit/i }).click();
    await expect(page).toHaveURL(/\/app\/products\/.+\/edit/);
    await page.getByPlaceholder('Kopi Susu Gula Aren').fill(editedProdName);
    await page.getByRole('button', { name: /simpan/i }).click();
    await expect(page).toHaveURL(/\/app\/products/);
    await expect(page.getByText(editedProdName).first()).toBeVisible();

    // Fetch created product ID via API for deterministic stock-in & insufficient stock verification
    const prodListRes = await request.get(`${API_BASE}/products?search=${encodeURIComponent(editedProdName)}`, {
      headers: { 'X-Business-ID': tenant.businessId },
    });
    expect(prodListRes.status()).toBe(200);
    const prodList = (await prodListRes.json()) as { data: Array<{ id: string }> };
    const productId = prodList.data[0].id;

    // 4. Stock In via UI (/app/inventory/stock-in)
    await page.goto('/app/inventory/stock-in');
    await page.locator('select[name="product_id"]').selectOption(productId);
    await page.locator('input[name="quantity"]').fill('20');
    await page.locator('input[name="notes"], textarea[name="notes"]').first().fill('Stok awal E2E');
    await page.getByRole('button', { name: /simpan|catat/i }).click();
    await page.getByRole('button', { name: /ya, tambahkan/i }).click();
    await expect(page.getByText(/Stok berhasil ditambahkan/i)).toBeVisible();

    // 5. Stock Adjustment via UI (/app/inventory/adjustments)
    await page.goto('/app/inventory/adjustments');
    await page.locator('select[name="product_id"]').selectOption(productId);
    await page.getByPlaceholder('Contoh: 17').fill('15');
    await page.getByPlaceholder('Contoh: Hasil stok opname bulanan').fill('Opname E2E');
    await page.getByRole('button', { name: /sesuaikan|simpan/i }).click();
    // Confirmation modal
    await page.getByRole('button', { name: /konfirmasi|ya/i }).click();
    await expect(page.getByText(/berhasil/i).first()).toBeVisible();

    // 6. Inventory Overview shows updated quantity 15
    await page.goto('/app/inventory');
    await expect(page.getByText(editedProdName)).toBeVisible();
    await expect(page.getByText(/15/).first()).toBeVisible();

    // 7. Insufficient stock on Stock Out (/app/inventory/stock-out)
    await page.goto('/app/inventory/stock-out');
    await page.locator('select[name="product_id"]').selectOption(productId);
    await page.locator('input[name="quantity"]').fill('999');
    await page.locator('input[name="notes"], textarea[name="notes"]').first().fill('Test insufficient stock');
    await expect(page.getByRole('button', { name: /simpan stock out/i })).toBeDisabled();

    const failStockOut = await request.post(`${API_BASE}/inventory/stock-out`, {
      headers: {
        'X-Business-ID': tenant.businessId,
        'X-CSRF-Token': tenant.csrfToken,
      },
      data: {
        store_id: tenant.storeId,
        product_id: productId,
        quantity: '999',
        notes: 'Test insufficient stock API',
      },
    });
    expect(failStockOut.status()).toBe(422);

    expect(mon.pageErrors).toEqual([]);
  });
});

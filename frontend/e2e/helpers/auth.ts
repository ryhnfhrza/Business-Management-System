import { expect, type Page } from '@playwright/test';

export async function loginViaUI(page: Page, email: string, password: string): Promise<void> {
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill(password);
  await page.getByRole('button', { name: /masuk/i }).click();
}

export async function registerViaUI(
  page: Page,
  opts: {
    name: string;
    email: string;
    password: string;
    businessName: string;
  },
): Promise<void> {
  await page.goto('/register');
  await page.locator('#name').fill(opts.name);
  await page.locator('#email').fill(opts.email);
  await page.locator('#password').fill(opts.password);
  await page.locator('#password_confirmation').fill(opts.password);
  await page.locator('#business_name').fill(opts.businessName);
  await page.getByRole('button', { name: /daftar/i }).click();
  await expect(page).toHaveURL(/\/app\/dashboard/);
}

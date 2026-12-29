import { expect, type APIRequestContext, type Page } from '@playwright/test';

export const API_BASE = 'http://127.0.0.1:18088/api/v1';

export function uniqueId(prefix: string): string {
  return `${prefix}_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
}

export interface RegisteredTenant {
  email: string;
  password: string;
  businessId: string;
  storeId: string;
  csrfToken: string;
}

export async function registerBusinessViaAPI(
  request: APIRequestContext,
  prefix: string,
): Promise<RegisteredTenant> {
  const tag = uniqueId(prefix);
  const email = `${tag}@example.com`;
  const password = 'E2EPassword123!';

  const regRes = await request.post(`${API_BASE}/auth/register`, {
    data: {
      name: `Owner ${tag}`,
      email,
      password,
      password_confirmation: password,
      business_name: `Bisnis ${tag}`,
      business_category: 'Retail',
    },
  });
  expect(regRes.status()).toBe(201);
  const regJson = (await regRes.json()) as {
    data: { active_business_id: string; csrf_token: string };
  };
  const businessId = regJson.data.active_business_id;
  const csrfToken = regJson.data.csrf_token;

  const storesRes = await request.get(`${API_BASE}/stores`, {
    headers: { 'X-Business-ID': businessId },
  });
  expect(storesRes.status()).toBe(200);
  const storesJson = (await storesRes.json()) as {
    data: Array<{ id: string }>;
  };

  return {
    email,
    password,
    businessId,
    storeId: storesJson.data[0].id,
    csrfToken,
  };
}

export interface RuntimeMonitor {
  pageErrors: string[];
  cspViolations: string[];
  consoleErrors: string[];
}

export function attachRuntimeMonitors(page: Page): RuntimeMonitor {
  const monitor: RuntimeMonitor = {
    pageErrors: [],
    cspViolations: [],
    consoleErrors: [],
  };

  page.on('pageerror', (err) => {
    monitor.pageErrors.push(err.message);
  });

  page.on('console', (msg) => {
    if (msg.type() === 'error') {
      monitor.consoleErrors.push(msg.text());
    }
  });

  void page.addInitScript(() => {
    window.addEventListener('securitypolicyviolation', (e) => {
      (window as unknown as { __cspViolations?: string[] }).__cspViolations ??= [];
      (window as unknown as { __cspViolations: string[] }).__cspViolations.push(
        `${e.violatedDirective}:${e.blockedURI}`,
      );
    });
  });

  return monitor;
}

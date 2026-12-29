import { check, sleep } from 'k6';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { applySessionCookies, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { seedReadFixtures } from '../helpers/data.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

export const options = {
  stages: getSelectedStages(),
  thresholds: getThresholds('products'),
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_prod');
  seedReadFixtures(cfg.apiBase, tenant);
  return {
    apiBase: cfg.apiBase,
    businessId: tenant.businessId,
    storeId: tenant.storeId,
    csrfToken: tenant.csrfToken,
    sessionCookie: tenant.sessionCookie,
  };
}

export default function (data) {
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);

  const prodRes = apiGet(`${data.apiBase}/products?page=1&limit=20`, data, {
    tags: { endpoint: 'products_list' },
  });
  check(prodRes, { 'products status 200': (r) => r.status === 200 });

  const catRes = apiGet(`${data.apiBase}/categories?page=1&limit=50`, data, {
    tags: { endpoint: 'categories_list' },
  });
  check(catRes, { 'categories status 200': (r) => r.status === 200 });

  const invRes = apiGet(`${data.apiBase}/inventory?store_id=${data.storeId}&page=1&limit=20`, data, {
    tags: { endpoint: 'inventory_list' },
  });
  check(invRes, { 'inventory status 200': (r) => r.status === 200 });

  sleep(0.3);
}

export const handleSummary = buildSummaryHandler('products');

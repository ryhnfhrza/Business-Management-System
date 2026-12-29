import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { applySessionCookies, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { seedRealisticReportsFixtures } from '../helpers/data.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

const dashDur = new Trend('endpoint_dashboard_duration', true);
const dashErr = new Rate('endpoint_dashboard_error_rate');
const dashCnt = new Counter('endpoint_dashboard_count');

const prodDur = new Trend('endpoint_products_duration', true);
const prodErr = new Rate('endpoint_products_error_rate');
const prodCnt = new Counter('endpoint_products_count');

const invDur = new Trend('endpoint_inventory_duration', true);
const invErr = new Rate('endpoint_inventory_error_rate');
const invCnt = new Counter('endpoint_inventory_count');

const finDur = new Trend('endpoint_finance_duration', true);
const finErr = new Rate('endpoint_finance_error_rate');
const finCnt = new Counter('endpoint_finance_count');

const repDur = new Trend('endpoint_reports_duration', true);
const repErr = new Rate('endpoint_reports_error_rate');
const repCnt = new Counter('endpoint_reports_count');

const baseThresholds = getThresholds('mixed');

export const options = {
  setupTimeout: '120s',
  stages: getSelectedStages(),
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
  thresholds: {
    ...baseThresholds,
    unexpected_5xx_count: ['count==0'],
    endpoint_dashboard_duration: ['p(95)<500', 'p(99)<1000'],
    endpoint_products_duration: ['p(95)<500', 'p(99)<1000'],
    endpoint_inventory_duration: ['p(95)<500', 'p(99)<1000'],
    endpoint_finance_duration: ['p(95)<500', 'p(99)<1000'],
    endpoint_reports_duration: ['p(95)<500', 'p(99)<1000'],
  },
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_mix_v2');
  const seeded = seedRealisticReportsFixtures(cfg.apiBase, tenant);
  return {
    apiBase: cfg.apiBase,
    businessId: tenant.businessId,
    storeId: tenant.storeId,
    csrfToken: tenant.csrfToken,
    sessionCookie: tenant.sessionCookie,
    seeded,
  };
}

function record(counter, trend, errRate, res) {
  counter.add(1);
  trend.add(res.timings.duration);
  errRate.add(res.status < 200 || res.status >= 400);
}

export default function (data) {
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);
  const roll = Math.random();

  // Distribution: Dashboard 20%, Products 20%, Inventory 15%, Finance 20%, Reports 25%
  if (roll < 0.2) {
    const scope = Math.random() < 0.5 ? 'ALL' : data.storeId;
    const res = apiGet(`${data.apiBase}/dashboard/summary?period=this_month&store_id=${scope}`, data, {
      tags: { endpoint: 'dashboard' },
    });
    record(dashCnt, dashDur, dashErr, res);
    check(res, { 'dashboard 200': (r) => r.status === 200 });
  } else if (roll < 0.4) {
    const url =
      Math.random() < 0.7
        ? `${data.apiBase}/products?page=1&limit=20`
        : `${data.apiBase}/categories?page=1&limit=50`;
    const res = apiGet(url, data, { tags: { endpoint: 'products' } });
    record(prodCnt, prodDur, prodErr, res);
    check(res, { 'products 200': (r) => r.status === 200 });
  } else if (roll < 0.55) {
    const res = apiGet(`${data.apiBase}/inventory?store_id=${data.storeId}&page=1&limit=20`, data, {
      tags: { endpoint: 'inventory' },
    });
    record(invCnt, invDur, invErr, res);
    check(res, { 'inventory 200': (r) => r.status === 200 });
  } else if (roll < 0.75) {
    const url =
      Math.random() < 0.5
        ? `${data.apiBase}/incomes?store_id=ALL&page=1&limit=20`
        : `${data.apiBase}/expenses?store_id=${data.storeId}&page=1&limit=20`;
    const res = apiGet(url, data, { tags: { endpoint: 'finance' } });
    record(finCnt, finDur, finErr, res);
    check(res, { 'finance 200': (r) => r.status === 200 });
  } else {
    const url =
      Math.random() < 0.5
        ? `${data.apiBase}/reports/sales?period=this_month&store_id=ALL`
        : `${data.apiBase}/reports/profit-loss?period=this_month&store_id=${data.storeId}`;
    const res = apiGet(url, data, { tags: { endpoint: 'reports' } });
    record(repCnt, repDur, repErr, res);
    check(res, { 'reports 200': (r) => r.status === 200 });
  }

  sleep(0.3);
}

export const handleSummary = buildSummaryHandler('mixed-workload', [
  'dashboard',
  'products',
  'inventory',
  'finance',
  'reports',
]);

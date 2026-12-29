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

const salesDuration = new Trend('endpoint_reports_sales_duration', true);
const salesErrors = new Rate('endpoint_reports_sales_error_rate');
const salesCount = new Counter('endpoint_reports_sales_count');

const incomeDuration = new Trend('endpoint_reports_income_duration', true);
const incomeErrors = new Rate('endpoint_reports_income_error_rate');
const incomeCount = new Counter('endpoint_reports_income_count');

const expenseDuration = new Trend('endpoint_reports_expense_duration', true);
const expenseErrors = new Rate('endpoint_reports_expense_error_rate');
const expenseCount = new Counter('endpoint_reports_expense_count');

const plDuration = new Trend('endpoint_reports_profit_loss_duration', true);
const plErrors = new Rate('endpoint_reports_profit_loss_error_rate');
const plCount = new Counter('endpoint_reports_profit_loss_count');

const invDuration = new Trend('endpoint_reports_inventory_duration', true);
const invErrors = new Rate('endpoint_reports_inventory_error_rate');
const invCount = new Counter('endpoint_reports_inventory_count');

const mgrDuration = new Trend('endpoint_reports_store_manager_duration', true);
const mgrErrors = new Rate('endpoint_reports_store_manager_error_rate');
const mgrCount = new Counter('endpoint_reports_store_manager_count');

export const options = {
  setupTimeout: '120s',
  stages: getSelectedStages(),
  thresholds: getThresholds('reports'),
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_rep_v2');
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

function recordEndpoint(counter, trend, errRate, res) {
  counter.add(1);
  trend.add(res.timings.duration);
  errRate.add(res.status < 200 || res.status >= 400);
}

export default function (data) {
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);

  // 1. reports_sales (ALL + Store A)
  for (const sid of ['ALL', data.storeId]) {
    const res = apiGet(`${data.apiBase}/reports/sales?period=this_month&store_id=${sid}`, data, {
      tags: { endpoint: 'reports_sales' },
    });
    recordEndpoint(salesCount, salesDuration, salesErrors, res);
    check(res, { 'sales report 200': (r) => r.status === 200 });
  }

  // 2. reports_income (ALL + Store A)
  for (const sid of ['ALL', data.storeId]) {
    const res = apiGet(`${data.apiBase}/reports/income?period=this_month&store_id=${sid}`, data, {
      tags: { endpoint: 'reports_income' },
    });
    recordEndpoint(incomeCount, incomeDuration, incomeErrors, res);
    check(res, { 'income report 200': (r) => r.status === 200 });
  }

  // 3. reports_expense (ALL + Store A)
  for (const sid of ['ALL', data.storeId]) {
    const res = apiGet(`${data.apiBase}/reports/expenses?period=this_month&store_id=${sid}`, data, {
      tags: { endpoint: 'reports_expense' },
    });
    recordEndpoint(expenseCount, expenseDuration, expenseErrors, res);
    check(res, { 'expense report 200': (r) => r.status === 200 });
  }

  // 4. reports_profit_loss (ALL + Store A)
  for (const sid of ['ALL', data.storeId]) {
    const res = apiGet(`${data.apiBase}/reports/profit-loss?period=this_month&store_id=${sid}`, data, {
      tags: { endpoint: 'reports_profit_loss' },
    });
    recordEndpoint(plCount, plDuration, plErrors, res);
    check(res, { 'profit-loss report 200': (r) => r.status === 200 });
  }

  // 5. reports_inventory (ALL + Store A)
  for (const sid of ['ALL', data.storeId]) {
    const res = apiGet(`${data.apiBase}/reports/inventory/analytics?store_id=${sid}`, data, {
      tags: { endpoint: 'reports_inventory' },
    });
    recordEndpoint(invCount, invDuration, invErrors, res);
    check(res, { 'inventory analytics 200': (r) => r.status === 200 });
  }

  // 6. reports_store_manager (STORE_MANAGER reading authorized Store A)
  const mgrCtx = { businessId: data.businessId, csrfToken: data.seeded.mgrCsrfToken };
  applySessionCookies(data.apiBase, data.seeded.mgrSessionCookie, data.seeded.mgrCsrfToken);
  const resMgrSales = apiGet(`${data.apiBase}/reports/sales?period=this_month`, mgrCtx, {
    tags: { endpoint: 'reports_store_manager' },
  });
  recordEndpoint(mgrCount, mgrDuration, mgrErrors, resMgrSales);
  check(resMgrSales, {
    'mgr sales report 200': (r) => r.status === 200,
    'mgr sales scoped to storeA (50 txns)': (r) => Number(r.json('data.completed_count')) === 50,
  });

  sleep(0.5);
}

export const handleSummary = buildSummaryHandler('reports', [
  'reports_sales',
  'reports_income',
  'reports_expense',
  'reports_profit_loss',
  'reports_inventory',
  'reports_store_manager',
]);

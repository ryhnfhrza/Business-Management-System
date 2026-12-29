import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { applySessionCookies, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { seedRealisticDashboardFixtures } from '../helpers/data.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

const dashboardAllDuration = new Trend('endpoint_dashboard_all_duration', true);
const dashboardAllErrors = new Rate('endpoint_dashboard_all_error_rate');
const dashboardAllCount = new Counter('endpoint_dashboard_all_count');

const dashboardStoreDuration = new Trend('endpoint_dashboard_store_duration', true);
const dashboardStoreErrors = new Rate('endpoint_dashboard_store_error_rate');
const dashboardStoreCount = new Counter('endpoint_dashboard_store_count');

export const options = {
  setupTimeout: '120s',
  stages: getSelectedStages(),
  thresholds: getThresholds('dashboard'),
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_dash_v2');
  const seeded = seedRealisticDashboardFixtures(cfg.apiBase, tenant);
  return {
    apiBase: cfg.apiBase,
    businessId: tenant.businessId,
    storeId: tenant.storeId,
    storeBId: seeded.storeBId,
    csrfToken: tenant.csrfToken,
    sessionCookie: tenant.sessionCookie,
    seeded,
  };
}

export default function (data) {
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);

  const resAll = apiGet(
    `${data.apiBase}/dashboard/summary?period=this_month&store_id=ALL`,
    data,
    { tags: { endpoint: 'dashboard_all' } },
  );
  dashboardAllCount.add(1);
  dashboardAllDuration.add(resAll.timings.duration);
  dashboardAllErrors.add(resAll.status < 200 || resAll.status >= 400);
  check(resAll, {
    'dashboard ALL status 200': (r) => r.status === 200,
    'dashboard ALL has summary': (r) => Boolean(r.json('data.summary')),
  });

  const resStore = apiGet(
    `${data.apiBase}/dashboard/summary?period=this_month&store_id=${data.storeId}`,
    data,
    { tags: { endpoint: 'dashboard_store' } },
  );
  dashboardStoreCount.add(1);
  dashboardStoreDuration.add(resStore.timings.duration);
  dashboardStoreErrors.add(resStore.status < 200 || resStore.status >= 400);
  check(resStore, {
    'dashboard Store status 200': (r) => r.status === 200,
    'dashboard Store has summary': (r) => Boolean(r.json('data.summary')),
  });

  sleep(0.5);
}

export const handleSummary = buildSummaryHandler('dashboard', ['dashboard_all', 'dashboard_store']);

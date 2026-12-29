import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { applySessionCookies, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { seedRealisticFinanceFixtures } from '../helpers/data.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

const finBizDuration = new Trend('endpoint_finance_business_level_duration', true);
const finBizErrors = new Rate('endpoint_finance_business_level_error_rate');
const finBizCount = new Counter('endpoint_finance_business_level_count');

const finStoreDuration = new Trend('endpoint_finance_store_level_duration', true);
const finStoreErrors = new Rate('endpoint_finance_store_level_error_rate');
const finStoreCount = new Counter('endpoint_finance_store_level_count');

const finMgrDuration = new Trend('endpoint_finance_store_manager_duration', true);
const finMgrErrors = new Rate('endpoint_finance_store_manager_error_rate');
const finMgrCount = new Counter('endpoint_finance_store_manager_count');

export const options = {
  setupTimeout: '120s',
  stages: getSelectedStages(),
  thresholds: getThresholds('finance'),
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_fin');
  const seeded = seedRealisticFinanceFixtures(cfg.apiBase, tenant);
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
  // 1. finance_business_level (OWNER reading ALL / Business-Level + Cash Accounts)
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);

  const resBizIncList = apiGet(`${data.apiBase}/incomes?store_id=ALL&page=1&limit=20`, data, {
    tags: { endpoint: 'finance_business_level' },
  });
  recordEndpoint(finBizCount, finBizDuration, finBizErrors, resBizIncList);
  check(resBizIncList, { 'biz incomes list 200': (r) => r.status === 200 });

  const resBizExpList = apiGet(`${data.apiBase}/expenses?store_id=ALL&page=1&limit=20`, data, {
    tags: { endpoint: 'finance_business_level' },
  });
  recordEndpoint(finBizCount, finBizDuration, finBizErrors, resBizExpList);
  check(resBizExpList, { 'biz expenses list 200': (r) => r.status === 200 });

  const resBizIncDet = apiGet(`${data.apiBase}/incomes/${data.seeded.bizIncId}`, data, {
    tags: { endpoint: 'finance_business_level' },
  });
  recordEndpoint(finBizCount, finBizDuration, finBizErrors, resBizIncDet);
  check(resBizIncDet, { 'biz income detail 200': (r) => r.status === 200 });

  const resBizExpDet = apiGet(`${data.apiBase}/expenses/${data.seeded.bizExpId}`, data, {
    tags: { endpoint: 'finance_business_level' },
  });
  recordEndpoint(finBizCount, finBizDuration, finBizErrors, resBizExpDet);
  check(resBizExpDet, { 'biz expense detail 200': (r) => r.status === 200 });

  const resCashAccts = apiGet(`${data.apiBase}/cash-accounts`, data, {
    tags: { endpoint: 'finance_business_level' },
  });
  recordEndpoint(finBizCount, finBizDuration, finBizErrors, resCashAccts);
  check(resCashAccts, { 'cash accounts 200': (r) => r.status === 200 });

  // 2. finance_store_level (OWNER reading Store A)
  const resStoreIncList = apiGet(`${data.apiBase}/incomes?store_id=${data.storeId}&page=1&limit=20`, data, {
    tags: { endpoint: 'finance_store_level' },
  });
  recordEndpoint(finStoreCount, finStoreDuration, finStoreErrors, resStoreIncList);
  check(resStoreIncList, { 'store incomes list 200': (r) => r.status === 200 });

  const resStoreExpList = apiGet(`${data.apiBase}/expenses?store_id=${data.storeId}&page=1&limit=20`, data, {
    tags: { endpoint: 'finance_store_level' },
  });
  recordEndpoint(finStoreCount, finStoreDuration, finStoreErrors, resStoreExpList);
  check(resStoreExpList, { 'store expenses list 200': (r) => r.status === 200 });

  const resStoreIncDet = apiGet(`${data.apiBase}/incomes/${data.seeded.storeAIncId}`, data, {
    tags: { endpoint: 'finance_store_level' },
  });
  recordEndpoint(finStoreCount, finStoreDuration, finStoreErrors, resStoreIncDet);
  check(resStoreIncDet, { 'store income detail 200': (r) => r.status === 200 });

  const resStoreExpDet = apiGet(`${data.apiBase}/expenses/${data.seeded.storeAExpId}`, data, {
    tags: { endpoint: 'finance_store_level' },
  });
  recordEndpoint(finStoreCount, finStoreDuration, finStoreErrors, resStoreExpDet);
  check(resStoreExpDet, { 'store expense detail 200': (r) => r.status === 200 });

  // 3. finance_store_manager (STORE_MANAGER reading authorized Store A only)
  const mgrCtx = { businessId: data.businessId, csrfToken: data.seeded.mgrCsrfToken };
  applySessionCookies(data.apiBase, data.seeded.mgrSessionCookie, data.seeded.mgrCsrfToken);

  const resMgrIncList = apiGet(`${data.apiBase}/incomes?page=1&limit=20`, mgrCtx, {
    tags: { endpoint: 'finance_store_manager' },
  });
  recordEndpoint(finMgrCount, finMgrDuration, finMgrErrors, resMgrIncList);
  check(resMgrIncList, {
    'mgr incomes list 200': (r) => r.status === 200,
    'mgr incomes scoped to storeA': (r) => {
      const items = r.json('data');
      return Array.isArray(items) && items.every((it) => it.store_id === data.storeId);
    },
  });

  const resMgrExpList = apiGet(`${data.apiBase}/expenses?page=1&limit=20`, mgrCtx, {
    tags: { endpoint: 'finance_store_manager' },
  });
  recordEndpoint(finMgrCount, finMgrDuration, finMgrErrors, resMgrExpList);
  check(resMgrExpList, {
    'mgr expenses list 200': (r) => r.status === 200,
    'mgr expenses scoped to storeA': (r) => {
      const items = r.json('data');
      return Array.isArray(items) && items.every((it) => it.store_id === data.storeId);
    },
  });

  const resMgrIncDet = apiGet(`${data.apiBase}/incomes/${data.seeded.storeAIncId}`, mgrCtx, {
    tags: { endpoint: 'finance_store_manager' },
  });
  recordEndpoint(finMgrCount, finMgrDuration, finMgrErrors, resMgrIncDet);
  check(resMgrIncDet, { 'mgr income detail 200': (r) => r.status === 200 });

  const resMgrExpDet = apiGet(`${data.apiBase}/expenses/${data.seeded.storeAExpId}`, mgrCtx, {
    tags: { endpoint: 'finance_store_manager' },
  });
  recordEndpoint(finMgrCount, finMgrDuration, finMgrErrors, resMgrExpDet);
  check(resMgrExpDet, { 'mgr expense detail 200': (r) => r.status === 200 });

  sleep(0.5);
}

export const handleSummary = buildSummaryHandler('finance', [
  'finance_business_level',
  'finance_store_level',
  'finance_store_manager',
]);

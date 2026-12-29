import { check, sleep } from 'k6';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { applySessionCookies, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { seedPosFixtures, uniqueId } from '../helpers/data.js';
import { apiPost } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

export const options = {
  stages: getSelectedStages(),
  thresholds: getThresholds('pos_checkout'),
};

export function setup() {
  if (!cfg.allowWriteBenchmark) {
    throw new Error(
      'pos-sales.js is DISABLED by default to prevent unintended writes. Set ALLOW_WRITE_BENCHMARK=true explicitly to run against business_management_test.',
    );
  }
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_pos');
  const posData = seedPosFixtures(cfg.apiBase, tenant, 20);
  return {
    apiBase: cfg.apiBase,
    businessId: tenant.businessId,
    storeId: tenant.storeId,
    csrfToken: tenant.csrfToken,
    sessionCookie: tenant.sessionCookie,
    cashMethodId: posData.cashMethodId,
    productIds: posData.productIds,
  };
}

export default function (data) {
  applySessionCookies(data.apiBase, data.sessionCookie, data.csrfToken);

  // Distribute products across VUs to minimize artificial single-row lock contention
  const productId = data.productIds[(__VU - 1) % data.productIds.length];
  const res = apiPost(
    `${data.apiBase}/pos/checkout`,
    {
      store_id: data.storeId,
      discount_type: 'NONE',
      discount_value: '0',
      items: [{ product_id: productId, quantity: '1' }],
      payments: [
        {
          payment_method_id: data.cashMethodId,
          amount: 10000,
          cash_received: 10000,
        },
      ],
    },
    data,
    {
      headers: { 'Idempotency-Key': uniqueId(`k6_vu${__VU}_it${__ITER}`) },
      tags: { endpoint: 'pos_checkout' },
    },
  );

  check(res, {
    'checkout created 201': (r) => r.status === 201,
  });
  sleep(0.5);
}

export const handleSummary = buildSummaryHandler('pos-sales');

import { check, sleep } from 'k6';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { verifyBackendHealth } from '../helpers/auth.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

export const options = {
  stages: getSelectedStages(),
  thresholds: getThresholds('health'),
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  return { apiBase: cfg.apiBase };
}

export default function (data) {
  const res = apiGet(`${data.apiBase}/health`, null, { tags: { endpoint: 'health' } });
  check(res, {
    'health status 200': (r) => r.status === 200,
    'database connected': (r) => r.json('data.database') === 'connected',
  });
  sleep(0.2);
}

export const handleSummary = buildSummaryHandler('health-check');

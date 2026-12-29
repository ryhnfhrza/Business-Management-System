import { check, sleep } from 'k6';
import { getEnvConfig } from '../config/env.js';
import { getSelectedStages } from '../config/stages.js';
import { getThresholds } from '../config/thresholds.js';
import { loginUser, logoutUser, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { apiGet } from '../helpers/http.js';
import { buildSummaryHandler } from '../helpers/summary.js';

const cfg = getEnvConfig();

export const options = {
  stages: getSelectedStages(),
  thresholds: getThresholds('auth'),
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  // Dedicated test tenant created strictly in business_management_test
  const tenant = registerLoadTenant(cfg.apiBase, 'load_auth');
  return {
    apiBase: cfg.apiBase,
    email: tenant.email,
    password: tenant.password,
  };
}

export default function (data) {
  // Valid credentials only — Argon2id (64 MiB) is intentionally CPU/memory intensive.
  const loginRes = loginUser(data.apiBase, data.email, data.password);
  const ok = check(loginRes.res, {
    'login status 200': (r) => r.status === 200,
    'csrf token returned': (r) => Boolean(r.json('data.csrf_token')),
  });

  if (ok && loginRes.ctx) {
    const meRes = apiGet(`${data.apiBase}/auth/me`, loginRes.ctx, { tags: { endpoint: 'auth_me' } });
    check(meRes, { 'me status 200': (r) => r.status === 200 });
    logoutUser(data.apiBase, loginRes.ctx);
  }
  sleep(0.5);
}

export const handleSummary = buildSummaryHandler('authentication');

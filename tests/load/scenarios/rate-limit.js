import { check } from 'k6';
import { getEnvConfig } from '../config/env.js';
import { getThresholds } from '../config/thresholds.js';
import { loginUser, logoutUser, registerLoadTenant, verifyBackendHealth } from '../helpers/auth.js';
import { buildSummaryHandler } from '../helpers/summary.js';

// Controlled rate-limit verification scenario (run standalone, never concurrently with normal load tests).
const cfg = getEnvConfig();

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: getThresholds('rate_limit'),
};

export function setup() {
  verifyBackendHealth(cfg.apiBase);
  const tenant = registerLoadTenant(cfg.apiBase, 'load_rl');
  return {
    apiBase: cfg.apiBase,
    email: tenant.email,
    password: tenant.password,
  };
}

export default function (data) {
  // 1. Normal valid login succeeds (200)
  const validLogin = loginUser(data.apiBase, data.email, data.password);
  check(validLogin.res, { 'normal login 200': (r) => r.status === 200 });
  if (validLogin.ok && validLogin.ctx) {
    logoutUser(data.apiBase, validLogin.ctx);
  }

  // 2. IP+email limit (5 failed attempts -> 6th blocked with 429 RATE_LIMIT_EXCEEDED)
  for (let i = 0; i < 5; i++) {
    const failRes = loginUser(data.apiBase, data.email, 'WrongPassword123!');
    check(failRes.res, { 'failed login 401': (r) => r.status === 401 });
  }
  const blockedAcct = loginUser(data.apiBase, data.email, data.password);
  check(blockedAcct.res, {
    'ip+email limit returns 429': (r) => r.status === 429,
    'rate limit error code': (r) => r.json('error.code') === 'RATE_LIMIT_EXCEEDED',
  });

  // 3. Global IP limit (15 more failures on distinct emails = 20 total -> 21st blocked with 429)
  for (let i = 0; i < 15; i++) {
    const sprayRes = loginUser(data.apiBase, `spray_${Date.now()}_${i}@example.com`, 'WrongPassword123!');
    check(sprayRes.res, { 'spray login 401': (r) => r.status === 401 });
  }
  const blockedIP = loginUser(data.apiBase, `fresh_${Date.now()}@example.com`, 'ValidPassword123!');
  check(blockedIP.res, {
    'global IP limit returns 429': (r) => r.status === 429,
  });
}

export const handleSummary = buildSummaryHandler('rate-limit');

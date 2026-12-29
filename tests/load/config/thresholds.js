// Configurable SLO thresholds for k6 scenarios.

export function getThresholds(category = 'default') {
  const p95Ms = Number(__ENV.THRESHOLD_P95_MS || 500);
  const p99Ms = Number(__ENV.THRESHOLD_P99_MS || 1000);
  const maxErrRate = Number(__ENV.THRESHOLD_ERROR_RATE || 0.01);

  if (category === 'rate_limit') {
    // Rate-limit scenario intentionally triggers HTTP 429; check unexpected 5xx only.
    return {
      http_req_duration: [`p(95)<${p95Ms}`, `p(99)<${p99Ms}`],
      unexpected_5xx_count: ['count==0'],
    };
  }

  return {
    http_req_duration: [`p(95)<${p95Ms}`, `p(99)<${p99Ms}`],
    http_req_failed: [`rate<${maxErrRate}`],
    checks: ['rate>0.99'],
  };
}

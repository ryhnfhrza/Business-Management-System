// Environment and target safety validation for Grafana k6 load tests.

const DEFAULT_BASE_URL = 'http://127.0.0.1:18088';

export function getEnvConfig() {
  const baseUrl = (__ENV.BASE_URL || DEFAULT_BASE_URL).replace(/\/+$/, '');
  const appEnv = (__ENV.APP_ENV || '').toLowerCase();
  const dbName = __ENV.EXPECTED_DB_NAME || '';
  const allowedStaging = (__ENV.ALLOWED_STAGING_URL || '').replace(/\/+$/, '');

  if (appEnv === 'production') {
    throw new Error('SAFETY GUARD: Refusing to run k6 when APP_ENV=production.');
  }
  if (appEnv !== 'test') {
    throw new Error(`SAFETY GUARD: APP_ENV must be "test", got "${appEnv || '(empty)'}".`);
  }
  if (dbName !== 'business_management_test') {
    throw new Error(`SAFETY GUARD: EXPECTED_DB_NAME must be "business_management_test", got "${dbName || '(empty)'}".`);
  }

  const isLocal =
    /^http:\/\/(127\.0\.0\.1|localhost|host\.docker\.internal)(:\d+)?$/i.test(baseUrl);
  const isExplicitStaging = allowedStaging !== '' && baseUrl === allowedStaging;

  if (!isLocal && !isExplicitStaging) {
    throw new Error(
      `SAFETY GUARD: Target BASE_URL "${baseUrl}" is not an authorized localhost or ALLOWED_STAGING_URL.`,
    );
  }

  return {
    baseUrl,
    apiBase: `${baseUrl}/api/v1`,
    appEnv,
    dbName,
    allowWriteBenchmark: (__ENV.ALLOW_WRITE_BENCHMARK || 'false').toLowerCase() === 'true',
  };
}

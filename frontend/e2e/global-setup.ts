import type { FullConfig } from '@playwright/test';

export default async function globalSetup(_config: FullConfig) {
  // nosemgrep: typescript.react.security.react-insecure-request.react-insecure-request -- Local loopback E2E test server health check
  const res = await fetch('http://127.0.0.1:18088/api/v1/health');
  if (!res.ok) {
    throw new Error(`E2E backend health check failed with status ${res.status}`);
  }
  const body = (await res.json()) as {
    data?: { env?: string; database?: string };
  };
  if (body.data?.env === 'production') {
    throw new Error('E2E safety guard: backend cannot run in production mode');
  }
  if (body.data?.database !== 'connected') {
    throw new Error(`E2E backend database not connected: ${JSON.stringify(body)}`);
  }
}

import http from 'k6/http';
import { trackResponseMetrics } from './http.js';

export function verifyBackendHealth(apiBase) {
  const res = http.get(`${apiBase}/health`, { timeout: '10s' });
  trackResponseMetrics(res);
  if (res.status !== 200) {
    throw new Error(`Backend health check failed: status=${res.status}`);
  }
  const body = res.json();
  if (body?.data?.env === 'production') {
    throw new Error('SAFETY GUARD: Backend reports env=production.');
  }
  if (body?.data?.database !== 'connected') {
    throw new Error(`Backend database not connected: ${JSON.stringify(body)}`);
  }
  return body;
}

export function registerLoadTenant(apiBase, prefix = 'loadtest') {
  const tag = `${prefix}_${Date.now()}_${Math.floor(Math.random() * 100000)}`;
  const email = `${tag}@example.com`;
  const password = 'LoadTestPassword123!';

  const res = http.post(
    `${apiBase}/auth/register`,
    JSON.stringify({
      name: `Load Owner ${tag}`,
      email,
      password,
      password_confirmation: password,
      business_name: `Load Biz ${tag}`,
      business_category: 'Retail',
    }),
    { headers: { 'Content-Type': 'application/json' }, timeout: '15s' },
  );
  trackResponseMetrics(res);
  if (res.status !== 201) {
    throw new Error(`registerLoadTenant failed (${res.status}): ${res.body}`);
  }

  const body = res.json();
  const businessId = body.data.active_business_id;
  const csrfToken = body.data.csrf_token;
  const sessionCookie = res.cookies?.session_id?.[0]?.value || '';

  const storesRes = http.get(`${apiBase}/stores`, {
    headers: { 'X-Business-ID': businessId },
    timeout: '15s',
  });
  trackResponseMetrics(storesRes);
  if (storesRes.status !== 200) {
    throw new Error(`list stores failed (${storesRes.status}): ${storesRes.body}`);
  }
  const storeId = storesRes.json().data[0].id;

  return {
    email,
    password,
    businessId,
    storeId,
    csrfToken,
    sessionCookie,
  };
}

export function loginUser(apiBase, email, password) {
  const res = http.post(
    `${apiBase}/auth/login`,
    JSON.stringify({ email, password }),
    { headers: { 'Content-Type': 'application/json' }, timeout: '15s' },
  );
  trackResponseMetrics(res);
  if (res.status !== 200) {
    return { ok: false, status: res.status, res };
  }
  const body = res.json();
  return {
    ok: true,
    status: res.status,
    res,
    ctx: {
      businessId: body.data.active_business_id,
      csrfToken: body.data.csrf_token,
    },
  };
}

export function logoutUser(apiBase, ctx) {
  const res = http.post(`${apiBase}/auth/logout`, null, {
    headers: {
      'Content-Type': 'application/json',
      'X-CSRF-Token': ctx?.csrfToken || '',
    },
    timeout: '15s',
  });
  trackResponseMetrics(res);
  return res;
}

export function applySessionCookies(apiBase, sessionCookie, csrfToken) {
  const jar = http.cookieJar();
  jar.set(apiBase, 'session_id', sessionCookie);
  jar.set(apiBase, 'csrf_token', csrfToken);
}

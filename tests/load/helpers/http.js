import http from 'k6/http';
import { Counter } from 'k6/metrics';

export const http4xxCount = new Counter('http_4xx_count');
export const http429Count = new Counter('http_429_count');
export const httpTimeoutCount = new Counter('http_timeout_count');
export const unexpected5xxCount = new Counter('unexpected_5xx_count');

export function trackResponseMetrics(res) {
  if (!res || res.status === 0) {
    httpTimeoutCount.add(1);
    return;
  }
  if (res.status >= 400 && res.status < 500) {
    http4xxCount.add(1);
  }
  if (res.status === 429) {
    http429Count.add(1);
  }
  if (res.status >= 500) {
    unexpected5xxCount.add(1);
  }
}

export function buildHeaders(ctx, extra = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...extra,
  };
  if (ctx?.businessId) {
    headers['X-Business-ID'] = ctx.businessId;
  }
  if (ctx?.csrfToken) {
    headers['X-CSRF-Token'] = ctx.csrfToken;
  }
  return headers;
}

export function apiGet(url, ctx, params = {}) {
  const res = http.get(url, {
    headers: buildHeaders(ctx, params.headers),
    tags: params.tags,
    timeout: params.timeout || '15s',
  });
  trackResponseMetrics(res);
  return res;
}

export function apiPost(url, payload, ctx, params = {}) {
  const res = http.post(url, JSON.stringify(payload), {
    headers: buildHeaders(ctx, params.headers),
    tags: params.tags,
    timeout: params.timeout || '15s',
  });
  trackResponseMetrics(res);
  return res;
}

export function apiPut(url, payload, ctx, params = {}) {
  const res = http.put(url, JSON.stringify(payload), {
    headers: buildHeaders(ctx, params.headers),
    tags: params.tags,
    timeout: params.timeout || '15s',
  });
  trackResponseMetrics(res);
  return res;
}

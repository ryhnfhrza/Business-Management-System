export function buildSummaryHandler(scenarioName, endpointNames = []) {
  return function handleSummary(data) {
    const stage = __ENV.STAGE || 'custom';
    const ts = new Date().toISOString().replace(/[:.]/g, '-');
    const outDir = __ENV.RESULTS_DIR || '/results';

    const dur = data.metrics?.http_req_duration?.values || {};
    const reqs = data.metrics?.http_reqs?.values || {};
    const failed = data.metrics?.http_req_failed?.values || {};
    const checksMetric = data.metrics?.checks?.values || {};
    const c4xx = data.metrics?.http_4xx_count?.values?.count || 0;
    const c5xx = data.metrics?.unexpected_5xx_count?.values?.count || 0;
    const c429 = data.metrics?.http_429_count?.values?.count || 0;
    const timeouts = data.metrics?.http_timeout_count?.values?.count || 0;

    const perEndpoint = {};
    let vuRequests = 0;
    for (const ep of endpointNames) {
      const epDur = data.metrics?.[`endpoint_${ep}_duration`]?.values;
      const epCount = data.metrics?.[`endpoint_${ep}_count`]?.values?.count || 0;
      const epErr = data.metrics?.[`endpoint_${ep}_error_rate`]?.values?.rate || 0;
      if (epDur) {
        vuRequests += epCount;
        perEndpoint[ep] = {
          requests: epCount,
          error_rate: Number(epErr.toFixed(6)),
          latency_ms: {
            avg: Number((epDur.avg || 0).toFixed(2)),
            med: Number((epDur.med || 0).toFixed(2)),
            p90: Number((epDur['p(90)'] || 0).toFixed(2)),
            p95: Number((epDur['p(95)'] || 0).toFixed(2)),
            p99: Number((epDur['p(99)'] || 0).toFixed(2)),
            max: Number((epDur.max || 0).toFixed(2)),
          },
        };
      }
    }

    const totalReqs = reqs.count || 0;
    const setupRequests = vuRequests > 0 ? Math.max(0, totalReqs - vuRequests) : 0;

    const report = {
      scenario: scenarioName,
      stage,
      timestamp_utc: new Date().toISOString(),
      http: {
        total_requests: totalReqs,
        vu_requests: vuRequests,
        setup_requests: setupRequests,
        rps: Number((reqs.rate || 0).toFixed(2)),
        error_rate: Number((failed.rate || 0).toFixed(6)),
        http_4xx_count: c4xx,
        http_5xx_count: c5xx,
        http_429_count: c429,
        timeout_count: timeouts,
        latency_ms: {
          avg: Number((dur.avg || 0).toFixed(2)),
          med: Number((dur.med || 0).toFixed(2)),
          p90: Number((dur['p(90)'] || 0).toFixed(2)),
          p95: Number((dur['p(95)'] || 0).toFixed(2)),
          p99: Number((dur['p(99)'] || 0).toFixed(2)),
          max: Number((dur.max || 0).toFixed(2)),
        },
      },
      ...(Object.keys(perEndpoint).length > 0 ? { per_endpoint: perEndpoint } : {}),
      checks: {
        passes: checksMetric.passes || 0,
        fails: checksMetric.fails || 0,
        rate: Number((checksMetric.rate || 0).toFixed(6)),
      },
      database_pool: 'NOT MEASURED (sql.DB.Stats() endpoint not exposed)',
      infrastructure: 'Collected externally via docker stats in run-k6.ps1 when available',
    };

    return {
      stdout: JSON.stringify(report, null, 2) + '\n',
      [`${outDir}/${scenarioName}_${stage}_${ts}.json`]: JSON.stringify(report, null, 2),
    };
  };
}

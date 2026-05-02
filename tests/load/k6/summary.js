import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

function metricVal(data, metricName, valueName) {
  const v = data.metrics[metricName]?.values?.[valueName];
  return v !== undefined ? Math.round(v * 10) / 10 : '--';
}

function calcRPS(data, metricName) {
  const count    = data.metrics[metricName]?.values?.count;
  const duration = data.state?.testRunDurationMs;

  if (!count || !duration) return '--';

  return Math.round((count / (duration / 1000)) * 10) / 10;
}


function buildOpReport(data, label, latencyMetric, countMetric) {
  return {
    operation:    label,
    rps:          calcRPS(data, countMetric || latencyMetric),
    avg_ms:       metricVal(data, latencyMetric, 'avg'),
    p50_ms:       metricVal(data, latencyMetric, 'med'),
    p99_ms:       metricVal(data, latencyMetric, 'p(99)'),
    status_200:   metricVal(data, 'status_200',  'count'),
    status_500:   metricVal(data, 'status_500',  'count'),
    status_502:   metricVal(data, 'status_502',  'count'),
    status_504:   metricVal(data, 'status_504',  'count'),
    status_other: metricVal(data, 'status_other','count'),
    checks_pass_rate: (() => {
      const passes = data.metrics.checks?.values?.passes ?? 0;
      const fails  = data.metrics.checks?.values?.fails  ?? 0;
      const total  = passes + fails;
      return total ? `${Math.round((passes / total) * 1000) / 10}%` : '--';
    })(),
  };
}

function getTopStatuses(data) {
  const statuses = [];
  
  const customStatusMetrics = ['status_200', 'status_500', 'status_502', 'status_504', 'status_other'];
  customStatusMetrics.forEach(metricName => {
    const count = data.metrics[metricName]?.values?.count;
    if (count && count > 0) {
      let code = metricName.replace('status_', '');
      if (code === 'other') code = '4xx/5xx';
      statuses.push({ code, count });
    }
  });
  
  if (statuses.length === 0) {
    const prefix = 'status_code_';
    Object.keys(data.metrics).forEach((key) => {
      if (key.startsWith(prefix)) {
        const count = data.metrics[key].values.count;
        if (count && count > 0) {
          const code = key.replace(prefix, '');
          statuses.push({ code, count });
        }
      }
    });
  }
  
  return statuses.sort((a, b) => b.count - a.count).slice(0, 5);
}

function formatTable(report) {
  const sep = '─'.repeat(72);

  const row = (label, value) =>
    `  ${label.padEnd(38)} ${String(value).padStart(12)}`;

  const opTable = (op) => [
    `  ┌── ${op.operation}`,
    row('RPS',                         op.rps),
    row('Avg latency, ms',             op.avg_ms),
    row('p50 latency, ms',             op.p50_ms),
    row('p99 latency, ms',             op.p99_ms),
    row('HTTP 200',                    op.status_200),
    row('HTTP 500',                    op.status_500),
    row('HTTP 502',                    op.status_502),
    row('HTTP 504',                    op.status_504),
    row('Other errors',                op.status_other),
    row('Checks pass rate',            op.checks_pass_rate),
  ].join('\n');

  return [
    '',
    sep,
    `  LOAD TEST REPORT — ${report.test_case.toUpperCase()}`,
    sep,
    `  Configuration`,
    row('Peak VUs',           report.config.peak_vus),
    row('Ramp-up duration',   report.config.ramp_duration),
    row('Stage duration',     report.config.stage_duration),
    row('Total DB chats',     report.config.chat_count),
    row('Links per chat',     report.config.links_per_chat),
    row('Total DB links',     report.config.total_links),
    sep,
    opTable(report.get_links),
    '',
    opTable(report.mutate_links),
    sep,
    '',
  ].join('\n');
}

function formatTopStatuses(topStatuses) {
  if (!topStatuses || topStatuses.length === 0) {
    return '\n  TOP HTTP STATUS CODES:\n  No status codes found\n';
  }
  
  let table = '\n  TOP HTTP STATUS CODES:\n';
  topStatuses.forEach((s) => {
    const icon = s.code.startsWith('2') ? '✅' : 
                  s.code.startsWith('4') ? '⚠️' : '❌';
    table += `  ${icon} ${s.code.padEnd(6)} : ${String(s.count).padStart(8)} requests\n`;
  });
  
  return table;
}

export function generateSummary(data, testCase, outputPath, cfg = {}) {
  const CHAT_COUNT     = parseInt(data.options?.tags?.chat_count     || '1000', 10);
  const LINKS_PER_CHAT = parseInt(data.options?.tags?.links_per_chat || '100',  10);

  const report = {
    test_case: testCase,
    generated_at: new Date().toISOString(),

    config: {
      peak_vus:       cfg.peak_vus      || '0',
      ramp_duration:  cfg.ramp_duration || '0',
      stage_duration: cfg.stage_duration || '0',
      chat_count:     CHAT_COUNT,
      links_per_chat: LINKS_PER_CHAT,
      total_links:    CHAT_COUNT * LINKS_PER_CHAT,
    },

    get_links: buildOpReport(
      data,
      'GET /links',
      'latency_get_links',
      'count_get_links',
    ),

    mutate_links: buildOpReport(
      data,
      'POST /links + DELETE /links (write cycle)',
      'latency_post_links',
      'count_post_links',
    ),

    top_http_codes: getTopStatuses(data),

    raw: {
      iterations:          metricVal(data, 'iterations',       'count'),
      http_reqs:           metricVal(data, 'http_reqs',        'count'),
      http_req_failed_rate:metricVal(data, 'http_req_failed',  'rate'),
      vus_max:             metricVal(data, 'vus_max',          'value'),
      test_duration_ms:    data.state?.testRunDurationMs,
    },
  };

  const statusTable = formatTopStatuses(report.top_http_codes);
  const output = {};

  output[outputPath] = JSON.stringify(report, null, 2);
  output[outputPath.replace('.json', '.md')] = textSummary(data, { indent: '  ', enableColors: false })
    + formatTable(report) + statusTable;

  output['stdout'] = textSummary(data, { indent: '  ', enableColors: true })
    + formatTable(report) + statusTable;

  return output;
}
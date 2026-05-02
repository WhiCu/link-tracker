export const BASE_URL       = __ENV.BASE_URL       || 'http://localhost:8080';
export const CHAT_COUNT     = parseInt(__ENV.CHAT_COUNT     || '1000', 10);
export const LINKS_PER_CHAT = parseInt(__ENV.LINKS_PER_CHAT || '100',  10);
export const PEAK_VUS       = parseInt(__ENV.VUS            || '16',   10);
export const RAMP_DURATION  = __ENV.RAMP_DURATION  || '1m';
export const STAGE_DURATION = __ENV.STAGE_DURATION || '5m';

export const WRITE_RATIO = 1 / 100;

export const BASE_THRESHOLDS = {
  http_req_failed: ['rate<0.01'],
  'http_req_duration{scenario:links}': ['p(99)<2000'],
};

export function pickChatID(vu, iter) {
  return ((vu * 1000 + iter) % CHAT_COUNT) + 1;
}

export function makeLink(n) {
  return n % 2 === 0
    ? `https://github.com/load-test-org/repo-${n}`
    : `https://stackoverflow.com/questions/${10000 + n}`;
}

export function headers(chatID) {
  return {
    'Content-Type': 'application/json',
    'Tg-Chat-Id': String(chatID),
  };
}

export function buildStages() {
  return [
    { duration: RAMP_DURATION,  target: PEAK_VUS },
    { duration: STAGE_DURATION, target: PEAK_VUS },
    { duration: '1m',          target: 0        },
  ];
}

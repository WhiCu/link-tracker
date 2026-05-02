import { sleep } from 'k6';
import {
  BASE_THRESHOLDS,
  buildStages,
  PEAK_VUS,
  RAMP_DURATION,
  STAGE_DURATION,
  CHAT_COUNT,
  LINKS_PER_CHAT,
} from './config.js';
import { runIteration } from './scenario.js';
import { generateSummary } from './summary.js';
 
const TEST_NAME = __ENV.TEST_NAME || 'load_test';
 
export const options = {
  scenarios: {
    links: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: buildStages(),
      gracefulRampDown: '30s',
    },
  },
  thresholds: BASE_THRESHOLDS,
  tags: {
    test_case:    TEST_NAME,
    peak_vus:     String(PEAK_VUS),
    ramp:         RAMP_DURATION,
    stage:        STAGE_DURATION,
    chat_count:   String(CHAT_COUNT),
    links_per_chat: String(LINKS_PER_CHAT),
  },
  summaryTrendStats: ['avg', 'med', 'p(90)', 'p(99)', 'min', 'max'],
};
 
export default function () {
  runIteration(__ITER);
  sleep(Math.random() * 0.04 + 0.01);
}
 
export function handleSummary(data) {
  return generateSummary(data, TEST_NAME, `tests/load/k6/results/${TEST_NAME}-summary.json`, {
    peak_vus:      String(PEAK_VUS),
    ramp_duration: RAMP_DURATION,
    stage_duration: STAGE_DURATION,
    chat_count:    String(CHAT_COUNT),
    links_per_chat: String(LINKS_PER_CHAT),
  });
}

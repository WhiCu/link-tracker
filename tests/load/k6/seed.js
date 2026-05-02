import { check, sleep } from 'k6';
import { SharedArray } from 'k6/data';
import exec from 'k6/execution';
import { CHAT_COUNT, LINKS_PER_CHAT, makeLink, BASE_URL } from './config.js';
import { api } from './api.js';

const chats = new SharedArray('chats', () =>
  Array.from({ length: CHAT_COUNT }, (_, i) => i + 1)
);

const SEED_VUS = parseInt(__ENV.SEED_VUS || '50', 10);

export const options = {
  scenarios: {
    seeding: {
      executor: 'shared-iterations',
      vus: SEED_VUS,
      iterations: CHAT_COUNT,
      maxDuration: '15m',
    },
  },
};

export default function () {
  const iter = exec.scenario.iterationInTest;
  const chatID = chats[iter % chats.length];

  if (CHAT_COUNT <= 100) {
    console.log(`[Iter ${iter}] Seeding chat ID: ${chatID}`);
  }

  const regRes = api.registerChat(chatID, { name: 'seed_register_chat' });
  check(regRes, {
    'reg ok (200/409)': (r) => r.status === 200 || r.status === 409,
  });

  const offset = (chatID - 1) * LINKS_PER_CHAT;
  for (let i = 0; i < LINKS_PER_CHAT; i++) {
    const linkURL = makeLink(offset + i);
    const addRes = api.addLink(chatID, linkURL, { name: 'seed_add_link' });

    check(addRes, {
      'link ok (200/409)': (r) => r.status === 200 || r.status === 409,
    });
  }

  sleep(0.1);
}

export function handleSummary(data) {
  const iterations = data.metrics.iterations?.values?.count ?? 0;
  const failed     = data.metrics.http_req_failed?.values?.passes ?? 0;
  const total      = data.metrics.http_reqs?.values?.count ?? 0;

  console.log('\n=== SEED SUMMARY ===');
  console.log(`Target URL       : ${BASE_URL}`);
  console.log(`Chats processed  : ${iterations}`);
  console.log(`Failed requests  : ${failed}`);
  console.log(`Total HTTP reqs  : ${total}`);
  console.log(`Expected links   : ${iterations * LINKS_PER_CHAT}`);

  return {};
}
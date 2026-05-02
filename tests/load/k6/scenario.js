import { check, group } from 'k6';
import { Counter, Trend } from 'k6/metrics';
import { CHAT_COUNT, WRITE_RATIO, makeLink, pickChatID } from './config.js';
import { api } from './api.js';

export const getLatency  = new Trend('latency_get_links',  true);
export const postLatency = new Trend('latency_post_links', true);
export const delLatency  = new Trend('latency_del_links',  true);

export const errCounter200 = new Counter('status_200');
export const errCounter500 = new Counter('status_500');
export const errCounter502 = new Counter('status_502');
export const errCounter504 = new Counter('status_504');
export const errCounterOther = new Counter('status_other');
export const getCounter  = new Counter('count_get_links');
export const postCounter = new Counter('count_post_links');
export const statusCounter = new Counter('http_status_codes');

function trackStatus(status) {
  statusCounter.add(1, { status: String(status) });
  switch (status) {
    case 200: errCounter200.add(1);   break;
    case 500: errCounter500.add(1);   break;
    case 502: errCounter502.add(1);   break;
    case 504: errCounter504.add(1);   break;
    default:  errCounterOther.add(1); break;
  }
}

export function doGetLinks(chatID) {
  const res = api.getLinks(chatID, { scenario: 'links', op: 'get' });

  getLatency.add(res.timings.duration);
  getCounter.add(1);
  trackStatus(res.status);

  check(res, {
    'GET /links → 200': (r) => r.status === 200,
    'GET /links → has links array': (r) => {
      try { return Array.isArray(JSON.parse(r.body).links); }
      catch (_) { return false; }
    },
  });

  return res;
}

export function doMutateLinks(chatID, iter) {
  const linkNum = CHAT_COUNT * 200 + __VU * 10000 + iter;
  const linkURL = makeLink(linkNum);

  const addRes = api.addLink(chatID, linkURL, { scenario: 'links', op: 'post' });

  postLatency.add(addRes.timings.duration);
  postCounter.add(1); 
  trackStatus(addRes.status);

  check(addRes, {
    'POST /links → 200 or 409': (r) => r.status === 200 || r.status === 409,
  });

  if (addRes.status === 200) {
    const delRes = api.deleteLink(chatID, linkURL, { scenario: 'links', op: 'delete' });

    delLatency.add(delRes.timings.duration);
    trackStatus(delRes.status);

    check(delRes, {
      'DELETE /links → 200': (r) => r.status === 200,
    });
  }
}

export function runIteration(iter) {
  const chatID = pickChatID(__VU, iter);

  if (Math.random() < WRITE_RATIO) {
    group('mutate', () => doMutateLinks(chatID, iter));
  } else {
    group('read', () => doGetLinks(chatID));
  }
}
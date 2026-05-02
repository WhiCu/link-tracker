import http from 'k6/http';
import { check } from 'k6';

export const options = {
    vus: 1,      
    iterations: 1,
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
    const chatId = 777; 
    const params = { headers: { 'Content-Type': 'application/json', 'Tg-Chat-Id': chatId.toString() } };

    const regRes = http.post(`${BASE_URL}/tg-chat/${chatId}`);
    check(regRes, {
        'Status is 200 or 409 (Chat)': (r) => r.status === 200 || r.status === 409,
    });

    const addRes = http.post(
        `${BASE_URL}/links`, 
        JSON.stringify({ link: 'https://github.com/WhiCu/test' }), 
        params
    );
    check(addRes, {
        'Status is 200 or 409 (Link)': (r) => r.status === 200 || r.status === 409,
    });

    const listRes = http.get(`${BASE_URL}/links`, params);
    const isOk = check(listRes, {
        'Status is 200 (Get)': (r) => r.status === 200,
        'Response has links': (r) => r.json().hasOwnProperty('links'),
    });

    if (isOk) {
        console.log(`SUCCESS: Smoke test passed for chatId ${chatId}`);
    } else {
        console.error(`FAILED: Smoke test failed. Response: ${listRes.body}`);
    }
}
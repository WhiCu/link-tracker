import http from 'k6/http';
import { BASE_URL, headers } from './config.js';

export const api = {
    registerChat: (chatId, customTags = {}) => {
        const url = `${BASE_URL}/tg-chat/${chatId}`;
        const res = http.post(url, null, { headers: headers(chatId), tags: customTags });
        
        if (res.status >= 400 && res.status !== 409) {
            console.error(`❌ [RegChat] Error ${res.status} | ID: ${chatId} | URL: ${url} | Body: ${res.body}`);
        }
        return res;
    },
    deleteChat: (chatId, customTags = {}) => {
        return http.del(`${BASE_URL}/tg-chat/${chatId}`, null, {
            headers: headers(chatId),
            tags: customTags
        });
    },

    getLinks: (chatId, customTags = {}) => {
        return http.get(`${BASE_URL}/links`, {
            headers: headers(chatId),
            tags: customTags
        });
    },
    addLink: (chatId, linkUrl, customTags = {}) => {
        const url = `${BASE_URL}/links`;
        const payload = JSON.stringify({ link: linkUrl });
        const res = http.post(url, payload, { headers: headers(chatId), tags: customTags });

        if (res.status >= 400 && res.status !== 409) {
            console.error(`❌ [AddLink] Error ${res.status} | Chat: ${chatId} | Link: ${linkUrl} | Body: ${res.body}`);
        }
        return res;
    },
    deleteLink: (chatId, linkUrl, customTags = {}) => {
        const payload = JSON.stringify({ link: linkUrl });
        return http.del(`${BASE_URL}/links`, payload, {
            headers: headers(chatId),
            tags: customTags
        });
    }
};
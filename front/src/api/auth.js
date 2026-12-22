import { request } from './client'

export const authApi = {
    me: () => request('/private/me'),

    register: (email, password) =>
        request('/public/auth/register', {
            method: 'POST',
            body: { email, password },
        }),

    login: (email, password) =>
        request('/public/auth/login', {
            method: 'POST',
            body: { email, password },
        }),

    logout: () =>
        request('/private/auth/logout', { method: 'POST' }),
}

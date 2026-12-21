import { request } from './client'

export const positionsApi = {
    list: () => request('/private/positions'),

    save: (personId, pos) =>
        request(`/private/positions/${personId}`, { method: 'PUT', body: pos }),

    reset: () => request('/private/positions', { method: 'DELETE' }),
}

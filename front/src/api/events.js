import { request } from './client'

export const eventsApi = {
    list: () => request('/private/events'),

    create: (personId, data) =>
        request(`/private/people/${personId}/events`, {
            method: 'POST',
            body: data,
        }),

    update: (eventId, data) =>
        request(`/private/events/${eventId}`, { method: 'PUT', body: data }),

    remove: (eventId) =>
        request(`/private/events/${eventId}`, { method: 'DELETE' }),
}

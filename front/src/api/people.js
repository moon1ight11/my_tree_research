import { request } from './client'

export const peopleApi = {
    list: () => request('/private/people'),

    get: (id) => request(`/private/people/${id}`),

    create: (data) =>
        request('/private/people', { method: 'POST', body: data }),

    update: (id, data) =>
        request(`/private/people/${id}`, { method: 'PUT', body: data }),

    remove: (id) =>
        request(`/private/people/${id}`, { method: 'DELETE' }),

    uploadPhoto: (id, file) => {
        const fd = new FormData()
        fd.append('file', file)
        return request(`/private/people/${id}/photo`, {
            method: 'POST',
            body: fd,
        })
    },

    deletePhoto: (id) =>
        request(`/private/people/${id}/photo`, { method: 'DELETE' }),
}

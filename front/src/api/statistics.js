import { request } from './client'

export const statisticsApi = {
    get: () => request('/private/statistics'),
}

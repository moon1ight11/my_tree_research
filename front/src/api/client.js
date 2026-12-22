const BASE = '/api/v1'

export class ApiError extends Error {
    constructor(status, message) {
        super(message)
        this.status = status
    }
}

export async function request(path, { method = 'GET', body, headers = {} } = {}) {
    const opts = {
        method,
        credentials: 'include',
        headers: { Accept: 'application/json', ...headers },
    }

    if (body instanceof FormData) {
        opts.body = body
    } else if (body !== undefined) {
        opts.headers['Content-Type'] = 'application/json'
        opts.body = JSON.stringify(body)
    }

    const res = await fetch(BASE + path, opts)

    if (res.status === 204) return null

    let data = null
    const ct = res.headers.get('content-type') || ''
    if (ct.includes('application/json')) {
        try {
            data = await res.json()
        } catch {
            data = null
        }
    }

    if (!res.ok) {
        const msg = data?.error || `HTTP ${res.status}`
        throw new ApiError(res.status, msg)
    }
    return data
}

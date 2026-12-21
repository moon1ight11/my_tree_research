const STORAGE_KEY = 'mtr:tree:positions'

export function loadPositions() {
    try {
        const raw = localStorage.getItem(STORAGE_KEY)
        return raw ? JSON.parse(raw) : {}
    } catch {
        return {}
    }
}

export function savePositions(map) {
    try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(map))
    } catch {
        /* storage may be unavailable — ignore */
    }
}

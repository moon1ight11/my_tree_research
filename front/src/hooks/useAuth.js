import { createContext, useContext, useState, useCallback } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { authApi } from '../api/auth'
import { ApiError } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
    const [authed, setAuthed] = useState(null)
    const qc = useQueryClient()

    const markAuthed = useCallback((v) => setAuthed(v), [])

    const login = useCallback(
        async (email, password) => {
            await authApi.login(email, password)
            setAuthed(true)
            qc.clear()
        },
        [qc],
    )

    const register = useCallback(
        async (email, password) => {
            await authApi.register(email, password)
            setAuthed(true)
            qc.clear()
        },
        [qc],
    )

    const logout = useCallback(async () => {
        try {
            await authApi.logout()
        } catch (e) {
            // даже если 401 — считаем, что вышли
        }
        setAuthed(false)
        qc.clear()
    }, [qc])

    const handleApiError = useCallback((err) => {
        if (err instanceof ApiError && err.status === 401) {
            setAuthed(false)
        }
    }, [])

    return (
        <AuthContext.Provider
            value={{ authed, login, register, logout, markAuthed, handleApiError }}
        >
            {children}
        </AuthContext.Provider>
    )
}

export function useAuth() {
    const ctx = useContext(AuthContext)
    if (!ctx) throw new Error('useAuth must be used within AuthProvider')
    return ctx
}

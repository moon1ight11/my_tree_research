import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider, useAuth } from './hooks/useAuth'
import AuthPage from './pages/AuthPage/AuthPage'
import TreePage from './pages/TreePage/TreePage'

const qc = new QueryClient({
    defaultOptions: {
        queries: { staleTime: 60_000, retry: false },
    },
})

function RequireAuth({ children }) {
    const { authed } = useAuth()
    if (authed === false) return <Navigate to="/auth" replace />
    return children
}

function PublicOnly({ children }) {
    const { authed } = useAuth()
    if (authed === true) return <Navigate to="/" replace />
    return children
}

export default function App() {
    return (
        <QueryClientProvider client={qc}>
            <AuthProvider>
                <BrowserRouter>
                    <Routes>
                        <Route
                            path="/auth"
                            element={
                                <PublicOnly>
                                    <AuthPage />
                                </PublicOnly>
                            }
                        />
                        <Route
                            path="/"
                            element={
                                <RequireAuth>
                                    <TreePage />
                                </RequireAuth>
                            }
                        />
                        <Route path="*" element={<Navigate to="/" replace />} />
                    </Routes>
                </BrowserRouter>
            </AuthProvider>
        </QueryClientProvider>
    )
}

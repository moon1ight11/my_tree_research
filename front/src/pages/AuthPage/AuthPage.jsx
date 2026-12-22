import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../hooks/useAuth'
import Logo from '../../components/Logo/Logo'
import LoginForm from './LoginForm'
import RegisterForm from './RegisterForm'
import styles from './AuthPage.module.css'

export default function AuthPage() {
    const [tab, setTab] = useState('login')
    const nav = useNavigate()
    const { authed, markAuthed } = useAuth()

    useEffect(() => {
        if (authed === true) {
            nav('/', { replace: true })
        }
    }, [authed, nav])

    const onSuccess = () => {
        markAuthed(true)
        nav('/', { replace: true })
    }

    return (
        <div className={styles.wrap}>
            <div className={styles.card}>
                <div className={styles.brand}>
                    <Logo />
                </div>
                <p className={styles.sub}>Войдите или создайте аккаунт</p>

                <div className={styles.tabs}>
                    <button
                        className={tab === 'login' ? styles.tabActive : styles.tab}
                        onClick={() => setTab('login')}
                    >
                        Вход
                    </button>
                    <button
                        className={tab === 'register' ? styles.tabActive : styles.tab}
                        onClick={() => setTab('register')}
                    >
                        Регистрация
                    </button>
                </div>

                {tab === 'login' ? (
                    <LoginForm onSuccess={onSuccess} />
                ) : (
                    <RegisterForm onSuccess={onSuccess} />
                )}
            </div>
        </div>
    )
}

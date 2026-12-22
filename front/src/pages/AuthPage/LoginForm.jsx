import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useAuth } from '../../hooks/useAuth'
import { ApiError } from '../../api/client'
import styles from './AuthPage.module.css'

const schema = z.object({
    email: z.string().email('Некорректный email'),
    password: z.string().min(8, 'Минимум 8 символов'),
})

export default function LoginForm({ onSuccess }) {
    const { login } = useAuth()
    const {
        register,
        handleSubmit,
        setError,
        formState: { errors, isSubmitting },
    } = useForm({ resolver: zodResolver(schema) })

    const onSubmit = async (data) => {
        try {
            await login(data.email, data.password)
            onSuccess()
        } catch (e) {
            const msg = e instanceof ApiError ? e.message : 'Ошибка соединения'
            setError('root', { message: msg })
        }
    }

    return (
        <form onSubmit={handleSubmit(onSubmit)} className={styles.form}>
            <label className={styles.field}>
                <span>Email</span>
                <input type="email" autoComplete="email" {...register('email')} />
                {errors.email && <span className={styles.err}>{errors.email.message}</span>}
            </label>

            <label className={styles.field}>
                <span>Пароль</span>
                <input
                    type="password"
                    autoComplete="current-password"
                    {...register('password')}
                />
                {errors.password && (
                    <span className={styles.err}>{errors.password.message}</span>
                )}
            </label>

            {errors.root && <div className={styles.err}>{errors.root.message}</div>}

            <button type="submit" disabled={isSubmitting} className={styles.submit}>
                {isSubmitting ? 'Вход…' : 'Войти'}
            </button>
        </form>
    )
}

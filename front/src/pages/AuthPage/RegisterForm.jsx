import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useAuth } from '../../hooks/useAuth'
import { ApiError } from '../../api/client'
import styles from './AuthPage.module.css'

const schema = z
    .object({
        email: z.string().email('Некорректный email'),
        password: z.string().min(8, 'Минимум 8 символов'),
        confirm_password: z.string(),
    })
    .refine((d) => d.password === d.confirm_password, {
        message: 'Пароли не совпадают',
        path: ['confirm_password'],
    })

export default function RegisterForm({ onSuccess }) {
    const { register: registerUser } = useAuth()
    const {
        register,
        handleSubmit,
        setError,
        formState: { errors, isSubmitting },
    } = useForm({ resolver: zodResolver(schema) })

    const onSubmit = async (data) => {
        try {
            await registerUser(data.email, data.password)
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
                    autoComplete="new-password"
                    {...register('password')}
                />
                {errors.password && (
                    <span className={styles.err}>{errors.password.message}</span>
                )}
            </label>

            <label className={styles.field}>
                <span>Повторите пароль</span>
                <input
                    type="password"
                    autoComplete="new-password"
                    {...register('confirm_password')}
                />
                {errors.confirm_password && (
                    <span className={styles.err}>{errors.confirm_password.message}</span>
                )}
            </label>

            {errors.root && <div className={styles.err}>{errors.root.message}</div>}

            <button type="submit" disabled={isSubmitting} className={styles.submit}>
                {isSubmitting ? 'Регистрация…' : 'Зарегистрироваться'}
            </button>
        </form>
    )
}

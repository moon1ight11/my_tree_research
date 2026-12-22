import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { peopleApi } from '../../api/people'
import { eventsApi } from '../../api/events'
import { ApiError } from '../../api/client'
import styles from './PersonModal.module.css'

export default function EventsList({ personId, events }) {
    const qc = useQueryClient()
    const [adding, setAdding] = useState(false)
    const [year, setYear] = useState('')
    const [description, setDescription] = useState('')
    const [error, setError] = useState(null)

    const { data: full } = useQuery({
        queryKey: ['person', personId],
        queryFn: () => peopleApi.get(personId),
        enabled: !!personId,
    })
    const list = events ?? full?.life_events ?? []

    const invalidate = () => {
        qc.invalidateQueries({ queryKey: ['people'] })
        qc.invalidateQueries({ queryKey: ['person', personId] })
        qc.invalidateQueries({ queryKey: ['statistics'] })
    }

    const createMut = useMutation({
        mutationFn: (data) => eventsApi.create(personId, data),
        onSuccess: () => {
            invalidate()
            setAdding(false)
            setYear('')
            setDescription('')
            setError(null)
        },
        onError: (e) => setError(e instanceof ApiError ? e.message : 'Ошибка'),
    })

    const deleteMut = useMutation({
        mutationFn: (eventId) => eventsApi.remove(eventId),
        onSuccess: invalidate,
        onError: (e) => setError(e instanceof ApiError ? e.message : 'Ошибка'),
    })

    const onAdd = () => {
        const y = Number(year)
        if (!y || y < 1000 || y > new Date().getFullYear() + 1) {
            setError('Год: 1000..текущий+1')
            return
        }
        if (!description.trim()) {
            setError('Описание обязательно')
            return
        }
        createMut.mutate({ year: y, description: description.trim(), order_number: 0 })
    }

    return (
        <div className={styles.eventsBlock}>
            <h3>События жизни</h3>

            {list.length === 0 && !adding && (
                <div className={styles.muted}>Событий пока нет</div>
            )}

            <ul className={styles.eventsList}>
                {list.map((e) => (
                    <li key={e.id} className={styles.eventItem}>
                        <span>
                            <b>{e.year}</b> — {e.description}
                        </span>
                        <button
                            type="button"
                            className={styles.eventRemove}
                            onClick={() => deleteMut.mutate(e.id)}
                            disabled={deleteMut.isPending}
                            aria-label="Удалить событие"
                        >
                            ×
                        </button>
                    </li>
                ))}
            </ul>

            {adding ? (
                <div className={styles.eventForm}>
                    <input
                        type="number"
                        placeholder="Год"
                        value={year}
                        onChange={(e) => setYear(e.target.value)}
                        className={styles.eventYear}
                    />
                    <input
                        type="text"
                        placeholder="Описание"
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                        className={styles.eventDesc}
                    />
                    <button
                        type="button"
                        className={styles.btnPrimary}
                        onClick={onAdd}
                        disabled={createMut.isPending}
                    >
                        {createMut.isPending ? '…' : 'Добавить'}
                    </button>
                    <button
                        type="button"
                        className={styles.btnSecondary}
                        onClick={() => {
                            setAdding(false)
                            setError(null)
                        }}
                    >
                        Отмена
                    </button>
                </div>
            ) : (
                <button
                    type="button"
                    className={styles.btnSecondary}
                    onClick={() => setAdding(true)}
                >
                    + Добавить событие
                </button>
            )}

            {error && <div className={styles.err}>{error}</div>}
        </div>
    )
}

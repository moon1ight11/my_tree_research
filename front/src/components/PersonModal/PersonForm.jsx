import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { peopleApi } from '../../api/people'
import { ApiError } from '../../api/client'
import styles from './PersonModal.module.css'
import { useQuery } from '@tanstack/react-query'
import EventsList from './EventsList'
import PhotoUpload from './PhotoUpload'

const currentYear = new Date().getFullYear()

const schema = z
    .object({
        first_name: z.string().min(1, 'Обязательное поле').max(100),
        last_name: z.string().min(1, 'Обязательное поле').max(100),
        middle_name: z.string().max(100).optional().or(z.literal('')),
        maiden_name: z.string().max(100).optional().or(z.literal('')),
        gender: z.enum(['male', 'female', 'unknown']),
        is_alive: z.enum(['alive', 'dead', 'unknown']),
        birth_year: z
            .union([z.coerce.number().int().min(1000).max(currentYear + 1), z.literal('')])
            .optional(),
        birth_place: z.string().max(5000).optional().or(z.literal('')),
        death_year: z
            .union([z.coerce.number().int().min(1000).max(currentYear + 1), z.literal('')])
            .optional(),
        death_cause: z.string().max(5000).optional().or(z.literal('')),
        death_place: z.string().max(5000).optional().or(z.literal('')),
        burial_place: z.string().max(5000).optional().or(z.literal('')),
        occupation: z.string().max(5000).optional().or(z.literal('')),
        spouse_info: z.string().max(5000).optional().or(z.literal('')),
        search_info: z.string().max(5000).optional().or(z.literal('')),
        father_id: z.string().optional().or(z.literal('')),
        mother_id: z.string().optional().or(z.literal('')),
    })
    .refine(
        (d) =>
            !d.birth_year ||
            !d.death_year ||
            Number(d.death_year) >= Number(d.birth_year),
        { message: 'Год смерти не может быть раньше года рождения', path: ['death_year'] },
    )
    .refine(
        (d) => !d.father_id || !d.mother_id || d.father_id !== d.mother_id,
        { message: 'Отец и мать — разные люди', path: ['mother_id'] },
    )

function toFormValues(p) {
    if (!p) {
        return {
            first_name: '',
            last_name: '',
            middle_name: '',
            maiden_name: '',
            gender: 'unknown',
            is_alive: 'unknown',
            birth_year: '',
            birth_place: '',
            death_year: '',
            death_cause: '',
            death_place: '',
            burial_place: '',
            occupation: '',
            spouse_info: '',
            search_info: '',
            father_id: '',
            mother_id: '',
        }
    }
    return {
        first_name: p.first_name ?? '',
        last_name: p.last_name ?? '',
        middle_name: p.middle_name ?? '',
        maiden_name: p.maiden_name ?? '',
        gender: p.gender ?? 'unknown',
        is_alive: p.is_alive ?? 'unknown',
        birth_year: p.birth_year ?? '',
        birth_place: p.birth_place ?? '',
        death_year: p.death_year ?? '',
        death_cause: p.death_cause ?? '',
        death_place: p.death_place ?? '',
        burial_place: p.burial_place ?? '',
        occupation: p.occupation ?? '',
        spouse_info: p.spouse_info ?? '',
        search_info: p.search_info ?? '',
        father_id: p.father_id ?? '',
        mother_id: p.mother_id ?? '',
    }
}

function toApiPayload(d) {
    const emptyToNull = (v) => (v === '' || v === undefined ? null : v)
    const numOrNull = (v) => (v === '' || v === undefined ? null : Number(v))
    return {
        first_name: d.first_name,
        last_name: d.last_name,
        middle_name: emptyToNull(d.middle_name),
        maiden_name: emptyToNull(d.maiden_name),
        gender: d.gender,
        is_alive: d.is_alive,
        birth_year: numOrNull(d.birth_year),
        birth_place: emptyToNull(d.birth_place),
        death_year: numOrNull(d.death_year),
        death_cause: emptyToNull(d.death_cause),
        death_place: emptyToNull(d.death_place),
        burial_place: emptyToNull(d.burial_place),
        occupation: emptyToNull(d.occupation),
        spouse_info: emptyToNull(d.spouse_info),
        search_info: emptyToNull(d.search_info),
        father_id: emptyToNull(d.father_id),
        mother_id: emptyToNull(d.mother_id),
    }
}

export default function PersonForm({ person, onSaved, onCancel, onCreateRelative, createDefaults, createHeading }) {
    const isEdit = Boolean(person)
    const qc = useQueryClient()
    const [rootError, setRootError] = useState(null)

    const { data: allPeople = [] } = useQuery({
        queryKey: ['people'],
        queryFn: peopleApi.list,
    })

    const candidates = allPeople.filter((p) => p.id !== person?.id)

    const fatherCandidates = candidates.filter(
        (p) => p.gender === 'male' || p.gender === 'unknown',
    )

    const motherCandidates = candidates.filter(
        (p) => p.gender === 'female' || p.gender === 'unknown',
    )

    const childCandidates = allPeople.filter(
        (p) => p.id !== person?.id && (p.father_id === person?.id || p.mother_id === person?.id),
    )

    const {
        register,
        handleSubmit,
        watch,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(schema),
        defaultValues: { ...toFormValues(person), ...createDefaults },
    })

    const gender = watch('gender')
    const isAlive = watch('is_alive')

    const mutation = useMutation({
        mutationFn: (payload) =>
            isEdit
                ? peopleApi.update(person.id, payload)
                : peopleApi.create(payload),
        onSuccess: (data) => {
            qc.setQueryData(['person', data.id], data)
            qc.invalidateQueries({ queryKey: ['people'] })
            qc.invalidateQueries({ queryKey: ['person', data.id] })
            qc.invalidateQueries({ queryKey: ['me'] })
            qc.invalidateQueries({ queryKey: ['statistics'] })
            onSaved?.(data)
        },
        onError: (e) => {
            const msg = e instanceof ApiError ? e.message : 'Ошибка соединения'
            setRootError(msg)
        },
    })

    const onSubmit = (data) => {
        setRootError(null)
        mutation.mutate(toApiPayload(data))
    }

    return (
        <form onSubmit={handleSubmit(onSubmit)} className={styles.form}>
            <h2>{isEdit ? 'Редактирование' : createHeading || 'Новый человек'}</h2>

            {isEdit && person?.id && (
                <PhotoUpload personId={person.id} photoPath={person.photo_path} />
            )}

            <div className={styles.row}>
                <label className={styles.field}>
                    <span>Имя *</span>
                    <input {...register('first_name')} />
                    {errors.first_name && (
                        <span className={styles.err}>{errors.first_name.message}</span>
                    )}
                </label>
                <label className={styles.field}>
                    <span>Фамилия *</span>
                    <input {...register('last_name')} />
                    {errors.last_name && (
                        <span className={styles.err}>{errors.last_name.message}</span>
                    )}
                </label>
            </div>

            <div className={styles.row}>
                <label className={styles.field}>
                    <span>Отчество</span>
                    <input {...register('middle_name')} />
                </label>
                {gender === 'female' && (
                    <label className={styles.field}>
                        <span>Девичья фамилия</span>
                        <input {...register('maiden_name')} />
                    </label>
                )}
            </div>

            <div className={styles.row}>
                <label className={styles.field}>
                    <span>Пол</span>
                    <select {...register('gender')}>
                        <option value="unknown">Неизвестно</option>
                        <option value="male">Мужской</option>
                        <option value="female">Женский</option>
                    </select>
                </label>
                <label className={styles.field}>
                    <span>Статус</span>
                    <select {...register('is_alive')}>
                        <option value="unknown">Неизвестно</option>
                        <option value="alive">Жив</option>
                        <option value="dead">Умер</option>
                    </select>
                </label>
            </div>

            <div className={styles.row}>
                <label className={styles.field}>
                    <span>Год рождения</span>
                    <input type="number" {...register('birth_year')} />
                    {errors.birth_year && (
                        <span className={styles.err}>{errors.birth_year.message}</span>
                    )}
                </label>
                <label className={styles.field}>
                    <span>Место рождения</span>
                    <input {...register('birth_place')} />
                </label>
            </div>

            {isAlive !== 'alive' && (
                <>
                    <div className={styles.row}>
                        <label className={styles.field}>
                            <span>Год смерти</span>
                            <input type="number" {...register('death_year')} />
                            {errors.death_year && (
                                <span className={styles.err}>{errors.death_year.message}</span>
                            )}
                        </label>
                        <label className={styles.field}>
                            <span>Причина смерти</span>
                            <input {...register('death_cause')} />
                        </label>
                    </div>
                    <div className={styles.row}>
                        <label className={styles.field}>
                            <span>Место смерти</span>
                            <input {...register('death_place')} />
                        </label>
                        <label className={styles.field}>
                            <span>Место захоронения</span>
                            <input {...register('burial_place')} />
                        </label>
                    </div>
                </>
            )}

            {isEdit && person?.id && <EventsList personId={person.id} />}

            <label className={styles.field}>
                <span>Деятельность</span>
                <input {...register('occupation')} />
            </label>

            <label className={styles.field}>
                <span>Супруг(а)</span>
                <textarea rows={2} {...register('spouse_info')} />
            </label>

            <label className={styles.field}>
                <span>Информация для поиска</span>
                <textarea rows={3} {...register('search_info')} />
            </label>

            <div className={styles.row}>
                <label className={styles.field}>
                    <span className={styles.fieldHeader}>
                        <span>Отец</span>
                        {isEdit && onCreateRelative && (
                            <button
                                type="button"
                                className={styles.btnAddLink}
                                onClick={() => onCreateRelative('father')}
                            >
                                + Создать
                            </button>
                        )}
                    </span>
                    <select {...register('father_id')}>
                        <option value="">— не указан —</option>
                        {fatherCandidates.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.last_name} {p.first_name}
                                {p.birth_year ? ` (${p.birth_year})` : ''}
                            </option>
                        ))}
                    </select>
                    {errors.father_id && (
                        <span className={styles.err}>{errors.father_id.message}</span>
                    )}
                </label>

                <label className={styles.field}>
                    <span className={styles.fieldHeader}>
                        <span>Мать</span>
                        {isEdit && onCreateRelative && (
                            <button
                                type="button"
                                className={styles.btnAddLink}
                                onClick={() => onCreateRelative('mother')}
                            >
                                + Создать
                            </button>
                        )}
                    </span>
                    <select {...register('mother_id')}>
                        <option value="">— не указана —</option>
                        {motherCandidates.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.last_name} {p.first_name}
                                {p.birth_year ? ` (${p.birth_year})` : ''}
                            </option>
                        ))}
                    </select>
                    {errors.mother_id && (
                        <span className={styles.err}>{errors.mother_id.message}</span>
                    )}
                </label>
            </div>

            {isEdit && onCreateRelative && (
                <div className={styles.field}>
                    <span>Дети</span>
                    <div className={styles.childrenRow}>
                        {childCandidates.length === 0 ? (
                            <span className={styles.mutedHint}>детей пока нет</span>
                        ) : (
                            <span className={styles.mutedHint}>
                                {childCandidates.map((c) => `${c.last_name} ${c.first_name}`).join(', ')}
                            </span>
                        )}
                        <button
                            type="button"
                            className={styles.btnAdd}
                            onClick={() => onCreateRelative('child')}
                        >
                            + Добавить ребёнка
                        </button>
                    </div>
                </div>
            )}

            {rootError && <div className={styles.err}>{rootError}</div>}

            <div className={styles.actions}>
                <button
                    type="button"
                    className={styles.btnSecondary}
                    onClick={onCancel}
                    disabled={isSubmitting || mutation.isPending}
                >
                    Отмена
                </button>
                <button
                    type="submit"
                    className={styles.btnPrimary}
                    disabled={isSubmitting || mutation.isPending}
                >
                    {mutation.isPending ? 'Сохранение…' : 'Сохранить'}
                </button>
            </div>
        </form>
    )
}

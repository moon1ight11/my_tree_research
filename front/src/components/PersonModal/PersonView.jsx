import { useQuery } from '@tanstack/react-query'

import { peopleApi } from '../../api/people'
import styles from './PersonModal.module.css'

function fmtYears(p) {
    const b = p.birth_year ?? '?'
    if (p.is_alive === 'alive') return `${b}–`
    if (p.is_alive === 'dead') return `${b}–${p.death_year ?? '?'}`
    return `${b}–?`
}

function fullName(p) {
    const parts = [p.last_name, p.first_name, p.middle_name].filter(Boolean)
    return parts.join(' ') || '—'
}

export default function PersonView({ person, onEdit, onClose, onDeleted }) {
    const { data: full } = useQuery({
        queryKey: ['person', person.id],
        queryFn: () => peopleApi.get(person.id),
        initialData: person.life_events ? person : undefined,
    })
    const { data: allPeople = [] } = useQuery({
        queryKey: ['people'],
        queryFn: peopleApi.list,
    })
    const personInList = allPeople.find((x) => x.id === person.id)
    const p = {
        ...(personInList ?? {}),
        ...(full ?? {}),
        ...person,
        life_events: full?.life_events ?? person.life_events ?? [],
    }
    for (const source of [personInList, full]) {
        if (!source) continue
        for (const key of Object.keys(source)) {
            if (p[key] === undefined || p[key] === null || p[key] === '') {
                p[key] = source[key]
            }
        }
    }
    const byId = new Map(allPeople.map((x) => [x.id, x]))
    const father = p.father_id ? byId.get(p.father_id) : null
    const mother = p.mother_id ? byId.get(p.mother_id) : null

    const personName = (x) =>
        x ? `${x.last_name} ${x.first_name}${x.birth_year ? ` (${x.birth_year})` : ''}` : '—'


    const events = p.life_events ?? []

    return (
        <div className={styles.view}>
            <div className={styles.viewHeader}>
                <div className={styles.avatar}>
                    {p.photo_path ? (
                        <img src={p.photo_path} alt="" loading="lazy" />
                    ) : (
                        <span className={styles.avatarPlaceholder}>
                            {p.gender === 'male' ? '♂' : p.gender === 'female' ? '♀' : '?'}
                        </span>
                    )}
                </div>
                <div>
                    <h2>{fullName(p)}</h2>
                    {p.maiden_name && (
                        <div className={styles.muted}>(урожд. {p.maiden_name})</div>
                    )}
                    <div className={styles.muted}>
                        {fmtYears(p)}
                        {p.age != null && ` (${p.age} лет)`}
                    </div>
                </div>
            </div>

            {p.birth_year || p.birth_place ? (
                <section className={styles.section}>
                    <h3>Рождение</h3>
                    {p.birth_year && <div>Год: {p.birth_year}</div>}
                    {p.birth_place && <div>Место: {p.birth_place}</div>}
                </section>
            ) : null}

            {p.is_alive !== 'alive' && (p.death_year || p.death_cause || p.death_place) ? (
                <section className={styles.section}>
                    <h3>Смерть</h3>
                    {p.death_year && <div>Год: {p.death_year}</div>}
                    {p.death_cause && <div>Причина: {p.death_cause}</div>}
                    {p.death_place && <div>Место: {p.death_place}</div>}
                    {p.burial_place && <div>Захоронение: {p.burial_place}</div>}
                </section>
            ) : null}

            {p.occupation && (
                <section className={styles.section}>
                    <h3>Деятельность</h3>
                    <div>{p.occupation}</div>
                </section>
            )}

            {(p.father_id || p.mother_id) && (
                <section className={styles.section}>
                    <h3>Родители</h3>
                    {p.father_id && <div>Отец: {personName(father)}</div>}
                    {p.mother_id && <div>Мать: {personName(mother)}</div>}
                </section>
            )}

            {p.spouse_info && (
                <section className={styles.section}>
                    <h3>Супруг(а)</h3>
                    <div>{p.spouse_info}</div>
                </section>
            )}

            <section className={styles.section}>
                <h3>События жизни</h3>
                {events.length === 0 ? (
                    <div className={styles.muted}>Событий пока нет</div>
                ) : (
                    <ul className={styles.events}>
                        {events.map((e) => (
                            <li key={e.id}>
                                <b>{e.year}</b> — {e.description}
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            {p.search_info && (
                <section className={styles.section}>
                    <h3>Информация для поиска</h3>
                    <div>{p.search_info}</div>
                </section>
            )}

            <div className={styles.actions}>
                <button className={styles.btnDanger} onClick={onDeleted}>
                    Удалить
                </button>
                <button className={styles.btnSecondary} onClick={onClose}>
                    Закрыть
                </button>
                <button className={styles.btnPrimary} onClick={onEdit}>
                    Редактировать
                </button>
            </div>
        </div>
    )
}

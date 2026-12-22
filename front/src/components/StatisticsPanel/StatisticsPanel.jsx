import { useQuery } from '@tanstack/react-query'
import { statisticsApi } from '../../api/statistics'
import { ApiError } from '../../api/client'
import StatSection from './StatSection'
import styles from './StatisticsPanel.module.css'

export default function StatisticsPanel({ open, onClose }) {
    const { data, isLoading, error } = useQuery({
        queryKey: ['statistics'],
        queryFn: statisticsApi.get,
        enabled: open,
        staleTime: 5 * 60_000,
    })

    if (!open) return null

    return (
        <>
            <div className={styles.backdrop} onClick={onClose} />
            <aside className={styles.panel} role="dialog" aria-label="Статистика">
                <div className={styles.header}>
                    <h2>Статистика</h2>
                    <button
                        className={styles.close}
                        onClick={onClose}
                        aria-label="Закрыть"
                    >
                        ×
                    </button>
                </div>

                <div className={styles.body}>
                    {isLoading && <div className={styles.muted}>Загрузка…</div>}

                    {error && (
                        <div className={styles.err}>
                            {error instanceof ApiError ? error.message : 'Ошибка'}
                        </div>
                    )}

                    {data && data.total_people === 0 && (
                        <div className={styles.muted}>
                            Дерево пустое — добавьте людей, чтобы увидеть статистику.
                        </div>
                    )}

                    {data && data.total_people > 0 && (
                        <>
                            <StatSection title="Общее">
                                <StatRow label="Всего людей" value={data.total_people} />
                                <StatRow label="Живых" value={data.alive} />
                                <StatRow label="Умерших" value={data.dead} />
                                <StatRow label="Статус неизвестен" value={data.status_unknown} />
                                <StatRow label="Мужчин" value={data.male} />
                                <StatRow label="Женщин" value={data.female} />
                                <StatRow label="Пол неизвестен" value={data.gender_unknown} />
                            </StatSection>

                            <StatSection title="Продолжительность жизни">
                                <StatRow label="Средняя" value={fmtFloat(data.avg_lifespan)} />
                                <StatRow label="У мужчин" value={fmtFloat(data.avg_lifespan_male)} />
                                <StatRow label="У женщин" value={fmtFloat(data.avg_lifespan_female)} />
                            </StatSection>

                            <StatSection title="Родственники">
                                <StatRow
                                    label="Братья/сёстры и двоюродные"
                                    value={(data.siblings ?? 0) + (data.cousins ?? 0)}
                                />
                                <StatRow label="Дяди/тёти" value={data.uncles_aunts} />
                                <StatRow label="Племянники" value={data.nephews} />
                                <StatRow label="Дети" value={data.children} />
                                <StatRow label="Внуки" value={data.grandchildren} />
                            </StatSection>

                            <StatSection title="Поколения">
                                <StatRow label="Количество" value={data.generations_count} />
                                {data.people_by_generation?.map((g) => (
                                    <StatRow
                                        key={g.generation}
                                        label={generationLabel(g.generation)}
                                        value={g.count}
                                    />
                                ))}
                            </StatSection>

                            <StatSection title="Папина ветка">
                                <StatRow label="Всего" value={data.fathers_branch.total} />
                                <StatRow
                                    label="Средняя продолжительность жизни у мужчин"
                                    value={fmtFloat(data.fathers_branch.avg_lifespan_male)}
                                />
                                <StatRow
                                    label="Средняя продолжительность жизни у женщин"
                                    value={fmtFloat(data.fathers_branch.avg_lifespan_female)}
                                />
                            </StatSection>

                            <StatSection title="Мамина ветка">
                                <StatRow label="Всего" value={data.mothers_branch.total} />
                                <StatRow
                                    label="Средняя продолжительность жизни у мужчин"
                                    value={fmtFloat(data.mothers_branch.avg_lifespan_male)}
                                />
                                <StatRow
                                    label="Средняя продолжительность жизни у женщин"
                                    value={fmtFloat(data.mothers_branch.avg_lifespan_female)}
                                />
                            </StatSection>
                        </>
                    )}
                </div>
            </aside>
        </>
    )
}

function StatRow({ label, value }) {
    return (
        <div className={styles.row}>
            <span className={styles.label}>{label}</span>
            <span className={styles.value}>{value ?? '—'}</span>
        </div>
    )
}

function fmtFloat(v) {
    if (v == null) return '—'
    return Number(v).toFixed(1)
}

const GENERATION_LABELS = {
    '-4': 'Прапрабабушки и прапрадедушки',
    '-3': 'Прабабушки и прадедушки',
    '-2': 'Бабушки и дедушки',
    '-1': 'Родители',
    0: 'Моё поколение',
    1: 'Дети',
    2: 'Внуки',
    3: 'Правнуки',
    4: 'Праправнуки',
}

function generationLabel(gen) {
    if (gen in GENERATION_LABELS) return GENERATION_LABELS[gen]
    return gen < 0 ? `Предки (${gen})` : `Потомки (+${gen})`
}

import { useEffect, useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { peopleApi } from '../../api/people'
import { authApi } from '../../api/auth'
import { ApiError } from '../../api/client'
import { useAuth } from '../../hooks/useAuth'
import { useBranchFilter } from '../../hooks/useBranchFilter'
import { positionsApi } from '../../api/positions'
import TreeView from '../../components/TreeView/TreeView'
import PersonModal from '../../components/PersonModal/PersonModal'
import StatisticsPanel from '../../components/StatisticsPanel/StatisticsPanel'
import Timeline from '../../components/Timeline/Timeline'
import Logo from '../../components/Logo/Logo'
import styles from './TreePage.module.css'

function toPersonPayload(p) {
    return {
        first_name: p.first_name,
        last_name: p.last_name,
        middle_name: p.middle_name ?? null,
        maiden_name: p.maiden_name ?? null,
        gender: p.gender ?? 'unknown',
        is_alive: p.is_alive ?? 'unknown',
        birth_year: p.birth_year ?? null,
        birth_place: p.birth_place ?? null,
        death_year: p.death_year ?? null,
        death_cause: p.death_cause ?? null,
        death_place: p.death_place ?? null,
        burial_place: p.burial_place ?? null,
        occupation: p.occupation ?? null,
        spouse_info: p.spouse_info ?? null,
        search_info: p.search_info ?? null,
        father_id: p.father_id ?? null,
        mother_id: p.mother_id ?? null,
    }
}

export default function TreePage() {
    const { logout, markAuthed, handleApiError } = useAuth()
    const qc = useQueryClient()

    const [modal, setModal] = useState({ mode: null, person: null })
    const [modalKey, setModalKey] = useState(0)
    const [statsOpen, setStatsOpen] = useState(false)
    const [timelineOpen, setTimelineOpen] = useState(false)
    const [editPositions, setEditPositions] = useState(false)
    const [menuOpen, setMenuOpen] = useState(false)
    const [branch, setBranch] = useState('father')

    const { data: savedPositions } = useQuery({
        queryKey: ['positions'],
        queryFn: positionsApi.list,
        retry: false,
    })

    const savePosition = useMutation({
        mutationFn: ({ id, pos }) => positionsApi.save(id, pos),
        onMutate: ({ id, pos }) => {
            qc.setQueryData(['positions'], (old) => ({ ...(old ?? {}), [id]: pos }))
        },
    })

    const resetPositions = useMutation({
        mutationFn: () => positionsApi.reset(),
        onSuccess: () => qc.setQueryData(['positions'], {}),
    })

    const { data: people, isLoading, error } = useQuery({
        queryKey: ['people'],
        queryFn: peopleApi.list,
        retry: false,
    })

    const { data: me } = useQuery({
        queryKey: ['me'],
        queryFn: authApi.me,
        retry: false,
    })

    const rootId = me?.root_person_id ?? null
    const filtered = useBranchFilter(people, rootId, branch)

    useEffect(() => {
        if (people) markAuthed(true)
        if (error instanceof ApiError && error.status === 401) {
            handleApiError(error)
        }
    }, [people, error, markAuthed, handleApiError])

    const openCreate = () => setModal({ mode: 'create', person: null })
    const openView = (person) => setModal({ mode: 'view', person })
    const openEdit = (person) => setModal({ mode: 'edit', person })
    const closeModal = () => setModal({ mode: null, person: null })

    const onMovePerson = (id, pos) => {
        savePosition.mutate({ id, pos })
    }

    const resetLayout = () => {
        resetPositions.mutate()
    }

    const onSaved = async (saved) => {
        qc.invalidateQueries({ queryKey: ['people'] })
        qc.invalidateQueries({ queryKey: ['statistics'] })
        try {
            const full = await peopleApi.get(saved.id)
            qc.setQueryData(['person', saved.id], full)
            qc.invalidateQueries({ queryKey: ['people'] })
            setModalKey((k) => k + 1)
            setModal({ mode: 'view', person: full })
        } catch (e) {
            setModalKey((k) => k + 1)
            setModal({ mode: 'view', person: saved })
        }
    }

    const onRelativeCreated = async (role, created) => {
        if (!modal.person) return
        const target = modal.person
        const current =
            people?.find((p) => p.id === target.id) ??
            (await peopleApi.get(target.id))
        qc.invalidateQueries({ queryKey: ['people'] })
        qc.invalidateQueries({ queryKey: ['statistics'] })
        qc.invalidateQueries({ queryKey: ['person', target.id] })

        try {
            if (role === 'father' || role === 'mother') {
                const link = role === 'father' ? { father_id: created.id } : { mother_id: created.id }
                const withLink = await peopleApi.update(target.id, { ...toPersonPayload(current), ...link })
                qc.setQueryData(['person', target.id], withLink)
                setModalKey((k) => k + 1)
                setModal({ mode: 'edit', person: withLink })
                return
            }

            if (role === 'child') {
                const link = current.gender === 'female' ? { mother_id: target.id } : { father_id: target.id }
                const linked = await peopleApi.update(created.id, { ...toPersonPayload(created), ...link })
                qc.setQueryData(['person', created.id], linked)
                setModalKey((k) => k + 1)
                setModal({ mode: 'edit', person: current })
                return
            }
        } catch (e) {
            alert(e instanceof ApiError ? e.message : 'Ошибка привязки')
        }

        setModalKey((k) => k + 1)
        setModal({ mode: 'edit', person: current })
    }

    const onDeleted = async () => {
        if (!modal.person) return
        if (!window.confirm('Удалить человека?')) return
        try {
            await peopleApi.remove(modal.person.id)
            qc.invalidateQueries({ queryKey: ['people'] })
            qc.invalidateQueries({ queryKey: ['statistics'] })
            closeModal()
        } catch (e) {
            alert(e instanceof ApiError ? e.message : 'Ошибка удаления')
        }
    }

    if (isLoading) return <div className={styles.center}>Загрузка…</div>
    if (error && !(error instanceof ApiError && error.status === 401)) {
        return <div className={styles.center}>Ошибка: {error.message}</div>
    }
    const isEmpty = !people || people.length === 0

    const actionButtons = (
        <>
            <button
                onClick={() => setEditPositions((v) => !v)}
                className={editPositions ? styles.branchActive : styles.btnGhost}
            >
                {editPositions ? 'Готово' : 'Редактировать дерево'}
            </button>
            {editPositions && (
                <button onClick={resetLayout} className={styles.btnGhost}>
                    Сбросить позиции
                </button>
            )}
            <button onClick={() => setTimelineOpen(true)} className={styles.btnGhost}>
                Таймлайн
            </button>
            <button onClick={() => setStatsOpen(true)} className={styles.btnGhost}>
                Статистика
            </button>
            <button onClick={logout} className={styles.btnGhost}>
                Выйти
            </button>
        </>
    )

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <div className={styles.headerLeft}>
                    <div className={styles.branches} role="tablist" aria-label="Ветка дерева">
                        <button
                            role="tab"
                            aria-selected={branch === 'father'}
                            className={branch === 'father' ? styles.branchActive : styles.branch}
                            onClick={() => setBranch('father')}
                        >
                            <span className={styles.branchDotMale} aria-hidden="true" />
                            Отец
                        </button>
                        <button
                            role="tab"
                            aria-selected={branch === 'mother'}
                            className={branch === 'mother' ? styles.branchActive : styles.branch}
                            onClick={() => setBranch('mother')}
                        >
                            <span className={styles.branchDotFemale} aria-hidden="true" />
                            Мать
                        </button>
                    </div>
                </div>

                <div className={styles.headerBrand}>
                    <Logo size="sm" />
                </div>

                <div className={styles.actions}>
                    <button
                        className={styles.menuBtn}
                        onClick={() => setMenuOpen((v) => !v)}
                        aria-label="Меню"
                        aria-expanded={menuOpen}
                    >
                        ☰
                    </button>
                    {menuOpen && (
                        <>
                            <div
                                className={styles.menuBackdrop}
                                onClick={() => setMenuOpen(false)}
                            />
                            <div className={styles.menu} onClick={() => setMenuOpen(false)}>
                                {actionButtons}
                            </div>
                        </>
                    )}
                </div>
            </header>

            <main className={styles.main}>
                {isEmpty ? (
                    <div className={styles.empty}>
                        <h2>Дерево пустое</h2>
                        <p>Добавьте первого человека — он станет корнем дерева.</p>
                    </div>
                ) : (
                    <TreeView
                        people={filtered}
                        rootId={rootId}
                        branch={branch}
                        positions={savedPositions ?? {}}
                        onMovePerson={onMovePerson}
                        onNodeClick={openView}
                        editable={editPositions}
                    />
                )}
            </main>

            <button className={styles.fab} onClick={openCreate} aria-label="Добавить человека">
                +
            </button>

            <PersonModal
                key={modalKey}
                mode={modal.mode}
                person={modal.person}
                onClose={closeModal}
                onEdit={() => openEdit(modal.person)}
                onSaved={onSaved}
                onDeleted={onDeleted}
                onCreateRelative={modal.mode === 'edit'}
                onRelativeCreated={onRelativeCreated}
            />

            <StatisticsPanel open={statsOpen} onClose={() => setStatsOpen(false)} />

            <Timeline
                open={timelineOpen}
                onClose={() => setTimelineOpen(false)}
                people={filtered}
                onPersonClick={openView}
            />
        </div>
    )
}

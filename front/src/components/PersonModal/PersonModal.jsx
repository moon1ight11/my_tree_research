import { useEffect, useState } from 'react'
import PersonForm from './PersonForm'
import PersonView from './PersonView'
import styles from './PersonModal.module.css'

function relativeDefaults(role) {
    if (role === 'father') return { gender: 'male' }
    if (role === 'mother') return { gender: 'female' }
    return {}
}

function relativeHeading(role) {
    if (role === 'father') return 'Новый отец'
    if (role === 'mother') return 'Новая мать'
    return 'Новый ребёнок'
}

export default function PersonModal({
    mode,
    person,
    onClose,
    onEdit,
    onSaved,
    onDeleted,
    onCreateRelative,
    onRelativeCreated,
}) {
    const [createRelative, setCreateRelative] = useState(null)

    useEffect(() => {
        if (!mode) setCreateRelative(null)
    }, [mode])

    const beginCreateRelative = (role) => {
        setCreateRelative(role)
    }

    const handleRelativeSaved = (created) => {
        onRelativeCreated?.(createRelative, created)
        setCreateRelative(null)
    }

    const handleRelativeCancel = () => {
        setCreateRelative(null)
    }

    useEffect(() => {
        const onKey = (e) => {
            if (e.key === 'Escape') onClose()
        }
        window.addEventListener('keydown', onKey)
        return () => window.removeEventListener('keydown', onKey)
    }, [onClose])

    if (!mode) return null

    return (
        <div className={styles.overlay} onClick={onClose}>
            <div
                className={styles.modal}
                onClick={(e) => e.stopPropagation()}
                role="dialog"
                aria-modal="true"
            >
                <button
                    className={styles.close}
                    onClick={onClose}
                    aria-label="Закрыть"
                >
                    ×
                </button>

                {mode === 'view' && person && (
                    <PersonView
                        person={person}
                        onEdit={onEdit}
                        onClose={onClose}
                        onDeleted={onDeleted}
                    />
                )}

                {mode === 'view' && !person && (
                    <div style={{ color: 'var(--ink-secondary)' }}>Загрузка карточки…</div>
                )}

                {mode === 'edit' && person && !createRelative && (
                    <PersonForm
                        person={person}
                        onSaved={onSaved}
                        onCancel={onClose}
                        onCreateRelative={onCreateRelative ? beginCreateRelative : undefined}
                    />
                )}

                {mode === 'edit' && person && createRelative && (
                    <PersonForm
                        person={null}
                        onSaved={handleRelativeSaved}
                        onCancel={handleRelativeCancel}
                        createDefaults={relativeDefaults(createRelative)}
                        createHeading={relativeHeading(createRelative)}
                    />
                )}

                {mode === 'create' && (
                    <PersonForm
                        person={null}
                        onSaved={onSaved}
                        onCancel={onClose}
                    />
                )}
            </div>
        </div>
    )
}

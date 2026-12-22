import { useRef, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { peopleApi } from '../../api/people'
import { ApiError } from '../../api/client'
import styles from './PersonModal.module.css'

function withCacheBust(path, version) {
    if (!path) return path
    if (!version || path.startsWith('blob:') || path.startsWith('data:')) return path
    const sep = path.includes('?') ? '&' : '?'
    return `${path}${sep}v=${version}`
}

export default function PhotoUpload({ personId, photoPath: initialPhotoPath }) {
    const qc = useQueryClient()
    const inputRef = useRef(null)
    const [error, setError] = useState(null)
    const [photoPath, setPhotoPath] = useState(initialPhotoPath ?? null)
    const [version, setVersion] = useState(0)

    const invalidate = () => {
        qc.invalidateQueries({ queryKey: ['people'] })
        qc.invalidateQueries({ queryKey: ['person', personId] })
    }

    const uploadMut = useMutation({
        mutationFn: (file) => peopleApi.uploadPhoto(personId, file),
        onSuccess: (data) => {
            setPhotoPath(data?.photo_path ?? null)
            setVersion((v) => v + 1)
            invalidate()
            setError(null)
        },
        onError: (e) => setError(e instanceof ApiError ? e.message : 'Ошибка загрузки'),
    })

    const deleteMut = useMutation({
        mutationFn: () => peopleApi.deletePhoto(personId),
        onSuccess: () => {
            setPhotoPath(null)
            invalidate()
        },
        onError: (e) => setError(e instanceof ApiError ? e.message : 'Ошибка'),
    })

    const onFileChange = (e) => {
        const file = e.target.files?.[0]
        if (!file) return
        setError(null)
        uploadMut.mutate(file)
        e.target.value = ''
    }

    return (
        <div className={styles.photoBlock}>
            <div className={styles.photoPreview}>
                {photoPath ? (
                    <img src={withCacheBust(photoPath, version)} alt="" className={styles.photoImg} />
                ) : (
                    <span className={styles.photoPlaceholder}>нет фото</span>
                )}
            </div>

            <div className={styles.photoActions}>
                <input
                    ref={inputRef}
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    onChange={onFileChange}
                    style={{ display: 'none' }}
                />
                <button
                    type="button"
                    className={styles.btnSecondary}
                    onClick={() => inputRef.current?.click()}
                    disabled={uploadMut.isPending}
                >
                    {uploadMut.isPending ? 'Загрузка…' : photoPath ? 'Заменить' : 'Загрузить'}
                </button>

                {photoPath && (
                    <button
                        type="button"
                        className={styles.btnDanger}
                        onClick={() => deleteMut.mutate()}
                        disabled={deleteMut.isPending}
                    >
                        {deleteMut.isPending ? '…' : 'Удалить'}
                    </button>
                )}
            </div>

            {error && <div className={styles.err}>{error}</div>}
        </div>
    )
}

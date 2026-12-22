import { useState } from 'react'
import { Panel, useReactFlow, getNodesBounds, getViewportForBounds } from '@xyflow/react'
import { toPng } from 'html-to-image'
import styles from './ExportControl.module.css'

const SCALES = [1, 2, 3, 4]
const PADDING = 60 // margin around the tree, in graph coordinates

function readBackground() {
    const bg = getComputedStyle(document.body).backgroundColor
    if (!bg || bg === 'transparent' || bg === 'rgba(0, 0, 0, 0)') return '#ffffff'
    return bg
}

export default function ExportControl() {
    const { getNodes } = useReactFlow()
    const [open, setOpen] = useState(false)
    const [scale, setScale] = useState(2)
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState(null)

    const onExport = async () => {
        setBusy(true)
        setError(null)
        try {
            const nodes = getNodes()
            if (!nodes.length) {
                setError('Нет данных для экспорта')
                return
            }

            // Bounding box of the whole (filtered) branch, expanded by padding.
            const raw = getNodesBounds(nodes)
            const bounds = {
                x: raw.x - PADDING,
                y: raw.y - PADDING,
                width: raw.width + PADDING * 2,
                height: raw.height + PADDING * 2,
            }

            // The output pixel size grows with the chosen scale factor,
            // so large trees stay legible.
            const width = Math.ceil(bounds.width * scale)
            const height = Math.ceil(bounds.height * scale)

            const viewport = getViewportForBounds(bounds, width, height, 0.05, 8, 0)

            const viewportEl = document.querySelector('.react-flow__viewport')
            if (!viewportEl) {
                setError('Не найден viewport дерева')
                return
            }

            const dataUrl = await toPng(viewportEl, {
                backgroundColor: readBackground(),
                width,
                height,
                pixelRatio: 1,
                style: {
                    width: `${width}px`,
                    height: `${height}px`,
                    transform: `translate(${viewport.x}px, ${viewport.y}px) scale(${viewport.zoom})`,
                },
            })

            const link = document.createElement('a')
            link.download = `tree-${new Date().toISOString().slice(0, 10)}-x${scale}.png`
            link.href = dataUrl
            link.click()
            setOpen(false)
        } catch (e) {
            setError(e?.message ?? 'Ошибка экспорта')
        } finally {
            setBusy(false)
        }
    }

    return (
        <>
            <Panel position="top-right">
                <button className={styles.trigger} onClick={() => setOpen(true)}>
                    Экспорт
                </button>
            </Panel>

            {open && (
                <div
                    className={styles.overlay}
                    onClick={() => {
                        if (!busy) setOpen(false)
                    }}
                >
                    <div className={styles.dialog} onClick={(e) => e.stopPropagation()}>
                        <h3 className={styles.title}>Экспорт дерева</h3>
                        <p className={styles.hint}>Текущая ветка будет сохранена в PNG.</p>

                        <span className={styles.label}>Масштаб</span>
                        <div className={styles.scales}>
                            {SCALES.map((s) => (
                                <button
                                    key={s}
                                    className={s === scale ? styles.scaleActive : styles.scale}
                                    onClick={() => setScale(s)}
                                    disabled={busy}
                                >
                                    x{s}
                                </button>
                            ))}
                        </div>

                        {error && <p className={styles.error}>{error}</p>}

                        <div className={styles.actions}>
                            <button
                                className={styles.cancel}
                                onClick={() => setOpen(false)}
                                disabled={busy}
                            >
                                Отмена
                            </button>
                            <button className={styles.confirm} onClick={onExport} disabled={busy}>
                                {busy ? 'Сохранение…' : 'Сохранить PNG'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </>
    )
}

import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { eventsApi } from '../../api/events'
import { WORLD_EVENTS } from '../../constants/worldEvents'
import styles from './Timeline.module.css'

const MARKER = 12
const LANE_H = 18
const BAND_TOP = 18 // space above the axis for world markers
const BAND_BOTTOM = 30 // space below the axis for tick labels
const MIN_GAP = 18 // horizontal gap between markers on one lane
const PAD = 140

// Visible time window (years) shown across the screen width.
const SPANS = [
    [10, '10 лет'],
    [50, '50 лет'],
    [100, '100 лет'],
    ['all', 'Всё'],
]

// Pick a "nice" tick step so labels are at least ~64px apart.
function niceStep(pxPerYear) {
    const candidates = [1, 2, 5, 10, 20, 50, 100]
    for (const s of candidates) {
        if (s * pxPerYear >= 64) return s
    }
    return 200
}

// Place markers on stacked lanes so that they do not overlap.
function assignLanes(items, xOf, minGap) {
    const sorted = [...items].sort((a, b) => xOf(a) - xOf(b))
    const lastX = []
    const placed = []
    for (const it of sorted) {
        const x = xOf(it)
        let lane = lastX.findIndex((lx) => x - lx >= minGap)
        if (lane === -1) {
            lane = lastX.length
            lastX.push(x)
        } else {
            lastX[lane] = x
        }
        placed.push({ item: it, x, lane })
    }
    return placed
}

function personName(p) {
    if (!p) return ''
    return [p.first_name, p.last_name].filter(Boolean).join(' ')
}

function categoryClass(category) {
    if (category === 'Мир') return styles.catWorld
    if (category === 'Россия') return styles.catRussia
    return styles.catSelf
}

export default function Timeline({ open, onClose, people = [], onPersonClick }) {
    const [span, setSpan] = useState(100)
    const [containerW, setContainerW] = useState(0)
    const [hover, setHover] = useState(null)
    const scrollRef = useRef(null)

    const { data: events } = useQuery({
        queryKey: ['events'],
        queryFn: eventsApi.list,
        enabled: open,
        retry: false,
    })

    // Track the width of the scroll area to map the visible span to pixels.
    useEffect(() => {
        const el = scrollRef.current
        if (!el) return
        const update = () => setContainerW(el.clientWidth)
        update()
        const ro = new ResizeObserver(update)
        ro.observe(el)
        return () => ro.disconnect()
    }, [open])

    const model = useMemo(() => {
        const byId = new Map(people.map((p) => [p.id, p]))
        const ids = new Set(people.map((p) => p.id))

        const tree = []
        for (const p of people) {
            if (p.birth_year) {
                tree.push({ year: p.birth_year, category: 'Вы', text: 'Рождение', person: p })
            }
            if (p.death_year) {
                tree.push({ year: p.death_year, category: 'Вы', text: 'Смерть', person: p })
            }
        }
        for (const e of events ?? []) {
            if (!ids.has(e.person_id)) continue
            tree.push({ year: e.year, category: 'Вы', text: e.description, person: byId.get(e.person_id) })
        }

        const world = WORLD_EVENTS.map((w) => ({ ...w, category: w.category ?? 'Мир' }))

        const years = [...tree.map((t) => t.year), ...world.map((w) => w.year)]
        let minYear = years.length ? Math.min(...years) : new Date().getFullYear() - 50
        let maxYear = years.length ? Math.max(...years) : new Date().getFullYear()
        minYear -= 1
        maxYear += 1
        if (maxYear - minYear < 1) maxYear = minYear + 1

        return { tree, world, minYear, maxYear }
    }, [people, events])

    const { minYear, maxYear } = model
    const totalRange = Math.max(1, maxYear - minYear)

    const avail = Math.max(containerW - PAD * 2, 240)
    const pxPerYear = span === 'all' ? avail / totalRange : avail / span

    const xOf = (e) => PAD + (e.year - minYear) * pxPerYear

    const worldPlaced = assignLanes(model.world, xOf, MIN_GAP)
    const treePlaced = assignLanes(model.tree, xOf, MIN_GAP)

    const maxWorldLane = worldPlaced.reduce((m, p) => Math.max(m, p.lane), 0)
    const maxTreeLane = treePlaced.reduce((m, p) => Math.max(m, p.lane), 0)

    const axisY = model.world.length ? BAND_TOP + maxWorldLane * LANE_H + MARKER / 2 + 10 : 40
    const canvasHeight = axisY + BAND_BOTTOM + maxTreeLane * LANE_H + MARKER / 2 + 24
    const canvasWidth = totalRange * pxPerYear + PAD * 2

    const step = niceStep(pxPerYear)
    const ticks = []
    for (let y = Math.ceil(minYear / step) * step; y <= maxYear; y += step) ticks.push(y)

    if (!open) return null

    const showHover = (item) => (e) => setHover({ item, x: e.clientX, y: e.clientY })
    const moveHover = (e) => setHover((h) => (h ? { ...h, x: e.clientX, y: e.clientY } : h))

    return (
        <div className={styles.overlay} onClick={onClose}>
            <div className={styles.panel} onClick={(e) => e.stopPropagation()}>
                <header className={styles.header}>
                    <h2 className={styles.title}>Таймлайн</h2>

                    <div className={styles.legend}>
                        <span className={`${styles.dot} ${styles.catWorld}`} /> Мир
                        <span className={`${styles.dot} ${styles.catRussia}`} /> Россия
                        <span className={`${styles.dot} ${styles.catSelf}`} /> Вы
                    </div>

                    <div className={styles.seg}>
                        {SPANS.map(([value, label]) => (
                            <button
                                key={String(value)}
                                type="button"
                                className={span === value ? styles.segActive : styles.segBtn}
                                onClick={() => setSpan(value)}
                            >
                                {label}
                            </button>
                        ))}
                    </div>

                    <button type="button" className={styles.close} onClick={onClose} aria-label="Закрыть">
                        ×
                    </button>
                </header>

                <div className={styles.scroll} ref={scrollRef}>
                    <div className={styles.canvas} style={{ width: canvasWidth, height: canvasHeight }}>
                        <div className={styles.axis} style={{ top: axisY }} />

                        {ticks.map((y) => (
                            <div
                                key={y}
                                className={styles.tick}
                                style={{ left: PAD + (y - minYear) * pxPerYear, top: axisY }}
                            >
                                <span className={styles.tickLine} />
                                <span className={styles.tickLabel}>{y}</span>
                            </div>
                        ))}

                        {worldPlaced.map(({ item, x, lane }, i) => (
                            <div key={`w${i}`} className={styles.wrap} style={{ left: x }}>
                                <span
                                    className={`${styles.marker} ${categoryClass(item.category)}`}
                                    style={{ top: axisY - BAND_TOP - lane * LANE_H }}
                                    onMouseEnter={showHover(item)}
                                    onMouseMove={moveHover}
                                    onMouseLeave={() => setHover(null)}
                                />
                            </div>
                        ))}

                        {treePlaced.map(({ item, x, lane }, i) => (
                            <div key={`t${i}`} className={styles.wrap} style={{ left: x }}>
                                <span
                                    className={`${styles.marker} ${categoryClass(item.category)}`}
                                    style={{ top: axisY + BAND_BOTTOM + lane * LANE_H }}
                                    onMouseEnter={showHover(item)}
                                    onMouseMove={moveHover}
                                    onMouseLeave={() => setHover(null)}
                                    onClick={() => item.person && onPersonClick?.(item.person)}
                                />
                            </div>
                        ))}
                    </div>
                </div>
            </div>

            {hover && (
                <div className={styles.tooltip} style={{ left: hover.x + 14, top: hover.y + 14 }}>
                    <div className={styles.tipYear}>{hover.item.year}</div>
                    <div className={styles.tipText}>{hover.item.title ?? hover.item.text}</div>
                    {hover.item.person && (
                        <div className={styles.tipName}>{personName(hover.item.person)}</div>
                    )}
                </div>
            )}
        </div>
    )
}

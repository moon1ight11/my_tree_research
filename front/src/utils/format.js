export function fullName(p) {
    const parts = [p.last_name, p.first_name, p.middle_name].filter(Boolean)
    return parts.join(' ') || '—'
}

export function fullNameParts(p) {
    return {
        last: p.last_name || '',
        first: p.first_name || '',
        middle: p.middle_name || '',
    }
}

export function shortName(p) {
    const f = p.first_name?.[0] ? ` ${p.first_name[0]}.` : ''
    const m = p.middle_name?.[0] ? ` ${p.middle_name[0]}.` : ''
    return `${p.last_name || '—'}${f}${m}`
}

export function fmtYears(p) {
    const b = p.birth_year ?? '?'
    if (p.is_alive === 'alive') return `${b}–`
    if (p.is_alive === 'dead') return `${b}–${p.death_year ?? '?'}`
    return `${b}–?`
}

export function genderColor(g) {
    if (g === 'male') return 'var(--male)'
    if (g === 'female') return 'var(--female)'
    return 'var(--unknown)'
}

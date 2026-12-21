export function filterByBranch(people, rootId, mode) {
    if (!people?.length) return people

    const byId = new Map(people.map((p) => [p.id, p]))
    const childrenOf = new Map()
    for (const p of people) {
        if (p.father_id) {
            if (!childrenOf.has(p.father_id)) childrenOf.set(p.father_id, [])
            childrenOf.get(p.father_id).push(p.id)
        }
        if (p.mother_id) {
            if (!childrenOf.has(p.mother_id)) childrenOf.set(p.mother_id, [])
            childrenOf.get(p.mother_id).push(p.id)
        }
    }

    let root = rootId && byId.get(rootId)
    if (!root) {
        const roots = people.filter((p) => !p.father_id && !p.mother_id)
        root = roots.sort((a, b) => a.id.localeCompare(b.id))[0] ?? people[0]
    }

    const parentId = mode === 'father' ? root.father_id : root.mother_id
    const otherParentId = mode === 'father' ? root.mother_id : root.father_id

    if (!parentId || !byId.has(parentId)) {
        // Нет отца/матери — ветка пустая (только корень)
        return [root]
    }

    const visited = new Set()
    const queue = [parentId]
    while (queue.length) {
        const cur = queue.shift()
        if (visited.has(cur) || cur === otherParentId) continue
        visited.add(cur)

        const p = byId.get(cur)
        if (!p) continue

        if (p.father_id && !visited.has(p.father_id)) queue.push(p.father_id)
        if (p.mother_id && !visited.has(p.mother_id)) queue.push(p.mother_id)
        for (const childId of childrenOf.get(cur) ?? []) {
            if (!visited.has(childId)) queue.push(childId)
        }
    }

    visited.add(root.id)

    return people.filter((p) => visited.has(p.id))
}

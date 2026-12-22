import dagre from '@dagrejs/dagre'

const NODE_W = 200
const NODE_H = 80
const NODESEP = 60
const RANKSEP = 110
const JUNCTION_SIZE = 8
const ROW_HEIGHT = 200

function buildChildrenMap(people) {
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
    return childrenOf
}

function findRoot(people, byId, rootId) {
    let root = rootId && byId.get(rootId)
    if (!root) {
        const roots = people.filter((p) => !p.father_id && !p.mother_id)
        root = roots.sort((a, b) => a.id.localeCompare(b.id))[0] ?? people[0]
    }
    return root
}

/* Positions are computed by dagre (layered graph with crossing minimisation).
   Couples are modelled implicitly through parent→child edges; rendering then
   uses junction «bus» nodes and highlights the whole ancestor tree. */
export function layoutTree(people, rootId, branch = 'father') {
    if (!people || people.length === 0) {
        return { nodes: [], edges: [] }
    }

    const byId = new Map(people.map((p) => [p.id, p]))
    const root = findRoot(people, byId, rootId)

    // Unions (couples): a child's recorded parents form one union.
    const unionOfChild = new Map()
    const unions = new Map()
    for (const p of people) {
        const parents = []
        if (p.father_id && byId.has(p.father_id)) parents.push(p.father_id)
        if (p.mother_id && byId.has(p.mother_id) && p.mother_id !== p.father_id) {
            parents.push(p.mother_id)
        }
        if (parents.length === 0) continue
        parents.sort()
        const key = parents.join('|')
        unionOfChild.set(p.id, key)
        if (!unions.has(key)) {
            unions.set(key, { key, parents, children: [] })
        }
        unions.get(key).children.push(p.id)
    }

    // Layered layout with dagre.
    const g = new dagre.graphlib.Graph()
    g.setGraph({ rankdir: 'TB', nodesep: NODESEP, ranksep: RANKSEP, marginx: 0, marginy: 0 })
    g.setDefaultEdgeLabel(() => ({}))
    for (const p of people) {
        g.setNode(p.id, { width: NODE_W, height: NODE_H })
    }
    for (const p of people) {
        if (p.father_id && byId.has(p.father_id)) g.setEdge(p.father_id, p.id)
        if (p.mother_id && byId.has(p.mother_id)) g.setEdge(p.mother_id, p.id)
    }
    dagre.layout(g)

    const centerX = new Map()
    const centerY = new Map()
    for (const p of people) {
        const n = g.node(p.id)
        centerX.set(p.id, n?.x ?? 0)
        centerY.set(p.id, n?.y ?? 0)
    }

    // Generation = dagre rank. In a TB layout every node of the same rank shares
    // the same dagre Y, so we map each distinct Y to a row index and pin every
    // person to a fixed horizontal row. Only X may then be changed by dragging.
    const distinctYs = [...new Set(people.map((p) => g.node(p.id)?.y ?? 0))].sort((a, b) => a - b)
    const rankByY = new Map(distinctYs.map((y, i) => [y, i]))
    const rankOf = (id) => rankByY.get(g.node(id)?.y ?? 0) ?? 0

    // Direct line = all direct ancestors of the root (the whole ancestor tree).
    const ancestors = new Set()
    const queue = [root.id]
    while (queue.length) {
        const id = queue.shift()
        if (ancestors.has(id)) continue
        ancestors.add(id)
        const p = byId.get(id)
        if (!p) continue
        if (p.father_id && byId.has(p.father_id)) queue.push(p.father_id)
        if (p.mother_id && byId.has(p.mother_id)) queue.push(p.mother_id)
    }

    const directUnionKeys = new Set()
    const directEdgeIds = new Set()
    for (const id of ancestors) {
        const key = unionOfChild.get(id)
        if (!key) continue
        directUnionKeys.add(key)
        directEdgeIds.add(`c:u:${key}:${id}`)
        for (const pid of unions.get(key).parents) {
            if (ancestors.has(pid)) directEdgeIds.add(`p:${pid}:u:${key}`)
        }
    }

    const normalStyle = { stroke: 'var(--border-strong)', strokeWidth: 1.5, opacity: 0.6 }
    const directStyle = { stroke: 'var(--accent)', strokeWidth: 2.4, opacity: 0.95 }

    const nodes = []
    for (const p of people) {
        nodes.push({
            id: p.id,
            type: 'person',
            position: {
                x: (centerX.get(p.id) ?? 0) - NODE_W / 2,
                y: rankOf(p.id) * ROW_HEIGHT,
            },
            data: { person: p, isRoot: p.id === root.id, direct: ancestors.has(p.id) },
        })
    }

    const edges = []
    for (const u of unions.values()) {
        const jId = `u:${u.key}`
        const parentX = u.parents.reduce((s, id) => s + (centerX.get(id) ?? 0), 0) / u.parents.length
        const parentY = u.parents.reduce((s, id) => s + (centerY.get(id) ?? 0), 0) / u.parents.length
        const childX = u.children.reduce((s, id) => s + (centerX.get(id) ?? 0), 0) / u.children.length
        const childY = u.children.reduce((s, id) => s + (centerY.get(id) ?? 0), 0) / u.children.length
        const jx = (parentX + childX) / 2
        const jy = (parentY + childY) / 2
        nodes.push({
            id: jId,
            type: 'union',
            position: { x: jx - JUNCTION_SIZE / 2, y: jy - JUNCTION_SIZE / 2 },
            data: { direct: directUnionKeys.has(u.key), parents: u.parents, children: u.children },
            selectable: false,
            draggable: false,
        })

        for (const pid of u.parents) {
            const id = `p:${pid}:${jId}`
            edges.push({
                id,
                source: pid,
                target: jId,
                sourceHandle: 'bottom',
                targetHandle: 'top',
                type: 'smoothstep',
                style: directEdgeIds.has(id) ? directStyle : normalStyle,
            })
        }
        for (const cid of u.children) {
            const id = `c:${jId}:${cid}`
            edges.push({
                id,
                source: jId,
                target: cid,
                sourceHandle: 'bottom',
                targetHandle: 'top',
                type: 'smoothstep',
                style: directEdgeIds.has(id) ? directStyle : normalStyle,
            })
        }
    }

    return { nodes, edges }
}

/* Recomputes junction («bus») positions from the current person positions.
   Called while dragging so the connector lines follow the moved people. */
export function repositionJunctions(nodes) {
    const centers = new Map()
    for (const n of nodes) {
        if (n.type === 'person') {
            centers.set(n.id, { x: n.position.x + NODE_W / 2, y: n.position.y + NODE_H / 2 })
        }
    }
    const centerOf = (id) => centers.get(id) ?? { x: 0, y: 0 }
    return nodes.map((n) => {
        if (n.type !== 'union' || !n.data?.parents?.length || !n.data?.children?.length) return n
        const { parents, children } = n.data
        const px = parents.reduce((s, id) => s + centerOf(id).x, 0) / parents.length
        const py = parents.reduce((s, id) => s + centerOf(id).y, 0) / parents.length
        const cx = children.reduce((s, id) => s + centerOf(id).x, 0) / children.length
        const cy = children.reduce((s, id) => s + centerOf(id).y, 0) / children.length
        return {
            ...n,
            position: {
                x: (px + cx) / 2 - JUNCTION_SIZE / 2,
                y: (py + cy) / 2 - JUNCTION_SIZE / 2,
            },
        }
    })
}

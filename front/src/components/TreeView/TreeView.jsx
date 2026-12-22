import { useMemo, useCallback, useEffect, useState } from 'react'
import { ReactFlow, Controls, Background, MiniMap, applyNodeChanges } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import PersonCard from '../PersonCard/PersonCard'
import UnionNode from './UnionNode'
import ExportControl from './ExportControl'
import { layoutTree, repositionJunctions } from '../../utils/treeLayout'
import styles from './TreeView.module.css'

const nodeTypes = { person: PersonCard, union: UnionNode }

// Concrete colours for the MiniMap (rendered on a <canvas>, so CSS vars don't apply).
const MINIMAP_COLORS = {
    male: '#3d5a80',
    female: '#9d4e4e',
    neutral: '#8a7d68',
    accent: '#8b4513',
    union: '#a89878',
}

function miniMapColor(node) {
    if (node.type === 'union') return MINIMAP_COLORS.union
    if (node.data?.direct) return MINIMAP_COLORS.accent
    const gender = node.data?.person?.gender
    if (gender === 'female') return MINIMAP_COLORS.female
    if (gender === 'male') return MINIMAP_COLORS.male
    return MINIMAP_COLORS.neutral
}

export default function TreeView({ people, rootId, branch, positions, onMovePerson, onNodeClick, editable = false }) {
    const layout = useMemo(
        () => layoutTree(people, rootId, branch),
        [people, rootId, branch],
    )

    const buildNodes = useCallback(() => {
        const withOverrides = layout.nodes.map((n) => {
            if (n.type === 'person' && positions && positions[n.id]) {
                // The generation row (Y) stays fixed; only the saved X is applied.
                return { ...n, position: { x: positions[n.id].x, y: n.position.y } }
            }
            return n
        })
        return repositionJunctions(withOverrides)
    }, [layout, positions])

    const [nodes, setNodes] = useState(buildNodes)

    // Rebuild when the branch/data change or when saved positions change.
    useEffect(() => {
        setNodes(buildNodes())
    }, [buildNodes])

    const onNodesChange = useCallback((changes) => {
        setNodes((nds) => {
            // Generation rows are fixed: ignore any vertical movement, keep X only.
            const fixedY = new Map(nds.map((n) => [n.id, n.position.y]))
            const pinned = changes.map((ch) => {
                if (ch.type !== 'position') return ch
                const base = ch.position ?? ch.positionAbsolute
                if (!base) return ch
                return { ...ch, position: { x: base.x, y: fixedY.get(ch.id) ?? base.y } }
            })
            return repositionJunctions(applyNodeChanges(pinned, nds))
        })
    }, [])

    const onNodeDragStop = useCallback(
        (_, node) => {
            if (node.type === 'person') onMovePerson?.(node.id, node.position)
        },
        [onMovePerson],
    )

    const graphKey = `${rootId ?? ''}:${branch ?? ''}:${people?.length ?? 0}`

    const onNodeClickInternal = useCallback(
        (_, node) => {
            if (node.type !== 'person') return
            onNodeClick?.(node.data.person)
        },
        [onNodeClick],
    )

    return (
        <div className={styles.wrap}>
            <ReactFlow
                key={graphKey}
                nodes={nodes}
                edges={layout.edges}
                nodeTypes={nodeTypes}
                onNodesChange={onNodesChange}
                onNodeClick={onNodeClickInternal}
                onNodeDragStop={onNodeDragStop}
                fitView
                fitViewOptions={{ padding: 0.2, maxZoom: 1 }}
                minZoom={0.1}
                maxZoom={1.5}
                nodesDraggable={editable}
                nodesConnectable={false}
                elementsSelectable={false}
                proOptions={{ hideAttribution: true }}
            >
                <Controls showInteractive={false} />
                <MiniMap
                    pannable
                    zoomable
                    nodeColor={miniMapColor}
                    nodeStrokeWidth={0}
                    maskColor="rgba(44, 36, 24, 0.08)"
                />
                <Background color="var(--border)" gap={24} size={1} />
                <ExportControl />
            </ReactFlow>
        </div>
    )
}

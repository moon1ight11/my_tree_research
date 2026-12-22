import { memo } from 'react'
import { Handle, Position } from '@xyflow/react'
import styles from './UnionNode.module.css'

function UnionNode({ data }) {
    return (
        <div className={`${styles.dot} ${data?.direct ? styles.direct : ''}`}>
            <Handle type="target" id="top" position={Position.Top} className={styles.handle} />
            <Handle type="source" id="bottom" position={Position.Bottom} className={styles.handle} />
        </div>
    )
}

export default memo(UnionNode)

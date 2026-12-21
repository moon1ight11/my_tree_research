import { memo } from 'react'
import { Handle, Position } from '@xyflow/react'
import Avatar from './Avatar'
import { fullName, fullNameParts, fmtYears } from '../../utils/format'
import styles from './PersonCard.module.css'

function PersonCard({ data, selected }) {
    const { person, isRoot, direct } = data
    const { last, first, middle } = fullNameParts(person)

    const classes = [styles.card]
    if (selected) classes.push(styles.selected)
    if (direct) classes.push(styles.direct)
    if (isRoot) classes.push(styles.root)

    return (
        <div className={classes.join(' ')}>
            <Handle type="target" id="top" position={Position.Top} className={styles.handle} />
            <Avatar person={person} size={48} />
            <div className={styles.info}>
                <div className={styles.name} title={fullName(person)}>
                    {last && <span className={styles.nameLast}>{last}</span>}
                    {first && <span className={styles.nameFirst}>{first}</span>}
                    {middle && <span className={styles.nameMiddle}>{middle}</span>}
                </div>
                <div className={styles.years}>{fmtYears(person)}</div>
            </div>
            <Handle type="source" id="bottom" position={Position.Bottom} className={styles.handle} />
        </div>
    )
}

export default memo(PersonCard)

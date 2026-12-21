import TreeMark from './TreeMark'
import styles from './Logo.module.css'

export default function Logo({ size = 'lg' }) {
    return (
        <span className={`${styles.logo} ${size === 'sm' ? styles.sm : styles.lg}`}>
            <span>my</span>
            <TreeMark className={styles.mark} size={size === 'sm' ? 26 : 38} />
            <span>research</span>
        </span>
    )
}

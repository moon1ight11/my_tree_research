import styles from './StatisticsPanel.module.css'

export default function StatSection({ title, children }) {
    return (
        <section className={styles.section}>
            <h3>{title}</h3>
            <div className={styles.rows}>{children}</div>
        </section>
    )
}

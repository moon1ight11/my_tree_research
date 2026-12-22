import { genderColor } from '../../utils/format'
import styles from './PersonCard.module.css'

export default function Avatar({ person, size = 48 }) {
    const color = genderColor(person.gender)

    if (person.photo_path) {
        return (
            <img
                className={styles.avatarImg}
                src={person.photo_path}
                alt=""
                loading="lazy"
                style={{ width: size, height: size }}
            />
        )
    }

    return (
        <svg
            className={styles.avatarSvg}
            width={size}
            height={size}
            viewBox="0 0 48 48"
            aria-hidden="true"
        >
            <circle cx="24" cy="24" r="24" fill="var(--paper-bg)" />
            {person.gender === 'male' && (
                <g fill={color}>
                    <circle cx="24" cy="16" r="8" />
                    <path d="M8 44c0-9 7-16 16-16s16 7 16 16z" />
                </g>
            )}
            {person.gender === 'female' && (
                <g fill={color}>
                    <circle cx="24" cy="16" r="8" />
                    <path d="M10 44c0-8 6-14 14-14s14 6 14 14z" />
                    <path d="M14 16c0-6 4-10 10-10s10 4 10 10c-2-4-5-6-10-6s-8 2-10 6z" />
                </g>
            )}
            {person.gender !== 'male' && person.gender !== 'female' && (
                <g fill={color}>
                    <circle cx="24" cy="16" r="8" />
                    <path d="M8 44c0-9 7-16 16-16s16 7 16 16z" />
                </g>
            )}
        </svg>
    )
}

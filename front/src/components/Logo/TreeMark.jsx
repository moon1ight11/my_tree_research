export default function TreeMark({ className = '', size = 28 }) {
    return (
        <svg
            className={className}
            width={size}
            height={size}
            viewBox="0 0 32 32"
            fill="none"
            aria-hidden="true"
        >
            {/* Крона — силуэт из мягких долей (перекрывающиеся окружности) */}
            <g fill="currentColor">
                <circle cx="11.5" cy="13" r="5.4" />
                <circle cx="20.5" cy="13" r="5.4" />
                <circle cx="16" cy="9.5" r="5.6" />
                <circle cx="10" cy="16.5" r="4.6" />
                <circle cx="22" cy="16.5" r="4.6" />
                <circle cx="16" cy="15.5" r="5.6" />
            </g>
            {/* Ствол с расширением-корнями */}
            <path
                d="M14.7 16C14.5 20 14.3 24 13.4 28.3 15 27.5 17 27.5 18.6 28.3 17.7 24 17.5 20 17.3 16Z"
                fill="currentColor"
            />
        </svg>
    )
}

interface StarRatingProps {
  rating: number
  maxStars?: number
  interactive?: boolean
  onRate?: (rating: number) => void
  size?: 'sm' | 'md' | 'lg'
}

export default function StarRating({
  rating,
  maxStars = 5,
  interactive = false,
  onRate,
  size = 'md',
}: StarRatingProps) {
  const sizeClass = `stars-${size}`

  return (
    <span className={`star-rating ${sizeClass}`}>
      {Array.from({ length: maxStars }, (_, i) => {
        const starValue = i + 1
        const filled = starValue <= Math.round(rating)
        return (
          <span
            key={i}
            className={`star ${filled ? 'star-filled' : 'star-empty'} ${interactive ? 'star-interactive' : ''}`}
            onClick={() => interactive && onRate?.(starValue)}
            role={interactive ? 'button' : undefined}
            tabIndex={interactive ? 0 : undefined}
            onKeyDown={(e) => {
              if (interactive && (e.key === 'Enter' || e.key === ' ')) {
                onRate?.(starValue)
              }
            }}
          >
            ★
          </span>
        )
      })}
    </span>
  )
}

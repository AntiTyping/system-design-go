import { Link } from 'react-router-dom'
import { Business } from '../api/client'
import StarRating from './StarRating'

function priceLabel(range?: number): string {
  if (!range) return ''
  return '$'.repeat(range)
}

export default function BusinessCard({ business }: { business: Business }) {
  return (
    <Link to={`/businesses/${business.id}`} className="business-card">
      <div className="business-card-body">
        <h3 className="business-card-name">{business.name}</h3>
        <div className="business-card-rating">
          <StarRating rating={business.avg_rating} size="sm" />
          <span className="review-count">{business.review_count} reviews</span>
          {business.price_range && (
            <span className="price-range">{priceLabel(business.price_range)}</span>
          )}
        </div>
        {business.categories && business.categories.length > 0 && (
          <div className="business-card-categories">
            {business.categories.map((cat) => (
              <span key={cat} className="category-tag">{cat}</span>
            ))}
          </div>
        )}
        <p className="business-card-address">
          {business.address}, {business.city}, {business.state}
        </p>
        {business.description && (
          <p className="business-card-desc">{business.description}</p>
        )}
      </div>
    </Link>
  )
}

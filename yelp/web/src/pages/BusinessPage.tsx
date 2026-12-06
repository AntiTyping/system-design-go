import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import api, { Business, Review } from '../api/client'
import StarRating from '../components/StarRating'
import ReviewForm from '../components/ReviewForm'
import Can from '../components/Can'
import { useAuth } from '../context/AuthContext'
import { useAbilities } from '../hooks/useAbilities'

function priceLabel(range?: number): string {
  if (!range) return ''
  return '$'.repeat(range)
}

export default function BusinessPage() {
  const { id } = useParams<{ id: string }>()
  const { user } = useAuth()
  const { role } = useAbilities()
  const queryClient = useQueryClient()
  const [editingReview, setEditingReview] = useState<Review | null>(null)

  const { data: business, isLoading: loadingBiz } = useQuery({
    queryKey: ['business', id],
    queryFn: async () => {
      const { data } = await api.get<Business>(`/businesses/${id}`)
      return data
    },
    enabled: !!id,
  })

  const { data: reviewsData, isLoading: loadingReviews } = useQuery({
    queryKey: ['reviews', id],
    queryFn: async () => {
      const { data } = await api.get<{ reviews: Review[]; total: number }>(
        `/businesses/${id}/reviews`,
        { params: { page: 1, size: 50 } },
      )
      return data
    },
    enabled: !!id,
  })

  const handleDelete = async (reviewId: string) => {
    await api.delete(`/reviews/${reviewId}?business_id=${id}`)
    queryClient.invalidateQueries({ queryKey: ['reviews', id] })
    queryClient.invalidateQueries({ queryKey: ['business', id] })
  }

  if (loadingBiz) return <div className="loading-page">Loading...</div>
  if (!business) return <div className="error-page">Business not found</div>

  return (
    <div className="business-page">
      <div className="business-header">
        <h1>{business.name}</h1>
        <div className="business-meta">
          <StarRating rating={business.avg_rating} size="lg" />
          <span className="review-count-lg">{business.review_count} reviews</span>
          {business.price_range && (
            <span className="price-badge">{priceLabel(business.price_range)}</span>
          )}
        </div>
        {business.categories && business.categories.length > 0 && (
          <div className="business-categories">
            {business.categories.map((cat) => (
              <span key={cat} className="category-tag">{cat}</span>
            ))}
          </div>
        )}
      </div>

      <div className="business-details">
        <div className="business-info">
          {business.description && <p className="biz-description">{business.description}</p>}
          <div className="info-grid">
            <div className="info-item">
              <strong>Address</strong>
              <span>{business.address}, {business.city}, {business.state} {business.zip_code}</span>
            </div>
            {business.phone && (
              <div className="info-item">
                <strong>Phone</strong>
                <span>{business.phone}</span>
              </div>
            )}
            {business.website && (
              <div className="info-item">
                <strong>Website</strong>
                <span>{business.website}</span>
              </div>
            )}
          </div>
        </div>
      </div>

      <div className="reviews-section">
        <h2>Reviews</h2>
        <Can action="create" resource="Review" fallback={
          <p className="login-prompt"><a href="/login">Log in</a> to write a review</p>
        }>
          {!editingReview && <ReviewForm businessId={id!} />}
        </Can>

        {loadingReviews && <p className="loading">Loading reviews...</p>}
        {reviewsData?.reviews?.map((review) => (
          <div key={review.id} className="review-card">
            {editingReview?.id === review.id ? (
              <ReviewForm
                businessId={id!}
                review={review}
                onCancel={() => setEditingReview(null)}
              />
            ) : (
              <>
                <div className="review-header">
                  <strong>{review.user_name}</strong>
                  <StarRating rating={review.rating} size="sm" />
                  <span className="review-date">
                    {new Date(review.created_at).toLocaleDateString()}
                  </span>
                </div>
                <p className="review-body">{review.body}</p>
                {(user?.id === review.user_id || ['moderator', 'admin'].includes(role)) && (
                  <div className="review-actions">
                    <button className="btn-edit" onClick={() => setEditingReview(review)}>Edit</button>
                    <button className="btn-delete" onClick={() => handleDelete(review.id)}>Delete</button>
                  </div>
                )}
              </>
            )}
          </div>
        ))}
        {reviewsData?.reviews?.length === 0 && (
          <p className="no-reviews">No reviews yet. Be the first to review!</p>
        )}
      </div>
    </div>
  )
}

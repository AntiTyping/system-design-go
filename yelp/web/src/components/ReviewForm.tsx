import { useState, useEffect } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import api, { Review } from '../api/client'
import StarRating from './StarRating'

interface ReviewFormProps {
  businessId: string
  review?: Review
  onCancel?: () => void
}

export default function ReviewForm({ businessId, review, onCancel }: ReviewFormProps) {
  const [rating, setRating] = useState(review?.rating ?? 0)
  const [body, setBody] = useState(review?.body ?? '')
  const [error, setError] = useState('')
  const queryClient = useQueryClient()
  const isEdit = !!review

  useEffect(() => {
    if (review) {
      setRating(review.rating)
      setBody(review.body)
    }
  }, [review])

  const mutation = useMutation({
    mutationFn: () =>
      isEdit
        ? api.put(`/reviews/${review.id}`, { rating, body, business_id: businessId })
        : api.post(`/businesses/${businessId}/reviews`, { rating, body }),
    onSuccess: () => {
      if (!isEdit) {
        setRating(0)
        setBody('')
      }
      setError('')
      queryClient.invalidateQueries({ queryKey: ['reviews', businessId] })
      queryClient.invalidateQueries({ queryKey: ['business', businessId] })
      onCancel?.()
    },
    onError: (err: any) => {
      setError(err.response?.data?.error || `Failed to ${isEdit ? 'update' : 'submit'} review`)
    },
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (rating === 0) {
      setError('Please select a rating')
      return
    }
    if (!body.trim()) {
      setError('Please write a review')
      return
    }
    mutation.mutate()
  }

  return (
    <form onSubmit={handleSubmit} className="review-form">
      <h3>{isEdit ? 'Edit Review' : 'Write a Review'}</h3>
      {error && <p className="form-error">{error}</p>}
      <div className="review-form-rating">
        <span>Your rating:</span>
        <StarRating rating={rating} interactive onRate={setRating} size="lg" />
      </div>
      <textarea
        className="review-textarea"
        placeholder="Share your experience..."
        value={body}
        onChange={(e) => setBody(e.target.value)}
        rows={4}
      />
      <div className="review-form-buttons">
        <button type="submit" className="btn btn-primary" disabled={mutation.isPending}>
          {mutation.isPending ? (isEdit ? 'Updating...' : 'Submitting...') : (isEdit ? 'Update Review' : 'Submit Review')}
        </button>
        {isEdit && onCancel && (
          <button type="button" className="btn btn-cancel" onClick={onCancel}>
            Cancel
          </button>
        )}
      </div>
    </form>
  )
}

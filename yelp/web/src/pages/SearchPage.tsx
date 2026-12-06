import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import api, { SearchResult } from '../api/client'
import BusinessCard from '../components/BusinessCard'

export default function SearchPage() {
  const [searchParams] = useSearchParams()
  const q = searchParams.get('q') || ''
  const category = searchParams.get('category') || ''
  const page = parseInt(searchParams.get('page') || '1')

  const { data, isLoading, error } = useQuery({
    queryKey: ['search', q, category, page],
    queryFn: async () => {
      const params: Record<string, string | number> = { page, size: 20 }
      if (q) params.q = q
      if (category) params.category = category
      const { data } = await api.get<SearchResult>('/search', { params })
      return data
    },
  })

  return (
    <div className="search-page">
      <div className="search-header">
        <h1>
          {q && <>Results for &ldquo;{q}&rdquo;</>}
          {category && !q && <>Category: {category}</>}
          {!q && !category && <>All Businesses</>}
        </h1>
        {data && <p className="result-count">{data.total} results found</p>}
      </div>

      {isLoading && <p className="loading">Searching...</p>}
      {error && <p className="error-msg">Search failed. Please try again.</p>}

      {data && (
        <div className="business-grid">
          {data.businesses?.map((b) => (
            <BusinessCard key={b.id} business={b} />
          ))}
          {(!data.businesses || data.businesses.length === 0) && (
            <p className="no-results">No businesses found. Try a different search.</p>
          )}
        </div>
      )}
    </div>
  )
}

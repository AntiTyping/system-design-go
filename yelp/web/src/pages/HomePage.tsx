import { useQuery } from '@tanstack/react-query'
import api, { Business, Category } from '../api/client'
import SearchBar from '../components/SearchBar'
import BusinessCard from '../components/BusinessCard'
import { Link } from 'react-router-dom'

export default function HomePage() {
  const { data: businesses, isLoading } = useQuery({
    queryKey: ['businesses'],
    queryFn: async () => {
      const { data } = await api.get<{ businesses: Business[] }>('/businesses', { params: { page: 1, size: 8 } })
      return data.businesses
    },
  })

  const { data: categories } = useQuery({
    queryKey: ['categories'],
    queryFn: async () => {
      const { data } = await api.get<{ categories: Category[] }>('/categories')
      return data.categories
    },
  })

  return (
    <div className="home-page">
      <section className="hero">
        <h1>Find the Best Local Businesses</h1>
        <p className="hero-sub">Restaurants, bars, cafes, and more</p>
        <SearchBar large />
      </section>

      {categories && categories.length > 0 && (
        <section className="categories-section">
          <h2>Browse by Category</h2>
          <div className="categories-grid">
            {categories.map((cat) => (
              <Link
                key={cat.id}
                to={`/search?category=${cat.slug}`}
                className="category-pill"
              >
                {cat.name}
              </Link>
            ))}
          </div>
        </section>
      )}

      <section className="featured-section">
        <h2>Featured Businesses</h2>
        {isLoading ? (
          <p className="loading">Loading businesses...</p>
        ) : (
          <div className="business-grid">
            {businesses?.map((b) => (
              <BusinessCard key={b.id} business={b} />
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

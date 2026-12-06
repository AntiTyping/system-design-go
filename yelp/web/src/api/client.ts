import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export interface Business {
  id: string
  name: string
  description?: string
  address: string
  city: string
  state: string
  zip_code: string
  latitude: number
  longitude: number
  phone?: string
  website?: string
  price_range?: number
  avg_rating: number
  review_count: number
  categories?: string[]
}

export interface Review {
  id: string
  business_id: string
  user_id: string
  user_name: string
  rating: number
  body: string
  created_at: string
}

export interface SearchResult {
  businesses: Business[]
  total: number
  page: number
  size: number
}

export interface Suggestion {
  id: string
  name: string
}

export interface Category {
  id: number
  name: string
  slug: string
}

export interface AbilitiesResponse {
  abilities: Record<string, string[]>
  role: string
}

export interface AuthResponse {
  user: { id: string; email: string; name: string }
  token: string
}

export default api

import { useQuery } from '@tanstack/react-query'
import api, { AbilitiesResponse } from '../api/client'
import { useAuth } from '../context/AuthContext'

type Resource = 'Review' | 'Business' | 'Category' | 'User'
type Action = 'read' | 'create' | 'update' | 'delete'

interface UseAbilitiesReturn {
  can: (action: Action, resource: Resource) => boolean
  role: string
  isLoading: boolean
}

export function useAbilities(): UseAbilitiesReturn {
  const { user } = useAuth()

  const { data, isLoading } = useQuery({
    queryKey: ['abilities', user?.id ?? 'guest'],
    queryFn: async () => {
      const { data } = await api.get<AbilitiesResponse>('/abilities')
      return data
    },
    staleTime: 5 * 60 * 1000,
  })

  const can = (action: Action, resource: Resource): boolean => {
    if (!data) return false
    return data.abilities[resource]?.includes(action) ?? false
  }

  return {
    can,
    role: data?.role ?? 'guest',
    isLoading,
  }
}

import { ReactNode } from 'react'
import { useAbilities } from '../hooks/useAbilities'

type Action = 'read' | 'create' | 'update' | 'delete'
type Resource = 'Review' | 'Business' | 'Category' | 'User'

interface CanProps {
  action: Action
  resource: Resource
  children: ReactNode
  fallback?: ReactNode
}

export default function Can({ action, resource, children, fallback = null }: CanProps) {
  const { can } = useAbilities()
  return can(action, resource) ? <>{children}</> : <>{fallback}</>
}

import { useQuery } from '@tanstack/react-query'
import { apiGet } from './client'
import type { AuditEntry } from '../types'

interface AuditResponse {
  entries: AuditEntry[]
  total: number
}

export function useAuditLog(params: Record<string, string>) {
  const searchStr = new URLSearchParams(params).toString()

  return useQuery({
    queryKey: ['audit-log', params],
    queryFn: () =>
      apiGet<AuditResponse>(`/api/audit-log${searchStr ? `?${searchStr}` : ''}`),
  })
}

import { useQuery, useMutation, useQueryClient, keepPreviousData } from '@tanstack/react-query'
import { apiGet, apiPost, apiPut, apiPatch, apiDelete } from './client'
import type { Order, OrdersResponse } from '../types'

interface OrderResponse {
  order: Order
}

export function useOrders(params: Record<string, string>) {
  const searchStr = new URLSearchParams(params).toString()

  return useQuery({
    queryKey: ['orders', params],
    queryFn: () =>
      apiGet<OrdersResponse>(`/api/orders${searchStr ? `?${searchStr}` : ''}`),
    placeholderData: keepPreviousData,
  })
}

export function useOrder(id: number | null) {
  return useQuery({
    queryKey: ['order', id],
    queryFn: () => apiGet<OrderResponse>(`/api/orders/${id}`),
    enabled: id !== null && id !== undefined,
  })
}

export function useCreateOrder() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: Partial<Order>) =>
      apiPost<OrderResponse>('/api/orders', data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
  })
}

export function useUpdateOrder() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Order> }) =>
      apiPut<OrderResponse>(`/api/orders/${id}`, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
  })
}

export function useUpdateOrderStatus() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      apiPatch<OrderResponse>(`/api/orders/${id}/status`, { status }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
      void queryClient.invalidateQueries({ queryKey: ['order'] })
    },
  })
}

export function useDeleteOrder() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => apiDelete<void>(`/api/orders/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
  })
}

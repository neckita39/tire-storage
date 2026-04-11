import { createContext, useContext } from 'react'
import { Navigate, Outlet } from 'react-router-dom'
import { useMe } from '../api/auth'
import type { User } from '../types'

interface AuthContextValue {
  user: User
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within ProtectedRoute')
  }
  return ctx
}

export function ProtectedRoute() {
  const { data, isLoading, isError } = useMe()

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-stone-50">
        <div className="text-stone-400 text-lg">Загрузка...</div>
      </div>
    )
  }

  if (isError || !data?.user) {
    return <Navigate to="/login" replace />
  }

  return (
    <AuthContext value={{ user: data.user }}>
      <Outlet />
    </AuthContext>
  )
}

export function SuperAdminRoute() {
  const { user } = useAuth()

  if (user.role !== 'super_admin') {
    return <Navigate to="/orders" replace />
  }

  return <Outlet />
}

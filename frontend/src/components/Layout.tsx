import { useState } from 'react'
import { Outlet } from 'react-router-dom'
import Sidebar from './Sidebar'
import { ToastProvider } from './Toast'
import { useAuth } from '../hooks/useAuth'

export default function Layout() {
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const { user } = useAuth()

  return (
    <ToastProvider>
      <div className="min-h-screen bg-stone-50">
        {/* Desktop sidebar */}
        <div className="hidden md:fixed md:inset-y-0 md:flex md:w-60 md:flex-col z-30">
          <Sidebar />
        </div>

        {/* Mobile top bar */}
        <div className="md:hidden sticky top-0 z-20 flex items-center gap-3 bg-white border-b border-stone-200 px-4 py-3">
          <button
            type="button"
            onClick={() => setSidebarOpen(true)}
            className="text-stone-600 hover:text-stone-900"
            aria-label="Меню"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="w-6 h-6">
              <path d="M3 12h18M3 6h18M3 18h18" />
            </svg>
          </button>
          <span className="font-bold text-stone-900 text-sm">Хранение шин</span>
          <span className="ml-auto text-xs text-stone-500">{user.username}</span>
        </div>

        {/* Mobile sidebar overlay */}
        {sidebarOpen && (
          <div className="fixed inset-0 z-40 md:hidden">
            <div className="fixed inset-0 bg-black/30" onClick={() => setSidebarOpen(false)} />
            <div className="fixed inset-y-0 left-0 w-60 z-50">
              <Sidebar onClose={() => setSidebarOpen(false)} />
            </div>
          </div>
        )}

        {/* Main content */}
        <main className="md:ml-60 min-h-screen">
          <Outlet />
        </main>
      </div>
    </ToastProvider>
  )
}

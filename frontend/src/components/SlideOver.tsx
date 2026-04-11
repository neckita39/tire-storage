import { useEffect, type ReactNode } from 'react'

interface SlideOverProps {
  open: boolean
  onClose: () => void
  onMinimize?: () => void
  title: string
  children: ReactNode
  footer?: ReactNode
}

export default function SlideOver({ open, onClose, onMinimize, title, children, footer }: SlideOverProps) {
  useEffect(() => {
    if (!open) return

    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape') onClose()
    }

    document.addEventListener('keydown', handleKeyDown)
    document.body.style.overflow = 'hidden'

    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      document.body.style.overflow = ''
    }
  }, [open, onClose])

  return (
    <div
      className={`fixed inset-0 z-40 transition-opacity duration-300 ${
        open ? 'opacity-100 pointer-events-auto' : 'opacity-0 pointer-events-none'
      }`}
    >
      {/* Backdrop */}
      <div
        className={`fixed inset-0 bg-black/30 transition-opacity duration-300 ${
          open ? 'opacity-100' : 'opacity-0'
        }`}
        onClick={onClose}
      />

      {/* Panel */}
      <div
        className={`fixed inset-y-0 right-0 w-full max-w-2xl bg-white shadow-xl flex flex-col transition-transform duration-300 ease-out ${
          open ? 'translate-x-0' : 'translate-x-full'
        }`}
      >
        {/* Left-side tab (Bitrix-style "ear") */}
        <div className="absolute left-0 top-4 -translate-x-full flex flex-col gap-1">
          {/* Close tab */}
          <button
            type="button"
            onClick={onClose}
            className="bg-white border border-r-0 border-stone-300 rounded-l-lg px-2 py-3 shadow-md hover:bg-stone-50 transition-colors cursor-pointer group"
            aria-label="Закрыть"
            title="Закрыть"
          >
            <svg className="w-4 h-4 text-stone-400 group-hover:text-stone-700 transition-colors" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
          {/* Minimize tab */}
          {onMinimize && (
            <button
              type="button"
              onClick={onMinimize}
              className="bg-white border border-r-0 border-stone-300 rounded-l-lg px-2 py-3 shadow-md hover:bg-amber-50 transition-colors cursor-pointer group"
              aria-label="Свернуть"
              title="Свернуть"
            >
              <svg className="w-4 h-4 text-stone-400 group-hover:text-amber-600 transition-colors" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
              </svg>
            </button>
          )}
        </div>

        {/* Header */}
        <div className="flex items-center justify-between px-6 py-4 border-b border-stone-200">
          <h2 className="text-lg font-semibold text-stone-900">{title}</h2>
        </div>

        {/* Body (scrollable) */}
        <div className="flex-1 overflow-y-auto px-6 py-4">
          {children}
        </div>

        {/* Footer (sticky) */}
        {footer && (
          <div className="border-t border-stone-200 px-6 py-4 bg-white">
            {footer}
          </div>
        )}
      </div>
    </div>
  )
}

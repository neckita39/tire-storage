import { useEffect, useRef, useState, type ReactNode } from 'react'

interface SlideOverProps {
  open: boolean
  onClose: () => void
  onMinimize?: () => void
  title: string
  children: ReactNode
  footer?: ReactNode
}

const ANIM_MS = 300

export default function SlideOver({ open, onClose, onMinimize, title, children, footer }: SlideOverProps) {
  const [render, setRender] = useState(false)
  const [visible, setVisible] = useState(false)
  const closing = useRef(false)

  useEffect(() => {
    if (open) {
      closing.current = false
      setRender(true)
      // Next frame: trigger slide-in
      requestAnimationFrame(() => requestAnimationFrame(() => setVisible(true)))
    } else if (render && !closing.current) {
      // Start close animation
      closing.current = true
      setVisible(false)
      setTimeout(() => {
        setRender(false)
        closing.current = false
      }, ANIM_MS)
    }
  }, [open, render])

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', onKey)
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = ''
    }
  }, [open, onClose])

  if (!render) return null

  return (
    <div className="fixed inset-0 z-40">
      {/* Backdrop */}
      <div
        className={`fixed inset-0 bg-black transition-opacity duration-300 ${visible ? 'opacity-30' : 'opacity-0'}`}
        onClick={onClose}
      />

      {/* Panel */}
      <div
        className={`fixed inset-y-0 right-0 w-full max-w-2xl bg-white shadow-2xl flex flex-col transition-transform duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] ${
          visible ? 'translate-x-0' : 'translate-x-full'
        }`}
      >
        {/* Left tabs (Bitrix-style) */}
        <div className="absolute left-0 top-4 -translate-x-full flex flex-col gap-1">
          <button
            type="button"
            onClick={onClose}
            className="bg-white border border-r-0 border-stone-300 rounded-l-lg px-2 py-3 shadow-md hover:bg-stone-50 transition-colors cursor-pointer group"
            title="Закрыть"
          >
            <svg className="w-4 h-4 text-stone-400 group-hover:text-stone-700 transition-colors" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
          {onMinimize && (
            <button
              type="button"
              onClick={onMinimize}
              className="bg-white border border-r-0 border-stone-300 rounded-l-lg px-2 py-3 shadow-md hover:bg-amber-50 transition-colors cursor-pointer group"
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
          <button
            type="button"
            onClick={onClose}
            className="text-stone-400 hover:text-stone-600 transition-colors cursor-pointer"
          >
            <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {/* Body */}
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

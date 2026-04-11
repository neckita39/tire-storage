import { useState, useEffect } from 'react'

export interface MinimizedItem {
  id: number
  label: string // начало ФИО клиента
}

const STORAGE_KEY = 'tire_minimized_sliders'

function loadItems(): MinimizedItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : []
  } catch {
    return []
  }
}

function saveItems(items: MinimizedItem[]) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
}

export function useMinimized() {
  const [items, setItems] = useState<MinimizedItem[]>(loadItems)

  useEffect(() => {
    saveItems(items)
  }, [items])

  function minimize(id: number, label: string) {
    setItems((prev) => {
      if (prev.some((i) => i.id === id)) return prev
      return [...prev, { id, label }]
    })
  }

  function restore(id: number) {
    setItems((prev) => prev.filter((i) => i.id !== id))
    return id
  }

  function remove(id: number) {
    setItems((prev) => prev.filter((i) => i.id !== id))
  }

  function clearAll() {
    setItems([])
  }

  return { items, minimize, restore, remove, clearAll }
}

interface MinimizedPanelProps {
  items: MinimizedItem[]
  onRestore: (id: number) => void
  onRemove: (id: number) => void
  onClearAll: () => void
}

export default function MinimizedPanel({ items, onRestore, onRemove, onClearAll }: MinimizedPanelProps) {
  if (items.length === 0) return null

  return (
    <div className="fixed bottom-0 left-0 right-0 z-30 lg:left-60">
      <div className="bg-white border-t border-stone-200 shadow-lg px-4 py-2 flex items-center gap-2 overflow-x-auto">
        <span className="text-xs text-stone-400 flex-shrink-0">Свёрнутые:</span>

        {items.map((item) => (
          <div
            key={item.id}
            className="flex items-center gap-1 bg-amber-50 border border-amber-200 rounded-lg px-3 py-1.5 flex-shrink-0 group cursor-pointer hover:bg-amber-100 transition-colors"
            onClick={() => onRestore(item.id)}
          >
            <span className="text-sm text-amber-800 font-medium max-w-[120px] truncate">
              №{item.id} {item.label}
            </span>
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation()
                onRemove(item.id)
              }}
              className="text-amber-400 hover:text-red-500 transition-colors ml-1"
              title="Убрать"
            >
              <svg className="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        ))}

        <button
          type="button"
          onClick={onClearAll}
          className="text-xs text-stone-400 hover:text-red-500 transition-colors flex-shrink-0 ml-2"
          title="Очистить все"
        >
          Очистить все
        </button>
      </div>
    </div>
  )
}

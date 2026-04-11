import { useState, useMemo, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useAuditLog } from '../api/audit'
import { useUsers } from '../api/users'
import Badge from '../components/Badge'

/* ────────── helpers ────────── */

function actionBadge(action: string) {
  const lower = action.toLowerCase()
  if (lower.includes('создан') || lower.includes('create')) {
    return <Badge variant="green">{action}</Badge>
  }
  if (lower.includes('изменен') || lower.includes('update') || lower.includes('обновлен')) {
    return <Badge variant="amber">{action}</Badge>
  }
  if (lower.includes('вход') || lower.includes('login_success') || lower === 'login') {
    return <Badge variant="blue">{action}</Badge>
  }
  if (lower.includes('неудач') || lower.includes('login_fail') || lower.includes('failed')) {
    return <Badge variant="red">{action}</Badge>
  }
  if (lower.includes('печать') || lower.includes('print')) {
    return <Badge variant="purple">{action}</Badge>
  }
  if (lower.includes('удал') || lower.includes('delete')) {
    return <Badge variant="red">{action}</Badge>
  }
  if (lower.includes('выход') || lower.includes('logout')) {
    return <Badge variant="gray">{action}</Badge>
  }
  if (lower.includes('выда') || lower.includes('return') || lower.includes('status')) {
    return <Badge variant="amber">{action}</Badge>
  }
  return <Badge variant="gray">{action}</Badge>
}

function formatDateTime(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/* ────────── Pagination (same style as OrdersPage) ────────── */

interface PaginationProps {
  page: number
  pageSize: number
  total: number
  onPageChange: (p: number) => void
}

function Pagination({ page, pageSize, total, onPageChange }: PaginationProps) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)

  return (
    <div className="flex flex-wrap items-center justify-between gap-4 py-3 text-sm text-stone-600">
      <span>
        {from}-{to} из {total}
      </span>
      <div className="flex gap-1">
        <button
          onClick={() => onPageChange(page - 1)}
          disabled={page <= 1}
          className="px-2 py-1 rounded hover:bg-stone-100 disabled:opacity-30 disabled:cursor-not-allowed"
        >
          &laquo;
        </button>
        {Array.from({ length: Math.min(totalPages, 7) }, (_, i) => {
          let p: number
          if (totalPages <= 7) {
            p = i + 1
          } else if (page <= 4) {
            p = i + 1
          } else if (page >= totalPages - 3) {
            p = totalPages - 6 + i
          } else {
            p = page - 3 + i
          }
          return (
            <button
              key={p}
              onClick={() => onPageChange(p)}
              className={`px-2.5 py-1 rounded text-sm ${
                p === page
                  ? 'bg-amber-600 text-white font-medium'
                  : 'hover:bg-stone-100'
              }`}
            >
              {p}
            </button>
          )
        })}
        <button
          onClick={() => onPageChange(page + 1)}
          disabled={page >= totalPages}
          className="px-2 py-1 rounded hover:bg-stone-100 disabled:opacity-30 disabled:cursor-not-allowed"
        >
          &raquo;
        </button>
      </div>
    </div>
  )
}

/* ────────── AuditPage ────────── */

const ACTIONS = [
  { value: '', label: 'Все действия' },
  { value: 'login', label: 'Вход' },
  { value: 'login_failed', label: 'Неудачный вход' },
  { value: 'logout', label: 'Выход' },
  { value: 'order_created', label: 'Создание записи' },
  { value: 'order_updated', label: 'Изменение записи' },
  { value: 'order_deleted', label: 'Удаление записи' },
  { value: 'order_returned', label: 'Выдача шин' },
  { value: 'order_printed', label: 'Печать' },
  { value: 'user_created', label: 'Создание пользователя' },
  { value: 'user_updated', label: 'Изменение пользователя' },
  { value: 'settings_updated', label: 'Изменение настроек' },
]

export default function AuditPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { data: usersData } = useUsers()

  const [dateFrom, setDateFrom] = useState(searchParams.get('date_from') || '')
  const [dateTo, setDateTo] = useState(searchParams.get('date_to') || '')
  const [userId, setUserId] = useState(searchParams.get('user_id') || '')
  const [action, setAction] = useState(searchParams.get('action') || '')

  const page = Number(searchParams.get('page')) || 1
  const pageSize = 50

  const queryParams = useMemo(() => {
    const p: Record<string, string> = {}
    if (dateFrom) p.date_from = dateFrom
    if (dateTo) p.date_to = dateTo
    if (userId) p.user_id = userId
    if (action) p.action = action
    p.page = String(page)
    p.page_size = String(pageSize)
    return p
  }, [dateFrom, dateTo, userId, action, page])

  const { data, isLoading } = useAuditLog(queryParams)

  const handleApply = useCallback(() => {
    const next = new URLSearchParams()
    if (dateFrom) next.set('date_from', dateFrom)
    if (dateTo) next.set('date_to', dateTo)
    if (userId) next.set('user_id', userId)
    if (action) next.set('action', action)
    setSearchParams(next)
  }, [dateFrom, dateTo, userId, action, setSearchParams])

  function handlePageChange(p: number) {
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev)
      next.set('page', String(p))
      return next
    })
  }

  return (
    <div className="p-4 md:p-6 max-w-7xl mx-auto">
      <h1 className="text-2xl font-bold text-stone-900 mb-6">Журнал действий</h1>

      {/* Filters */}
      <div className="bg-white rounded-xl border border-stone-200 p-4 mb-4">
        <div className="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-5 gap-3">
          <div>
            <label className="block text-xs font-medium text-stone-500 mb-1">Дата от</label>
            <input
              type="date"
              value={dateFrom}
              onChange={(e) => setDateFrom(e.target.value)}
              className="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-stone-500 mb-1">Дата до</label>
            <input
              type="date"
              value={dateTo}
              onChange={(e) => setDateTo(e.target.value)}
              className="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-stone-500 mb-1">Пользователь</label>
            <select
              value={userId}
              onChange={(e) => setUserId(e.target.value)}
              className="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            >
              <option value="">Все</option>
              {usersData?.users?.map((u) => (
                <option key={u.id} value={String(u.id)}>
                  {u.username}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label className="block text-xs font-medium text-stone-500 mb-1">Действие</label>
            <select
              value={action}
              onChange={(e) => setAction(e.target.value)}
              className="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            >
              {ACTIONS.map((a) => (
                <option key={a.value} value={a.value}>
                  {a.label}
                </option>
              ))}
            </select>
          </div>
          <div className="flex items-end">
            <button
              type="button"
              onClick={handleApply}
              className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 transition-colors text-sm w-full"
            >
              Применить
            </button>
          </div>
        </div>
      </div>

      {/* Table */}
      <div className="bg-white rounded-xl border border-stone-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-stone-50 border-b border-stone-200">
                <th className="text-left px-4 py-3 font-medium text-stone-500">Дата/время</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Пользователь</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Действие</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Описание</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">IP</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-stone-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="text-center py-12 text-stone-400">
                    Загрузка...
                  </td>
                </tr>
              ) : !data?.entries?.length ? (
                <tr>
                  <td colSpan={5} className="text-center py-12 text-stone-400">
                    Записи не найдены
                  </td>
                </tr>
              ) : (
                data.entries.map((entry) => (
                  <tr key={entry.id} className="hover:bg-stone-50 transition-colors">
                    <td className="px-4 py-3 text-stone-600 whitespace-nowrap">
                      {formatDateTime(entry.created_at)}
                    </td>
                    <td className="px-4 py-3 text-stone-900">{entry.username || '---'}</td>
                    <td className="px-4 py-3">{actionBadge(entry.action)}</td>
                    <td className="px-4 py-3 text-stone-600 max-w-md truncate">{entry.details}</td>
                    <td className="px-4 py-3 text-stone-500 font-mono text-xs">{entry.ip_address}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {data && data.total > 0 && (
          <div className="border-t border-stone-200 px-4">
            <Pagination
              page={page}
              pageSize={pageSize}
              total={data.total}
              onPageChange={handlePageChange}
            />
          </div>
        )}
      </div>
    </div>
  )
}

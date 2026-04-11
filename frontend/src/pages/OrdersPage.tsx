import { useState, useMemo, useCallback, useEffect, useRef, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useOrders, useCreateOrder, useUpdateOrder, useUpdateOrderStatus, useDeleteOrder } from '../api/orders'
import { ApiRequestError } from '../api/client'
import SlideOver from '../components/SlideOver'
import Badge from '../components/Badge'
import FormField from '../components/FormField'
import PhoneInput from '../components/PhoneInput'
import ConfirmDialog from '../components/ConfirmDialog'
import { useToast } from '../components/Toast'
import type { Order } from '../types'

/* ────────── helpers ────────── */

function seasonLabel(s: string): string {
  switch (s) {
    case 'winter': return 'Зимняя'
    case 'summer': return 'Летняя'
    case 'allseason': return 'Всесезонная'
    default: return ''
  }
}

function formatDate(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleDateString('ru-RU')
}

/* ────────── OrderForm ────────── */

interface OrderFormData {
  client_name: string
  client_phone: string
  client_address: string
  car_plate: string
  tire_name: string
  quantity: number
  with_rims: boolean
  seasonality: '' | 'winter' | 'summer' | 'allseason'
  received_date: string
  storage_until: string
  price: string
  tire_condition: string
  notes: string
  consent_given: boolean
}

function emptyFormData(): OrderFormData {
  return {
    client_name: '',
    client_phone: '',
    client_address: '',
    car_plate: '',
    tire_name: '',
    quantity: 4,
    with_rims: false,
    seasonality: '',
    received_date: new Date().toISOString().slice(0, 10),
    storage_until: '',
    price: '',
    tire_condition: '',
    notes: '',
    consent_given: false,
  }
}

function orderToFormData(order: Order): OrderFormData {
  return {
    client_name: order.client_name,
    client_phone: order.client_phone,
    client_address: order.client_address,
    car_plate: order.car_plate,
    tire_name: order.tire_name,
    quantity: order.quantity,
    with_rims: order.with_rims,
    seasonality: order.seasonality,
    received_date: order.received_date ? order.received_date.slice(0, 10) : '',
    storage_until: order.storage_until ? order.storage_until.slice(0, 10) : '',
    price: order.price != null ? String(order.price) : '',
    tire_condition: order.tire_condition,
    notes: order.notes,
    consent_given: order.consent_given,
  }
}

function formDataToPayload(fd: OrderFormData) {
  return {
    client_name: fd.client_name,
    client_phone: fd.client_phone,
    client_address: fd.client_address,
    car_plate: fd.car_plate,
    tire_name: fd.tire_name,
    quantity: fd.quantity,
    with_rims: fd.with_rims,
    seasonality: fd.seasonality,
    received_date: fd.received_date,
    storage_until: fd.storage_until || null,
    price: fd.price ? Number(fd.price) : null,
    tire_condition: fd.tire_condition,
    notes: fd.notes,
    consent_given: fd.consent_given,
  }
}

interface OrderFormProps {
  order: Order | null
  onClose: () => void
}

function OrderForm({ order, onClose }: OrderFormProps) {
  const isEdit = order !== null
  const [form, setForm] = useState<OrderFormData>(
    isEdit ? orderToFormData(order) : emptyFormData(),
  )
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [generalError, setGeneralError] = useState('')
  const [confirmDelete, setConfirmDelete] = useState(false)

  const createMutation = useCreateOrder()
  const updateMutation = useUpdateOrder()
  const statusMutation = useUpdateOrderStatus()
  const deleteMutation = useDeleteOrder()
  const { toast } = useToast()

  const isSaving = createMutation.isPending || updateMutation.isPending

  function setField<K extends keyof OrderFormData>(key: K, value: OrderFormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }))
    setFieldErrors((prev) => {
      if (prev[key]) {
        const next = { ...prev }
        delete next[key]
        return next
      }
      return prev
    })
  }

  function handleSubmit(e: FormEvent, andPrint = false) {
    e.preventDefault()
    setGeneralError('')
    setFieldErrors({})

    const payload = formDataToPayload(form)

    const onSuccess = (data: { order: Order }) => {
      toast(isEdit ? 'Запись обновлена' : 'Запись создана')
      if (andPrint) {
        window.open(`/orders/${data.order.id}/print`, '_blank')
      }
      onClose()
    }

    const onError = (err: Error) => {
      if (err instanceof ApiRequestError) {
        setGeneralError(err.message)
        if (err.fields) setFieldErrors(err.fields)
      } else {
        setGeneralError('Ошибка сервера')
      }
    }

    if (isEdit) {
      updateMutation.mutate({ id: order.id, data: payload }, { onSuccess, onError })
    } else {
      createMutation.mutate(payload, { onSuccess, onError })
    }
  }

  function handleReturn() {
    if (!order) return
    statusMutation.mutate(
      { id: order.id, status: 'returned' },
      {
        onSuccess: () => {
          toast('Шины выданы клиенту')
          onClose()
        },
        onError: (err) => {
          if (err instanceof ApiRequestError) {
            setGeneralError(err.message)
          }
        },
      },
    )
  }

  function handleDelete() {
    if (!order) return
    deleteMutation.mutate(order.id, {
      onSuccess: () => {
        toast('Запись удалена')
        onClose()
      },
      onError: (err) => {
        if (err instanceof ApiRequestError) {
          setGeneralError(err.message)
        }
      },
    })
  }

  const footer = (
    <div className="flex flex-wrap items-center gap-3">
      <button
        type="submit"
        form="order-form"
        disabled={isSaving}
        className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 disabled:opacity-50 transition-colors text-sm"
      >
        Сохранить
      </button>
      <button
        type="button"
        disabled={isSaving}
        onClick={(e) => handleSubmit(e as unknown as FormEvent, true)}
        className="bg-stone-800 text-white font-medium px-4 py-2 rounded-lg hover:bg-stone-900 disabled:opacity-50 transition-colors text-sm"
      >
        Сохранить и печатать
      </button>
      <button
        type="button"
        onClick={onClose}
        className="text-sm text-stone-500 hover:text-stone-700 transition-colors px-3 py-2"
      >
        Отмена
      </button>
      {isEdit && order.status === 'stored' && (
        <button
          type="button"
          onClick={handleReturn}
          disabled={statusMutation.isPending}
          className="ml-auto bg-green-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-green-700 disabled:opacity-50 transition-colors text-sm"
        >
          Выдать
        </button>
      )}
    </div>
  )

  return (
    <>
      <SlideOver
        open
        onClose={onClose}
        title={isEdit ? `Запись #${order.id}` : 'Новая запись'}
        footer={footer}
      >
        {generalError && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
            {generalError}
          </div>
        )}

        <form id="order-form" onSubmit={handleSubmit} className="space-y-6">
          {/* Client info */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <FormField
              label="ФИО клиента"
              name="client_name"
              required
              value={form.client_name}
              onChange={(e) => setField('client_name', e.currentTarget.value)}
              error={fieldErrors.client_name}
              placeholder="Иванов Иван Иванович"
            />
            <PhoneInput
              label="Телефон"
              name="client_phone"
              required
              value={form.client_phone}
              onChange={(v) => setField('client_phone', v)}
              error={fieldErrors.client_phone}
            />
            <FormField
              label="Адрес"
              name="client_address"
              value={form.client_address}
              onChange={(e) => setField('client_address', e.currentTarget.value)}
              error={fieldErrors.client_address}
            />
            <FormField
              label="Номер авто"
              name="car_plate"
              required
              value={form.car_plate}
              onChange={(e) => setField('car_plate', e.currentTarget.value.toUpperCase())}
              error={fieldErrors.car_plate}
              placeholder="А000АА 00"
              className="font-mono"
            />
          </div>

          {/* Tire info */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <FormField
              label="Название шин"
              name="tire_name"
              required
              value={form.tire_name}
              onChange={(e) => setField('tire_name', e.currentTarget.value)}
              error={fieldErrors.tire_name}
              placeholder="Bridgestone Blizzak 205/55 R16"
            />
            <FormField
              label="Количество"
              name="quantity"
              type="number"
              min={1}
              max={20}
              required
              value={String(form.quantity)}
              onChange={(e) => setField('quantity', Number(e.currentTarget.value))}
              error={fieldErrors.quantity}
            />
            <div>
              <label className="block text-sm font-medium text-stone-700 mb-1">С дисками</label>
              <label className="flex items-center gap-2 mt-1.5">
                <input
                  type="checkbox"
                  checked={form.with_rims}
                  onChange={(e) => setField('with_rims', e.target.checked)}
                  className="rounded border-stone-300 text-amber-600 focus:ring-amber-500"
                />
                <span className="text-sm text-stone-600">Да, с дисками</span>
              </label>
            </div>
            <div>
              <label htmlFor="seasonality" className="block text-sm font-medium text-stone-700 mb-1">
                Сезонность
              </label>
              <select
                id="seasonality"
                value={form.seasonality}
                onChange={(e) => setField('seasonality', e.target.value as OrderFormData['seasonality'])}
                className="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500 focus:border-amber-500"
              >
                <option value="">Не указана</option>
                <option value="winter">Зимняя</option>
                <option value="summer">Летняя</option>
                <option value="allseason">Всесезонная</option>
              </select>
              {fieldErrors.seasonality && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.seasonality}</p>
              )}
            </div>
            <FormField
              label="Дата приёма"
              name="received_date"
              type="date"
              required
              value={form.received_date}
              onChange={(e) => setField('received_date', e.currentTarget.value)}
              error={fieldErrors.received_date}
            />
            <FormField
              label="Срок хранения до"
              name="storage_until"
              type="date"
              value={form.storage_until}
              onChange={(e) => setField('storage_until', e.currentTarget.value)}
              error={fieldErrors.storage_until}
            />
            <FormField
              label="Стоимость"
              name="price"
              type="number"
              min={0}
              step="0.01"
              value={form.price}
              onChange={(e) => setField('price', e.currentTarget.value)}
              error={fieldErrors.price}
              placeholder="0.00"
            />
            <FormField
              label="Состояние / дефекты"
              name="tire_condition"
              value={form.tire_condition}
              onChange={(e) => setField('tire_condition', e.currentTarget.value)}
              error={fieldErrors.tire_condition}
            />
          </div>

          {/* Notes */}
          <FormField
            label="Примечания"
            name="notes"
            multiline
            value={form.notes}
            onChange={(e) => setField('notes', e.currentTarget.value)}
            error={fieldErrors.notes}
          />

          {/* Consent */}
          {!isEdit && (
            <label className="flex items-start gap-2">
              <input
                type="checkbox"
                checked={form.consent_given}
                onChange={(e) => setField('consent_given', e.target.checked)}
                className="mt-0.5 rounded border-stone-300 text-amber-600 focus:ring-amber-500"
              />
              <span className="text-sm text-stone-600">
                Клиент согласен на обработку персональных данных
              </span>
            </label>
          )}
        </form>

        {/* Delete */}
        {isEdit && (
          <div className="mt-8 pt-4 border-t border-stone-200">
            <button
              type="button"
              onClick={() => setConfirmDelete(true)}
              className="text-sm text-red-600 hover:text-red-800 transition-colors"
            >
              Удалить запись
            </button>
          </div>
        )}
      </SlideOver>

      <ConfirmDialog
        open={confirmDelete}
        onClose={() => setConfirmDelete(false)}
        onConfirm={handleDelete}
        title="Удалить запись?"
        message={`Запись #${order?.id} будет удалена безвозвратно.`}
      />
    </>
  )
}

/* ────────── Pagination ────────── */

interface PaginationProps {
  page: number
  pageSize: number
  total: number
  onPageChange: (p: number) => void
  onPageSizeChange: (s: number) => void
}

function Pagination({ page, pageSize, total, onPageChange, onPageSizeChange }: PaginationProps) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)

  return (
    <div className="flex flex-wrap items-center justify-between gap-4 py-3 text-sm text-stone-600">
      <div className="flex items-center gap-2">
        <span>На странице:</span>
        {[20, 50, 100].map((size) => (
          <button
            key={size}
            onClick={() => onPageSizeChange(size)}
            className={`px-2 py-1 rounded ${
              pageSize === size
                ? 'bg-amber-100 text-amber-800 font-medium'
                : 'hover:bg-stone-100'
            }`}
          >
            {size}
          </button>
        ))}
      </div>

      <div className="flex items-center gap-2">
        <span>
          {from}-{to} из {total}
        </span>
        <div className="flex gap-1 ml-2">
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
    </div>
  )
}

/* ────────── OrdersPage ────────── */

export default function OrdersPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [slideOrder, setSlideOrder] = useState<Order | null | 'new'>(null)
  const { toast } = useToast()

  // Read params
  const search = searchParams.get('search') || ''
  const orderId = searchParams.get('order_id') || ''
  const clientName = searchParams.get('client_name') || ''
  const clientPhone = searchParams.get('client_phone') || ''
  const carPlate = searchParams.get('car_plate') || ''
  const status = searchParams.get('status') || ''
  const seasonality = searchParams.get('seasonality') || ''
  const page = Number(searchParams.get('page')) || 1
  const pageSize = Number(searchParams.get('page_size')) || 20

  // Debounced search
  const searchRef = useRef(search)
  const [debouncedSearch, setDebouncedSearch] = useState(search)
  const debounceTimer = useRef<ReturnType<typeof setTimeout>>(null)

  useEffect(() => {
    searchRef.current = search
    if (debounceTimer.current) clearTimeout(debounceTimer.current)
    debounceTimer.current = setTimeout(() => {
      setDebouncedSearch(searchRef.current)
    }, 300)
    return () => {
      if (debounceTimer.current) clearTimeout(debounceTimer.current)
    }
  }, [search])

  // Build query params
  const queryParams = useMemo(() => {
    const p: Record<string, string> = {}
    if (debouncedSearch) p.search = debouncedSearch
    if (orderId) p.order_id = orderId
    if (clientName) p.client_name = clientName
    if (clientPhone) p.client_phone = clientPhone
    if (carPlate) p.car_plate = carPlate
    if (status) p.status = status
    if (seasonality) p.seasonality = seasonality
    p.page = String(page)
    p.page_size = String(pageSize)
    return p
  }, [debouncedSearch, orderId, clientName, clientPhone, carPlate, status, seasonality, page, pageSize])

  const { data, isLoading } = useOrders(queryParams)

  const setParam = useCallback(
    (key: string, value: string) => {
      setSearchParams((prev) => {
        const next = new URLSearchParams(prev)
        if (value) {
          next.set(key, value)
        } else {
          next.delete(key)
        }
        // Reset page when filters change
        if (key !== 'page' && key !== 'page_size') {
          next.delete('page')
        }
        return next
      })
    },
    [setSearchParams],
  )

  function resetFilters() {
    setSearchParams({})
  }

  function handlePageChange(p: number) {
    setParam('page', String(p))
  }

  function handlePageSizeChange(s: number) {
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev)
      next.set('page_size', String(s))
      next.delete('page')
      return next
    })
  }

  function handlePrint(e: React.MouseEvent, orderId: number) {
    e.stopPropagation()
    window.open(`/orders/${orderId}/print`, '_blank')
  }

  // Show filters row
  const [showFilters, setShowFilters] = useState(
    !!(orderId || clientName || clientPhone || carPlate || status || seasonality),
  )

  void toast // ensure toast is used in scope for OrderForm

  return (
    <div className="p-4 md:p-6 max-w-7xl mx-auto">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-2xl font-bold text-stone-900">Записи</h1>
          {data && (
            <div className="flex gap-4 mt-1 text-sm text-stone-500">
              <span>Всего: {data.total}</span>
              <span>На хранении: {data.stored}</span>
              <span>Выдано: {data.returned}</span>
            </div>
          )}
        </div>
        <button
          type="button"
          onClick={() => setSlideOrder('new')}
          className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 transition-colors text-sm"
        >
          + Новая запись
        </button>
      </div>

      {/* Search */}
      <div className="bg-white rounded-xl border border-stone-200 p-4 mb-4">
        <div className="flex gap-3">
          <input
            type="text"
            value={search}
            onChange={(e) => setParam('search', e.target.value)}
            placeholder="Поиск по ФИО, телефону, номеру авто, названию шин..."
            className="flex-1 rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500 focus:border-amber-500"
          />
          <button
            type="button"
            onClick={() => setShowFilters(!showFilters)}
            className="text-sm text-stone-500 hover:text-stone-700 px-3 py-2 rounded-lg hover:bg-stone-50 transition-colors whitespace-nowrap"
          >
            {showFilters ? 'Скрыть фильтры' : 'Фильтры'}
          </button>
        </div>

        {showFilters && (
          <div className="mt-4 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-6 gap-3">
            <input
              type="text"
              value={orderId}
              onChange={(e) => setParam('order_id', e.target.value)}
              placeholder="N заявки"
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <input
              type="text"
              value={clientName}
              onChange={(e) => setParam('client_name', e.target.value)}
              placeholder="ФИО"
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <input
              type="text"
              value={clientPhone}
              onChange={(e) => setParam('client_phone', e.target.value)}
              placeholder="Телефон"
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <input
              type="text"
              value={carPlate}
              onChange={(e) => setParam('car_plate', e.target.value)}
              placeholder="Номер авто"
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <select
              value={status}
              onChange={(e) => setParam('status', e.target.value)}
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            >
              <option value="">Все статусы</option>
              <option value="stored">На хранении</option>
              <option value="returned">Выдано</option>
            </select>
            <select
              value={seasonality}
              onChange={(e) => setParam('seasonality', e.target.value)}
              className="rounded-lg border border-stone-300 px-3 py-2 text-sm text-stone-900 focus:outline-none focus:ring-2 focus:ring-amber-500"
            >
              <option value="">Все сезоны</option>
              <option value="winter">Зимняя</option>
              <option value="summer">Летняя</option>
              <option value="allseason">Всесезонная</option>
            </select>
          </div>
        )}

        {showFilters && (
          <div className="mt-3 flex items-center gap-3">
            <button
              type="button"
              onClick={() => {
                /* filters are live, this is just for clarity */
              }}
              className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 transition-colors text-sm"
            >
              Найти
            </button>
            <button
              type="button"
              onClick={resetFilters}
              className="text-sm text-stone-500 hover:text-stone-700 transition-colors"
            >
              Сбросить
            </button>
          </div>
        )}
      </div>

      {/* Table */}
      <div className="bg-white rounded-xl border border-stone-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-stone-50 border-b border-stone-200">
                <th className="text-left px-4 py-3 font-medium text-stone-500">N</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Клиент</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Авто</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Шины</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Шт.</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Дата</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Статус</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-stone-100">
              {isLoading ? (
                <tr>
                  <td colSpan={8} className="text-center py-12 text-stone-400">
                    Загрузка...
                  </td>
                </tr>
              ) : !data?.orders?.length ? (
                <tr>
                  <td colSpan={8} className="text-center py-12 text-stone-400">
                    Записи не найдены
                  </td>
                </tr>
              ) : (
                data.orders.map((order) => (
                  <tr
                    key={order.id}
                    onClick={() => setSlideOrder(order)}
                    className="hover:bg-stone-50 cursor-pointer transition-colors"
                  >
                    <td className="px-4 py-3 font-medium text-stone-900">{order.id}</td>
                    <td className="px-4 py-3">
                      <div className="text-stone-900">{order.client_name}</div>
                      <div className="text-xs text-stone-500">{order.client_phone}</div>
                    </td>
                    <td className="px-4 py-3 font-mono text-stone-700">{order.car_plate}</td>
                    <td className="px-4 py-3">
                      <div className="text-stone-900">{order.tire_name}</div>
                      <div className="text-xs text-stone-500">
                        {seasonLabel(order.seasonality)}
                        {order.with_rims ? ' / с дисками' : ''}
                      </div>
                    </td>
                    <td className="px-4 py-3 text-stone-700">{order.quantity}</td>
                    <td className="px-4 py-3 text-stone-700">{formatDate(order.received_date)}</td>
                    <td className="px-4 py-3">
                      <Badge variant={order.status === 'stored' ? 'green' : 'amber'}>
                        {order.status === 'stored' ? 'На хранении' : 'Выдано'}
                      </Badge>
                    </td>
                    <td className="px-4 py-3">
                      <button
                        type="button"
                        onClick={(e) => handlePrint(e, order.id)}
                        className="text-sm text-amber-700 hover:text-amber-900 transition-colors"
                      >
                        Печать
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {data && data.total > 0 && (
          <div className="border-t border-stone-200 px-4">
            <Pagination
              page={page}
              pageSize={pageSize}
              total={data.total}
              onPageChange={handlePageChange}
              onPageSizeChange={handlePageSizeChange}
            />
          </div>
        )}
      </div>

      {/* SlideOver for create / edit */}
      {slideOrder !== null && (
        <OrderForm
          order={slideOrder === 'new' ? null : slideOrder}
          onClose={() => setSlideOrder(null)}
        />
      )}
    </div>
  )
}

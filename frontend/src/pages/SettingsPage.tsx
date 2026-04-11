import { useState, useEffect, type FormEvent } from 'react'
import { useSettings, useUpdateSettings } from '../api/settings'
import { ApiRequestError } from '../api/client'
import FormField from '../components/FormField'
import { useToast } from '../components/Toast'
import type { Settings } from '../types'

const emptySettings: Settings = {
  company_name: '',
  company_inn: '',
  company_address: '',
  company_phone: '',
  company_email: '',
}

export default function SettingsPage() {
  const { data, isLoading } = useSettings()
  const updateMutation = useUpdateSettings()
  const { toast } = useToast()

  const [form, setForm] = useState<Settings>(emptySettings)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [generalError, setGeneralError] = useState('')

  useEffect(() => {
    if (data?.settings) {
      setForm(data.settings)
    }
  }, [data])

  function setField(key: keyof Settings, value: string) {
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

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setGeneralError('')
    setFieldErrors({})

    updateMutation.mutate(form, {
      onSuccess: () => {
        toast('Настройки сохранены')
      },
      onError: (err) => {
        if (err instanceof ApiRequestError) {
          setGeneralError(err.message)
          if (err.fields) setFieldErrors(err.fields)
        } else {
          setGeneralError('Ошибка сервера')
        }
      },
    })
  }

  if (isLoading) {
    return (
      <div className="p-4 md:p-6 max-w-2xl mx-auto">
        <div className="text-stone-400 text-center py-12">Загрузка...</div>
      </div>
    )
  }

  return (
    <div className="p-4 md:p-6 max-w-2xl mx-auto">
      <h1 className="text-2xl font-bold text-stone-900 mb-1">Настройки</h1>
      <p className="text-sm text-stone-500 mb-6">Реквизиты организации — данные для квитанций и политики обработки персональных данных</p>

      <div className="bg-white rounded-xl border border-stone-200 p-6">
        {generalError && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
            {generalError}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <FormField
            label="Наименование"
            name="company_name"
            required
            value={form.company_name}
            onChange={(e) => setField('company_name', e.currentTarget.value)}
            error={fieldErrors.company_name}
            placeholder="ИП Елисеев А.Л."
          />
          <FormField
            label="ИНН"
            name="company_inn"
            required
            value={form.company_inn}
            onChange={(e) => setField('company_inn', e.currentTarget.value)}
            error={fieldErrors.company_inn}
            placeholder="1234567890"
          />
          <FormField
            label="Адрес"
            name="company_address"
            required
            value={form.company_address}
            onChange={(e) => setField('company_address', e.currentTarget.value)}
            error={fieldErrors.company_address}
          />
          <FormField
            label="Телефон"
            name="company_phone"
            value={form.company_phone}
            onChange={(e) => setField('company_phone', e.currentTarget.value)}
            error={fieldErrors.company_phone}
          />
          <FormField
            label="Email"
            name="company_email"
            type="email"
            value={form.company_email}
            onChange={(e) => setField('company_email', e.currentTarget.value)}
            error={fieldErrors.company_email}
          />

          <div className="pt-2">
            <button
              type="submit"
              disabled={updateMutation.isPending}
              className="bg-amber-600 text-white font-medium px-5 py-2.5 rounded-lg hover:bg-amber-700 disabled:opacity-50 transition-colors text-sm"
            >
              Сохранить
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

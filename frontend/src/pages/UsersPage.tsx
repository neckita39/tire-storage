import { useState, type FormEvent } from 'react'
import { useUsers, useCreateUser, useUpdateUser, useDeactivateUser, useActivateUser } from '../api/users'
import { ApiRequestError } from '../api/client'
import { useAuth } from '../hooks/useAuth'
import SlideOver from '../components/SlideOver'
import Badge from '../components/Badge'
import FormField from '../components/FormField'
import { useToast } from '../components/Toast'
import type { User } from '../types'

/* ────────── UserForm ────────── */

interface UserFormProps {
  user: User | null
  onClose: () => void
}

function UserForm({ user, onClose }: UserFormProps) {
  const isEdit = user !== null
  const [username, setUsername] = useState(isEdit ? user.username : '')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [generalError, setGeneralError] = useState('')

  const createMutation = useCreateUser()
  const updateMutation = useUpdateUser()
  const { toast } = useToast()

  const isSaving = createMutation.isPending || updateMutation.isPending

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setGeneralError('')
    setFieldErrors({})

    if (password && password !== confirmPassword) {
      setFieldErrors({ confirm_password: 'Пароли не совпадают' })
      return
    }

    if (!isEdit && !password) {
      setFieldErrors({ password: 'Пароль обязателен' })
      return
    }

    const onSuccess = () => {
      toast(isEdit ? 'Пользователь обновлён' : 'Пользователь создан')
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
      const data: { username: string; password?: string } = { username }
      if (password) data.password = password
      updateMutation.mutate({ id: user.id, data }, { onSuccess, onError })
    } else {
      createMutation.mutate({ username, password, role: 'admin' }, { onSuccess, onError })
    }
  }

  const footer = (
    <div className="flex items-center gap-3">
      <button
        type="submit"
        form="user-form"
        disabled={isSaving}
        className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 disabled:opacity-50 transition-colors text-sm"
      >
        Сохранить
      </button>
      <button
        type="button"
        onClick={onClose}
        className="text-sm text-stone-500 hover:text-stone-700 transition-colors px-3 py-2"
      >
        Отмена
      </button>
    </div>
  )

  return (
    <SlideOver
      open
      onClose={onClose}
      title={isEdit ? `Пользователь: ${user.username}` : 'Новый пользователь'}
      footer={footer}
    >
      {generalError && (
        <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
          {generalError}
        </div>
      )}

      <form id="user-form" onSubmit={handleSubmit} className="space-y-4">
        <FormField
          label="Логин"
          name="username"
          required
          value={username}
          onChange={(e) => setUsername(e.currentTarget.value)}
          error={fieldErrors.username}
        />
        <FormField
          label={isEdit ? 'Новый пароль (оставьте пустым, если не менять)' : 'Пароль'}
          name="password"
          type="password"
          required={!isEdit}
          value={password}
          onChange={(e) => setPassword(e.currentTarget.value)}
          error={fieldErrors.password}
          autoComplete="new-password"
        />
        <FormField
          label="Подтверждение пароля"
          name="confirm_password"
          type="password"
          required={!!password}
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.currentTarget.value)}
          error={fieldErrors.confirm_password}
          autoComplete="new-password"
        />
      </form>
    </SlideOver>
  )
}

/* ────────── UsersPage ────────── */

export default function UsersPage() {
  const { data, isLoading } = useUsers()
  const { user: currentUser } = useAuth()
  const [slideUser, setSlideUser] = useState<User | null | 'new'>(null)
  const deactivateMutation = useDeactivateUser()
  const activateMutation = useActivateUser()
  const { toast } = useToast()

  function handleToggleActive(user: User) {
    if (user.is_active) {
      deactivateMutation.mutate(user.id, {
        onSuccess: () => toast('Пользователь деактивирован'),
      })
    } else {
      activateMutation.mutate(user.id, {
        onSuccess: () => toast('Пользователь активирован'),
      })
    }
  }

  function formatDate(iso: string): string {
    if (!iso) return ''
    return new Date(iso).toLocaleDateString('ru-RU')
  }

  return (
    <div className="p-4 md:p-6 max-w-5xl mx-auto">
      {/* Header */}
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-stone-900">Пользователи</h1>
        <button
          type="button"
          onClick={() => setSlideUser('new')}
          className="bg-amber-600 text-white font-medium px-4 py-2 rounded-lg hover:bg-amber-700 transition-colors text-sm"
        >
          + Новый пользователь
        </button>
      </div>

      {/* Table */}
      <div className="bg-white rounded-xl border border-stone-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-stone-50 border-b border-stone-200">
                <th className="text-left px-4 py-3 font-medium text-stone-500">Логин</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Роль</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Статус</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Создан</th>
                <th className="text-left px-4 py-3 font-medium text-stone-500">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-stone-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="text-center py-12 text-stone-400">
                    Загрузка...
                  </td>
                </tr>
              ) : !data?.users?.length ? (
                <tr>
                  <td colSpan={5} className="text-center py-12 text-stone-400">
                    Пользователи не найдены
                  </td>
                </tr>
              ) : (
                data.users.map((user) => {
                  const isSelf = user.id === currentUser.id
                  return (
                    <tr key={user.id} className="hover:bg-stone-50 transition-colors">
                      <td className="px-4 py-3 font-medium text-stone-900">{user.username}</td>
                      <td className="px-4 py-3">
                        <Badge variant={user.role === 'super_admin' ? 'purple' : 'blue'}>
                          {user.role === 'super_admin' ? 'Суперадминистратор' : 'Администратор'}
                        </Badge>
                      </td>
                      <td className="px-4 py-3">
                        <Badge variant={user.is_active ? 'green' : 'gray'}>
                          {user.is_active ? 'Активен' : 'Неактивен'}
                        </Badge>
                      </td>
                      <td className="px-4 py-3 text-stone-600">{formatDate(user.created_at)}</td>
                      <td className="px-4 py-3">
                        {!isSelf && (
                          <div className="flex gap-3">
                            <button
                              type="button"
                              onClick={() => setSlideUser(user)}
                              className="text-sm text-amber-700 hover:text-amber-900 transition-colors"
                            >
                              Изменить
                            </button>
                            <button
                              type="button"
                              onClick={() => handleToggleActive(user)}
                              disabled={deactivateMutation.isPending || activateMutation.isPending}
                              className="text-sm text-stone-500 hover:text-stone-700 disabled:opacity-50 transition-colors"
                            >
                              {user.is_active ? 'Деактивировать' : 'Активировать'}
                            </button>
                          </div>
                        )}
                      </td>
                    </tr>
                  )
                })
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* SlideOver */}
      {slideUser !== null && (
        <UserForm
          user={slideUser === 'new' ? null : slideUser}
          onClose={() => setSlideUser(null)}
        />
      )}
    </div>
  )
}

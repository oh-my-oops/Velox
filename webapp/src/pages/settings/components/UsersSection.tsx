import { useState } from 'react'
import { LuPlus } from 'react-icons/lu'
import { useAuthStore } from '@/stores/auth'
import {
  useUsers,
  useCreateUser,
  useUpdateUser,
  useDeleteUser,
  useResetPassword,
  useLibraryAccess,
  useSetLibraryAccess,
} from '@/hooks/stores/useUsers'
import { useLibraries } from '@/hooks/stores/useMedia'
import { SectionHeader, Field, Modal, ErrorMsg, Spinner, inputClass, inputDisabled } from './shared'
import type { User } from '@/types/api'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'

export function UsersSection() {
  const { t } = useTranslation('settings')
  const { user: currentUser } = useAuthStore()
  const { data: users, isLoading } = useUsers()
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [editingUser, setEditingUser] = useState<User | null>(null)

  return (
    <div className="max-w-3xl">
      <div className="flex items-center justify-between">
        <SectionHeader
          title={t('sections.users.title')}
          description={`${users?.length || 0} ${(users?.length || 0) === 1 ? 'user' : 'users'}`}
        />
        <button
          onClick={() => setIsCreateOpen(true)}
          className="flex items-center gap-2 rounded bg-netflix-red px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-netflix-red-hover"
        >
          <LuPlus size={16} />
          {t('users.actions.addUser')}
        </button>
      </div>

      {isLoading ? (
        <Spinner />
      ) : (
        <div className="mt-6 overflow-hidden rounded-xl bg-netflix-dark">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="border-b border-netflix-gray bg-netflix-black/50">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-400">
                    {t('users.table.user')}
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-400">
                    {t('users.table.role')}
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-400">
                    {t('users.table.created')}
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-400">
                    {t('users.table.actions')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {users?.map((u) => (
                  <tr
                    key={u.id}
                    className="border-b border-netflix-gray/50 last:border-b-0 hover:bg-netflix-gray/30"
                  >
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        <div className="flex h-8 w-8 items-center justify-center rounded-full bg-netflix-gray text-sm font-medium text-white">
                          {(u.display_name || u.username).charAt(0).toUpperCase()}
                        </div>
                        <div>
                          <p className="text-sm font-medium text-white">
                            {u.display_name || u.username}
                          </p>
                          <p className="text-xs text-gray-500">{u.username}</p>
                        </div>
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <span
                        className={`rounded px-2 py-0.5 text-xs font-medium ${
                          u.is_admin
                            ? 'bg-purple-500/20 text-purple-400'
                            : 'bg-blue-500/20 text-blue-400'
                        }`}
                      >
                        {u.is_admin ? t('users.roles.admin') : t('users.roles.user')}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-xs text-gray-400">
                      {new Date(u.created_at).toLocaleDateString()}
                    </td>
                    <td className="px-4 py-3">
                      <div className="flex gap-2">
                        <button
                          onClick={() => setEditingUser(u)}
                          className="rounded bg-netflix-gray px-3 py-1 text-xs text-white hover:bg-gray-600"
                        >
                          {t('users.actions.edit')}
                        </button>
                        {currentUser && u.id !== currentUser.id && <DeleteUserBtn userId={u.id} />}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {users?.length === 0 && (
            <p className="py-8 text-center text-sm text-gray-400">{t('users.noUsers')}</p>
          )}
        </div>
      )}

      {isCreateOpen && <CreateUserModal onClose={() => setIsCreateOpen(false)} />}
      {editingUser && <EditUserModal user={editingUser} onClose={() => setEditingUser(null)} />}
    </div>
  )
}

function CreateUserModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation('settings')
  const { mutate: createUser, isPending } = useCreateUser()
  const [form, setForm] = useState({
    username: '',
    password: '',
    display_name: '',
    is_admin: false,
  })
  const [error, setError] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (!form.username || !form.password) {
      setError(t('users.errors.required'))
      return
    }
    if (form.password.length < 8) {
      setError(t('users.errors.passwordLength'))
      return
    }
    // The server requires a display name; without one, show the username.
    const user = { ...form, display_name: form.display_name.trim() || form.username }
    createUser(user, { onSuccess: onClose, onError: (err: Error) => setError(errorText(err)) })
  }

  return (
    <Modal title={t('users.modals.add')} onClose={onClose}>
      {error && <ErrorMsg>{error}</ErrorMsg>}
      <form onSubmit={handleSubmit} className="space-y-4">
        <Field label={t('users.fields.username')}>
          <input
            type="text"
            value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })}
            className={inputClass}
            required
          />
        </Field>
        <Field label={t('users.fields.displayName')}>
          <input
            type="text"
            value={form.display_name}
            onChange={(e) => setForm({ ...form, display_name: e.target.value })}
            className={inputClass}
          />
        </Field>
        <Field label={t('users.fields.password')}>
          <input
            type="password"
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
            className={inputClass}
            required
            minLength={8}
          />
        </Field>
        <div className="flex items-center gap-3">
          <input
            type="checkbox"
            id="new_is_admin"
            checked={form.is_admin}
            onChange={(e) => setForm({ ...form, is_admin: e.target.checked })}
            className="h-4 w-4 rounded"
          />
          <label htmlFor="new_is_admin" className="text-sm text-gray-300">
            {t('users.fields.administrator')}
          </label>
        </div>
        <div className="flex justify-end gap-3 pt-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded px-4 py-2 text-gray-300 hover:bg-netflix-gray hover:text-white"
          >
            {t('users.actions.cancel')}
          </button>
          <button
            type="submit"
            disabled={isPending}
            className="rounded bg-netflix-red px-4 py-2 font-semibold text-white hover:bg-netflix-red-hover disabled:opacity-50"
          >
            {isPending ? t('users.modals.creating') : t('users.modals.create')}
          </button>
        </div>
      </form>
    </Modal>
  )
}

function EditUserModal({ user, onClose }: { user: User; onClose: () => void }) {
  const { t } = useTranslation('settings')
  const { user: currentUser } = useAuthStore()
  const { mutateAsync: updateUser, isPending } = useUpdateUser()
  const { mutateAsync: setLibraryAccess, isPending: isSavingAccess } = useSetLibraryAccess()
  const { mutateAsync: resetPassword, isPending: isResetting } = useResetPassword()
  const { data: libraries } = useLibraries()
  const { data: access } = useLibraryAccess(user.id)
  const [form, setForm] = useState({
    display_name: user.display_name || '',
    is_admin: user.is_admin,
    password: '',
  })
  // null until a library is ticked or unticked, so the saved access shows until then.
  const [libraryIds, setLibraryIds] = useState<number[] | null>(null)
  const checkedIds = libraryIds ?? access?.library_ids ?? []
  const [error, setError] = useState('')
  // Your own password is changed under Security, which asks for the current one.
  const isSelf = currentUser?.id === user.id

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (form.password && form.password.length < 8) {
      setError(t('users.errors.passwordLength'))
      return
    }
    try {
      await updateUser({
        id: user.id,
        data: { display_name: form.display_name, is_admin: form.is_admin },
      })
      // Admins see every library, so their list is left as it is.
      if (libraryIds && !form.is_admin) {
        await setLibraryAccess({ userId: user.id, libraryIds })
      }
      if (form.password) {
        await resetPassword({ userId: user.id, password: form.password })
      }
      onClose()
    } catch (err) {
      setError(errorText(err))
    }
  }

  return (
    <Modal title={t('users.modals.edit')} onClose={onClose}>
      {error && <ErrorMsg>{error}</ErrorMsg>}
      <form onSubmit={handleSubmit} className="space-y-4">
        <Field label={t('fields.username')}>
          <input type="text" value={user.username} disabled className={inputDisabled} />
        </Field>
        <Field label={t('users.fields.displayName')}>
          <input
            type="text"
            value={form.display_name}
            onChange={(e) => setForm({ ...form, display_name: e.target.value })}
            className={inputClass}
          />
        </Field>
        {!isSelf && (
          <Field label={t('users.fields.newPassword')}>
            <input
              type="password"
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              placeholder=""
              autoComplete="new-password"
              className={inputClass}
            />
            <p className="mt-1 text-xs text-gray-500">{t('users.newPasswordHint')}</p>
          </Field>
        )}
        <div className="flex items-center gap-3">
          <input
            type="checkbox"
            id="edit_is_admin"
            checked={form.is_admin}
            onChange={(e) => setForm({ ...form, is_admin: e.target.checked })}
            className="h-4 w-4 rounded"
          />
          <label htmlFor="edit_is_admin" className="text-sm text-gray-300">
            {t('users.fields.administrator')}
          </label>
        </div>
        {!form.is_admin && libraries && access && (
          <Field label={t('users.fields.libraries')}>
            <div className="space-y-2">
              {libraries.map((lib) => (
                <div key={lib.id} className="flex items-center gap-3">
                  <input
                    type="checkbox"
                    id={`edit_library_${lib.id}`}
                    checked={checkedIds.includes(lib.id)}
                    onChange={(e) =>
                      setLibraryIds(
                        e.target.checked
                          ? [...checkedIds, lib.id]
                          : checkedIds.filter((id) => id !== lib.id),
                      )
                    }
                    className="h-4 w-4 rounded"
                  />
                  <label htmlFor={`edit_library_${lib.id}`} className="text-sm text-gray-300">
                    {lib.name}
                  </label>
                </div>
              ))}
              <p className="text-xs text-gray-500">{t('users.librariesHint')}</p>
            </div>
          </Field>
        )}
        <div className="flex justify-end gap-3 pt-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded px-4 py-2 text-gray-300 hover:bg-netflix-gray hover:text-white"
          >
            {t('users.actions.cancel')}
          </button>
          <button
            type="submit"
            disabled={isPending || isSavingAccess || isResetting}
            className="rounded bg-netflix-red px-4 py-2 font-semibold text-white hover:bg-netflix-red-hover disabled:opacity-50"
          >
            {isPending || isSavingAccess || isResetting
              ? t('users.modals.saving')
              : t('users.modals.save')}
          </button>
        </div>
      </form>
    </Modal>
  )
}

function DeleteUserBtn({ userId }: { userId: number }) {
  const { t } = useTranslation('settings')
  const { mutate: deleteUser, isPending } = useDeleteUser()
  const [confirm, setConfirm] = useState(false)

  if (confirm) {
    return (
      <div className="flex gap-1">
        <button
          onClick={() => deleteUser(userId)}
          disabled={isPending}
          className="rounded bg-netflix-red px-2.5 py-1 text-xs text-white hover:bg-netflix-red-hover"
        >
          {t('users.actions.confirm')}
        </button>
        <button
          onClick={() => setConfirm(false)}
          className="rounded bg-netflix-gray px-2.5 py-1 text-xs text-gray-300 hover:bg-gray-600"
        >
          {t('users.actions.cancel')}
        </button>
      </div>
    )
  }

  return (
    <button
      onClick={() => setConfirm(true)}
      className="rounded bg-red-500/20 px-3 py-1 text-xs text-red-400 hover:bg-red-500/30"
    >
      {t('users.actions.delete')}
    </button>
  )
}

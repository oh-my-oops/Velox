import { useState } from 'react'
import {
  useProfile,
  useUpdateProfile,
  usePreferences,
  useUpdatePreferences,
  useSessions,
  useRevokeSession,
  useChangePassword,
  useLogout,
} from '@/hooks/stores/useAuth'
import { useUIStore } from '@/stores/ui'
import { Select } from '@/components/ui/Select'
import { LuLogOut, LuMonitor } from 'react-icons/lu'
import { errorText } from '@/lib/errors'

export default function ProfilePage() {
  // useLogout (not the raw store action): it revokes the refresh token
  // server-side and clears the React Query cache, so the next user to sign in
  // on this tab cannot be served this one's cached data.
  const { mutate: logout } = useLogout()

  const [activeTab, setActiveTab] = useState<'profile' | 'preferences' | 'security' | 'sessions'>(
    'profile',
  )

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white">Profile Settings</h1>
          <p className="text-gray-400">Manage your account and preferences</p>
        </div>
        <button
          onClick={() => logout()}
          className="flex items-center gap-2 rounded bg-netflix-gray px-4 py-2 text-white transition-colors hover:bg-red-600"
        >
          <LuLogOut size={16} />
          Sign out
        </button>
      </div>

      {/* Tabs */}
      <div className="border-b border-netflix-gray">
        <div className="flex gap-6">
          {(['profile', 'preferences', 'security', 'sessions'] as const).map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`relative py-3 text-sm font-medium capitalize transition-colors ${
                activeTab === tab ? 'text-white' : 'text-gray-400 hover:text-white'
              }`}
            >
              {tab}
              {activeTab === tab && (
                <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-netflix-red" />
              )}
            </button>
          ))}
        </div>
      </div>

      {/* Tab Content */}
      <div className="max-w-2xl">
        {activeTab === 'profile' && <ProfileTab />}
        {activeTab === 'preferences' && <PreferencesTab />}
        {activeTab === 'security' && <SecurityTab />}
        {activeTab === 'sessions' && <SessionsTab />}
      </div>
    </div>
  )
}

function ProfileTab() {
  const { data: profile } = useProfile()
  const { mutate: updateProfile, isPending } = useUpdateProfile()
  const [displayName, setDisplayName] = useState(profile?.display_name || '')
  const [success, setSuccess] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setSuccess('')
    updateProfile(
      { display_name: displayName },
      {
        onSuccess: () => {
          setSuccess('Profile updated successfully')
        },
      },
    )
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {success && (
        <div className="rounded-lg bg-green-500/20 p-3 text-sm text-green-400">{success}</div>
      )}

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Username</label>
        <input
          type="text"
          value={profile?.username || ''}
          disabled
          className="w-full rounded bg-netflix-gray px-4 py-3 text-gray-400"
        />
        <p className="mt-1 text-xs text-gray-500">Username cannot be changed</p>
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Display Name</label>
        <input
          type="text"
          value={displayName}
          onChange={(e) => setDisplayName(e.target.value)}
          className="w-full rounded bg-netflix-gray px-4 py-3 text-white outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red"
        />
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Role</label>
        <div className="flex items-center gap-2">
          <span
            className={`rounded px-3 py-1 text-sm ${
              profile?.is_admin
                ? 'bg-purple-500/20 text-purple-400'
                : 'bg-blue-500/20 text-blue-400'
            }`}
          >
            {profile?.is_admin ? 'Administrator' : 'User'}
          </span>
        </div>
      </div>

      <button
        type="submit"
        disabled={isPending}
        className="rounded bg-netflix-red px-6 py-2 font-semibold text-white transition-colors hover:bg-netflix-red-hover disabled:opacity-50"
      >
        {isPending ? 'Saving...' : 'Save Changes'}
      </button>
    </form>
  )
}

function PreferencesTab() {
  const { data: preferences } = usePreferences()
  const { mutate: updatePreferences, isPending } = useUpdatePreferences()
  const { theme, setTheme } = useUIStore()

  const [prefs, setPrefs] = useState({
    subtitle_language: preferences?.subtitle_language || '',
    audio_language: preferences?.audio_language || '',
    max_streaming_quality: preferences?.max_streaming_quality || 'original',
    theme: theme,
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    updatePreferences({
      user_id: preferences?.user_id || 0,
      subtitle_language: prefs.subtitle_language,
      audio_language: prefs.audio_language,
      max_streaming_quality: prefs.max_streaming_quality,
      theme: prefs.theme,
      language: preferences?.language || 'en',
    })
    setTheme(prefs.theme)
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Subtitle Languages</label>
        <div className="flex flex-wrap gap-4 mt-2">
          {[
            { id: 'vi', label: 'Vietnamese' },
            { id: 'en', label: 'English' },
          ].map((lang) => (
            <label key={lang.id} className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                className="w-4 h-4 rounded bg-netflix-gray border-gray-600 text-netflix-red focus:ring-netflix-red"
                checked={prefs.subtitle_language.split(',').includes(lang.id)}
                onChange={(e) => {
                  const langs = prefs.subtitle_language.split(',').filter(Boolean)
                  if (e.target.checked) {
                    langs.push(lang.id)
                  } else {
                    const idx = langs.indexOf(lang.id)
                    if (idx > -1) langs.splice(idx, 1)
                  }
                  setPrefs({ ...prefs, subtitle_language: Array.from(new Set(langs)).join(',') })
                }}
              />
              <span className="text-gray-300">{lang.label}</span>
            </label>
          ))}
        </div>
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Audio Language</label>
        <Select
          value={prefs.audio_language}
          onChange={(e) => setPrefs({ ...prefs, audio_language: e.target.value })}
          className="w-full bg-netflix-gray transition-all focus:border-netflix-red"
        >
          <option value="">Auto</option>
          <option value="vi">Vietnamese</option>
          <option value="en">English</option>
        </Select>
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">
          Max Streaming Quality
        </label>
        <Select
          value={prefs.max_streaming_quality}
          onChange={(e) => setPrefs({ ...prefs, max_streaming_quality: e.target.value })}
          className="w-full bg-netflix-gray transition-all focus:border-netflix-red"
        >
          <option value="original">Original</option>
          <option value="4k">4K</option>
          <option value="1080p">1080p</option>
          <option value="720p">720p</option>
          <option value="480p">480p</option>
        </Select>
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Theme</label>
        <Select
          value={theme}
          onChange={(e) =>
            setPrefs({ ...prefs, theme: e.target.value as 'light' | 'dark' | 'system' })
          }
          className="w-full bg-netflix-gray transition-all focus:border-netflix-red"
        >
          <option value="system">System</option>
          <option value="light">Light</option>
          <option value="dark">Dark</option>
        </Select>
      </div>

      <button
        type="submit"
        disabled={isPending}
        className="rounded bg-netflix-red px-6 py-2 font-semibold text-white transition-colors hover:bg-netflix-red-hover disabled:opacity-50"
      >
        {isPending ? 'Saving...' : 'Save Preferences'}
      </button>
    </form>
  )
}

function SecurityTab() {
  const { mutate: changePassword, isPending } = useChangePassword()
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setSuccess('')

    if (newPassword !== confirmPassword) {
      setError('Passwords do not match')
      return
    }

    if (newPassword.length < 8) {
      setError('Password must be at least 8 characters')
      return
    }

    changePassword(
      { old_password: oldPassword, new_password: newPassword },
      {
        onSuccess: () => {
          setSuccess('Password changed successfully')
          setOldPassword('')
          setNewPassword('')
          setConfirmPassword('')
        },
        onError: (err: Error) => {
          setError(errorText(err))
        },
      },
    )
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {error && (
        <div className="rounded-lg bg-netflix-red/20 p-3 text-sm text-netflix-red">{error}</div>
      )}
      {success && (
        <div className="rounded-lg bg-green-500/20 p-3 text-sm text-green-400">{success}</div>
      )}

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Current Password</label>
        <input
          type="password"
          value={oldPassword}
          onChange={(e) => setOldPassword(e.target.value)}
          className="w-full rounded bg-netflix-gray px-4 py-3 text-white outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red"
          required
        />
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">New Password</label>
        <input
          type="password"
          value={newPassword}
          onChange={(e) => setNewPassword(e.target.value)}
          className="w-full rounded bg-netflix-gray px-4 py-3 text-white outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red"
          required
          minLength={8}
        />
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-gray-400">Confirm Password</label>
        <input
          type="password"
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.target.value)}
          className="w-full rounded bg-netflix-gray px-4 py-3 text-white outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red"
          required
        />
      </div>

      <button
        type="submit"
        disabled={isPending}
        className="rounded bg-netflix-red px-6 py-2 font-semibold text-white transition-colors hover:bg-netflix-red-hover disabled:opacity-50"
      >
        {isPending ? 'Changing...' : 'Change Password'}
      </button>
    </form>
  )
}

function SessionsTab() {
  const { data: sessions, isLoading } = useSessions()
  const { mutate: revokeSession } = useRevokeSession()

  if (isLoading) {
    return (
      <div className="flex h-32 items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-netflix-red border-t-transparent" />
      </div>
    )
  }

  return (
    <div className="space-y-4">
      {sessions?.map((session) => (
        <div
          key={session.id}
          className="flex items-center justify-between rounded-lg bg-netflix-dark p-4"
        >
          <div className="flex items-center gap-4">
            <div className="flex h-10 w-10 items-center justify-center rounded bg-netflix-gray">
              <LuMonitor size={20} className="text-gray-400" />
            </div>
            <div>
              <p className="font-medium text-white">{session.device_name || 'Unknown Device'}</p>
              <p className="text-sm text-gray-400">{session.ip_address}</p>
              <p className="text-xs text-gray-500">
                Last active: {new Date(session.last_active_at).toLocaleString()}
              </p>
            </div>
          </div>
          <button
            onClick={() => revokeSession(session.id)}
            className="rounded bg-netflix-gray px-3 py-1 text-sm text-white transition-colors hover:bg-netflix-red"
          >
            Revoke
          </button>
        </div>
      ))}
    </div>
  )
}

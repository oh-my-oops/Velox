/**
 * Desktop-only sign-in, in the Android app's two steps: the server (typed, or
 * found by the local network scan), then the account.
 * Web users go straight to /login (which assumes same-origin /api).
 */

import { useEffect, useState } from 'react'
import { useNavigate, Navigate } from 'react-router'
import {
  LuChevronLeft,
  LuChevronRight,
  LuCloud,
  LuLoaderCircle,
  LuRefreshCw,
  LuSearch,
  LuWifi,
  LuWifiOff,
} from 'react-icons/lu'
import { useAuthStore } from '@/stores/auth'
import { useLogin } from '@/hooks/stores/useAuth'
import { useTranslation } from '@/hooks/useTranslation'
import { isTauri } from '@/platform'
import type { LanServer } from '@/platform/desktop-adapter'
import { Logo } from '@/components/Logo'
import { ForgotPasswordHelp } from '@/components/ForgotPasswordHelp'
import { errorText } from '@/lib/errors'

const URL_PATTERN = /^https?:\/\/[^/]+/i
const HEALTH_TIMEOUT_MS = 5000

const inputClass =
  'w-full rounded bg-netflix-gray px-4 py-3 text-white placeholder-gray-400 outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red'

type Connection =
  | { status: 'checking' }
  | { status: 'connected'; latencyMs: number }
  | { status: 'failed' }

function normalizeUrl(input: string): string {
  let url = input.trim()
  if (!url) return ''
  if (!/^https?:\/\//i.test(url)) {
    url = `http://${url}`
  }
  // Strip trailing slash + /api suffix the user may have pasted in.
  return url.replace(/\/+$/, '').replace(/\/api$/, '')
}

export default function OnboardingPage() {
  const navigate = useNavigate()
  const { isAuthenticated } = useAuthStore()
  const { t } = useTranslation('auth')

  const [step, setStep] = useState<'server' | 'account'>('server')
  const [serverUrl, setServerUrl] = useState('')
  const [urlError, setUrlError] = useState('')
  const [scanning, setScanning] = useState(false)
  const [found, setFound] = useState<LanServer[] | null>(null) // null until a scan ends
  const [connection, setConnection] = useState<Connection>({ status: 'checking' })
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  const { mutate: login, isPending } = useLogin()

  // Pre-fill if user previously set a URL but hasn't logged in yet.
  useEffect(() => {
    if (!isTauri()) return
    let mounted = true
    ;(async () => {
      const { getServerUrl } = await import('@/platform/desktop-adapter')
      const existing = await getServerUrl()
      if (mounted && existing) setServerUrl(existing)
    })()
    return () => {
      mounted = false
    }
  }, [])

  // Desktop-only screen — web hits /login directly.
  if (!isTauri()) return <Navigate to="/login" replace />
  if (isAuthenticated) return <Navigate to="/" replace />

  const checkConnection = async (url: string) => {
    setConnection({ status: 'checking' })
    const started = performance.now()
    const ok = await fetch(`${url}/api/health`, {
      signal: AbortSignal.timeout(HEALTH_TIMEOUT_MS),
    }).then(
      (res) => res.ok,
      () => false,
    )
    setConnection(
      ok
        ? { status: 'connected', latencyMs: Math.round(performance.now() - started) }
        : { status: 'failed' },
    )
  }

  const connect = async (input: string) => {
    const url = normalizeUrl(input)
    if (!URL_PATTERN.test(url)) {
      setUrlError(t('connect.errors.invalidUrl'))
      return
    }
    const { setServerUrl: persistUrl } = await import('@/platform/desktop-adapter')
    await persistUrl(url)
    setServerUrl(url)
    setUrlError('')
    setError('')
    setStep('account')
    void checkConnection(url)
  }

  const scan = async () => {
    setScanning(true)
    setFound(null)
    const { scanLanServers } = await import('@/platform/desktop-adapter')
    setFound(await scanLanServers())
    setScanning(false)
  }

  const signIn = (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (!username || !password) {
      setError(t('login.errors.required'))
      return
    }
    login(
      { username, password },
      {
        onSuccess: () => navigate('/'),
        onError: (err: Error) => setError(errorText(err, t('login.errors.invalid'))),
      },
    )
  }

  return (
    <div className="flex min-h-screen flex-col bg-netflix-black">
      <div className="absolute inset-0 bg-gradient-to-b from-netflix-black/50 via-netflix-black/80 to-netflix-black" />

      <header className="relative z-10 p-6">
        <Logo size="lg" />
      </header>

      <main className="relative z-10 flex flex-1 items-center justify-center px-4">
        <div className="w-full max-w-md rounded-xl bg-black/75 p-8 backdrop-blur-sm md:p-12">
          {step === 'server' ? (
            <>
              <h1 className="mb-2 text-3xl font-bold text-white">{t('connect.title')}</h1>
              <p className="mb-8 text-sm text-gray-400">{t('connect.subtitle')}</p>

              <form
                onSubmit={(e) => {
                  e.preventDefault()
                  void connect(serverUrl)
                }}
                className="space-y-4"
              >
                <div>
                  <input
                    type="text"
                    value={serverUrl}
                    onChange={(e) => {
                      setServerUrl(e.target.value)
                      setUrlError('')
                    }}
                    placeholder="http://192.168.1.10:8098"
                    className={inputClass}
                    autoFocus
                  />
                  <p
                    className={`mt-1.5 text-xs ${urlError ? 'text-netflix-red' : 'text-gray-500'}`}
                  >
                    {urlError || t('connect.noApiSuffix')}
                  </p>
                </div>

                <button
                  type="submit"
                  className="w-full rounded bg-netflix-red py-3 font-semibold text-white transition-colors hover:bg-netflix-red-hover"
                >
                  {t('connect.continue')}
                </button>
              </form>

              <button
                type="button"
                onClick={scan}
                disabled={scanning}
                className="mt-4 flex w-full items-center justify-center gap-2 rounded border border-gray-600 py-3 text-white transition-colors hover:border-gray-400 disabled:cursor-not-allowed disabled:text-gray-400"
              >
                {scanning ? (
                  <LuLoaderCircle size={18} className="animate-spin" />
                ) : (
                  <LuSearch size={18} />
                )}
                {scanning ? t('connect.scanning') : t('connect.scan')}
              </button>

              {found?.length === 0 && (
                <p className="mt-3 text-center text-sm text-gray-400">{t('connect.scanNone')}</p>
              )}
              {found?.map((server) => (
                <button
                  key={server.url}
                  type="button"
                  onClick={() => connect(server.url)}
                  className="mt-2 flex w-full items-center gap-3 rounded bg-netflix-gray px-4 py-3 text-left transition-colors hover:bg-white/10"
                >
                  <LuCloud size={20} className="shrink-0 text-netflix-red" />
                  <span className="flex-1">
                    <span className="block font-semibold text-white">
                      {server.version ? `Velox ${server.version}` : 'Velox'}
                    </span>
                    <span className="block text-sm text-gray-400">
                      {server.url.replace(/^http:\/\//, '')}
                    </span>
                  </span>
                  <LuChevronRight size={18} className="text-gray-400" />
                </button>
              ))}

              <p className="mt-8 text-center text-xs text-gray-500">{t('connect.contactAdmin')}</p>
            </>
          ) : (
            <>
              <div className="mb-6 flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => setStep('server')}
                  aria-label={t('connect.back')}
                  className="-ml-2 rounded p-1 text-netflix-red transition-colors hover:bg-white/10"
                >
                  <LuChevronLeft size={24} />
                </button>
                <h1 className="text-3xl font-bold text-white">{t('login.title')}</h1>
              </div>

              <button
                type="button"
                onClick={() => setStep('server')}
                className="mb-4 flex w-full items-center gap-2 rounded-full bg-netflix-gray px-4 py-2 text-left text-sm transition-colors hover:bg-white/10"
              >
                <LuCloud size={16} className="shrink-0 text-gray-400" />
                <span className="flex-1 truncate text-gray-300">{serverUrl}</span>
                <span className="font-semibold text-netflix-red">{t('connect.change')}</span>
              </button>

              <div
                className={`mb-4 flex items-center gap-2 rounded px-3 py-2.5 text-sm ${
                  connection.status === 'connected'
                    ? 'bg-green-950/60 text-green-400'
                    : connection.status === 'failed'
                      ? 'bg-netflix-red/15 text-netflix-red'
                      : 'bg-netflix-gray text-gray-400'
                }`}
              >
                {connection.status === 'checking' ? (
                  <LuLoaderCircle size={16} className="shrink-0 animate-spin" />
                ) : connection.status === 'connected' ? (
                  <LuWifi size={16} className="shrink-0" />
                ) : (
                  <LuWifiOff size={16} className="shrink-0" />
                )}
                <span className="flex-1">
                  {connection.status === 'checking'
                    ? t('connect.checking')
                    : connection.status === 'connected'
                      ? `${t('connect.connected')} · ${connection.latencyMs}ms`
                      : t('connect.failed')}
                </span>
                {connection.status === 'failed' && (
                  <button
                    type="button"
                    onClick={() => checkConnection(serverUrl)}
                    className="flex shrink-0 items-center gap-1 rounded px-2 py-1 font-semibold transition-colors hover:bg-white/10"
                  >
                    <LuRefreshCw size={14} />
                    {t('connect.retry')}
                  </button>
                )}
              </div>

              {error && (
                <div className="mb-4 rounded bg-netflix-red/20 p-3 text-sm text-netflix-red">
                  {error}
                </div>
              )}

              <form onSubmit={signIn} className="space-y-4">
                <input
                  type="text"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  placeholder={t('login.username')}
                  className={inputClass}
                  disabled={isPending}
                  autoComplete="username"
                  autoFocus
                />

                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={t('login.password')}
                  className={inputClass}
                  disabled={isPending}
                  autoComplete="current-password"
                />

                <button
                  type="submit"
                  disabled={isPending}
                  className="w-full rounded bg-netflix-red py-3 font-semibold text-white transition-colors hover:bg-netflix-red-hover disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {isPending ? t('login.signingIn') : t('login.title')}
                </button>
              </form>

              <ForgotPasswordHelp username={username} />

              <p className="mt-8 text-center text-xs text-gray-500">{t('footer.contact')}</p>
            </>
          )}
        </div>
      </main>
    </div>
  )
}

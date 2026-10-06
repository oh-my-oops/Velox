import { useState } from 'react'
import { useTranslation } from '@/hooks/useTranslation'

interface ForgotPasswordHelpProps {
  username: string
}

/** The "Forgot password?" link of the sign-in pages and the help it opens. */
export function ForgotPasswordHelp({ username }: ForgotPasswordHelpProps) {
  const [open, setOpen] = useState(false)
  const { t } = useTranslation('auth')

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(!open)}
        className="mt-4 text-sm text-gray-400 hover:text-white hover:underline"
      >
        {t('login.forgot.link')}
      </button>
      {open && (
        <div className="mt-3 space-y-2 rounded bg-netflix-gray/60 p-4 text-sm text-gray-300">
          <p>{t('login.forgot.askAdmin')}</p>
          <p>{t('login.forgot.isAdmin')}</p>
          <code className="block rounded bg-black/60 px-3 py-2 font-mono text-xs break-words text-white">
            docker exec velox /app/velox <span className="whitespace-nowrap">reset-password</span>{' '}
            {username.trim() || '<username>'}
          </code>
        </div>
      )}
    </>
  )
}

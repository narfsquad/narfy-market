import { clsx } from 'clsx'
import { Shield } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link, NavLink, Outlet } from 'react-router'

import { useMarketRequests, useMe } from '@/api/hooks'

import { LanguageSwitch } from './LanguageSwitch'
import { Avatar, Copium, CopiumIcon } from './ui'

export function Layout() {
  const { t } = useTranslation()
  const { data: me } = useMe()

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="sticky top-0 z-30 border-b border-white/6 bg-ink-900/75 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
          <Link
            to="/markets"
            className="flex items-center gap-2 rounded-lg focus-ring"
            aria-label={t('layout.home')}
          >
            <CopiumIcon className="size-8 sm:size-7" />
            <span className="font-display text-lg font-bold tracking-tight max-sm:hidden">
              narfy<span className="text-copium">.market</span>
            </span>
          </Link>

          {me && (
            <nav className="flex items-center gap-2 sm:gap-3">
              <LanguageSwitch />
              {me.isAdmin && <AdminLink />}
              <div
                className="flex h-9 items-center rounded-xl border border-copium/20 bg-copium/8 px-3 text-sm text-copium"
                title={t('layout.balance')}
              >
                <Copium amount={me.balance} />
              </div>
              <NavLink
                to="/portfolio"
                aria-label={t('layout.portfolio')}
                title={t('layout.portfolio')}
                className={({ isActive }) =>
                  clsx(
                    'rounded-full p-0.5 ring-2 focus-ring transition',
                    isActive ? 'ring-copium' : 'ring-transparent hover:ring-white/20',
                  )
                }
              >
                <Avatar name={me.displayName} url={me.avatarUrl} />
              </NavLink>
            </nav>
          )}
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
        <Outlet />
      </main>

      <footer className="border-t border-white/6 py-6 text-center text-xs text-zinc-500">
        Narfsquad ebacklash International Gaming Germany e.V. · {t('layout.disclaimer')}
      </footer>
    </div>
  )
}

/** Its own component, so only admins load the pending suggestions. */
function AdminLink() {
  const { t } = useTranslation()
  const { data: pending = [] } = useMarketRequests('pending')
  const count = pending.length
  const label = count > 0 ? t('layout.adminPending', { count }) : t('layout.admin')

  return (
    <NavLink
      to="/admin"
      aria-label={label}
      title={label}
      className={({ isActive }) =>
        clsx(
          'flex h-9 items-center gap-1.5 rounded-xl px-2.5 text-sm font-medium focus-ring transition sm:px-3',
          isActive ? 'bg-white/10 text-white' : 'text-zinc-400 hover:text-white',
        )
      }
    >
      <span className="relative">
        <Shield className="size-4" />
        {count > 0 && (
          <span className="absolute -top-2 -right-2 flex h-4 min-w-4 items-center justify-center rounded-full bg-copium px-1 text-[10px] leading-none font-bold text-ink-900 tabular-nums">
            {count > 9 ? '9+' : count}
          </span>
        )}
      </span>
      <span className="max-sm:hidden">{t('layout.admin')}</span>
    </NavLink>
  )
}

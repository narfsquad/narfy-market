import { clsx } from 'clsx'
import { Shield } from 'lucide-react'
import { Link, NavLink, Outlet } from 'react-router'

import { useMe } from '@/api/hooks'

import { Avatar, Copium, CopiumIcon } from './ui'

export function Layout() {
  const { data: me } = useMe()

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="sticky top-0 z-30 border-b border-white/6 bg-ink-900/75 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
          <Link
            to="/markets"
            className="flex items-center gap-2 rounded-lg focus-ring"
            aria-label="narfy.market, all markets"
          >
            <CopiumIcon className="size-8 sm:size-7" />
            <span className="font-display text-lg font-bold tracking-tight max-sm:hidden">
              narfy<span className="text-copium">.market</span>
            </span>
          </Link>

          {me && (
            <nav className="flex items-center gap-2 sm:gap-3">
              {me.isAdmin && (
                <NavLink
                  to="/admin"
                  aria-label="Admin"
                  title="Admin"
                  className={({ isActive }) =>
                    clsx(
                      'flex h-9 items-center gap-1.5 rounded-xl px-2.5 text-sm font-medium focus-ring transition sm:px-3',
                      isActive ? 'bg-white/10 text-white' : 'text-zinc-400 hover:text-white',
                    )
                  }
                >
                  <Shield className="size-4" />
                  <span className="max-sm:hidden">Admin</span>
                </NavLink>
              )}
              <div
                className="flex h-9 items-center rounded-xl border border-copium/20 bg-copium/8 px-3 text-sm text-copium"
                title="Your Copium balance"
              >
                <Copium amount={me.balance} />
              </div>
              <NavLink
                to="/portfolio"
                aria-label="Your portfolio"
                title="Your portfolio"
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
        Narfsquad ebacklash International Gaming Germany e.V. · Copium has no monetary value. Cope
        responsibly.
      </footer>
    </div>
  )
}

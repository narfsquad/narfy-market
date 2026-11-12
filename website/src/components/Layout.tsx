import { clsx } from 'clsx'
import { LogOut, Shield } from 'lucide-react'
import { NavLink, Outlet, useNavigate } from 'react-router'

import { useLogout, useMe } from '@/api/hooks'

import { Avatar, Copium, CopiumIcon } from './ui'

const navClass = ({ isActive }: { isActive: boolean }) =>
    clsx(
        'focus-ring rounded-lg px-3 py-1.5 text-sm font-medium transition',
        isActive ? 'bg-white/10 text-white' : 'text-zinc-400 hover:text-white',
    )

export function Layout() {
    const { data: me } = useMe()
    const logout = useLogout()
    const navigate = useNavigate()

    return (
        <div className="flex min-h-dvh flex-col">
            <header className="sticky top-0 z-30 border-b border-white/6 bg-ink-900/75 backdrop-blur-xl">
                <div className="mx-auto flex h-16 max-w-6xl items-center gap-2 px-4 sm:gap-4">
                    <NavLink
                        to="/markets"
                        className="mr-2 flex items-center gap-2 rounded-lg focus-ring"
                    >
                        <CopiumIcon className="size-7" />
                        <span className="font-display text-lg font-bold tracking-tight max-sm:hidden">
                            narfy<span className="text-copium">.market</span>
                        </span>
                    </NavLink>

                    <nav className="flex items-center gap-1">
                        <NavLink to="/markets" className={navClass} end>
                            Markets
                        </NavLink>
                        <NavLink to="/portfolio" className={navClass}>
                            Portfolio
                        </NavLink>
                        {me?.isAdmin && (
                            <NavLink to="/admin" className={navClass}>
                                <Shield className="inline size-4 sm:mr-1" />
                                <span className="max-sm:hidden">Admin</span>
                            </NavLink>
                        )}
                    </nav>

                    {me && (
                        <div className="ml-auto flex items-center gap-3">
                            <div
                                className="rounded-xl border border-copium/20 bg-copium/8 px-3 py-1.5 text-sm text-copium"
                                title="Your Copium balance"
                            >
                                <Copium amount={me.balance} />
                            </div>
                            <Avatar name={me.displayName} url={me.avatarUrl} />
                            <button
                                className="rounded-lg p-2 text-zinc-400 focus-ring transition hover:text-white"
                                aria-label="Log out"
                                title="Log out"
                                onClick={() =>
                                    logout.mutate(undefined, {
                                        onSuccess: () => void navigate('/'),
                                    })
                                }
                            >
                                <LogOut className="size-4" />
                            </button>
                        </div>
                    )}
                </div>
            </header>

            <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
                <Outlet />
            </main>

            <footer className="border-t border-white/6 py-6 text-center text-xs text-zinc-500">
                Narfsquad ebacklash international giming e.V. · Copium has no monetary value. Cope
                responsibly.
            </footer>
        </div>
    )
}

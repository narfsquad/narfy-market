import { clsx } from 'clsx'
import { Crown } from 'lucide-react'
import { useState } from 'react'

import { useLeaderboard, useMarkets, useMe } from '@/api/hooks'
import type { Market } from '@/api/types'
import { MarketCard } from '@/components/MarketCard'
import { RequestMarketButton } from '@/components/RequestMarketDialog'
import { Avatar, Copium, EmptyState, Spinner } from '@/components/ui'

const tabs = [
    { id: 'live', label: 'Live', match: (m: Market) => m.status === 'open' },
    { id: 'closed', label: 'Awaiting result', match: (m: Market) => m.status === 'closed' },
    {
        id: 'settled',
        label: 'Settled',
        match: (m: Market) => m.status === 'resolved' || m.status === 'cancelled',
    },
] as const

type TabId = (typeof tabs)[number]['id']

export function Markets() {
    const { data: me } = useMe()
    const { data: markets, isPending } = useMarkets()
    const [tab, setTab] = useState<TabId>('live')

    const active = tabs.find((t) => t.id === tab) ?? tabs[0]
    const visible = markets?.filter(active.match) ?? []

    return (
        <div className="grid gap-8 lg:grid-cols-[1fr_18rem]">
            <section className="flex flex-col gap-6">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <h1 className="font-display text-3xl font-bold tracking-tight">
                            Hey {me?.displayName ?? 'there'} 👋
                        </h1>
                        <p className="mt-1 text-zinc-400">
                            What&apos;s your read on the year ahead?
                        </p>
                    </div>
                    <RequestMarketButton />
                </div>

                <div className="flex w-fit gap-1 rounded-xl bg-ink-850 p-1" role="tablist">
                    {tabs.map((t) => {
                        const count = markets?.filter(t.match).length ?? 0
                        return (
                            <button
                                key={t.id}
                                role="tab"
                                aria-selected={tab === t.id}
                                onClick={() => setTab(t.id)}
                                className={clsx(
                                    'rounded-lg px-3 py-1.5 text-sm font-medium focus-ring transition',
                                    tab === t.id
                                        ? 'bg-white/10 text-white'
                                        : 'text-zinc-400 hover:text-white',
                                )}
                            >
                                {t.label}
                                <span className="ml-1.5 text-xs text-zinc-500 tabular-nums">
                                    {count}
                                </span>
                            </button>
                        )
                    })}
                </div>

                {isPending && <Spinner />}
                {!isPending && visible.length === 0 && (
                    <EmptyState title="Nothing here yet">
                        Suggest a prediction and get the Copium flowing.
                    </EmptyState>
                )}
                <div className="grid gap-4 sm:grid-cols-2">
                    {visible.map((m) => (
                        <MarketCard key={m.id} market={m} />
                    ))}
                </div>
            </section>

            <Leaderboard />
        </div>
    )
}

function Leaderboard() {
    const { data: entries } = useLeaderboard()
    const { data: me } = useMe()

    return (
        <aside className="h-fit card p-5 lg:sticky lg:top-24">
            <h2 className="mb-4 flex items-center gap-2 font-display text-lg font-semibold">
                <Crown className="size-5 text-copium" /> Copium Lords
            </h2>
            <ol className="flex flex-col gap-1">
                {entries?.slice(0, 10).map((e) => (
                    <li
                        key={e.userId}
                        className={clsx(
                            'flex items-center gap-3 rounded-xl px-2 py-1.5',
                            e.userId === me?.id && 'bg-copium/8',
                        )}
                    >
                        <span
                            className={clsx(
                                'w-5 text-center text-sm font-bold tabular-nums',
                                e.rank === 1 ? 'text-copium' : 'text-zinc-500',
                            )}
                        >
                            {e.rank}
                        </span>
                        <Avatar name={e.displayName} url={e.avatarUrl} size="sm" />
                        <span className="flex-1 truncate text-sm">{e.displayName}</span>
                        <Copium amount={e.netWorth} className="text-sm text-zinc-200" />
                    </li>
                ))}
            </ol>
            <p className="mt-4 text-xs text-zinc-500">
                Net worth = balance + Copium in live markets.
            </p>
        </aside>
    )
}

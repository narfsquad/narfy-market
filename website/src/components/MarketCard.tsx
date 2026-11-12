import { Clock, Hash, Trophy, Users } from 'lucide-react'
import { Link } from 'react-router'

import type { Market } from '@/api/types'
import { formatRelative, formatValue } from '@/lib/format'

import { ProbabilityBar } from './ProbabilityBar'
import { Copium, StatusBadge } from './ui'

export function MarketCard({ market }: { market: Market }) {
    return (
        <Link
            to={`/markets/${market.id}`}
            className="group flex flex-col gap-4 card p-5 focus-ring transition hover:-translate-y-0.5 hover:border-copium/30 hover:shadow-copium/5"
        >
            <div className="flex items-start justify-between gap-3">
                <StatusBadge status={market.status} />
                <span className="inline-flex items-center gap-1 text-xs text-zinc-500">
                    {market.kind === 'numeric' ? <Hash className="size-3.5" /> : null}
                    {market.kind === 'numeric' ? 'Guess the number' : 'Yes / No'}
                </span>
            </div>

            <h3 className="font-display text-lg leading-snug font-semibold text-balance group-hover:text-white">
                {market.title}
            </h3>

            <div className="mt-auto flex flex-col gap-3">
                <MarketOutcome market={market} />
                <div className="flex items-center justify-between text-xs text-zinc-400">
                    <Copium amount={market.pool.total} className="text-zinc-200" />
                    <span className="inline-flex items-center gap-1">
                        <Users className="size-3.5" />
                        {market.pool.participants}
                    </span>
                    <span className="inline-flex items-center gap-1">
                        <Clock className="size-3.5" />
                        {formatRelative(
                            market.status === 'resolved'
                                ? (market.resolvedAt ?? market.closesAt)
                                : market.closesAt,
                        )}
                    </span>
                </div>
            </div>
        </Link>
    )
}

function MarketOutcome({ market }: { market: Market }) {
    if (market.status === 'resolved') {
        const result =
            market.kind === 'binary'
                ? (market.resolvedOutcome ?? '').toUpperCase()
                : formatValue(market.resolvedValue ?? 0, market.unit)
        return (
            <div className="flex items-center gap-2 rounded-xl bg-violet/10 px-3 py-2 text-sm">
                <Trophy className="size-4 text-violet-300" />
                <span className="text-zinc-400">Result:</span>
                <span className="font-semibold text-white">{result}</span>
            </div>
        )
    }
    if (market.kind === 'binary') return <ProbabilityBar probability={market.pool.yesProbability} />
    return (
        <div className="rounded-xl bg-white/4 px-3 py-2 text-sm text-zinc-400">
            Closest guess wins the most{market.unit ? ` · in ${market.unit}` : ''}
        </div>
    )
}

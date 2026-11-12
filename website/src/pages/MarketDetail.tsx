import { clsx } from 'clsx'
import { ArrowLeft, Clock, Info, Trophy, Users } from 'lucide-react'
import { Link, useParams } from 'react-router'

import {
    useMarket,
    useMarketHistory,
    useMarketPositions,
    useMarketWagers,
    useMe,
} from '@/api/hooks'
import type { Market, Position, Wager } from '@/api/types'
import { BetPanel } from '@/components/BetPanel'
import { GuessChart, ProbabilityChart } from '@/components/charts'
import { ProbabilityBar } from '@/components/ProbabilityBar'
import { Avatar, Copium, EmptyState, Spinner, StatusBadge } from '@/components/ui'
import { formatDate, formatNumber, formatRelative, formatValue } from '@/lib/format'

export function MarketDetail() {
    const id = Number(useParams().id)
    const { data: me } = useMe()
    const { data: market, isPending, isError } = useMarket(id)
    const { data: positions = [] } = useMarketPositions(id)

    if (isPending) return <Spinner />
    if (isError) {
        return (
            <EmptyState title="Market not found">
                <Link to="/markets" className="text-copium underline">
                    Back to all markets
                </Link>
            </EmptyState>
        )
    }

    const mine = positions.filter((p) => p.userId === me?.id)

    return (
        <div className="flex flex-col gap-6">
            <Link
                to="/markets"
                className="inline-flex w-fit items-center gap-1 rounded-lg text-sm text-zinc-400 focus-ring hover:text-white"
            >
                <ArrowLeft className="size-4" /> All markets
            </Link>

            <div className="grid gap-6 lg:grid-cols-[1fr_22rem]">
                <div className="flex min-w-0 flex-col gap-6">
                    <Header market={market} />
                    <ResolutionBanner market={market} />
                    <ChartCard market={market} positions={positions} />
                    {market.description && (
                        <section className="card p-5">
                            <h2 className="mb-2 flex items-center gap-2 font-display font-semibold">
                                <Info className="size-4 text-zinc-400" /> Resolution rules
                            </h2>
                            <p className="text-sm whitespace-pre-line text-zinc-300">
                                {market.description}
                            </p>
                        </section>
                    )}
                    <PositionsCard market={market} positions={positions} myId={me?.id} />
                </div>

                <div className="flex flex-col gap-6 lg:sticky lg:top-24 lg:h-fit">
                    <BetPanel market={market} myPositions={mine} />
                    <ActivityCard id={id} />
                </div>
            </div>
        </div>
    )
}

function Header({ market }: { market: Market }) {
    return (
        <header className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-3">
                <StatusBadge status={market.status} />
                {(market.status === 'open' || market.status === 'closed') && (
                    <span className="inline-flex items-center gap-1 text-sm text-zinc-400">
                        <Clock className="size-4" />
                        {market.status === 'open' ? 'Closes ' : 'Closed '}
                        {formatRelative(market.closesAt)}
                        <span className="text-zinc-600">· {formatDate(market.closesAt)}</span>
                    </span>
                )}
            </div>
            <h1 className="font-display text-3xl leading-tight font-bold tracking-tight text-balance sm:text-4xl">
                {market.title}
            </h1>
            <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm text-zinc-400">
                <span className="inline-flex items-center gap-1.5">
                    Pool <Copium amount={market.pool.total} className="text-zinc-100" />
                </span>
                <span className="inline-flex items-center gap-1.5">
                    <Users className="size-4" /> {market.pool.participants} betting
                </span>
                {market.kind === 'numeric' && market.tolerance !== null && (
                    <span title="A guess this far off gets half the payout weight of a perfect guess">
                        Tolerance ±{formatValue(market.tolerance, market.unit)}
                    </span>
                )}
            </div>
        </header>
    )
}

function ResolutionBanner({ market }: { market: Market }) {
    if (market.status !== 'resolved' && market.status !== 'cancelled') return null
    if (market.status === 'cancelled') {
        return (
            <div className="card border-zinc-500/30 p-4 text-sm text-zinc-300">
                This market was cancelled and every bet was refunded.
                {market.resolutionNote && (
                    <span className="text-zinc-400"> {market.resolutionNote}</span>
                )}
            </div>
        )
    }
    const result =
        market.kind === 'binary'
            ? (market.resolvedOutcome ?? '').toUpperCase()
            : formatValue(market.resolvedValue ?? 0, market.unit)
    return (
        <div className="flex items-center gap-4 card border-violet/40 bg-violet/10 p-5">
            <Trophy className="size-8 shrink-0 text-copium" />
            <div>
                <p className="text-sm text-zinc-400">
                    Resolved {formatRelative(market.resolvedAt ?? market.closesAt)}
                </p>
                <p className="font-display text-2xl font-bold">{result}</p>
                {market.resolutionNote && (
                    <p className="mt-1 text-sm text-zinc-300">{market.resolutionNote}</p>
                )}
            </div>
        </div>
    )
}

function ChartCard({ market, positions }: { market: Market; positions: Position[] }) {
    const { data: history = [], dataUpdatedAt } = useMarketHistory(market.id)
    return (
        <section className="flex flex-col gap-4 card p-5">
            {market.kind === 'binary' ? (
                <>
                    <ProbabilityBar probability={market.pool.yesProbability} size="lg" />
                    {history.length > 0 ? (
                        <ProbabilityChart
                            points={history}
                            until={Math.min(
                                dataUpdatedAt,
                                new Date(market.resolvedAt ?? market.closesAt).getTime(),
                            )}
                        />
                    ) : (
                        <p className="py-10 text-center text-sm text-zinc-500">
                            No bets yet. Be the first!
                        </p>
                    )}
                </>
            ) : (
                <>
                    <h2 className="font-display font-semibold">Where the crowd is guessing</h2>
                    {positions.length > 0 ? (
                        <GuessChart
                            positions={positions}
                            resolvedValue={market.resolvedValue}
                            unit={market.unit}
                        />
                    ) : (
                        <p className="py-10 text-center text-sm text-zinc-500">
                            No guesses yet. Be the first!
                        </p>
                    )}
                </>
            )}
        </section>
    )
}

function PositionsCard({
    market,
    positions,
    myId,
}: {
    market: Market
    positions: Position[]
    myId: number | undefined
}) {
    if (positions.length === 0) return null
    return (
        <section className="card p-5">
            <h2 className="mb-3 font-display font-semibold">Who&apos;s in</h2>
            <ul className="flex flex-col divide-y divide-white/5">
                {positions.map((p) => (
                    <li
                        key={`${p.userId}-${p.side ?? 'guess'}`}
                        className={clsx(
                            'flex items-center gap-3 py-2.5',
                            p.userId === myId && 'font-semibold',
                        )}
                    >
                        <Avatar name={p.displayName} url={p.avatarUrl} size="sm" />
                        <span className="flex-1 truncate text-sm">{p.displayName}</span>
                        <PositionChoice position={p} unit={market.unit} />
                        <Copium amount={p.stake} className="w-20 justify-end text-sm" />
                        {p.payout !== null && (
                            <Copium
                                amount={p.payout - p.stake}
                                signed
                                className={clsx(
                                    'w-20 justify-end text-sm',
                                    p.payout >= p.stake ? 'text-yes' : 'text-no',
                                )}
                            />
                        )}
                    </li>
                ))}
            </ul>
        </section>
    )
}

function PositionChoice({
    position,
    unit,
}: {
    position: Pick<Position, 'side' | 'guess'>
    unit: string | null
}) {
    if (position.side) {
        return (
            <span
                className={clsx(
                    'rounded-md px-2 py-0.5 text-xs font-bold uppercase',
                    position.side === 'yes' ? 'bg-yes/15 text-yes' : 'bg-no/15 text-no',
                )}
            >
                {position.side}
            </span>
        )
    }
    return (
        <span className="rounded-md bg-violet/15 px-2 py-0.5 text-xs font-semibold text-violet-300 tabular-nums">
            {formatValue(position.guess ?? 0, unit)}
        </span>
    )
}

function ActivityCard({ id }: { id: number }) {
    const { data: wagers = [] } = useMarketWagers(id)
    if (wagers.length === 0) return null
    return (
        <section className="card p-5">
            <h2 className="mb-3 font-display font-semibold">Latest bets</h2>
            <ul className="flex max-h-80 flex-col gap-2.5 overflow-y-auto">
                {wagers.map((w: Wager) => (
                    <li key={w.id} className="flex items-center gap-2 text-sm">
                        <Avatar name={w.displayName} url={w.avatarUrl} size="sm" />
                        <span className="truncate">{w.displayName}</span>
                        <PositionChoice position={w} unit={null} />
                        <span className="ml-auto text-xs whitespace-nowrap text-zinc-500">
                            {formatNumber(w.amount)} · {formatRelative(w.createdAt)}
                        </span>
                    </li>
                ))}
            </ul>
        </section>
    )
}

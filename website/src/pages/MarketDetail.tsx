import { clsx } from 'clsx'
import { ArrowLeft, Clock, EyeOff, Info, Trophy, Users } from 'lucide-react'
import { useTranslation } from 'react-i18next'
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
import { MarketAdminActions } from '@/components/MarketAdminActions'
import { GuessChart, OptionChart, ProbabilityChart } from '@/components/charts'
import { OptionBars } from '@/components/OptionBars'
import { ProbabilityBar } from '@/components/ProbabilityBar'
import { Tag } from '@/components/tags'
import { Avatar, Copium, EmptyState, Spinner, StatusBadge } from '@/components/ui'
import { formatDate, formatNumber, formatRelative, formatValue } from '@/lib/format'
import { marketResult, optionColor } from '@/lib/options'

export function MarketDetail() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const { data: me } = useMe()
  const { data: market, isPending, isError } = useMarket(id)
  const { data: positions = [] } = useMarketPositions(id)

  if (isPending) return <Spinner />
  if (isError) {
    return (
      <EmptyState title={t('market.notFound')}>
        <Link to="/markets" className="text-copium underline">
          {t('market.backToAll')}
        </Link>
      </EmptyState>
    )
  }

  const mine = positions.filter((p) => p.userId !== null && p.userId === me?.id)

  return (
    <div className="flex flex-col gap-6">
      <Link
        to="/markets"
        className="inline-flex w-fit items-center gap-1 rounded-lg text-sm text-zinc-400 focus-ring hover:text-white"
      >
        <ArrowLeft className="size-4" /> {t('market.all')}
      </Link>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="flex min-w-0 flex-col gap-6">
          <Header market={market} />
          <ResolutionBanner market={market} />
          <ChartCard market={market} positions={positions} />
          {market.description && (
            <section className="card p-5">
              <h2 className="mb-2 flex items-center gap-2 font-display font-semibold">
                <Info className="size-4 text-zinc-400" /> {t('market.rules')}
              </h2>
              <p className="text-sm whitespace-pre-line text-zinc-300">{market.description}</p>
            </section>
          )}
          <PositionsCard market={market} positions={positions} myId={me?.id} />
        </div>

        <div className="flex min-w-0 flex-col gap-6 lg:sticky lg:top-24 lg:h-fit">
          <BetPanel market={market} myPositions={mine} />
          <ActivityCard market={market} />
        </div>
      </div>
    </div>
  )
}

function Header({ market }: { market: Market }) {
  const { t } = useTranslation()
  return (
    <header className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <StatusBadge status={market.status} />
        {(market.status === 'open' || market.status === 'closed') && (
          <span className="inline-flex items-center gap-1 text-sm text-zinc-400">
            <Clock className="size-4" />
            {t(market.status === 'open' ? 'market.closes' : 'market.closed', {
              when: formatRelative(market.closesAt),
            })}
            <span className="text-zinc-600">· {formatDate(market.closesAt)}</span>
          </span>
        )}
        <MarketAdminActions market={market} className="ml-auto" />
      </div>
      <h1 className="font-display text-3xl leading-tight font-bold tracking-tight text-balance wrap-break-word sm:text-4xl">
        {market.title}
      </h1>
      {market.tags.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label={t('common.tags')}>
          {market.tags.map((tag) => (
            <li key={tag}>
              <Link
                to={`/markets?${new URLSearchParams({ tag }).toString()}`}
                className="rounded-md focus-ring transition hover:brightness-125"
              >
                <Tag name={tag} />
              </Link>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-zinc-400">
        {market.creator && (
          <span className="inline-flex min-w-0 items-center gap-1.5">
            <Avatar name={market.creator.displayName} url={market.creator.avatarUrl} size="sm" />
            <span className="truncate">
              {t('common.by')} <span className="text-zinc-100">{market.creator.displayName}</span>
            </span>
          </span>
        )}
        <span className="inline-flex items-center gap-1.5">
          {t('market.pool')} <Copium amount={market.pool.total} className="text-zinc-100" />
        </span>
        <span className="inline-flex items-center gap-1.5">
          <Users className="size-4" />{' '}
          {t('market.participants', { number: formatNumber(market.pool.participants) })}
        </span>
        {market.kind === 'numeric' && market.tolerance !== null && (
          <span title={t('market.toleranceHint')}>
            {t('common.tolerance')} ±{formatValue(market.tolerance, market.unit)}
          </span>
        )}
      </div>
    </header>
  )
}

function ResolutionBanner({ market }: { market: Market }) {
  const { t } = useTranslation()
  if (market.status !== 'resolved' && market.status !== 'cancelled') return null
  if (market.status === 'cancelled') {
    return (
      <div className="card border-zinc-500/30 p-4 text-sm text-zinc-300">
        {t('market.cancelled')}
        {market.resolutionNote && <span className="text-zinc-400"> {market.resolutionNote}</span>}
      </div>
    )
  }
  const result = marketResult(market)
  return (
    <div className="flex items-center gap-4 card border-violet/40 bg-violet/10 p-5">
      <Trophy className="size-8 shrink-0 text-copium" />
      <div>
        <p className="text-sm text-zinc-400">
          {t('market.resolved', { when: formatRelative(market.resolvedAt ?? market.closesAt) })}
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
  const { t } = useTranslation()
  const { data: history = [], dataUpdatedAt } = useMarketHistory(market.id)
  const until = Math.min(dataUpdatedAt, new Date(market.resolvedAt ?? market.closesAt).getTime())
  return (
    <section className="flex flex-col gap-4 card p-5">
      {market.kind === 'choice' ? (
        <>
          <OptionBars options={market.options} winnerId={market.resolvedOptionId} showPools />
          {history.length > 0 ? (
            <OptionChart options={market.options} points={history} until={until} />
          ) : (
            <p className="py-10 text-center text-sm text-zinc-500">{t('market.noBets')}</p>
          )}
        </>
      ) : market.kind === 'binary' ? (
        <>
          <ProbabilityBar probability={market.pool.yesProbability} size="lg" />
          {history.length > 0 ? (
            <ProbabilityChart points={history} until={until} />
          ) : (
            <p className="py-10 text-center text-sm text-zinc-500">{t('market.noBets')}</p>
          )}
        </>
      ) : (
        <>
          <h2 className="font-display font-semibold">{t('market.crowd')}</h2>
          {positions.length > 0 ? (
            <GuessChart
              positions={positions}
              resolvedValue={market.resolvedValue}
              unit={market.unit}
            />
          ) : (
            <p className="py-10 text-center text-sm text-zinc-500">{t('market.noGuesses')}</p>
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
  const { t } = useTranslation()
  if (positions.length === 0) return null
  // Until the market is resolved the API only names your own positions.
  const visible = positions.filter((p) => p.userId !== null)
  const hidden = visible.length < positions.length
  const others = market.pool.participants - (visible.length > 0 ? 1 : 0)
  return (
    <section className="card p-5">
      <h2 className="mb-3 font-display font-semibold">{t('market.whosIn')}</h2>
      {hidden && (
        <p
          className={clsx(
            'flex items-center gap-2 text-sm text-zinc-400',
            visible.length > 0 && 'mb-3',
          )}
        >
          <EyeOff className="size-4 shrink-0" />
          {t('market.othersIn', { count: others, number: formatNumber(others) })}
        </p>
      )}
      <ul className="flex flex-col divide-y divide-white/5">
        {visible.map((p) => (
          <li
            key={`${p.userId}-${p.side ?? p.optionId ?? 'guess'}`}
            className={clsx('flex items-center gap-3 py-2.5', p.userId === myId && 'font-semibold')}
          >
            <Avatar name={p.displayName ?? ''} url={p.avatarUrl} size="sm" />
            <span className="flex-1 truncate text-sm">{p.displayName}</span>
            <PositionChoice position={p} market={market} />
            <Copium amount={p.stake} className="w-20 justify-end text-sm" />
            {p.payout !== null && (
              <Copium
                amount={p.payout - (p.stake - p.freeStake)}
                signed
                className={clsx(
                  'w-20 justify-end text-sm',
                  p.payout >= p.stake - p.freeStake ? 'text-yes' : 'text-no',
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
  market,
}: {
  position: Pick<Position, 'side' | 'guess' | 'optionId' | 'optionLabel'>
  market: Market
}) {
  const { t } = useTranslation()
  if (position.optionId !== null) {
    const index = market.options.findIndex((o) => o.id === position.optionId)
    const color = optionColor(Math.max(index, 0))
    return (
      <span
        className="max-w-32 truncate rounded-md px-2 py-0.5 text-xs font-semibold"
        style={{ backgroundColor: `${color}26`, color }}
        title={position.optionLabel ?? undefined}
      >
        {position.optionLabel}
      </span>
    )
  }
  if (position.side) {
    return (
      <span
        className={clsx(
          'rounded-md px-2 py-0.5 text-xs font-bold uppercase',
          position.side === 'yes' ? 'bg-yes/15 text-yes' : 'bg-no/15 text-no',
        )}
      >
        {t(`common.${position.side}`)}
      </span>
    )
  }
  return (
    <span className="rounded-md bg-violet/15 px-2 py-0.5 text-xs font-semibold text-violet-300 tabular-nums">
      {formatValue(position.guess ?? 0, market.unit)}
    </span>
  )
}

function ActivityCard({ market }: { market: Market }) {
  const { t } = useTranslation()
  const { data: wagers = [] } = useMarketWagers(market.id)
  if (wagers.length === 0) return null
  return (
    <section className="card p-5">
      <h2 className="mb-3 font-display font-semibold">
        {market.status === 'resolved' ? t('market.latestBets') : t('market.yourBets')}
      </h2>
      <ul className="flex max-h-80 flex-col gap-2.5 overflow-y-auto">
        {wagers.map((w: Wager) => (
          <li key={w.id} className="flex items-center gap-2 text-sm">
            <Avatar name={w.displayName} url={w.avatarUrl} size="sm" />
            <span className="truncate">{w.displayName}</span>
            <PositionChoice position={w} market={market} />
            <span className="ml-auto text-xs whitespace-nowrap text-zinc-500">
              {formatNumber(w.amount)} · {formatRelative(w.createdAt)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}

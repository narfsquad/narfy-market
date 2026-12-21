import { clsx } from 'clsx'
import { CircleCheck, Clock, Hash, ListChecks, Trophy, Users } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import type { Market } from '@/api/types'
import { useMe } from '@/api/hooks'
import { formatRelative } from '@/lib/format'
import { marketResult } from '@/lib/options'

import { MarketAdminActions } from './MarketAdminActions'
import { OptionBars } from './OptionBars'
import { ProbabilityBar } from './ProbabilityBar'
import { Tag } from './tags'
import { Avatar, Copium, StatusBadge } from './ui'

export function MarketCard({ market }: { market: Market }) {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const adminActions = me?.isAdmin && (market.status === 'open' || market.status === 'closed')
  return (
    // The admin buttons sit beside the link, since buttons may not be nested in a link.
    <div className="relative flex">
      <Link
        to={`/markets/${market.id}`}
        className="group flex flex-1 flex-col gap-4 card p-5 focus-ring transition hover:-translate-y-0.5 hover:border-copium/30 hover:shadow-copium/5"
      >
        <div className={clsx('flex items-start justify-between gap-3', adminActions && 'pr-20')}>
          <StatusBadge status={market.status} />
          <span className="inline-flex items-center gap-1 text-xs text-zinc-500">
            {market.kind === 'numeric' && <Hash className="size-3.5" />}
            {market.kind === 'choice' && <ListChecks className="size-3.5" />}
            {t(`kind.${market.kind}`)}
          </span>
        </div>

        <h3 className="font-display text-lg leading-snug font-semibold text-balance wrap-break-word group-hover:text-white">
          {market.title}
        </h3>
        {market.creator && (
          <div className="-mt-2 flex items-center gap-1.5 text-xs text-zinc-400">
            <Avatar name={market.creator.displayName} url={market.creator.avatarUrl} size="sm" />
            <span className="truncate">
              {t('common.by')} {market.creator.displayName}
            </span>
          </div>
        )}
        {market.tags.length > 0 && (
          <ul className="flex flex-wrap gap-1.5" aria-label={t('common.tags')}>
            {market.tags.map((tag) => (
              <li key={tag}>
                <Tag name={tag} />
              </li>
            ))}
          </ul>
        )}

        <div className="mt-auto flex flex-col gap-3">
          <MarketOutcome market={market} />
          {market.myStake > 0 && (
            <div className="flex items-center justify-between rounded-xl bg-copium/8 px-3 py-2 text-sm">
              <span className="inline-flex items-center gap-1.5 text-zinc-300">
                <CircleCheck className="size-4 text-copium" /> {t('card.yourBet')}
              </span>
              <Copium amount={market.myStake} className="text-white" />
            </div>
          )}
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
      <MarketAdminActions market={market} className="absolute top-4 right-4" />
    </div>
  )
}

function MarketOutcome({ market }: { market: Market }) {
  const { t } = useTranslation()
  if (market.status === 'resolved') {
    const result = marketResult(market)
    return (
      <div className="flex items-center gap-2 rounded-xl bg-violet/10 px-3 py-2 text-sm">
        <Trophy className="size-4 text-violet-300" />
        <span className="text-zinc-400">{t('card.result')}</span>
        <span className="font-semibold text-white">{result}</span>
      </div>
    )
  }
  if (market.kind === 'binary') return <ProbabilityBar probability={market.pool.yesProbability} />
  if (market.kind === 'choice') return <OptionBars options={market.options} limit={3} />
  return (
    <div className="rounded-xl bg-white/4 px-3 py-2 text-sm text-zinc-400">
      {market.unit ? t('card.closestWinsUnit', { unit: market.unit }) : t('card.closestWins')}
    </div>
  )
}

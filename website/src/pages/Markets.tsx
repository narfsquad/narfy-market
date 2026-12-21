import { clsx } from 'clsx'
import { ArrowLeft, Crown, History } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'

import { useLeaderboard, useMarkets, useMe } from '@/api/hooks'
import type { Market } from '@/api/types'
import { MarketCard } from '@/components/MarketCard'
import { RequestMarketButton } from '@/components/RequestMarketDialog'
import { Tag } from '@/components/tags'
import { Avatar, Button, Copium, EmptyState, inputClass, Spinner } from '@/components/ui'
import { historySorts, liveSorts, sortOpenMarkets } from '@/lib/sort'

const isSettled = (m: Market) => m.status === 'resolved' || m.status === 'cancelled'

export function Markets() {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const { data: markets = [], isPending } = useMarkets()
  // The view lives in the URL, so the back button and shared links work.
  const [params, setParams] = useSearchParams()
  const showHistory = params.get('view') === 'history'
  const activeTag = params.get('tag')
  const sorts = showHistory ? historySorts : liveSorts
  const sort = sorts.find((s) => s.id === params.get('sort')) ?? sorts[0]

  const setParam = (key: 'view' | 'tag' | 'sort', value: string | null) =>
    setParams((prev) => {
      const next = new URLSearchParams(prev)
      if (value === null) next.delete(key)
      else next.set(key, value)
      return next
    })

  const inView = markets.filter((m) => isSettled(m) === showHistory)
  // Keep the active tag in the list even without matches, so it can be unset.
  const tags = [...new Set([...inView.flatMap((m) => m.tags), ...(activeTag ? [activeTag] : [])])]
  const visible = inView.filter((m) => activeTag === null || m.tags.includes(activeTag))

  const open = sortOpenMarkets(
    visible.filter((m) => m.status === 'open'),
    sort,
  )
  // Too late to bet here, so there is no point in listing those without one first.
  const waiting = visible.filter((m) => m.status === 'closed').toSorted(sort.compare)
  const history = visible.toSorted(sort.compare)

  const sortSelect = (
    <label className="ml-auto flex items-center gap-2 text-sm whitespace-nowrap text-zinc-400">
      {t('markets.sortBy')}
      <select
        className={clsx(inputClass, 'w-auto scheme-dark')}
        value={sort.id}
        onChange={(e) => setParam('sort', e.target.value === sorts[0].id ? null : e.target.value)}
      >
        {sorts.map((s) => (
          <option key={s.id} value={s.id} className="bg-ink-850">
            {t(`sort.${s.id}`)}
          </option>
        ))}
      </select>
    </label>
  )

  return (
    <div className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,1fr)_18rem]">
      <section className="flex flex-col gap-6">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="min-w-0">
            <h1 className="font-display text-3xl font-bold tracking-tight wrap-anywhere">
              {showHistory
                ? t('markets.history')
                : t('markets.greeting', { name: me?.displayName ?? t('markets.greetingFallback') })}
            </h1>
            {showHistory && <p className="mt-1 text-zinc-400">{t('markets.historyIntro')}</p>}
          </div>
          <div className="flex flex-wrap gap-2">
            <Button
              variant="secondary"
              onClick={() => setParam('view', showHistory ? null : 'history')}
            >
              {showHistory ? <ArrowLeft className="size-4" /> : <History className="size-4" />}
              {showHistory ? t('markets.backToOpen') : t('markets.history')}
            </Button>
            <RequestMarketButton />
          </div>
        </div>

        {(tags.length > 0 || showHistory) && (
          <div className="flex flex-wrap items-center justify-between gap-3">
            {tags.length > 0 && (
              <div
                className="flex flex-wrap gap-2"
                role="group"
                aria-label={t('markets.filterByTag')}
              >
                {tags
                  .toSorted((a, b) => a.localeCompare(b))
                  .map((tag) => (
                    <button
                      key={tag}
                      type="button"
                      aria-pressed={tag === activeTag}
                      onClick={() => setParam('tag', tag === activeTag ? null : tag)}
                      className="rounded-md focus-ring transition hover:brightness-125"
                    >
                      <Tag name={tag} active={tag === activeTag} />
                    </button>
                  ))}
              </div>
            )}
            {showHistory && sortSelect}
          </div>
        )}

        {isPending ? (
          <Spinner />
        ) : showHistory ? (
          <MarketGrid markets={history} empty={<EmptyState title={t('markets.historyEmpty')} />} />
        ) : (
          <>
            <MarketSection title={t('markets.open')} count={open.length} action={sortSelect}>
              <MarketGrid
                markets={open}
                empty={<EmptyState title={t('markets.empty')}>{t('markets.emptyHint')}</EmptyState>}
              />
            </MarketSection>
            {waiting.length > 0 && (
              <MarketSection title={t('markets.waiting')} count={waiting.length}>
                <MarketGrid markets={waiting} />
              </MarketSection>
            )}
          </>
        )}
      </section>

      <Leaderboard />
    </div>
  )
}

function MarketSection({
  title,
  count,
  action,
  children,
}: {
  title: string
  count: number
  action?: ReactNode
  children: ReactNode
}) {
  return (
    <section className="flex flex-col gap-4" aria-label={title}>
      <div className="flex items-center justify-between gap-3">
        <h2 className="font-display text-xl font-semibold">
          {title}
          <span className="ml-2 text-sm font-medium text-zinc-500 tabular-nums">{count}</span>
        </h2>
        {action}
      </div>
      {children}
    </section>
  )
}

function MarketGrid({ markets, empty }: { markets: Market[]; empty?: ReactNode }) {
  if (markets.length === 0) return empty
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
      {markets.map((m) => (
        <MarketCard key={m.id} market={m} />
      ))}
    </div>
  )
}

function Leaderboard() {
  const { t } = useTranslation()
  const { data: entries } = useLeaderboard()
  const { data: me } = useMe()

  return (
    <aside className="h-fit card p-5 lg:sticky lg:top-24">
      <h2 className="mb-4 flex items-center gap-2 font-display text-lg font-semibold">
        <Crown className="size-5 text-copium" /> {t('markets.leaderboard')}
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
      <p className="mt-4 text-xs text-zinc-500">{t('markets.netWorth')}</p>
    </aside>
  )
}

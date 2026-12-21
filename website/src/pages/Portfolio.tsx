import { clsx } from 'clsx'
import { LogOut } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'

import { useLedger, useLogout, useMe, useMyRequests, usePortfolio } from '@/api/hooks'
import { Avatar, Button, Copium, EmptyState, Spinner, StatusBadge } from '@/components/ui'
import { formatRelative, formatValue } from '@/lib/format'

export function Portfolio() {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const { data: positions, isPending } = usePortfolio()
  const { data: ledger = [] } = useLedger()
  const { data: requests = [] } = useMyRequests()
  const logout = useLogout()
  const navigate = useNavigate()

  const atStake =
    positions
      ?.filter((p) => p.marketStatus === 'open' || p.marketStatus === 'closed')
      .reduce((s, p) => s + p.stake - p.freeStake, 0) ?? 0
  const won =
    positions?.reduce(
      (s, p) => s + (p.payout ?? 0) - (p.payout === null ? 0 : p.stake - p.freeStake),
      0,
    ) ?? 0

  return (
    <div className="flex flex-col gap-8">
      {me && (
        <div className="flex items-center gap-4">
          <Avatar name={me.displayName} url={me.avatarUrl} size="lg" />
          <div className="flex min-w-0 flex-1 flex-col items-start gap-2 sm:flex-row sm:items-center sm:gap-4">
            <h1 className="w-full min-w-0 truncate font-display text-3xl font-bold tracking-tight sm:w-auto sm:flex-1">
              {me.displayName}
            </h1>
            <Button
              variant="secondary"
              className="shrink-0"
              loading={logout.isPending}
              onClick={() => logout.mutate(undefined, { onSuccess: () => void navigate('/') })}
            >
              {!logout.isPending && <LogOut className="size-4" />}
              {t('portfolio.logout')}
            </Button>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <Stat label={t('portfolio.balance')} value={<Copium amount={me?.balance ?? 0} />} />
        <Stat label={t('portfolio.atStake')} value={<Copium amount={atStake} />} />
        <Stat
          label={t('portfolio.profit')}
          value={<Copium amount={won} signed className={won >= 0 ? 'text-yes' : 'text-no'} />}
        />
      </div>

      <section className="flex flex-col gap-3">
        <h2 className="font-display text-xl font-semibold">{t('portfolio.bets')}</h2>
        {isPending && <Spinner />}
        {positions?.length === 0 && (
          <EmptyState title={t('portfolio.betsEmpty')}>{t('portfolio.betsEmptyHint')}</EmptyState>
        )}
        <div className="divide-y divide-white/5 card">
          {positions?.map((p) => (
            <Link
              key={`${p.marketId}-${p.side ?? p.optionId ?? 'guess'}`}
              to={`/markets/${p.marketId}`}
              className="flex flex-wrap items-center gap-3 px-5 py-3 transition hover:bg-white/3"
            >
              <StatusBadge status={p.marketStatus} />
              <span className="min-w-40 flex-1 truncate font-medium">{p.marketTitle}</span>
              <span className="text-sm text-zinc-400">
                {p.side
                  ? t(`common.${p.side}`).toUpperCase()
                  : (p.optionLabel ?? formatValue(p.guess ?? 0, p.unit))}
              </span>
              <Copium amount={p.stake} className="text-sm" />
              {p.payout !== null && (
                <Copium
                  amount={p.payout - (p.stake - p.freeStake)}
                  signed
                  className={clsx(
                    'text-sm',
                    p.payout >= p.stake - p.freeStake ? 'text-yes' : 'text-no',
                  )}
                />
              )}
            </Link>
          ))}
        </div>
      </section>

      <div className="grid grid-cols-1 gap-8 lg:grid-cols-2">
        <section className="flex flex-col gap-3">
          <h2 className="font-display text-xl font-semibold">{t('portfolio.transactions')}</h2>
          <ul className="divide-y divide-white/5 card">
            {ledger.map((e) => (
              <li key={e.id} className="flex items-center gap-3 px-5 py-2.5 text-sm">
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{t(`portfolio.reason.${e.reason}`)}</p>
                  <p className="truncate text-xs text-zinc-500">
                    {e.marketTitle ?? '—'} · {formatRelative(e.createdAt)}
                  </p>
                </div>
                <Copium amount={e.delta} signed className={e.delta > 0 ? 'text-yes' : 'text-no'} />
              </li>
            ))}
          </ul>
        </section>

        <section className="flex flex-col gap-3">
          <h2 className="font-display text-xl font-semibold">{t('portfolio.suggestions')}</h2>
          {requests.length === 0 && (
            <p className="text-sm text-zinc-500">{t('portfolio.suggestionsEmpty')}</p>
          )}
          <ul className="flex flex-col gap-2">
            {requests.map((r) => (
              <li key={r.id} className="flex flex-col gap-1 card px-5 py-3">
                <div className="flex items-center gap-2">
                  <span
                    className={clsx(
                      'rounded-full px-2 py-0.5 text-xs font-semibold',
                      r.status === 'pending' && 'bg-amber-400/15 text-amber-300',
                      r.status === 'approved' && 'bg-yes/15 text-yes',
                      r.status === 'rejected' && 'bg-no/15 text-no',
                    )}
                  >
                    {t(`requestStatus.${r.status}`)}
                  </span>
                  <span className="truncate font-medium">{r.title}</span>
                </div>
                {r.reviewNote && (
                  <p className="text-xs text-zinc-400">
                    {t('portfolio.quote', { text: r.reviewNote })}
                  </p>
                )}
                {r.marketId && (
                  <Link to={`/markets/${r.marketId}`} className="text-xs text-copium underline">
                    {t('portfolio.goToMarket')}
                  </Link>
                )}
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  )
}

function Stat({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="card p-5">
      <p className="text-sm text-zinc-400">{label}</p>
      <p className="mt-1 font-display text-2xl">{value}</p>
    </div>
  )
}

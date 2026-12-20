import { clsx } from 'clsx'
import { Lock } from 'lucide-react'
import { useState, type SubmitEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useMe, usePlaceWager } from '@/api/hooks'
import type { Market, Position, Side } from '@/api/types'
import { useCelebrate } from '@/lib/celebrate'
import { formatMultiplier, formatNumber, formatPercent } from '@/lib/format'
import { multiplier, outcomeMultiplier, parimutuelPayout, projectedPayout } from '@/lib/odds'
import { optionColor } from '@/lib/options'

import { Button, Copium, Field, inputClass } from './ui'

const quickAmounts = [10, 50, 100, 250]

/**
 * Lets the user place or top up a bet. A fresh idempotency key is kept per
 * intended bet: double clicks or retries reuse it, so the server books once.
 */
export function BetPanel({ market, myPositions }: { market: Market; myPositions: Position[] }) {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const place = usePlaceWager()
  const celebrate = useCelebrate()

  const lockedGuess = myPositions.find((p) => p.guess !== null)?.guess ?? null
  const [side, setSide] = useState<Side>('yes')
  const [optionId, setOptionId] = useState<number | null>(market.options[0]?.id ?? null)
  const option = market.options.find((o) => o.id === optionId)
  const [guess, setGuess] = useState(lockedGuess?.toString() ?? '')
  const [amount, setAmount] = useState('')
  const [idempotencyKey, setIdempotencyKey] = useState(() => crypto.randomUUID())

  const balance = me?.balance ?? 0
  const value = Number(amount) || 0
  const canBet = market.status === 'open'
  // The house pays this much of the first bet, so nobody is too broke to play.
  const { freeStake } = market
  const spendable = balance + freeStake
  const tooMuch = value > spendable

  // Any change of intent is a new bet and gets a new key.
  const change =
    <T,>(setter: (v: T) => void) =>
    (v: T) => {
      setter(v)
      setIdempotencyKey(crypto.randomUUID())
    }

  const submit = (e: SubmitEvent) => {
    e.preventDefault()
    place.mutate(
      {
        marketId: market.id,
        amount: value,
        idempotencyKey,
        ...(market.kind === 'binary'
          ? { side }
          : market.kind === 'choice'
            ? { optionId: optionId ?? undefined }
            : { guess: Number(guess) }),
      },
      {
        onSuccess: (result) => {
          const allIn = value > freeStake && result.balance === 0
          celebrate(value, allIn)
          toast.success(
            allIn
              ? t('bet.successAllIn', { amount: formatNumber(value) })
              : t('bet.success', { amount: formatNumber(value) }),
          )
          setAmount('')
          setIdempotencyKey(crypto.randomUUID())
        },
        onError: (err) => toast.error(err instanceof ApiError ? err.description : t('bet.failed')),
      },
    )
  }

  if (!canBet) {
    return (
      <div className="flex flex-col items-center gap-2 card p-6 text-center">
        <Lock className="size-6 text-zinc-500" />
        <p className="font-display font-semibold">{t('bet.closed')}</p>
        <p className="text-sm text-zinc-400">
          {market.status === 'closed' ? t('bet.closedWaiting') : t('bet.closedSettled')}
        </p>
      </div>
    )
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-4 card p-5">
      <h2 className="font-display text-lg font-semibold">{t('bet.title')}</h2>

      {market.kind === 'binary' ? (
        <div className="grid grid-cols-2 gap-2">
          {(['yes', 'no'] as const).map((s) => {
            const m = multiplier(market.pool, s)
            const p = s === 'yes' ? market.pool.yesProbability : 1 - market.pool.yesProbability
            return (
              <button
                key={s}
                type="button"
                onClick={() => change(setSide)(s)}
                className={clsx(
                  'flex flex-col items-center rounded-xl border-2 py-3 focus-ring transition',
                  s === 'yes' ? 'text-yes' : 'text-no',
                  side === s
                    ? s === 'yes'
                      ? 'border-yes bg-yes/15'
                      : 'border-no bg-no/15'
                    : 'border-white/8 bg-white/3 hover:border-white/20',
                )}
              >
                <span className="text-lg font-bold uppercase">{t(`common.${s}`)}</span>
                <span className="text-xs text-zinc-400 tabular-nums">
                  {formatPercent(p)} · {m ? formatMultiplier(m) : t('bet.first')}
                </span>
              </button>
            )
          })}
        </div>
      ) : market.kind === 'choice' ? (
        <div className="flex flex-col gap-2" role="radiogroup" aria-label={t('bet.answer')}>
          {market.options.map((o, index) => {
            const m = outcomeMultiplier(market.pool.total, o.pool)
            const color = optionColor(index)
            const selected = o.id === optionId
            return (
              <button
                key={o.id}
                type="button"
                role="radio"
                aria-checked={selected}
                onClick={() => change(setOptionId)(o.id)}
                className={clsx(
                  'flex items-center gap-3 rounded-xl border-2 px-3 py-2.5 text-left focus-ring transition',
                  selected ? 'bg-white/8' : 'border-white/8 bg-white/3 hover:border-white/20',
                )}
                style={selected ? { borderColor: color } : undefined}
              >
                <span
                  className="size-2.5 shrink-0 rounded-full"
                  style={{ backgroundColor: color }}
                />
                <span className="min-w-0 flex-1 truncate font-semibold">{o.label}</span>
                <span className="shrink-0 text-xs text-zinc-400 tabular-nums">
                  {formatPercent(o.probability)} · {m ? formatMultiplier(m) : t('bet.first')}
                </span>
              </button>
            )
          })}
        </div>
      ) : (
        <Field
          label={`${t('bet.guess')}${market.unit ? ` (${market.unit})` : ''}`}
          hint={lockedGuess === null ? t('bet.guessHint') : t('bet.guessLocked')}
        >
          <input
            className={inputClass}
            type="number"
            step="any"
            required
            value={guess}
            disabled={lockedGuess !== null}
            onChange={(e) => change(setGuess)(e.target.value)}
          />
        </Field>
      )}

      <Field
        label={t('bet.amount')}
        hint={freeStake > 0 ? t('bet.freeHint', { amount: formatNumber(freeStake) }) : undefined}
      >
        <div className="relative">
          <input
            className={clsx(
              inputClass,
              'pr-16 text-base font-semibold tabular-nums',
              tooMuch && 'border-no/60',
            )}
            type="number"
            min={1}
            max={spendable}
            step={1}
            required
            placeholder="0"
            value={amount}
            onChange={(e) => change(setAmount)(e.target.value)}
          />
          <span className="absolute top-1/2 right-3 -translate-y-1/2 text-xs text-zinc-500">
            Copium
          </span>
        </div>
      </Field>
      <div className="flex flex-wrap gap-1.5">
        {freeStake > 0 && (
          <button
            type="button"
            onClick={() => change(setAmount)(String(freeStake))}
            className="rounded-lg bg-yes/15 px-2.5 py-1 text-xs font-semibold text-yes focus-ring hover:bg-yes/25"
          >
            {t('bet.free', { amount: formatNumber(freeStake) })}
          </button>
        )}
        {quickAmounts.map((q) => (
          <button
            key={q}
            type="button"
            onClick={() => change(setAmount)(String(value + q))}
            className="rounded-lg bg-white/6 px-2.5 py-1 text-xs font-semibold text-zinc-300 focus-ring hover:bg-white/12"
          >
            +{q}
          </button>
        ))}
        <button
          type="button"
          onClick={() => change(setAmount)(String(spendable))}
          className="rounded-lg bg-copium/12 px-2.5 py-1 text-xs font-semibold text-copium focus-ring hover:bg-copium/20"
        >
          {t('bet.allIn')}
        </button>
      </div>

      {freeStake > 0 && value > 0 && (
        <div className="flex items-center justify-between rounded-xl bg-white/4 px-3 py-2 text-sm">
          <span className="text-zinc-400">{t('bet.youPay')}</span>
          <Copium amount={Math.max(0, value - freeStake)} />
        </div>
      )}

      {market.kind === 'binary' && value > 0 && (
        <div className="flex items-center justify-between rounded-xl bg-white/4 px-3 py-2 text-sm">
          <span className="text-zinc-400">
            {t('bet.payoutIf', { outcome: t(`common.${side}`).toUpperCase() })}
          </span>
          <Copium
            className="text-copium"
            amount={projectedPayout(
              market.pool,
              side,
              myPositions.find((p) => p.side === side)?.stake ?? 0,
              value,
            )}
          />
        </div>
      )}

      {market.kind === 'choice' && option && value > 0 && (
        <div className="flex items-center justify-between gap-3 rounded-xl bg-white/4 px-3 py-2 text-sm">
          <span className="truncate text-zinc-400">
            {t('bet.payoutIf', { outcome: option.label })}
          </span>
          <Copium
            className="shrink-0 text-copium"
            amount={parimutuelPayout(
              market.pool.total,
              option.pool,
              myPositions.find((p) => p.optionId === option.id)?.stake ?? 0,
              value,
            )}
          />
        </div>
      )}

      <Button type="submit" size="lg" loading={place.isPending} disabled={value <= 0 || tooMuch}>
        {tooMuch ? t('bet.tooMuch') : t('bet.submit')}
      </Button>
      <p className="text-center text-xs text-zinc-500">{t('bet.final')}</p>
    </form>
  )
}

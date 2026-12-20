import { clsx } from 'clsx'
import { Trophy } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { MarketOption } from '@/api/types'
import { formatPercent } from '@/lib/format'
import { optionColor } from '@/lib/options'

import { Copium } from './ui'

/**
 * Implied chance of every answer of a multiple choice market, in display
 * order. `limit` shows only the most likely answers (used on cards).
 */
export function OptionBars({
  options,
  winnerId = null,
  limit,
  showPools = false,
}: {
  options: MarketOption[]
  winnerId?: number | null
  limit?: number
  showPools?: boolean
}) {
  const { t } = useTranslation()
  const colored = options.map((option, index) => ({ option, color: optionColor(index) }))
  const shown =
    limit === undefined
      ? colored
      : colored.toSorted((a, b) => b.option.pool - a.option.pool).slice(0, limit)
  const hidden = options.length - shown.length

  return (
    <ul className="flex flex-col gap-2">
      {shown.map(({ option, color }) => {
        const percent = Math.round(option.probability * 100)
        return (
          <li key={option.id} className="flex flex-col gap-1">
            <div className="flex items-center justify-between gap-3 text-xs font-semibold tabular-nums">
              <span
                className={clsx(
                  'inline-flex min-w-0 items-center gap-1.5',
                  winnerId === option.id ? 'text-copium' : 'text-zinc-200',
                )}
              >
                {winnerId === option.id && <Trophy className="size-3.5 shrink-0" />}
                <span className="truncate">{option.label}</span>
              </span>
              <span className="flex shrink-0 items-center gap-2 text-zinc-400">
                {showPools && <Copium amount={option.pool} className="text-zinc-500" />}
                {formatPercent(option.probability)}
              </span>
            </div>
            <div
              className="h-1.5 overflow-hidden rounded-full bg-white/6"
              role="meter"
              aria-valuenow={percent}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label={t('market.chanceOf', { label: option.label })}
            >
              <div
                className="h-full rounded-full transition-all duration-700"
                style={{ width: `${percent}%`, backgroundColor: color }}
              />
            </div>
          </li>
        )
      })}
      {hidden > 0 && (
        <li className="text-xs text-zinc-500">{t('market.moreAnswers', { count: hidden })}</li>
      )}
    </ul>
  )
}

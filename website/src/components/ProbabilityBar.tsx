import { clsx } from 'clsx'
import { useTranslation } from 'react-i18next'

import { formatPercent } from '@/lib/format'

export function ProbabilityBar({
  probability,
  size = 'md',
}: {
  probability: number
  size?: 'md' | 'lg'
}) {
  const { t } = useTranslation()
  const yes = Math.round(probability * 100)
  return (
    <div className="flex flex-col gap-1.5">
      <div
        className={clsx(
          'flex justify-between font-semibold tabular-nums',
          size === 'lg' ? 'text-base' : 'text-xs',
        )}
      >
        <span className="text-yes">
          {t('common.yes').toUpperCase()} {formatPercent(probability)}
        </span>
        <span className="text-no">
          {formatPercent(1 - probability)} {t('common.no').toUpperCase()}
        </span>
      </div>
      <div
        className={clsx(
          'flex overflow-hidden rounded-full bg-no/30',
          size === 'lg' ? 'h-3' : 'h-1.5',
        )}
        role="meter"
        aria-valuenow={yes}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-label={t('market.chanceOfYes')}
      >
        <div
          className="rounded-full bg-gradient-to-r from-emerald-500 to-yes transition-all duration-700"
          style={{ width: `${yes}%` }}
        />
      </div>
    </div>
  )
}

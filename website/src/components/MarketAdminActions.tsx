import { clsx } from 'clsx'
import { Gavel, Pencil } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useMe } from '@/api/hooks'
import type { Market } from '@/api/types'

import { EditMarketDialog } from './EditMarketDialog'
import { SettleDialog } from './SettleDialog'

const iconButton =
  'inline-flex size-8 items-center justify-center rounded-lg bg-white/6 text-zinc-300 ring-1 ring-white/10 focus-ring transition hover:bg-white/12 hover:text-white'

/** Edit and settle shortcuts, shown to admins on markets that are not settled yet. */
export function MarketAdminActions({ market, className }: { market: Market; className?: string }) {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const [dialog, setDialog] = useState<'edit' | 'settle' | null>(null)
  if (!me?.isAdmin || (market.status !== 'open' && market.status !== 'closed')) return null

  return (
    <div className={clsx('flex gap-1.5', className)}>
      <button
        type="button"
        className={iconButton}
        title={t('common.edit')}
        aria-label={t('common.edit')}
        onClick={() => setDialog('edit')}
      >
        <Pencil className="size-4" />
      </button>
      <button
        type="button"
        className={iconButton}
        title={t('admin.settle')}
        aria-label={t('admin.settle')}
        onClick={() => setDialog('settle')}
      >
        <Gavel className="size-4" />
      </button>
      {dialog === 'edit' && <EditMarketDialog market={market} onClose={() => setDialog(null)} />}
      {dialog === 'settle' && <SettleDialog market={market} onClose={() => setDialog(null)} />}
    </div>
  )
}

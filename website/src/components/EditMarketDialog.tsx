import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useUpdateMarket } from '@/api/hooks'
import type { Market, MarketDraft, MarketPatch } from '@/api/types'

import { MarketForm } from './MarketForm'
import { Modal } from './ui'

const toMinute = (iso: string) => Math.floor(new Date(iso).getTime() / 60_000)

function toPatch(market: Market, draft: MarketDraft): MarketPatch {
  const patch: MarketPatch = {
    title: draft.title.trim(),
    description: draft.description.trim(),
    tags: draft.tags,
  }
  if (market.kind === 'numeric') {
    patch.unit = draft.unit ?? ''
    if (draft.tolerance !== market.tolerance) patch.tolerance = draft.tolerance
  }
  // The input only knows minutes, and the API rejects times in the past. So an
  // untouched closing time must not be sent, or closed markets can't be edited.
  if (draft.closesAt && toMinute(draft.closesAt) !== toMinute(market.closesAt)) {
    patch.closesAt = draft.closesAt
  }
  return patch
}

/** Lets admins edit a market that is not settled yet. */
export function EditMarketDialog({ market, onClose }: { market: Market; onClose: () => void }) {
  const { t } = useTranslation()
  const update = useUpdateMarket()
  return (
    <Modal open onClose={onClose} title={t('editMarket.title')}>
      <MarketForm
        live
        requireClosesAt
        lockTolerance={market.pool.participants > 0}
        closesAtHint={market.status === 'closed' ? t('editMarket.reopenHint') : undefined}
        initial={{
          kind: market.kind,
          title: market.title,
          description: market.description,
          unit: market.unit ?? undefined,
          tolerance: market.tolerance ?? undefined,
          tags: market.tags,
          closesAt: market.closesAt,
        }}
        submitLabel={t('common.saveChanges')}
        loading={update.isPending}
        onSubmit={(draft) =>
          update.mutate(
            { id: market.id, ...toPatch(market, draft) },
            {
              onSuccess: () => {
                toast.success(t('common.saved'))
                onClose()
              },
              onError: (err) =>
                toast.error(err instanceof ApiError ? err.description : t('common.saveFailed')),
            },
          )
        }
      />
    </Modal>
  )
}

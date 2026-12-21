import { clsx } from 'clsx'
import { Gavel } from 'lucide-react'
import { useState } from 'react'
import { Trans, useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useCancelMarket, useResolveMarket } from '@/api/hooks'
import type { Market, Side } from '@/api/types'
import { i18n } from '@/i18n'
import { optionColor } from '@/lib/options'

import { Button, Copium, Field, inputClass, Modal } from './ui'

const onError = (err: Error) =>
  toast.error(err instanceof ApiError ? err.description : i18n.t('common.somethingWrong'))

/** Lets admins resolve or cancel a market that is not settled yet. */
export function SettleDialog({ market, onClose }: { market: Market; onClose: () => void }) {
  const { t } = useTranslation()
  const [outcome, setOutcome] = useState<Side | null>(null)
  const [optionId, setOptionId] = useState<number | null>(null)
  const [value, setValue] = useState('')
  const [note, setNote] = useState('')
  const resolve = useResolveMarket()
  const cancel = useCancelMarket()
  const noteOrUndefined = note.trim() || undefined
  const ready =
    market.kind === 'binary'
      ? outcome !== null
      : market.kind === 'choice'
        ? optionId !== null
        : value !== ''

  const submit = () =>
    resolve.mutate(
      {
        id: market.id,
        note: noteOrUndefined,
        ...(market.kind === 'binary'
          ? { outcome: outcome ?? undefined }
          : market.kind === 'choice'
            ? { optionId: optionId ?? undefined }
            : { value: Number(value) }),
      },
      {
        onSuccess: () => {
          toast.success(t('admin.resolved'))
          onClose()
        },
        onError,
      },
    )

  return (
    <Modal open onClose={onClose} title={t('admin.settleTitle')}>
      <div className="flex flex-col gap-4">
        <p className="font-medium">{market.title}</p>
        {market.kind === 'binary' ? (
          <div className="grid grid-cols-2 gap-2">
            {(['yes', 'no'] as const).map((s) => (
              <Button
                key={s}
                variant={s}
                size="lg"
                className={clsx(outcome === s && 'ring-2 ring-current')}
                onClick={() => setOutcome(s)}
              >
                {t(`common.${s}`).toUpperCase()}
              </Button>
            ))}
          </div>
        ) : market.kind === 'choice' ? (
          <div
            className="flex flex-col gap-2"
            role="radiogroup"
            aria-label={t('admin.winningAnswer')}
          >
            {market.options.map((o, index) => (
              <button
                key={o.id}
                type="button"
                role="radio"
                aria-checked={optionId === o.id}
                onClick={() => setOptionId(o.id)}
                className={clsx(
                  'flex items-center gap-3 rounded-xl border-2 px-3 py-2.5 text-left focus-ring transition',
                  optionId === o.id
                    ? 'border-copium bg-copium/10'
                    : 'border-white/8 bg-white/3 hover:border-white/20',
                )}
              >
                <span
                  className="size-2.5 shrink-0 rounded-full"
                  style={{ backgroundColor: optionColor(index) }}
                />
                <span className="min-w-0 flex-1 truncate font-semibold">{o.label}</span>
                <Copium amount={o.pool} className="shrink-0 text-xs text-zinc-400" />
              </button>
            ))}
          </div>
        ) : (
          <Field label={`${t('admin.actualValue')}${market.unit ? ` (${market.unit})` : ''}`}>
            <input
              className={inputClass}
              type="number"
              step="any"
              value={value}
              onChange={(e) => setValue(e.target.value)}
            />
          </Field>
        )}
        <Field label={t('admin.note')}>
          <input
            className={inputClass}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder={t('admin.noteSource')}
          />
        </Field>
        <p className="text-xs text-zinc-500">
          <Trans
            t={t}
            i18nKey="admin.payoutWarning"
            components={{
              amount: <Copium amount={market.pool.total} className="text-zinc-300" />,
            }}
          />
        </p>
        <div className="flex flex-wrap justify-between gap-2">
          <Button
            variant="ghost"
            loading={cancel.isPending}
            onClick={() =>
              cancel.mutate(
                { id: market.id, note: noteOrUndefined },
                {
                  onSuccess: () => {
                    toast(t('admin.cancelled'))
                    onClose()
                  },
                  onError,
                },
              )
            }
          >
            {t('admin.cancelMarket')}
          </Button>
          <Button disabled={!ready} loading={resolve.isPending} onClick={submit}>
            <Gavel className="size-4" /> {t('admin.resolve')}
          </Button>
        </div>
      </div>
    </Modal>
  )
}

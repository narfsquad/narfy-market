import { clsx } from 'clsx'
import { Plus, X } from 'lucide-react'
import { useState, type SubmitEvent } from 'react'
import { useTranslation } from 'react-i18next'

import type { MarketDraft, MarketKind } from '@/api/types'
import { addTags } from '@/lib/tags'

import { TagsField } from './tags'
import { Button, Field, inputClass } from './ui'

const MIN_OPTIONS = 2
const MAX_OPTIONS = 25

const kinds: MarketKind[] = ['binary', 'choice', 'numeric']

/** Converts an ISO timestamp into the value format of datetime-local inputs. */
function toLocalInput(iso: string | null | undefined) {
  if (!iso) return ''
  const date = new Date(iso)
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
}

interface Props {
  initial?: Partial<MarketDraft>
  requireClosesAt?: boolean
  /** The market is live already: its kind and answers are fixed. */
  live?: boolean
  /** Changing the tolerance would change the payouts of placed bets. */
  lockTolerance?: boolean
  closesAtHint?: string
  submitLabel: string
  loading?: boolean
  onSubmit: (draft: MarketDraft) => void
}

/** Shared form for suggesting, editing and creating markets. */
export function MarketForm({
  initial,
  requireClosesAt = false,
  live = false,
  lockTolerance = false,
  closesAtHint,
  submitLabel,
  loading,
  onSubmit,
}: Props) {
  const { t } = useTranslation()
  const [kind, setKind] = useState<MarketKind>(initial?.kind ?? 'binary')
  const [title, setTitle] = useState(initial?.title ?? '')
  const [description, setDescription] = useState(initial?.description ?? '')
  const [unit, setUnit] = useState(initial?.unit ?? '')
  const [tolerance, setTolerance] = useState(initial?.tolerance?.toString() ?? '')
  const [tags, setTags] = useState(initial?.tags ?? [])
  const [tagText, setTagText] = useState('')
  const [closesAt, setClosesAt] = useState(toLocalInput(initial?.closesAt))
  // Answer rows carry an id so React keeps inputs stable when one is removed.
  const [options, setOptions] = useState<{ id: string; value: string }[]>(() => {
    const start = initial?.options ?? []
    const padded = start.length >= MIN_OPTIONS ? start : [...start, '', ''].slice(0, MIN_OPTIONS)
    return padded.map((value) => ({ id: crypto.randomUUID(), value }))
  })

  const setOption = (id: string, value: string) =>
    setOptions((all) => all.map((o) => (o.id === id ? { ...o, value } : o)))

  const submit = (e: SubmitEvent) => {
    e.preventDefault()
    const draft: MarketDraft = { kind, title, description, tags: addTags(tags, tagText) }
    if (closesAt) draft.closesAt = new Date(closesAt).toISOString()
    if (kind === 'numeric' && unit) draft.unit = unit
    if (kind === 'numeric' && tolerance) draft.tolerance = Number(tolerance)
    if (kind === 'choice') draft.options = options.map((o) => o.value.trim()).filter(Boolean)
    onSubmit(draft)
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      {!live && (
        <div className="grid grid-cols-3 gap-1 rounded-xl bg-ink-950/60 p-1">
          {kinds.map((k) => (
            <button
              key={k}
              type="button"
              onClick={() => setKind(k)}
              className={clsx(
                'rounded-lg px-1 py-2 text-sm font-semibold focus-ring transition',
                kind === k ? 'bg-white/10 text-white' : 'text-zinc-400 hover:text-white',
              )}
            >
              {t(`form.kind.${k}`)}
            </button>
          ))}
        </div>
      )}

      <Field label={t('form.question')}>
        <input
          className={inputClass}
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder={t(`form.placeholder.${kind}`)}
          minLength={3}
          maxLength={140}
          required
        />
      </Field>

      <Field label={t('form.details')} hint={t('form.detailsHint')}>
        <textarea
          className={clsx(inputClass, 'h-24 resize-y py-2')}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          maxLength={5000}
        />
      </Field>

      {kind === 'choice' && !live && (
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1.5 text-sm font-medium text-zinc-300">
            {t('form.answers')}{' '}
            <span className="font-normal text-zinc-500">
              {t('form.answersHint', { min: MIN_OPTIONS, max: MAX_OPTIONS })}
            </span>
          </legend>
          {options.map((option, index) => (
            <div key={option.id} className="flex gap-2">
              <input
                className={inputClass}
                value={option.value}
                onChange={(e) => setOption(option.id, e.target.value)}
                placeholder={t('form.answer', { number: index + 1 })}
                aria-label={t('form.answer', { number: index + 1 })}
                maxLength={80}
                required={index < MIN_OPTIONS}
              />
              {options.length > MIN_OPTIONS && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label={t('form.removeAnswer', { number: index + 1 })}
                  onClick={() => setOptions((all) => all.filter((o) => o.id !== option.id))}
                >
                  <X className="size-4" />
                </Button>
              )}
            </div>
          ))}
          {options.length < MAX_OPTIONS && (
            <Button
              type="button"
              variant="secondary"
              size="sm"
              className="w-fit"
              onClick={() => setOptions((all) => [...all, { id: crypto.randomUUID(), value: '' }])}
            >
              <Plus className="size-4" /> {t('form.addAnswer')}
            </Button>
          )}
        </fieldset>
      )}

      {kind === 'numeric' && (
        <div className="grid grid-cols-2 gap-3">
          <Field label={t('form.unit')}>
            <input
              className={inputClass}
              value={unit}
              onChange={(e) => setUnit(e.target.value)}
              placeholder="€"
              maxLength={16}
            />
          </Field>
          <Field
            label={t('common.tolerance')}
            hint={lockTolerance ? t('form.toleranceLocked') : t('form.toleranceHint')}
          >
            <input
              className={inputClass}
              type="number"
              min="0"
              step="any"
              value={tolerance}
              onChange={(e) => setTolerance(e.target.value)}
              placeholder="500"
              required={live}
              disabled={lockTolerance}
            />
          </Field>
        </div>
      )}

      <TagsField tags={tags} text={tagText} onTagsChange={setTags} onTextChange={setTagText} />

      <Field
        label={t('form.closesAt')}
        hint={closesAtHint ?? (requireClosesAt ? undefined : t('form.closesAtHint'))}
      >
        <input
          className={inputClass}
          type="datetime-local"
          value={closesAt}
          onChange={(e) => setClosesAt(e.target.value)}
          required={requireClosesAt}
        />
      </Field>

      <Button type="submit" size="lg" loading={loading} className="mt-2">
        {submitLabel}
      </Button>
    </form>
  )
}

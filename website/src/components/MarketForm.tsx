import { clsx } from 'clsx'
import { useState, type SubmitEvent } from 'react'

import type { MarketDraft, MarketKind } from '@/api/types'

import { Button, Field, inputClass } from './ui'

/** Converts an ISO timestamp into the value format of datetime-local inputs. */
function toLocalInput(iso: string | null | undefined) {
    if (!iso) return ''
    const date = new Date(iso)
    return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
}

interface Props {
    initial?: Partial<MarketDraft>
    requireClosesAt?: boolean
    submitLabel: string
    loading?: boolean
    onSubmit: (draft: MarketDraft) => void
}

/** Shared form for suggesting, editing and creating markets. */
export function MarketForm({
    initial,
    requireClosesAt = false,
    submitLabel,
    loading,
    onSubmit,
}: Props) {
    const [kind, setKind] = useState<MarketKind>(initial?.kind ?? 'binary')
    const [title, setTitle] = useState(initial?.title ?? '')
    const [description, setDescription] = useState(initial?.description ?? '')
    const [unit, setUnit] = useState(initial?.unit ?? '')
    const [tolerance, setTolerance] = useState(initial?.tolerance?.toString() ?? '')
    const [closesAt, setClosesAt] = useState(toLocalInput(initial?.closesAt))

    const submit = (e: SubmitEvent) => {
        e.preventDefault()
        const draft: MarketDraft = { kind, title, description }
        if (closesAt) draft.closesAt = new Date(closesAt).toISOString()
        if (kind === 'numeric' && unit) draft.unit = unit
        if (kind === 'numeric' && tolerance) draft.tolerance = Number(tolerance)
        onSubmit(draft)
    }

    return (
        <form onSubmit={submit} className="flex flex-col gap-4">
            <div className="grid grid-cols-2 gap-2 rounded-xl bg-ink-950/60 p-1">
                {(['binary', 'numeric'] as const).map((k) => (
                    <button
                        key={k}
                        type="button"
                        onClick={() => setKind(k)}
                        className={clsx(
                            'rounded-lg py-2 text-sm font-semibold focus-ring transition',
                            kind === k
                                ? 'bg-white/10 text-white'
                                : 'text-zinc-400 hover:text-white',
                        )}
                    >
                        {k === 'binary' ? 'Yes / No' : 'Guess a number'}
                    </button>
                ))}
            </div>

            <Field label="Question">
                <input
                    className={inputClass}
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder={
                        kind === 'binary'
                            ? 'Will Jonas finally finish his bachelor thesis?'
                            : 'How much will Max pay for lawyers in 2027?'
                    }
                    minLength={3}
                    maxLength={140}
                    required
                />
            </Field>

            <Field label="Details & resolution rules" hint="How exactly do we decide the outcome?">
                <textarea
                    className={clsx(inputClass, 'h-24 resize-y py-2')}
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    maxLength={5000}
                />
            </Field>

            {kind === 'numeric' && (
                <div className="grid grid-cols-2 gap-3">
                    <Field label="Unit">
                        <input
                            className={inputClass}
                            value={unit}
                            onChange={(e) => setUnit(e.target.value)}
                            placeholder="€"
                            maxLength={16}
                        />
                    </Field>
                    <Field label="Tolerance" hint="Off by this much = half the payout weight">
                        <input
                            className={inputClass}
                            type="number"
                            min="0"
                            step="any"
                            value={tolerance}
                            onChange={(e) => setTolerance(e.target.value)}
                            placeholder="500"
                        />
                    </Field>
                </div>
            )}

            <Field
                label="Betting closes"
                hint={requireClosesAt ? undefined : 'Optional, admins decide'}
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

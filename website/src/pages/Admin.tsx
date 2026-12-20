import { clsx } from 'clsx'
import { Check, Gavel, Pencil, Plus, Tag as TagIcon, X } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import {
  useApproveMarketRequest,
  useCancelMarket,
  useCreateMarket,
  useGrant,
  useLeaderboard,
  useMarketRequests,
  useMarkets,
  useRejectMarketRequest,
  useResolveMarket,
  useUpdateMarket,
  useUpdateMarketRequest,
} from '@/api/hooks'
import type { Market, MarketRequest, Side } from '@/api/types'
import { MarketForm } from '@/components/MarketForm'
import { Tag, TagsField } from '@/components/tags'
import {
  Avatar,
  Button,
  Copium,
  EmptyState,
  Field,
  inputClass,
  Modal,
  StatusBadge,
} from '@/components/ui'
import { formatDate, formatRelative } from '@/lib/format'
import { optionColor } from '@/lib/options'
import { parseTags } from '@/lib/tags'

const onError = (err: Error) =>
  toast.error(err instanceof ApiError ? err.description : 'Something went wrong')

const kindLabels: Record<MarketRequest['kind'], string> = {
  binary: 'Yes / No',
  numeric: 'Number',
  choice: 'Multiple choice',
}

const sections = ['Suggestions', 'Resolve', 'Create', 'Copium'] as const
type Section = (typeof sections)[number]

export function Admin() {
  const [section, setSection] = useState<Section>('Suggestions')
  return (
    <div className="flex flex-col gap-6">
      <h1 className="font-display text-3xl font-bold tracking-tight">Admin</h1>
      <div className="flex w-fit flex-wrap gap-1 rounded-xl bg-ink-850 p-1">
        {sections.map((s) => (
          <button
            key={s}
            onClick={() => setSection(s)}
            className={clsx(
              'rounded-lg px-3 py-1.5 text-sm font-medium focus-ring transition',
              section === s ? 'bg-white/10 text-white' : 'text-zinc-400 hover:text-white',
            )}
          >
            {s}
          </button>
        ))}
      </div>
      {section === 'Suggestions' && <RequestQueue />}
      {section === 'Resolve' && <ResolveQueue />}
      {section === 'Create' && <CreateMarket />}
      {section === 'Copium' && <GrantCopium />}
    </div>
  )
}

function RequestQueue() {
  const { data: requests = [] } = useMarketRequests('pending')
  if (requests.length === 0)
    return <EmptyState title="Inbox zero">No pending suggestions.</EmptyState>
  return (
    <div className="grid gap-4 md:grid-cols-2">
      {requests.map((r) => (
        <RequestCard key={r.id} request={r} />
      ))}
    </div>
  )
}

function RequestCard({ request }: { request: MarketRequest }) {
  const [editing, setEditing] = useState(false)
  const [note, setNote] = useState('')
  const update = useUpdateMarketRequest()
  const approve = useApproveMarketRequest()
  const reject = useRejectMarketRequest()
  const noteOrUndefined = note.trim() || undefined

  return (
    <article className="flex flex-col gap-3 card p-5">
      <div className="flex items-center justify-between gap-2 text-xs text-zinc-400">
        <span>
          by <span className="text-zinc-200">{request.requesterName}</span> ·{' '}
          {formatRelative(request.createdAt)}
        </span>
        <span>{kindLabels[request.kind]}</span>
      </div>
      <h3 className="font-display text-lg font-semibold">{request.title}</h3>
      {request.description && (
        <p className="text-sm whitespace-pre-line text-zinc-400">{request.description}</p>
      )}
      {request.kind === 'choice' && (
        <ul className="flex flex-wrap gap-1.5">
          {request.options.map((o) => (
            <li key={o} className="rounded-md bg-white/6 px-2 py-0.5 text-xs text-zinc-200">
              {o}
            </li>
          ))}
        </ul>
      )}
      {request.tags.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label="Tags">
          {request.tags.map((tag) => (
            <li key={tag}>
              <Tag name={tag} />
            </li>
          ))}
        </ul>
      )}
      <dl className="grid grid-cols-2 gap-2 text-xs text-zinc-400">
        <div>
          <dt>Closes</dt>
          <dd className="text-zinc-200">{request.closesAt ? formatDate(request.closesAt) : '—'}</dd>
        </div>
        {request.kind === 'numeric' && (
          <div>
            <dt>Tolerance</dt>
            <dd className="text-zinc-200">
              {request.tolerance ?? '—'} {request.unit}
            </dd>
          </div>
        )}
      </dl>
      <input
        className={inputClass}
        placeholder="Note for the requester (optional)"
        value={note}
        onChange={(e) => setNote(e.target.value)}
      />
      <div className="flex flex-wrap gap-2">
        <Button
          variant="yes"
          size="sm"
          loading={approve.isPending}
          onClick={() =>
            approve.mutate(
              { id: request.id, note: noteOrUndefined },
              { onSuccess: () => toast.success('Market is live!'), onError },
            )
          }
        >
          <Check className="size-4" /> Approve
        </Button>
        <Button variant="secondary" size="sm" onClick={() => setEditing(true)}>
          <Pencil className="size-4" /> Edit
        </Button>
        <Button
          variant="no"
          size="sm"
          loading={reject.isPending}
          onClick={() =>
            reject.mutate(
              { id: request.id, note: noteOrUndefined },
              { onSuccess: () => toast('Suggestion rejected'), onError },
            )
          }
        >
          <X className="size-4" /> Reject
        </Button>
      </div>

      <Modal open={editing} onClose={() => setEditing(false)} title="Edit suggestion">
        <MarketForm
          initial={{
            kind: request.kind,
            title: request.title,
            description: request.description,
            unit: request.unit ?? undefined,
            tolerance: request.tolerance ?? undefined,
            options: request.options,
            tags: request.tags,
            closesAt: request.closesAt ?? undefined,
          }}
          submitLabel="Save changes"
          loading={update.isPending}
          onSubmit={(draft) =>
            update.mutate(
              { id: request.id, ...draft },
              {
                onSuccess: () => {
                  toast.success('Saved')
                  setEditing(false)
                },
                onError,
              },
            )
          }
        />
      </Modal>
    </article>
  )
}

function ResolveQueue() {
  const { data: markets = [] } = useMarkets()
  const [selected, setSelected] = useState<Market | null>(null)
  const [tagging, setTagging] = useState<Market | null>(null)
  const unresolved = markets
    .filter((m) => m.status === 'open' || m.status === 'closed')
    .toSorted((a, b) => a.closesAt.localeCompare(b.closesAt))

  if (unresolved.length === 0) return <EmptyState title="Nothing to resolve" />
  return (
    <>
      <div className="divide-y divide-white/5 card">
        {unresolved.map((m) => (
          <div key={m.id} className="flex flex-wrap items-center gap-3 px-5 py-3">
            <StatusBadge status={m.status} />
            <span className="min-w-40 flex-1 font-medium">{m.title}</span>
            <Copium amount={m.pool.total} className="text-sm text-zinc-300" />
            <Button size="sm" variant="ghost" onClick={() => setTagging(m)}>
              <TagIcon className="size-4" /> Tags
            </Button>
            <Button size="sm" variant="secondary" onClick={() => setSelected(m)}>
              <Gavel className="size-4" /> Settle
            </Button>
          </div>
        ))}
      </div>
      {selected && <ResolveDialog market={selected} onClose={() => setSelected(null)} />}
      {tagging && <TagsDialog market={tagging} onClose={() => setTagging(null)} />}
    </>
  )
}

function TagsDialog({ market, onClose }: { market: Market; onClose: () => void }) {
  const [tags, setTags] = useState(market.tags.join(', '))
  const update = useUpdateMarket()
  return (
    <Modal open onClose={onClose} title="Edit tags">
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          update.mutate(
            { id: market.id, tags: parseTags(tags) },
            {
              onSuccess: () => {
                toast.success('Tags saved')
                onClose()
              },
              onError,
            },
          )
        }}
      >
        <p className="font-medium">{market.title}</p>
        <TagsField value={tags} onChange={setTags} />
        <Button type="submit" loading={update.isPending}>
          Save tags
        </Button>
      </form>
    </Modal>
  )
}

function ResolveDialog({ market, onClose }: { market: Market; onClose: () => void }) {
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
          toast.success('Resolved and paid out!')
          onClose()
        },
        onError,
      },
    )

  return (
    <Modal open onClose={onClose} title="Settle market">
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
                {s.toUpperCase()}
              </Button>
            ))}
          </div>
        ) : market.kind === 'choice' ? (
          <div className="flex flex-col gap-2" role="radiogroup" aria-label="Winning answer">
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
          <Field label={`Actual value${market.unit ? ` (${market.unit})` : ''}`}>
            <input
              className={inputClass}
              type="number"
              step="any"
              value={value}
              onChange={(e) => setValue(e.target.value)}
            />
          </Field>
        )}
        <Field label="Note (optional)">
          <input
            className={inputClass}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder="Source / proof"
          />
        </Field>
        <p className="text-xs text-zinc-500">
          This pays out <Copium amount={market.pool.total} className="text-zinc-300" /> and cannot
          be undone.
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
                    toast('Market cancelled, all bets refunded')
                    onClose()
                  },
                  onError,
                },
              )
            }
          >
            Cancel & refund
          </Button>
          <Button disabled={!ready} loading={resolve.isPending} onClick={submit}>
            <Gavel className="size-4" /> Resolve
          </Button>
        </div>
      </div>
    </Modal>
  )
}

function CreateMarket() {
  const create = useCreateMarket()
  const [formKey, setFormKey] = useState(0)
  return (
    <div className="max-w-xl card p-6">
      <h2 className="mb-4 flex items-center gap-2 font-display text-lg font-semibold">
        <Plus className="size-5 text-copium" /> New market
      </h2>
      <MarketForm
        key={formKey}
        requireClosesAt
        submitLabel="Create market"
        loading={create.isPending}
        onSubmit={(draft) =>
          create.mutate(
            { ...draft, closesAt: draft.closesAt ?? '' },
            {
              onSuccess: () => {
                toast.success('Market is live!')
                setFormKey((k) => k + 1)
              },
              onError,
            },
          )
        }
      />
    </div>
  )
}

function GrantCopium() {
  const { data: users = [] } = useLeaderboard()
  const grant = useGrant()
  const [amounts, setAmounts] = useState<Record<number, string>>({})

  return (
    <div className="divide-y divide-white/5 card">
      {users.map((u) => (
        <form
          key={u.userId}
          className="flex flex-wrap items-center gap-3 px-5 py-3"
          onSubmit={(e) => {
            e.preventDefault()
            grant.mutate(
              { userId: u.userId, amount: Number(amounts[u.userId]) },
              {
                onSuccess: () => {
                  toast.success(`Granted Copium to ${u.displayName}`)
                  setAmounts((a) => ({ ...a, [u.userId]: '' }))
                },
                onError,
              },
            )
          }}
        >
          <Avatar name={u.displayName} url={u.avatarUrl} size="sm" />
          <span className="flex-1 font-medium">{u.displayName}</span>
          <Copium amount={u.balance} className="text-sm text-zinc-300" />
          <input
            className={clsx(inputClass, 'w-28')}
            type="number"
            min={1}
            required
            placeholder="Amount"
            value={amounts[u.userId] ?? ''}
            onChange={(e) => setAmounts((a) => ({ ...a, [u.userId]: e.target.value }))}
          />
          <Button size="sm" type="submit" variant="secondary">
            Grant
          </Button>
        </form>
      ))}
    </div>
  )
}

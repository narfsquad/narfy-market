import { clsx } from 'clsx'
import { X } from 'lucide-react'
import { useId, useRef, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { addTags, clipTag, MAX_TAGS } from '@/lib/tags'

export function Tag({ name, active = false }: { name: string; active?: boolean }) {
  return (
    <span
      className={clsx(
        'inline-block rounded-md px-2 py-0.5 text-xs font-medium',
        active ? 'bg-copium text-ink-900' : 'bg-white/8 text-zinc-300',
      )}
    >
      #{name}
    </span>
  )
}

/**
 * Text input that turns into pills on comma or enter. The unfinished text
 * belongs to the form, so submitting does not lose a tag that is no pill yet.
 */
export function TagsField({
  tags,
  text,
  onTagsChange,
  onTextChange,
}: {
  tags: string[]
  text: string
  onTagsChange: (tags: string[]) => void
  onTextChange: (text: string) => void
}) {
  const { t } = useTranslation()
  const id = useId()
  const input = useRef<HTMLInputElement>(null)
  const full = tags.length >= MAX_TAGS

  // Commas are handled here and not on key down, because this also covers
  // pasted lists and Android keyboards, which do not report the key.
  const change = (value: string) => {
    const end = value.lastIndexOf(',')
    if (end >= 0) onTagsChange(addTags(tags, value.slice(0, end)))
    onTextChange(clipTag(value.slice(end + 1).trimStart()))
  }

  const keyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.nativeEvent.isComposing) return
    if (e.key === 'Enter' && text.trim()) {
      e.preventDefault()
      onTagsChange(addTags(tags, text))
      onTextChange('')
    }
    if (e.key === 'Backspace' && !text && !e.repeat) onTagsChange(tags.slice(0, -1))
  }

  return (
    <div className="flex flex-col gap-1.5 text-sm">
      <label htmlFor={id} className="w-fit font-medium text-zinc-300">
        {t('common.tags')}
      </label>
      <div className="flex min-h-10 flex-wrap items-center gap-1.5 rounded-xl border border-white/10 bg-ink-950/60 px-2 py-1.5 transition focus-within:border-copium/50 focus-within:ring-2 focus-within:ring-copium/70">
        {tags.map((tag) => (
          <span
            key={tag}
            className="inline-flex max-w-full items-center gap-0.5 rounded-md bg-white/8 pl-2 text-xs font-medium text-zinc-300"
          >
            <span className="truncate">#{tag}</span>
            <button
              type="button"
              aria-label={t('form.removeTag', { tag })}
              onClick={() => {
                onTagsChange(tags.filter((other) => other !== tag))
                input.current?.focus()
              }}
              className="rounded-md p-1.5 text-zinc-500 focus-ring transition hover:text-white"
            >
              <X className="size-3" />
            </button>
          </span>
        ))}
        <input
          ref={input}
          id={id}
          aria-describedby={`${id}-hint`}
          className={clsx(
            'h-6 flex-1 bg-transparent px-1 text-zinc-100 outline-none placeholder:text-zinc-600',
            full ? 'min-w-4' : 'min-w-24',
          )}
          value={text}
          onChange={(e) => change(e.target.value)}
          onKeyDown={keyDown}
          placeholder={tags.length === 0 ? t('form.tagsPlaceholder') : undefined}
          // Not disabled, so backspace still removes the last tag.
          readOnly={full}
          autoComplete="off"
        />
      </div>
      <span id={`${id}-hint`} className="text-xs text-zinc-500">
        {full ? t('form.tagsFull', { max: MAX_TAGS }) : t('form.tagsHint', { max: MAX_TAGS })}
      </span>
    </div>
  )
}

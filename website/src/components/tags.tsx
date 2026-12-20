import { clsx } from 'clsx'

import { Field, inputClass } from './ui'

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

export function TagsField({
  value,
  onChange,
}: {
  value: string
  onChange: (value: string) => void
}) {
  return (
    <Field label="Tags" hint="Optional, up to 5, separated by commas">
      <input
        className={inputClass}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder="gaming, lan party"
      />
    </Field>
  )
}

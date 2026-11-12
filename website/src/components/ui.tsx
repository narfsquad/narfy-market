import { clsx } from 'clsx'
import { Loader2, X } from 'lucide-react'
import { useEffect, useId, useRef, type ButtonHTMLAttributes, type ReactNode } from 'react'

import type { MarketStatus } from '@/api/types'
import narfLogo from '@/assets/narf-logo-small.png'
import { FACE_STOPS } from '@/lib/coin-colors'
import { formatCopium } from '@/lib/format'

type Variant = 'primary' | 'secondary' | 'ghost' | 'yes' | 'no' | 'danger'

const variants: Record<Variant, string> = {
    primary: 'bg-copium text-ink-900 hover:bg-white shadow-lg shadow-copium/20',
    secondary: 'bg-white/8 text-zinc-100 hover:bg-white/14 border border-white/10',
    ghost: 'text-zinc-300 hover:text-white hover:bg-white/6',
    yes: 'bg-yes/15 text-yes hover:bg-yes/25 border border-yes/30',
    no: 'bg-no/15 text-no hover:bg-no/25 border border-no/30',
    danger: 'bg-no text-ink-900 hover:bg-rose-300',
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant
    size?: 'sm' | 'md' | 'lg'
    loading?: boolean
}

export function Button({
    variant = 'primary',
    size = 'md',
    loading = false,
    className,
    children,
    disabled,
    ...props
}: ButtonProps) {
    return (
        <button
            className={clsx(
                'inline-flex items-center justify-center gap-2 rounded-xl font-semibold focus-ring transition active:scale-[0.97] disabled:pointer-events-none disabled:opacity-50',
                size === 'sm' && 'h-8 px-3 text-sm',
                size === 'md' && 'h-10 px-4 text-sm',
                size === 'lg' && 'h-12 px-6 text-base',
                variants[variant],
                className,
            )}
            disabled={(disabled ?? false) || loading}
            {...props}
        >
            {loading && <Loader2 className="size-4 animate-spin" />}
            {children}
        </button>
    )
}

/** Flat gold Copium coin with the Narfsquad logo, matching the 3D coin face. */
export function CopiumIcon({ className }: { className?: string }) {
    // Unique gradient id, several coins are usually on screen at once.
    const gradient = useId()
    return (
        <svg viewBox="0 0 64 64" className={clsx('inline-block shrink-0', className)} aria-hidden>
            <defs>
                <radialGradient id={gradient} cx="0.4" cy="0.35" r="0.65">
                    {FACE_STOPS.map((stop) => (
                        <stop key={stop.offset} offset={stop.offset} stopColor={stop.color} />
                    ))}
                </radialGradient>
            </defs>
            <circle cx="32" cy="32" r="30" fill={`url(#${gradient})`} />
            <circle
                cx="32"
                cy="32"
                r="26"
                fill="none"
                stroke="#0b0814"
                strokeOpacity=".3"
                strokeWidth="1.5"
            />
            <image
                href={narfLogo}
                x="9"
                y="16"
                width="46"
                height="32"
                preserveAspectRatio="xMidYMid meet"
            />
        </svg>
    )
}

export function Copium({
    amount,
    className,
    signed = false,
}: {
    amount: number
    className?: string
    signed?: boolean
}) {
    const sign = signed && amount > 0 ? '+' : ''
    return (
        <span
            className={clsx(
                'inline-flex items-center gap-1.5 font-semibold tabular-nums',
                className,
            )}
        >
            <CopiumIcon className="size-[1.1em]" />
            {sign}
            {formatCopium(amount)}
        </span>
    )
}

export function Avatar({
    name,
    url,
    size = 'md',
}: {
    name: string
    url: string | null
    size?: 'sm' | 'md' | 'lg'
}) {
    const sizes = { sm: 'size-6 text-[10px]', md: 'size-8 text-xs', lg: 'size-12 text-base' }
    if (url) {
        return (
            <img
                src={url}
                alt=""
                className={clsx('shrink-0 rounded-full ring-1 ring-white/10', sizes[size])}
            />
        )
    }
    return (
        <span
            className={clsx(
                'grid shrink-0 place-items-center rounded-full bg-gradient-to-br from-violet to-copium-dim font-bold text-ink-900',
                sizes[size],
            )}
        >
            {name.slice(0, 2).toUpperCase()}
        </span>
    )
}

const statusStyles: Record<MarketStatus, string> = {
    open: 'bg-copium/12 text-copium',
    closed: 'bg-amber-400/12 text-amber-300',
    resolved: 'bg-violet/15 text-violet-300',
    cancelled: 'bg-zinc-500/15 text-zinc-400',
}

const statusLabels: Record<MarketStatus, string> = {
    open: 'Live',
    closed: 'Awaiting result',
    resolved: 'Resolved',
    cancelled: 'Cancelled',
}

export function StatusBadge({ status }: { status: MarketStatus }) {
    return (
        <span
            className={clsx(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold',
                statusStyles[status],
            )}
        >
            {status === 'open' && (
                <span className="size-1.5 animate-pulse rounded-full bg-copium" />
            )}
            {statusLabels[status]}
        </span>
    )
}

export function Spinner({ className }: { className?: string }) {
    return (
        <div className={clsx('grid place-items-center py-16', className)}>
            <Loader2 className="size-6 animate-spin text-copium" />
        </div>
    )
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-2 card px-6 py-12 text-center">
            <CopiumIcon className="size-10 animate-float opacity-60" />
            <p className="font-display text-lg font-semibold">{title}</p>
            {children && <div className="text-sm text-zinc-400">{children}</div>}
        </div>
    )
}

export function Field({
    label,
    hint,
    children,
}: {
    label: string
    hint?: ReactNode
    children: ReactNode
}) {
    return (
        <label className="flex flex-col gap-1.5 text-sm">
            <span className="font-medium text-zinc-300">{label}</span>
            {children}
            {hint && <span className="text-xs text-zinc-500">{hint}</span>}
        </label>
    )
}

export const inputClass =
    'focus-ring h-10 w-full rounded-xl border border-white/10 bg-ink-950/60 px-3 text-sm text-zinc-100 placeholder:text-zinc-600 transition focus:border-copium/50'

/** Accessible modal built on the native <dialog> element. */
export function Modal({
    open,
    onClose,
    title,
    children,
}: {
    open: boolean
    onClose: () => void
    title: string
    children: ReactNode
}) {
    const ref = useRef<HTMLDialogElement>(null)

    useEffect(() => {
        const dialog = ref.current
        if (!dialog) return
        if (open && !dialog.open) dialog.showModal()
        if (!open && dialog.open) dialog.close()
    }, [open])

    return (
        <dialog
            ref={ref}
            onClose={onClose}
            onClick={(e) => {
                if (e.target === ref.current) onClose()
            }}
            className="m-auto w-[min(92vw,34rem)] rounded-2xl border border-white/10 bg-ink-850 p-0 text-zinc-100 shadow-2xl backdrop:bg-ink-950/70 backdrop:backdrop-blur-sm open:animate-pop"
        >
            <div className="flex items-center justify-between border-b border-white/8 px-6 py-4">
                <h2 className="font-display text-lg font-semibold">{title}</h2>
                <button
                    onClick={onClose}
                    className="rounded-lg p-1 text-zinc-400 focus-ring hover:text-white"
                    aria-label="Close"
                >
                    <X className="size-5" />
                </button>
            </div>
            <div className="px-6 py-5">{children}</div>
        </dialog>
    )
}

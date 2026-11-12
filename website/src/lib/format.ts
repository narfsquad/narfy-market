const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 })
const whole = new Intl.NumberFormat('en')
const percent = new Intl.NumberFormat('en', { style: 'percent', maximumFractionDigits: 0 })
const decimal = new Intl.NumberFormat('en', { maximumFractionDigits: 2 })
const dateTime = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

export const formatCopium = (n: number) => (Math.abs(n) >= 100_000 ? compact : whole).format(n)
export const formatPercent = (n: number) => percent.format(n)
export const formatNumber = (n: number) => decimal.format(n)
export const formatDate = (iso: string) => dateTime.format(new Date(iso))

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 365 * 24 * 3600],
    ['month', 30 * 24 * 3600],
    ['week', 7 * 24 * 3600],
    ['day', 24 * 3600],
    ['hour', 3600],
    ['minute', 60],
]

/** "in 3 days", "2 hours ago", ... */
export function formatRelative(iso: string, now = Date.now()) {
    const seconds = (new Date(iso).getTime() - now) / 1000
    for (const [unit, size] of units) {
        if (Math.abs(seconds) >= size) return relative.format(Math.round(seconds / size), unit)
    }
    return relative.format(Math.round(seconds), 'second')
}

export function formatValue(value: number, unit: string | null) {
    if (!unit) return formatNumber(value)
    return `${formatNumber(value)} ${unit}`
}

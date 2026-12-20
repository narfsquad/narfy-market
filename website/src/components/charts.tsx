import { useTranslation } from 'react-i18next'
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'

import type { HistoryPoint, MarketOption, Position } from '@/api/types'
import { formatDate, formatNumber, formatPercent, formatTick } from '@/lib/format'
import { crowdEstimate, histogram } from '@/lib/odds'
import { optionColor } from '@/lib/options'
import { evenTicks } from '@/lib/ticks'

const axis = { stroke: '#71717a', fontSize: 11, tickLine: false, axisLine: false } as const
const tooltipStyle = {
  contentStyle: {
    background: '#161126',
    border: '1px solid rgb(255 255 255 / 0.1)',
    borderRadius: 12,
    fontSize: 12,
  },
  labelStyle: { color: '#a1a1aa' },
} as const

/** X axis props for a timeline from `from` to `to` (ms timestamps). */
function timeAxis(from: number, to: number) {
  return {
    ...axis,
    dataKey: 't',
    type: 'number',
    scale: 'time',
    domain: [from, to],
    ticks: evenTicks(from, to),
    tickFormatter: formatTick,
    minTickGap: 60,
  } as const
}

/** Implied YES probability after every bet. */
export function ProbabilityChart({ points, until }: { points: HistoryPoint[]; until: number }) {
  const { t } = useTranslation()
  // Start at 50% so the very first bet is visible as a move, and carry the
  // last value forward to `until` so the line spans the market's lifetime.
  const first = points[0] ? new Date(points[0].t).getTime() : until
  const last = points[points.length - 1]?.yesProbability ?? 0.5
  const end = Math.max(until, first)
  const data = [
    { t: first, p: 0.5 },
    ...points.map((point) => ({ t: new Date(point.t).getTime(), p: point.yesProbability })),
    { t: end, p: last },
  ]
  return (
    <ResponsiveContainer width="100%" height={240}>
      <AreaChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
        <defs>
          <linearGradient id="yesFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#34d399" stopOpacity={0.35} />
            <stop offset="100%" stopColor="#34d399" stopOpacity={0} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke="rgb(255 255 255 / 0.05)" vertical={false} />
        <XAxis {...timeAxis(first, end)} />
        <YAxis
          {...axis}
          domain={[0, 1]}
          tickFormatter={(v: number) => formatPercent(v)}
          width={48}
        />
        <ReferenceLine y={0.5} stroke="rgb(255 255 255 / 0.15)" strokeDasharray="4 4" />
        <Tooltip
          {...tooltipStyle}
          labelFormatter={(time) =>
            typeof time === 'number' ? formatDate(new Date(time).toISOString()) : ''
          }
          formatter={(v) => [formatPercent(Number(v)), t('common.yes').toUpperCase()]}
        />
        <Area
          type="stepAfter"
          dataKey="p"
          stroke="#34d399"
          strokeWidth={2}
          fill="url(#yesFill)"
          isAnimationActive
        />
      </AreaChart>
    </ResponsiveContainer>
  )
}

/** Implied chance of every answer of a choice market after every bet. */
export function OptionChart({
  options,
  points,
  until,
}: {
  options: MarketOption[]
  points: HistoryPoint[]
  until: number
}) {
  // Renders again with the date format of the new language.
  useTranslation()
  // Every answer starts equally likely; answers nobody bet on yet are at 0%.
  const start = Object.fromEntries(options.map((o) => [`o${o.id}`, 1 / options.length]))
  const rows = points.map((point) => ({
    t: new Date(point.t).getTime(),
    ...Object.fromEntries(options.map((o) => [`o${o.id}`, point.options?.[o.id] ?? 0])),
  }))
  const first = rows[0]?.t ?? until
  const last = rows[rows.length - 1] ?? start
  const end = Math.max(until, first)
  const data = [{ ...start, t: first }, ...rows, { ...last, t: end }]
  const labels = Object.fromEntries(options.map((o) => [`o${o.id}`, o.label]))

  return (
    <ResponsiveContainer width="100%" height={240}>
      <LineChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
        <CartesianGrid stroke="rgb(255 255 255 / 0.05)" vertical={false} />
        <XAxis {...timeAxis(first, end)} />
        <YAxis
          {...axis}
          domain={[0, 1]}
          tickFormatter={(v: number) => formatPercent(v)}
          width={48}
        />
        <Tooltip
          {...tooltipStyle}
          labelFormatter={(time) =>
            typeof time === 'number' ? formatDate(new Date(time).toISOString()) : ''
          }
          formatter={(v, key) => [formatPercent(Number(v)), labels[String(key)] ?? '']}
        />
        {options.map((o, index) => (
          <Line
            key={o.id}
            type="stepAfter"
            dataKey={`o${o.id}`}
            stroke={optionColor(index)}
            strokeWidth={2}
            dot={false}
            isAnimationActive
          />
        ))}
      </LineChart>
    </ResponsiveContainer>
  )
}

/** Stake weighted distribution of all numeric guesses. */
export function GuessChart({
  positions,
  resolvedValue,
  unit,
}: {
  positions: Position[]
  resolvedValue: number | null
  unit: string | null
}) {
  const { t } = useTranslation()
  const guesses = positions.flatMap((p) =>
    p.guess === null ? [] : [{ guess: p.guess, stake: p.stake }],
  )
  const data = histogram(guesses).map((b) =>
    Object.assign(b, { label: formatNumber((b.from + b.to) / 2) }),
  )
  const estimate = crowdEstimate(guesses)
  const suffix = unit ? ` ${unit}` : ''
  // A category axis cannot place arbitrary numbers, mark the bucket instead.
  const resultBucket =
    resolvedValue === null
      ? undefined
      : (data.find((b) => resolvedValue >= b.from && resolvedValue <= b.to) ?? null)?.label

  return (
    <div className="flex flex-col gap-3">
      {estimate !== null && (
        <p className="text-sm text-zinc-400">
          {t('market.crowdEstimate')}{' '}
          <span className="font-semibold text-copium">
            {formatNumber(estimate)}
            {suffix}
          </span>
        </p>
      )}
      <ResponsiveContainer width="100%" height={220}>
        <BarChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
          <CartesianGrid stroke="rgb(255 255 255 / 0.05)" vertical={false} />
          <XAxis dataKey="label" {...axis} minTickGap={16} />
          <YAxis {...axis} width={48} />
          <Tooltip
            {...tooltipStyle}
            cursor={{ fill: 'rgb(255 255 255 / 0.04)' }}
            labelFormatter={(v) => (typeof v === 'string' ? `≈ ${v}${suffix}` : '')}
            formatter={(v) => [Number(v), 'Copium']}
          />
          <Bar dataKey="stake" fill="#8b5cf6" radius={[6, 6, 0, 0]} />
          {resultBucket !== undefined && (
            <ReferenceLine
              x={resultBucket}
              stroke="#c6ff3d"
              strokeWidth={2}
              label={{ value: t('market.result'), fill: '#c6ff3d', fontSize: 11, position: 'top' }}
            />
          )}
        </BarChart>
      </ResponsiveContainer>
    </div>
  )
}

import type { Market } from '@/api/types'
import { i18n } from '@/i18n'

import { formatValue } from './format'

// Colours for the answers of multiple choice markets. Distinct from the
// yes/no green and red so a choice market never reads as a yes/no one.
const palette = [
  '#8b5cf6', // violet
  '#38bdf8', // sky
  '#fbbf24', // amber
  '#f472b6', // pink
  '#2dd4bf', // teal
  '#fb923c', // orange
  '#a3e635', // lime
  '#818cf8', // indigo
  '#e879f9', // fuchsia
  '#94a3b8', // slate
  '#0891b2', // dark cyan
  '#fef08a', // pale yellow
  '#d8b4fe', // lavender
  '#b45309', // brown
  '#2563eb', // blue
  '#fbcfe8', // pale pink
  '#4d7c0f', // olive
  '#99f6e4', // mint
  '#a21caf', // plum
  '#fed7aa', // peach
  '#bae6fd', // pale sky
  '#ca8a04', // mustard
  '#be185d', // raspberry
  '#0f766e', // dark teal
  '#f4f4f5', // white
] as const

/** Stable colour for the answer at `index` (its display position). */
export function optionColor(index: number) {
  return palette[index % palette.length] ?? palette[0]
}

/** Human readable result of a resolved market. */
export function marketResult(market: Market) {
  if (market.kind === 'binary') {
    return market.resolvedOutcome ? i18n.t(`common.${market.resolvedOutcome}`).toUpperCase() : ''
  }
  if (market.kind === 'choice') {
    return market.options.find((o) => o.id === market.resolvedOptionId)?.label ?? ''
  }
  return formatValue(market.resolvedValue ?? 0, market.unit)
}

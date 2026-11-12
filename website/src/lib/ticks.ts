/**
 * Evenly spaced, unique axis ticks from `from` to `to` (both included).
 *
 * Time axes get explicit ticks because recharts otherwise puts one on every
 * data point, and two points at the same timestamp then produce duplicate
 * React keys.
 */
export function evenTicks(from: number, to: number, count = 5) {
  if (!(to > from) || count < 2) return [from]
  const step = (to - from) / (count - 1)
  const ticks = Array.from({ length: count }, (_, i) => Math.round(from + i * step))
  return [...new Set(ticks)]
}

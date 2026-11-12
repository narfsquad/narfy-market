import type { Pool, Side } from '@/api/types'

/**
 * Projected payout of a binary bet if `side` wins, assuming nobody else bets
 * afterwards. Pari-mutuel: winners split the whole pool by stake.
 */
export function projectedPayout(pool: Pool, side: Side, myStakeOnSide: number, amount: number) {
  return parimutuelPayout(pool.total, side === 'yes' ? pool.yes : pool.no, myStakeOnSide, amount)
}

/**
 * Projected payout when the outcome with `outcomePool` wins after betting
 * `amount` more on it. Works for yes/no sides and multiple choice answers.
 */
export function parimutuelPayout(
  total: number,
  outcomePool: number,
  myStakeOnOutcome: number,
  amount: number,
) {
  const sidePool = outcomePool + amount
  const myStake = myStakeOnOutcome + amount
  if (sidePool <= 0) return 0
  return Math.floor(((total + amount) * myStake) / sidePool)
}

/** Payout multiplier for one Copium bet on `side` right now. */
export function multiplier(pool: Pool, side: Side) {
  return outcomeMultiplier(pool.total, side === 'yes' ? pool.yes : pool.no)
}

/** Payout multiplier for one Copium on an outcome holding `outcomePool`. */
export function outcomeMultiplier(total: number, outcomePool: number) {
  if (outcomePool === 0) return null
  return total / outcomePool
}

/** Relative weight of a numeric guess, mirrors pkg/payout.ProximityScore. */
export function proximityScore(guess: number, actual: number, tolerance: number) {
  if (tolerance <= 0) return 0
  return Math.pow(2, -Math.abs(guess - actual) / tolerance)
}

/** Stake weighted median of all guesses, the "crowd estimate". */
export function crowdEstimate(guesses: { guess: number; stake: number }[]) {
  if (guesses.length === 0) return null
  const sorted = guesses.toSorted((a, b) => a.guess - b.guess)
  const half = sorted.reduce((sum, g) => sum + g.stake, 0) / 2
  let running = 0
  for (const g of sorted) {
    running += g.stake
    if (running >= half) return g.guess
  }
  return sorted[sorted.length - 1]?.guess ?? null
}

export interface Bucket {
  from: number
  to: number
  stake: number
}

/** Groups stake weighted guesses into evenly sized buckets for a histogram. */
export function histogram(guesses: { guess: number; stake: number }[], buckets = 12): Bucket[] {
  if (guesses.length === 0) return []
  const values = guesses.map((g) => g.guess)
  const min = Math.min(...values)
  const max = Math.max(...values)
  if (min === max) return [{ from: min, to: max, stake: guesses.reduce((s, g) => s + g.stake, 0) }]

  const width = (max - min) / buckets
  const result = Array.from({ length: buckets }, (_, i) => ({
    from: min + i * width,
    to: min + (i + 1) * width,
    stake: 0,
  }))
  for (const g of guesses) {
    const index = Math.min(buckets - 1, Math.floor((g.guess - min) / width))
    const bucket = result[index]
    if (bucket) bucket.stake += g.stake
  }
  return result
}

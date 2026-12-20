import type { Market } from '@/api/types'

type Compare = (a: Market, b: Market) => number

const newest: Compare = (a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt)
const settledAt = (m: Market) => Date.parse(m.resolvedAt ?? m.closesAt)
const unbetFirst: Compare = (a, b) => Number(a.myStake > 0) - Number(b.myStake > 0)

interface Sort {
  id: string
  label: string
  compare: Compare
}

const byStake: Sort = { id: 'stake', label: 'Your bet', compare: (a, b) => b.myStake - a.myStake }
const byPool: Sort = {
  id: 'pool',
  label: 'Biggest pool',
  compare: (a, b) => b.pool.total - a.pool.total,
}

/** Sort orders of unsettled markets, the first one is the default. */
export const liveSorts: [Sort, ...Sort[]] = [
  { id: 'newest', label: 'Newest', compare: newest },
  {
    id: 'closing',
    label: 'Closing soon',
    compare: (a, b) => Date.parse(a.closesAt) - Date.parse(b.closesAt),
  },
  byStake,
  byPool,
]

/** Sort orders of settled markets, the first one is the default. */
export const historySorts: [Sort, ...Sort[]] = [
  { id: 'newest', label: 'Newest', compare: (a, b) => settledAt(b) - settledAt(a) },
  byStake,
  byPool,
]

/**
 * Sorts markets that still take bets. Those without a bet of yours come first,
 * unless you sort by your bet.
 */
export function sortOpenMarkets(markets: Market[], sort: Sort) {
  if (sort === byStake) return markets.toSorted(sort.compare)
  return markets.toSorted((a, b) => unbetFirst(a, b) || sort.compare(a, b))
}

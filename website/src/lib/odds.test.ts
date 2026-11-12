import type { Pool } from '@/api/types'

import {
  crowdEstimate,
  histogram,
  multiplier,
  outcomeMultiplier,
  parimutuelPayout,
  projectedPayout,
  proximityScore,
} from './odds'

const pool = (yes: number, no: number): Pool => ({
  yes,
  no,
  total: yes + no,
  yesProbability: yes + no === 0 ? 0.5 : yes / (yes + no),
  participants: 2,
})

describe('projectedPayout', () => {
  it('pays the whole pool to the only winner', () => {
    expect(projectedPayout(pool(0, 300), 'yes', 0, 100)).toBe(400)
  })

  it('splits proportionally with existing bets on the same side', () => {
    expect(projectedPayout(pool(100, 300), 'yes', 0, 100)).toBe(250)
  })

  it('includes my previous stake', () => {
    expect(projectedPayout(pool(100, 100), 'yes', 100, 100)).toBe(300)
  })

  it('returns 0 for an empty side and no amount', () => {
    expect(projectedPayout(pool(0, 0), 'no', 0, 0)).toBe(0)
  })
})

describe('multiplier', () => {
  it('is total over side pool', () => {
    expect(multiplier(pool(100, 300), 'yes')).toBe(4)
    expect(multiplier(pool(0, 300), 'yes')).toBeNull()
  })
})

describe('proximityScore', () => {
  it('halves every tolerance step', () => {
    expect(proximityScore(100, 100, 10)).toBe(1)
    expect(proximityScore(110, 100, 10)).toBe(0.5)
    expect(proximityScore(80, 100, 10)).toBe(0.25)
  })
})

describe('crowdEstimate', () => {
  it('is the stake weighted median', () => {
    expect(
      crowdEstimate([
        { guess: 10, stake: 1 },
        { guess: 50, stake: 10 },
        { guess: 1000, stake: 2 },
      ]),
    ).toBe(50)
    expect(crowdEstimate([])).toBeNull()
  })
})

describe('histogram', () => {
  it('puts all stake into buckets', () => {
    const buckets = histogram(
      [
        { guess: 0, stake: 5 },
        { guess: 10, stake: 5 },
        { guess: 5, stake: 1 },
      ],
      2,
    )
    expect(buckets).toHaveLength(2)
    expect(buckets.reduce((s, b) => s + b.stake, 0)).toBe(11)
  })
})

describe('parimutuelPayout', () => {
  it('pays the whole pool to the winning answer, split by stake', () => {
    // Pool of 600, 100 already on this answer, we add 100 to a 200 stake.
    expect(parimutuelPayout(600, 200, 0, 100)).toBe(Math.floor((700 * 100) / 300))
  })

  it('takes the whole pool when betting first on an answer', () => {
    expect(parimutuelPayout(500, 0, 0, 50)).toBe(550)
  })
})

describe('outcomeMultiplier', () => {
  it('is null while nobody bet on the answer', () => {
    expect(outcomeMultiplier(300, 0)).toBeNull()
    expect(outcomeMultiplier(300, 100)).toBe(3)
  })
})

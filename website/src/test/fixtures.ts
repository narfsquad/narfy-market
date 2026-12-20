import type { Market } from '@/api/types'

export const baseMarket: Market = {
  id: 0,
  kind: 'binary',
  status: 'open',
  title: '',
  description: '',
  unit: null,
  tolerance: null,
  closesAt: '2030-01-01T00:00:00Z',
  resolvedOutcome: null,
  resolvedValue: null,
  resolvedOptionId: null,
  resolutionNote: null,
  resolvedAt: null,
  createdAt: '2029-01-01T00:00:00Z',
  creator: { id: 1, displayName: 'Alice', avatarUrl: null },
  pool: { total: 0, yes: 0, no: 0, yesProbability: 0.5, participants: 0 },
  freeStake: 0,
  myStake: 0,
  tags: [],
  options: [],
}

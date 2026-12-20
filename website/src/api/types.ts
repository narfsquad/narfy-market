// Mirrors the DTOs of the Go API (see backend/docs/swagger.yaml).

export type MarketKind = 'binary' | 'numeric' | 'choice'
export type MarketStatus = 'open' | 'closed' | 'resolved' | 'cancelled'
export type Side = 'yes' | 'no'
export type RequestStatus = 'pending' | 'approved' | 'rejected'

export interface List<T> {
  items: T[]
}

export interface User {
  id: number
  username: string
  displayName: string
  avatarUrl: string | null
  isAdmin: boolean
  balance: number
}

export interface AuthProviders {
  discord: boolean
  devLogin: boolean
}

export interface Pool {
  total: number
  yes: number
  no: number
  yesProbability: number
  participants: number
}

/** One answer of a multiple choice market. */
export interface MarketOption {
  id: number
  label: string
  pool: number
  probability: number
}

export interface Creator {
  id: number
  displayName: string
  avatarUrl: string | null
}

export interface Market {
  id: number
  kind: MarketKind
  status: MarketStatus
  title: string
  description: string
  unit: string | null
  tolerance: number | null
  closesAt: string
  resolvedOutcome: Side | null
  resolvedValue: number | null
  resolvedOptionId: number | null
  resolutionNote: string | null
  resolvedAt: string | null
  createdAt: string
  /** Who created or suggested the market, null if that user is gone. */
  creator: Creator | null
  pool: Pool
  /** How much of your next bet the house pays, 0 once you have bet here. */
  freeStake: number
  /** What you have bet here in total, including the free stake. */
  myStake: number
  tags: string[]
  /** Answers of a choice market in display order, empty for other kinds. */
  options: MarketOption[]
}

export interface Position {
  /** null for other users' positions until the market is resolved */
  userId: number | null
  /** null for other users' positions until the market is resolved */
  displayName: string | null
  avatarUrl: string | null
  side: Side | null
  guess: number | null
  optionId: number | null
  optionLabel: string | null
  stake: number
  /** Part of `stake` the house paid. It is never refunded. */
  freeStake: number
  payout: number | null
}

export interface PortfolioPosition {
  marketId: number
  marketTitle: string
  marketKind: MarketKind
  marketStatus: MarketStatus
  closesAt: string
  unit: string | null
  side: Side | null
  guess: number | null
  optionId: number | null
  optionLabel: string | null
  stake: number
  /** Part of `stake` the house paid. It is never refunded. */
  freeStake: number
  payout: number | null
  resolvedOutcome: Side | null
  resolvedValue: number | null
  resolvedOptionId: number | null
}

/** Until the market is resolved the API only returns your own wagers. */
export interface Wager {
  id: number
  userId: number
  displayName: string
  avatarUrl: string | null
  side: Side | null
  guess: number | null
  optionId: number | null
  optionLabel: string | null
  amount: number
  createdAt: string
}

export interface HistoryPoint {
  t: string
  yesProbability: number
  totalPool: number
  /** Option id → implied probability, choice markets only. */
  options?: Record<string, number>
}

export interface LeaderboardEntry {
  rank: number
  userId: number
  displayName: string
  avatarUrl: string | null
  balance: number
  atStake: number
  netWorth: number
}

export interface LedgerEntry {
  id: number
  delta: number
  reason: 'signup_bonus' | 'wager' | 'payout' | 'refund' | 'admin_grant'
  balanceAfter: number
  marketId: number | null
  marketTitle: string | null
  createdAt: string
}

export interface MarketRequest {
  id: number
  kind: MarketKind
  status: RequestStatus
  title: string
  description: string
  unit: string | null
  tolerance: number | null
  options: string[]
  tags: string[]
  closesAt: string | null
  requestedBy: number
  requesterName: string
  reviewNote: string | null
  reviewedAt: string | null
  marketId: number | null
  createdAt: string
}

export interface PlaceWagerResult {
  wagerId: number
  balance: number
  replayed: boolean
}

export interface Problem {
  type: string
  title: string
  status: number
  detail: string
  code: string
  instance: string
  requestId?: string
  errors?: { field: string; message: string }[]
}

/** Fields of an unsettled market that can still change. Missing ones are kept. */
export type MarketPatch = Partial<Omit<MarketDraft, 'kind' | 'options'>>

export interface MarketDraft {
  kind: MarketKind
  title: string
  description: string
  unit?: string
  tolerance?: number
  options?: string[]
  tags?: string[]
  closesAt?: string
}

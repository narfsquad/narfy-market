// Mirrors the DTOs of the Go API (see backend/docs/swagger.yaml).

export type MarketKind = 'binary' | 'numeric'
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
    resolutionNote: string | null
    resolvedAt: string | null
    createdAt: string
    pool: Pool
}

export interface Position {
    userId: number
    displayName: string
    avatarUrl: string | null
    side: Side | null
    guess: number | null
    stake: number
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
    stake: number
    payout: number | null
    resolvedOutcome: Side | null
    resolvedValue: number | null
}

export interface Wager {
    id: number
    userId: number
    displayName: string
    avatarUrl: string | null
    side: Side | null
    guess: number | null
    amount: number
    createdAt: string
}

export interface HistoryPoint {
    t: string
    yesProbability: number
    totalPool: number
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

export interface MarketDraft {
    kind: MarketKind
    title: string
    description: string
    unit?: string
    tolerance?: number
    closesAt?: string
}

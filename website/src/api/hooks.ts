import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api, ApiError } from './client'
import type {
    AuthProviders,
    HistoryPoint,
    LeaderboardEntry,
    LedgerEntry,
    List,
    Market,
    MarketDraft,
    MarketRequest,
    PlaceWagerResult,
    PortfolioPosition,
    Position,
    RequestStatus,
    Side,
    User,
    Wager,
} from './types'

export const keys = {
    me: ['me'] as const,
    providers: ['auth', 'providers'] as const,
    markets: ['markets'] as const,
    market: (id: number) => ['markets', id] as const,
    history: (id: number) => ['markets', id, 'history'] as const,
    positions: (id: number) => ['markets', id, 'positions'] as const,
    wagers: (id: number) => ['markets', id, 'wagers'] as const,
    leaderboard: ['leaderboard'] as const,
    portfolio: ['me', 'positions'] as const,
    ledger: ['me', 'ledger'] as const,
    myRequests: ['me', 'requests'] as const,
    requests: (status?: RequestStatus) => ['admin', 'requests', status ?? 'all'] as const,
}

/** The logged in user, or null when there is no valid session. */
export function useMe() {
    return useQuery({
        queryKey: keys.me,
        queryFn: async () => {
            try {
                return await api<User>('/me')
            } catch (err) {
                if (err instanceof ApiError && err.status === 401) return null
                throw err
            }
        },
        staleTime: 30_000,
    })
}

export function useAuthProviders() {
    return useQuery({
        queryKey: keys.providers,
        queryFn: () => api<AuthProviders>('/auth/providers'),
        staleTime: Infinity,
    })
}

export function useLogout() {
    const qc = useQueryClient()
    return useMutation({
        mutationFn: () => api<undefined>('/auth/logout', { method: 'POST' }),
        onSuccess: () => {
            qc.setQueryData(keys.me, null)
            qc.removeQueries({ predicate: (q) => q.queryKey[0] !== 'me' })
        },
    })
}

export function useDevLogin() {
    const qc = useQueryClient()
    return useMutation({
        mutationFn: (body: { username: string; admin: boolean }) =>
            api<undefined>('/auth/dev/login', { method: 'POST', body }),
        onSuccess: () => qc.invalidateQueries({ queryKey: keys.me }),
    })
}

export function useMarkets() {
    return useQuery({
        queryKey: keys.markets,
        queryFn: () => api<List<Market>>('/markets').then((r) => r.items),
        refetchInterval: 30_000,
    })
}

export function useMarket(id: number) {
    return useQuery({
        queryKey: keys.market(id),
        queryFn: () => api<Market>(`/markets/${id}`),
        refetchInterval: 15_000,
    })
}

export function useMarketHistory(id: number) {
    return useQuery({
        queryKey: keys.history(id),
        queryFn: () => api<List<HistoryPoint>>(`/markets/${id}/history`).then((r) => r.items),
    })
}

export function useMarketPositions(id: number) {
    return useQuery({
        queryKey: keys.positions(id),
        queryFn: () => api<List<Position>>(`/markets/${id}/positions`).then((r) => r.items),
    })
}

export function useMarketWagers(id: number) {
    return useQuery({
        queryKey: keys.wagers(id),
        queryFn: () => api<List<Wager>>(`/markets/${id}/wagers`).then((r) => r.items),
        refetchInterval: 15_000,
    })
}

export function useLeaderboard() {
    return useQuery({
        queryKey: keys.leaderboard,
        queryFn: () => api<List<LeaderboardEntry>>('/leaderboard').then((r) => r.items),
    })
}

export function usePortfolio() {
    return useQuery({
        queryKey: keys.portfolio,
        queryFn: () => api<List<PortfolioPosition>>('/me/positions').then((r) => r.items),
    })
}

export function useLedger() {
    return useQuery({
        queryKey: keys.ledger,
        queryFn: () => api<List<LedgerEntry>>('/me/ledger').then((r) => r.items),
    })
}

export function useMyRequests() {
    return useQuery({
        queryKey: keys.myRequests,
        queryFn: () => api<List<MarketRequest>>('/me/market-requests').then((r) => r.items),
    })
}

export interface PlaceWagerInput {
    marketId: number
    side?: Side
    guess?: number
    amount: number
    /** One key per intended bet. Reusing it for a retry never books twice. */
    idempotencyKey: string
}

export function usePlaceWager() {
    const qc = useQueryClient()
    return useMutation({
        mutationFn: ({ marketId, idempotencyKey, ...body }: PlaceWagerInput) =>
            api<PlaceWagerResult>(`/markets/${marketId}/wagers`, {
                method: 'POST',
                body,
                headers: { 'Idempotency-Key': idempotencyKey },
            }),
        onSuccess: (result, { marketId }) => {
            qc.setQueryData<User | null>(keys.me, (me) =>
                me ? { ...me, balance: result.balance } : me,
            )
            void qc.invalidateQueries({ queryKey: keys.market(marketId) })
            void qc.invalidateQueries({ queryKey: keys.markets, exact: true })
            void qc.invalidateQueries({ queryKey: keys.leaderboard })
            void qc.invalidateQueries({ queryKey: keys.portfolio })
        },
    })
}

export function useCreateMarketRequest() {
    const qc = useQueryClient()
    return useMutation({
        mutationFn: (body: MarketDraft) =>
            api<MarketRequest>('/market-requests', { method: 'POST', body }),
        onSuccess: () => {
            void qc.invalidateQueries({ queryKey: keys.myRequests })
            void qc.invalidateQueries({ queryKey: ['admin', 'requests'] })
        },
    })
}

// --- admin -----------------------------------------------------------------

export function useMarketRequests(status?: RequestStatus) {
    return useQuery({
        queryKey: keys.requests(status),
        queryFn: () =>
            api<List<MarketRequest>>(
                `/admin/market-requests${status ? `?status=${status}` : ''}`,
            ).then((r) => r.items),
    })
}

function useAdminMutation<TInput, TResult>(fn: (input: TInput) => Promise<TResult>) {
    const qc = useQueryClient()
    return useMutation({
        mutationFn: fn,
        onSuccess: () => {
            void qc.invalidateQueries({ queryKey: ['admin'] })
            void qc.invalidateQueries({ queryKey: keys.markets })
            void qc.invalidateQueries({ queryKey: keys.me })
            void qc.invalidateQueries({ queryKey: keys.leaderboard })
        },
    })
}

export function useUpdateMarketRequest() {
    return useAdminMutation(({ id, ...body }: Partial<MarketDraft> & { id: number }) =>
        api<MarketRequest>(`/admin/market-requests/${id}`, { method: 'PATCH', body }),
    )
}

export function useApproveMarketRequest() {
    return useAdminMutation(({ id, ...body }: { id: number; closesAt?: string; note?: string }) =>
        api<Market>(`/admin/market-requests/${id}/approve`, { method: 'POST', body }),
    )
}

export function useRejectMarketRequest() {
    return useAdminMutation(({ id, ...body }: { id: number; note?: string }) =>
        api<MarketRequest>(`/admin/market-requests/${id}/reject`, { method: 'POST', body }),
    )
}

export function useCreateMarket() {
    return useAdminMutation((body: Required<Pick<MarketDraft, 'closesAt'>> & MarketDraft) =>
        api<Market>('/admin/markets', { method: 'POST', body }),
    )
}

export function useResolveMarket() {
    return useAdminMutation(
        ({ id, ...body }: { id: number; outcome?: Side; value?: number; note?: string }) =>
            api<Market>(`/admin/markets/${id}/resolve`, { method: 'POST', body }),
    )
}

export function useCancelMarket() {
    return useAdminMutation(({ id, ...body }: { id: number; note?: string }) =>
        api<Market>(`/admin/markets/${id}/cancel`, { method: 'POST', body }),
    )
}

export function useGrant() {
    return useAdminMutation(({ userId, amount }: { userId: number; amount: number }) =>
        api<{ balance: number }>(`/admin/users/${userId}/grants`, {
            method: 'POST',
            body: { amount },
        }),
    )
}

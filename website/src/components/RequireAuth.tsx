import type { ReactNode } from 'react'
import { Navigate } from 'react-router'

import { useMe } from '@/api/hooks'

import { Spinner } from './ui'

export function RequireAuth({ children, admin = false }: { children: ReactNode; admin?: boolean }) {
    const { data: me, isPending } = useMe()
    if (isPending) return <Spinner className="min-h-dvh" />
    if (!me) return <Navigate to="/" replace />
    if (admin && !me.isAdmin) return <Navigate to="/markets" replace />
    return children
}

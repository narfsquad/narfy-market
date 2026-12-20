import { lazy, Suspense } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Route, Routes } from 'react-router'

import { Layout } from './components/Layout'
import { RequireAuth } from './components/RequireAuth'
import { EmptyState, Spinner } from './components/ui'
import { Landing } from './pages/Landing'

// Route level code splitting keeps the landing page light.
const Markets = lazy(() => import('./pages/Markets').then((m) => ({ default: m.Markets })))
const MarketDetail = lazy(() =>
  import('./pages/MarketDetail').then((m) => ({ default: m.MarketDetail })),
)
const Portfolio = lazy(() => import('./pages/Portfolio').then((m) => ({ default: m.Portfolio })))
const Admin = lazy(() => import('./pages/Admin').then((m) => ({ default: m.Admin })))

export function App() {
  const { t } = useTranslation()
  return (
    <Suspense fallback={<Spinner className="min-h-dvh" />}>
      <Routes>
        <Route path="/" element={<Landing />} />
        <Route
          element={
            <RequireAuth>
              <Layout />
            </RequireAuth>
          }
        >
          <Route path="/markets" element={<Markets />} />
          <Route path="/markets/:id" element={<MarketDetail />} />
          <Route path="/portfolio" element={<Portfolio />} />
          <Route
            path="/admin"
            element={
              <RequireAuth admin>
                <Admin />
              </RequireAuth>
            }
          />
        </Route>
        <Route
          path="*"
          element={
            <div className="mx-auto max-w-md py-24">
              <EmptyState title={t('notFound.title')}>
                <Link to="/" className="text-copium underline">
                  {t('notFound.home')}
                </Link>
              </EmptyState>
            </div>
          }
        />
      </Routes>
    </Suspense>
  )
}

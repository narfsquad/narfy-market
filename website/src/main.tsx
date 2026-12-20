import './index.css'

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { I18nextProvider } from 'react-i18next'
import { BrowserRouter } from 'react-router'
import { Toaster } from 'sonner'

import { ApiError } from './api/client'
import { App } from './App'
import { CelebrationProvider } from './components/CelebrationProvider'
import { i18n } from './i18n'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Client errors will not fix themselves, only retry server hiccups.
      retry: (failureCount, error) =>
        !(error instanceof ApiError && error.status < 500) && failureCount < 2,
      refetchOnWindowFocus: true,
    },
  },
})

const root = document.getElementById('root')
if (!root) throw new Error('root element missing')

createRoot(root).render(
  <StrictMode>
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <CelebrationProvider>
            <App />
          </CelebrationProvider>
        </BrowserRouter>
        <Toaster theme="dark" position="bottom-right" richColors />
      </QueryClientProvider>
    </I18nextProvider>
  </StrictMode>,
)

import { ArrowRight, Gavel, Sparkles, TrendingUp } from 'lucide-react'
import { lazy, Suspense, useState, type SubmitEvent } from 'react'
import { Trans, useTranslation } from 'react-i18next'
import { Navigate, useNavigate, useSearchParams } from 'react-router'
import { toast } from 'sonner'

import { useAuthProviders, useDevLogin, useMe } from '@/api/hooks'
import { LanguageSwitch } from '@/components/LanguageSwitch'
import { Button, CopiumIcon, inputClass } from '@/components/ui'

const CoinHero = lazy(() => import('@/three/CoinHero'))

const loginErrors = ['denied', 'invalid_state', 'failed', 'not_member'] as const

function DiscordIcon() {
  return (
    <svg viewBox="0 0 24 24" className="size-5" fill="currentColor" aria-hidden>
      <path d="M20.3 4.4A19.8 19.8 0 0 0 15.4 3l-.6 1.3a18.4 18.4 0 0 0-5.6 0L8.6 3a19.7 19.7 0 0 0-4.9 1.5C.6 9.1-.3 13.6.1 18.1a19.9 19.9 0 0 0 6 3l1.3-2.1a12.9 12.9 0 0 1-2-1l.5-.4a14.2 14.2 0 0 0 12.2 0l.5.4a12.9 12.9 0 0 1-2 1l1.3 2.1a19.8 19.8 0 0 0 6-3c.5-5.2-.9-9.7-3.6-13.7ZM8 15.4c-1.2 0-2.2-1.1-2.2-2.4s1-2.4 2.2-2.4 2.2 1.1 2.2 2.4-1 2.4-2.2 2.4Zm8 0c-1.2 0-2.2-1.1-2.2-2.4s1-2.4 2.2-2.4 2.2 1.1 2.2 2.4-1 2.4-2.2 2.4Z" />
    </svg>
  )
}

const features = [
  { icon: TrendingUp, id: 'bet' },
  { icon: Sparkles, id: 'closer' },
  { icon: Gavel, id: 'fair' },
] as const

export function Landing() {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const { data: providers } = useAuthProviders()
  const [params] = useSearchParams()
  const loginError = loginErrors.find((e) => e === params.get('login'))

  if (me) return <Navigate to="/markets" replace />

  return (
    <div className="relative min-h-dvh overflow-hidden">
      <div className="absolute top-4 right-4 z-20">
        <LanguageSwitch />
      </div>
      <div className="mx-auto grid min-h-dvh max-w-6xl items-center gap-8 px-4 py-12 lg:grid-cols-2">
        <div className="relative z-10 flex flex-col gap-7">
          <span className="inline-flex w-fit items-center gap-2 rounded-full border border-white/10 bg-white/5 px-3 py-1 text-xs font-medium text-zinc-300">
            <CopiumIcon className="size-4" /> Narfsquad · {t('landing.badge')}
          </span>
          <h1 className="font-display text-5xl leading-[1.05] font-bold tracking-tight sm:text-6xl lg:text-7xl">
            <Trans
              t={t}
              i18nKey="landing.headline"
              components={{ copium: <span className="animate-shine text-gradient" /> }}
            />
          </h1>
          <p className="max-w-lg text-lg text-zinc-400">{t('landing.intro')}</p>

          {loginError && (
            <p className="w-fit rounded-xl border border-no/30 bg-no/10 px-4 py-2 text-sm text-no">
              {t(`landing.loginErrors.${loginError}`)}
            </p>
          )}

          <div className="flex flex-col gap-4">
            {providers?.discord !== false && (
              <a
                href="/api/v1/auth/discord/login"
                className="inline-flex h-14 w-fit items-center gap-3 rounded-2xl bg-[#5865F2] px-7 text-base font-semibold text-white shadow-xl focus-ring shadow-[#5865F2]/30 transition hover:-translate-y-0.5 hover:bg-[#4752c4]"
              >
                <DiscordIcon />
                {t('landing.discord')}
                <ArrowRight className="size-4" />
              </a>
            )}
            {providers?.devLogin && <DevLogin />}
          </div>
        </div>

        <div className="relative h-[22rem] sm:h-[28rem] lg:h-[36rem]">
          <div className="absolute inset-10 rounded-full bg-amber-400/10 blur-3xl" />
          <Suspense fallback={<CopiumIcon className="m-auto size-40 animate-float" />}>
            <CoinHero />
          </Suspense>
        </div>
      </div>

      <section className="mx-auto grid max-w-6xl gap-4 px-4 pb-20 sm:grid-cols-3">
        {features.map(({ icon: Icon, id }) => (
          <div key={id} className="card p-6">
            <Icon className="mb-3 size-6 text-copium" />
            <h2 className="font-display text-lg font-semibold">
              {t(`landing.features.${id}.title`)}
            </h2>
            <p className="mt-1 text-sm text-zinc-400">{t(`landing.features.${id}.text`)}</p>
          </div>
        ))}
      </section>
    </div>
  )
}

function DevLogin() {
  const { t } = useTranslation()
  const [username, setUsername] = useState('')
  const [admin, setAdmin] = useState(true)
  const login = useDevLogin()
  const navigate = useNavigate()

  const submit = (e: SubmitEvent) => {
    e.preventDefault()
    login.mutate(
      { username, admin },
      {
        onSuccess: () => void navigate('/markets'),
        onError: () => toast.error(t('landing.devLogin.failed')),
      },
    )
  }

  return (
    <form
      onSubmit={submit}
      className="flex w-fit flex-wrap items-center gap-2 rounded-2xl border border-dashed border-amber-400/40 p-3"
    >
      <span className="w-full text-xs font-semibold tracking-wide text-amber-300 uppercase">
        {t('landing.devLogin.title')}
      </span>
      <input
        className={`${inputClass} w-40`}
        placeholder={t('landing.devLogin.username')}
        value={username}
        onChange={(e) => setUsername(e.target.value)}
        pattern="[A-Za-z0-9]{2,32}"
        required
      />
      <label className="flex items-center gap-1.5 text-sm text-zinc-300">
        <input type="checkbox" checked={admin} onChange={(e) => setAdmin(e.target.checked)} />
        {t('landing.devLogin.admin')}
      </label>
      <Button type="submit" variant="secondary" loading={login.isPending}>
        {t('landing.devLogin.submit')}
      </Button>
    </form>
  )
}

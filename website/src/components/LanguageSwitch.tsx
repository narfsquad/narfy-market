import { useTranslation } from 'react-i18next'

import { currentLanguage, setLanguage } from '@/i18n'

/** Toggles between English and German, labelled with the language it switches to. */
export function LanguageSwitch() {
  const { t } = useTranslation()
  const other = currentLanguage() === 'de' ? 'en' : 'de'
  return (
    <button
      type="button"
      lang={other}
      aria-label={t('common.switchLanguage')}
      title={t('common.switchLanguage')}
      onClick={() => void setLanguage(other)}
      className="h-9 rounded-xl px-2 text-sm font-medium text-zinc-400 uppercase focus-ring transition hover:text-white"
    >
      {other}
    </button>
  )
}

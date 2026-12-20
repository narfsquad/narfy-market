import { createInstance } from 'i18next'
import { initReactI18next } from 'react-i18next'

import { de } from './de'
import { en, type Translation } from './en'

export type Language = 'en' | 'de'

const STORAGE_KEY = 'language'

export const i18n = createInstance()

// Makes `t` accept existing keys only.
declare module 'i18next' {
  interface CustomTypeOptions {
    resources: { translation: Translation }
  }
}

/** The language picked last, otherwise the first supported one of the browser. */
function initialLanguage(): Language {
  for (const tag of [window.localStorage.getItem(STORAGE_KEY), ...navigator.languages]) {
    const language = tag?.slice(0, 2).toLowerCase()
    if (language === 'de' || language === 'en') return language
  }
  return 'en'
}

export function currentLanguage(): Language {
  return i18n.resolvedLanguage === 'de' ? 'de' : 'en'
}

export function setLanguage(language: Language) {
  window.localStorage.setItem(STORAGE_KEY, language)
  return i18n.changeLanguage(language)
}

// Tells screen readers and the browser's translation prompt what they see.
i18n.on('languageChanged', (language) => {
  document.documentElement.lang = language
})

// The texts are bundled, so they are ready before the first render.
void i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, de: { translation: de } },
  lng: initialLanguage(),
  supportedLngs: ['en', 'de'],
  fallbackLng: 'en',
  // React escapes already.
  interpolation: { escapeValue: false },
})

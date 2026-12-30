import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import en from './en.json'

void i18n.use(initReactI18next).init({
  resources: { en: { translation: en } },
  lng: 'en',
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
  returnNull: false,
})

/** Adds the strings of a lazily loaded page, which keeps them out of the first load. */
export function addStrings(strings: object) {
  i18n.addResourceBundle('en', 'translation', strings, true)
}

export default i18n

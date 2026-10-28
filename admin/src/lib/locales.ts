export const locales = [
  "en-US",
  "uk-UA",
  "de-DE",
  "hi-IN",
  "ja-JP",
  "ru-RU",
  "fr-FR",
  "es-ES",
] as const;

export type Locale = (typeof locales)[number];

export function isLocale(value: unknown): value is Locale {
  return locales.some((locale) => locale === value);
}

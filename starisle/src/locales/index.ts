import { createI18n } from 'vue-i18n';

export type SupportedLocale = 'zh-CN' | 'en';

// Use the same namespace layout and build-time compiler as web/src/locales.
const modules = import.meta.glob('./*/*.json', { eager: true }) as Record<
  string,
  { default: Record<string, string> }
>;
const messages: Record<string, Record<string, Record<string, string>>> = {};
for (const [path, file] of Object.entries(modules)) {
  const match = path.match(/^\.\/([^/]+)\/([^/]+)\.json$/);
  if (!match) continue;
  const [, locale, namespace] = match;
  messages[locale] ??= {};
  messages[locale][namespace] = file.default;
}

const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: 'zh-CN',
  fallbackLocale: 'zh-CN',
  messages,
});

export function setLocale(locale: SupportedLocale) {
  i18n.global.locale.value = locale;
  document.documentElement.lang = locale;
}

export const t = i18n.global.t;
export default i18n;

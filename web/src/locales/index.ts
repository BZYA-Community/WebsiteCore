/**
 * @file i18n 国际化入口
 *
 * 语言包组织方式: src/locales/<locale>/<namespace>.json
 * 文件名即 namespace (如 ./zh-CN/common.json -> messages['zh-CN'].common)。
 * 纯 JSON 文件可直接导入 Crowdin / Weblate / Tolgee 等翻译平台,
 * 由社区译者按模块认领维护其他语言。
 */
import { createI18n, type DefineLocaleMessage } from 'vue-i18n';
import { setTimeLocale } from '@/utils/formatTime';

export const LOCALE_KEY = 'PAOPAO_LOCALE';

export const SUPPORTED_LOCALES = ['zh-CN', 'en'] as const;
export type SupportedLocale = (typeof SUPPORTED_LOCALES)[number];

/** 语言选项自称固定展示, 不进语言包 */
export const localeOptions: { label: string; value: SupportedLocale }[] = [
  { label: '简体中文', value: 'zh-CN' },
  { label: 'English', value: 'en' },
];

// 每种语言一个独立分包 (由 @intlify/unplugin-vue-i18n 预编译), 只下载正在使用的语言。
const files = import.meta.glob('./**/*.json') as Record<string, () => Promise<{ default: Record<string, unknown> }>>;

async function loadMessages(locale: SupportedLocale) {
  if (i18n.global.availableLocales.includes(locale) && Object.keys(i18n.global.getLocaleMessage(locale)).length) return;
  const entries = await Promise.all(Object.entries(files).flatMap(([path, load]) => {
    const matched = path.match(/^\.\/([^/]+)\/([^/]+)\.json$/);
    return matched?.[1] === locale ? [load().then((file) => [matched[2], file.default] as const)] : [];
  }));
  i18n.global.setLocaleMessage(locale, Object.fromEntries(entries) as unknown as DefineLocaleMessage);
}

/** 语言检测: localStorage -> 浏览器语言 -> 默认 zh-CN */
function detectLocale(): SupportedLocale {
  const saved = localStorage.getItem(LOCALE_KEY);
  if (saved && (SUPPORTED_LOCALES as readonly string[]).includes(saved)) {
    return saved as SupportedLocale;
  }
  const navLang = (navigator.language || '').toLowerCase();
  if (navLang.startsWith('zh')) return 'zh-CN';
  return 'en';
}

const i18n = createI18n<[DefineLocaleMessage], SupportedLocale, false>({
  legacy: false,
  globalInjection: true,
  locale: detectLocale(),
  fallbackLocale: 'zh-CN',
  messages: {} as Record<SupportedLocale, DefineLocaleMessage>,
  missingWarn: false,
  fallbackWarn: false,
});

function applyLocaleSideEffects(loc: string) {
  document.documentElement.lang = loc;
  setTimeLocale(loc);
}

export async function setLocale(loc: SupportedLocale) {
  await loadMessages(loc);
  i18n.global.locale.value = loc;
  localStorage.setItem(LOCALE_KEY, loc);
  applyLocaleSideEffects(loc);
}

export function getLocale(): SupportedLocale {
  return i18n.global.locale.value as SupportedLocale;
}

applyLocaleSideEffects(getLocale());

/** Resolves once there is text to show; main.ts waits for it before mounting. */
export const localeReady = loadMessages(getLocale());

export default i18n;

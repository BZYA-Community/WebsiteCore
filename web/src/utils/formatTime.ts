/**
 * @file 格式化日期. Built on Intl: these run on every page, a date library does not need to.
 */
let language: 'zh-CN' | 'en' = 'zh-CN';

/** 语言切换, 由 @/locales/index.ts 在初始化与 setLocale 时统一调用 */
export function setTimeLocale(locale: string) {
  language = locale === 'en' ? 'en' : 'zh-CN';
}

const pad = (value: number) => String(value).padStart(2, '0');
const day = (at: Date) => `${pad(at.getMonth() + 1)}-${pad(at.getDate())}`;
const clock = (at: Date) => `${pad(at.getHours())}:${pad(at.getMinutes())}`;

const units = [
  ['year', 31536000, '年'], ['month', 2592000, '个月'], ['day', 86400, '天'], ['hour', 3600, '小时'], ['minute', 60, '分钟'],
] as const;

export const formatRelativeTime = (time: number) => {
  const seconds = time - Date.now() / 1000;
  const size = Math.abs(seconds);
  if (size < 45) return language === 'en' ? (seconds > 0 ? 'in a moment' : 'just now') : (seconds > 0 ? '马上' : '刚刚');
  // Round within the unit, and move up when that fills it: 59.7 minutes is an hour.
  let index = units.findIndex(([, length]) => size >= length * 0.97);
  if (index < 0) index = units.length - 1;
  const [unit, length, label] = units[index];
  const count = Math.max(1, Math.round(size / length));
  if (language === 'en') return new Intl.RelativeTimeFormat('en').format(seconds < 0 ? -count : count, unit);
  return `${count} ${label}${seconds < 0 ? '前' : '后'}`;
};

export const formatTime = (time: number) => {
  const at = new Date(time * 1000);
  return `${at.getFullYear()}-${day(at)} ${clock(at)}`;
};

/** Recent: relative. Over three months: the date. Another year: the date with its year. */
const pretty = (time: number, withClock: boolean) => {
  const at = new Date(time * 1000);
  const now = new Date();
  const tail = withClock ? ` ${clock(at)}` : '';
  if (at.getFullYear() !== now.getFullYear()) return `${at.getFullYear()}-${day(at)}${tail}`;
  if (now.getTime() - at.getTime() > 100 * 86400_000) return `${day(at)}${tail}`;
  return formatRelativeTime(time);
};
export const formatPrettyTime = (time: number) => pretty(time, true);
export const formatPrettyDate = (time: number) => pretty(time, false);

/** 2026年9月3日 / September 3, 2026 */
export const formatDate = (time: number) =>
  new Intl.DateTimeFormat(language, { dateStyle: 'long' }).format(time * 1000);

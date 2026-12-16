/** Dates of events and issues, in the reader's own time zone. */
const at = (on: number) => new Date(on * 1000);
export const dayNumber = (on: number) => String(at(on).getDate());
export const monthName = (on: number, locale: string) => new Intl.DateTimeFormat(locale, { month: 'long' }).format(at(on));
export const weekday = (on: number, locale: string) => new Intl.DateTimeFormat(locale, { weekday: 'long' }).format(at(on));

/** "12月21日 周一 19:00 – 21:00", or both days when it lasts longer. */
export function eventSpan(from: number, to: number, locale: string) {
  const year = at(from).getFullYear() !== new Date().getFullYear() ? { year: 'numeric' } as const : {};
  const day = new Intl.DateTimeFormat(locale, { ...year, month: 'long', day: 'numeric', weekday: 'short' });
  const time = new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit', hour12: false });
  const start = `${day.format(at(from))} ${time.format(at(from))}`;
  if (to <= from) return start;
  return at(from).toDateString() === at(to).toDateString() ? `${start} – ${time.format(at(to))}` : `${start} – ${day.format(at(to))} ${time.format(at(to))}`;
}

/** Whole days until then, counted by the calendar rather than by 24 hours. */
export function daysUntil(on: number, now = new Date()) {
  const midnight = (date: Date) => new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
  return Math.round((midnight(at(on)) - midnight(now)) / 86_400_000);
}

/** ISO week number: the week belongs to the year its Thursday is in. */
export function weekNumber(on: number) {
  const day = at(on);
  const thursday = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 3 - ((day.getDay() + 6) % 7));
  const first = new Date(thursday.getFullYear(), 0, 4);
  return 1 + Math.round(((thursday.getTime() - first.getTime()) / 86_400_000 - 3 + ((first.getDay() + 6) % 7)) / 7);
}
export function weekSpan(on: number, locale: string) {
  const start = at(on);
  const end = new Date(start.getFullYear(), start.getMonth(), start.getDate() + 6);
  const format = new Intl.DateTimeFormat(locale, { month: 'long', day: 'numeric' });
  return `${format.format(start)} – ${format.format(end)}`;
}

/** Between a date field and seconds; '' means not set. */
export const toField = (on: number) => (on ? new Date(on * 1000 - at(on).getTimezoneOffset() * 60_000).toISOString().slice(0, 16) : '');
export const fromField = (value: string) => { const ms = value ? new Date(value).getTime() : NaN; return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000); };

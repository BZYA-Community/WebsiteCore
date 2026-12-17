import moment from 'moment';
import 'moment/dist/locale/zh-cn';
import { watchEffect } from 'vue';
import i18n from '@/locales';

watchEffect(() => { moment.locale(i18n.global.locale.value === 'en' ? 'en' : 'zh-cn'); });

function daysAgo(at: moment.Moment) {
  return moment().startOf('day').diff(moment(at).startOf('day'), 'days');
}

/** 今天 / 昨天 / 星期三 / 3月4日 / 2025年3月4日 */
export function dayLabel(ts: number): string {
  const { t } = i18n.global;
  const at = moment.unix(ts);
  const days = daysAgo(at);
  if (days <= 0) return t('message.chat.today');
  if (days === 1) return t('message.chat.yesterday');
  if (days < 7) return at.format('dddd');
  return at.format(at.year() === moment().year() ? t('message.chat.shortDate') : t('message.chat.dateFormat'));
}

export const clock = (ts: number) => moment.unix(ts).format('HH:mm');
export const sameDay = (a: number, b: number) => moment.unix(a).isSame(moment.unix(b), 'day');
export const isoTime = (ts: number) => new Date(ts * 1000).toISOString();

/** Conversation list: the clock for today, the day for anything older. */
export const listTime = (ts: number) => (daysAgo(moment.unix(ts)) <= 0 ? clock(ts) : dayLabel(ts));

import { computed, ref, watch } from 'vue';
import { connected } from '../service/env';
import { wallet, getWallet, signed } from '../service/client';
import { account, state } from '../store';

import { sayings, sayingIndex } from './sayings';
import { courses, classroom, units, progress, unitDone } from './courses';
import { stream, isMine } from './feed';
import { githubRepository } from './projects';

// Use local calendar dates. A local day can be shorter or longer than 24 hours.
export const dateKey = (date = new Date()) =>
  [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, '0'),
    String(date.getDate()).padStart(2, '0'),
  ].join('-');
const asDay = (n: number) => new Date(n * 86400000).toISOString().slice(0, 10);
const currentDay = () =>
  connected ? asDay(Math.floor((Date.now() + 28800000) / 86400000)) : dateKey();
export const today = ref(currentDay());
export function refreshDay() {
  const day = currentDay();
  if (day !== today.value && connected && signed.value) void getWallet();
  today.value = day;
}
window.setInterval(refreshDay, 30000);
window.addEventListener('focus', refreshDay);
document.addEventListener('visibilitychange', refreshDay);

export function shift(day: string, count: number) {
  const date = new Date(day + 'T12:00:00');
  date.setDate(date.getDate() + count);
  return dateKey(date);
}

// A publication and its feed entry are one event. Ignore reposts with identical copy or destinations.
const clean = (s: string) =>
  s
    .normalize('NFKC')
    .toLowerCase()
    .replace(/[\s\p{P}]/gu, '');
export const publications = computed(() => {
  const duplicates = new Set<string>();
  const own = stream.value
    .filter(
      (row) => isMine(row) && (row.kind === 'work' || row.kind === 'story'),
    )
    .reverse(); // The feed is newest first, including multiple local posts in the same millisecond.
  return own
    .filter((item) => {
      const id = item.key.split('/')[1];
      const draft =
        item.local && item.kind === 'work'
          ? account.value.works.find((w) => w.id === id)
          : undefined;
      const body =
        item.local && item.kind === 'story'
          ? account.value.blogs.find((s) => s.id === id)?.body
          : draft?.body || item.body;
      const unique = [item.key];
      if (item.local) {
        const content = clean(body || '');
        if (!content || !clean(item.title)) return false;
        unique.push(item.kind + ':' + content);
        for (const url of [draft?.github, draft?.url]) {
          if (!url) continue;
          const repo = githubRepository(url);
          unique.push(
            repo
              ? 'repo:' +
                  new URL(repo).pathname
                    .split('/')
                    .slice(1, 3)
                    .join('/')
                    .toLowerCase()
              : 'url:' + url.split('#')[0],
          );
        }
      }
      if (unique.some((key) => duplicates.has(key))) return false;
      unique.forEach((key) => duplicates.add(key));
      return true;
    })
    .map((item) => ({
      item,
      day: item.local ? item.date : dateKey(new Date(item.created)),
    }))
    .filter((x) => x.day <= today.value);
});

// The local day of first completion is stable, even when a learner reviews the same lesson later.
export const learned = computed(() => {
  const first = new Map<string, string>();
  for (const [day, keys] of Object.entries(account.value.days).sort(
    ([a], [b]) => a.localeCompare(b),
  )) {
    if (day > today.value) continue;
    for (const key of keys) if (!first.has(key)) first.set(key, day);
  }
  return first;
});
// Keep pre-upgrade history without letting a lesson or a publication create a check-in today.
watch(
  () => state.role,
  (role) => {
    if (connected || !role || account.value.legacyDays !== null) return;
    const dates = [
      ...learned.value.values(),
      ...publications.value.map((record) => record.day),
      ...Object.values(account.value.credits)
        .filter((c) => c.kind !== 'course')
        .map((c) => c.day),
    ];
    account.value.legacyDays = [
      ...new Set(dates.filter((day) => day && day < today.value)),
    ];
  },
  { immediate: true, flush: 'sync' },
);

export const activityLog = computed(() =>
  connected
    ? new Set(
        (wallet.value?.activity || [])
          .filter((d) => !d.frozen)
          .map((d) => asDay(d.day_no)),
      )
    : new Set(
        [
          ...(account.value.legacyDays || []),
          ...Object.keys(account.value.checkins),
        ].filter((day) => day <= today.value),
      ),
);
export const activeToday = computed(() => activityLog.value.has(today.value));
export const sayingFor = (day: string) =>
  connected
    ? activityLog.value.has(day)
      ? sayings[sayingIndex(day)]
      : undefined
    : sayings[account.value.checkins[day]];
export const dailyLine = computed(() => sayingFor(today.value));
export function checkIn() {
  refreshDay();
  if (connected || !state.role || activeToday.value) return false;
  account.value.checkins[today.value] = sayingIndex(today.value);
  return true;
}
export const chain = computed(() => {
  if (connected) {
    const w = wallet.value;
    const frozen = new Set<string>(),
      milestones = new Map<number, string>(),
      lengths = new Map<string, number>();
    for (const row of w?.activity || []) {
      const day = asDay(row.day_no);
      if (row.frozen) {
        frozen.add(day);
        continue;
      }
      lengths.set(day, row.streak);
      if (!milestones.has(row.streak)) milestones.set(row.streak, day);
    }
    return {
      frozen,
      lengths,
      milestones,
      count: w?.streak || 0,
      record: w?.longest || 0,
      stock: w?.freezes || 0,
    };
  }
  const log = activityLog.value;
  const days = [...log.keys()].sort();
  const cards = account.value.cards
    .filter((c) => c.day <= today.value)
    .slice()
    .sort((a, b) => a.day.localeCompare(b.day));
  const frozen = new Set<string>();
  const milestones = new Map<number, string>();
  const lengths = new Map<string, number>();
  let count = 0,
    record = 0,
    previous = '';
  // Only fill completed, missed days. Never spend on today, a day before purchase, or an inactive run.
  function bridge(until: string) {
    if (!previous) return;
    let day = shift(previous, 1);
    while (day < until && count) {
      const next = cards[frozen.size];
      if (!next || next.day > day) {
        count = 0;
        break;
      }
      frozen.add(day);
      day = shift(day, 1);
    }
  }
  for (const day of days) {
    bridge(day);
    previous = day;
    count++;
    record = Math.max(record, count);
    if (!milestones.has(count)) milestones.set(count, day);
    lengths.set(day, count);
  }
  bridge(today.value);
  return {
    count,
    record,
    lengths,
    milestones,
    frozen,
    stock: cards.length - frozen.size,
  };
});
export const currentStreak = computed(() => chain.value.count);
export const week = computed(() =>
  Array.from({ length: 7 }, (_, i) => {
    const day = shift(today.value, i - 6);
    return {
      day,
      done: activityLog.value.has(day),
      frozen: chain.value.frozen.has(day),
      label: Number(day.slice(-2)),
      isToday: i === 6,
    };
  }),
);
export function markStudy(key: string, done: boolean) {
  refreshDay();
  const log = account.value.days;
  const day = today.value;
  const records = log[day] || [];
  if (done && !learned.value.has(key)) {
    log[day] = [...records, key];
    return;
  }
  // A same-day correction should undo that entry without erasing previous days or other activity.
  if (!done && records.includes(key))
    log[day] = records.filter((row) => row !== key);
}
export const resumeCourse = computed(() => {
  const c =
    courses.find(
      (c) => c.id === account.value.recentCourse && progress(c).percent < 100,
    ) ||
    courses.find(
      (c) => account.value.last[c.id] && progress(c).percent < 100,
    ) ||
    courses.find((c) => progress(c).percent < 100) ||
    courses[0];
  if (!c) return { url: '/courses', course: undefined, unit: undefined };
  const list = units(c);
  const first = list.find((u) => !unitDone(c, u));
  const last = list.find((u) => u.id === account.value.last[c.id]);
  const next =
    last && !unitDone(c, last)
      ? last
      : list
          .slice(last ? list.indexOf(last) + 1 : 0)
          .find((u) => !unitDone(c, u)) || first;
  return {
    url: next ? '/learn/' + c.id + '/' + next.id : classroom(c),
    course: c,
    unit: next,
  };
});

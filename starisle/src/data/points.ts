import { connected } from '../service/env';
import { wallet, routeFor } from '../service/client';
import { computed, watch } from 'vue';
import { state, account, words as w, type Credit, localize } from '../store';
import { t } from '../locales';
import { courses, units } from './courses';
import { chain, publications, learned, refreshDay, today } from './study';
import { programs, status } from './programs';
import { localRoles } from './people';

export const FREEZE_PRICE = 30;
export const FREEZE_LIMIT = 2;
export const tiers = [
  { min: 0, name: w('新星', 'Newcomer'), color: '#52647c' },
  { min: 300, name: w('探索者', 'Explorer'), color: '#1e6c68' },
  { min: 1000, name: w('创造者', 'Maker'), color: '#355e9a' },
  { min: 3000, name: w('引路人', 'Guide'), color: '#71528b' },
  { min: 8000, name: w('领航者', 'Navigator'), color: '#91541e' },
];
export const trophies = [
  { days: 3, title: w('三日初燃', 'First spark') },
  { days: 7, title: w('一周行者', 'Week walker') },
  { days: 14, title: w('双周之星', 'Fortnight star') },
  { days: 30, title: w('月度达人', 'Steady orbit') },
  { days: 100, title: w('百日先锋', 'Century club') },
  { days: 365, title: w('全年之光', 'Year of light') },
];
watch(
  [() => chain.value.record, () => state.role],
  ([record, role]) => {
    if (!connected && role)
      account.value.streakRecord = Math.max(record, account.value.streakRecord);
  },
  { immediate: true },
);
export const bestTrophy = computed(() =>
  trophies
    .filter(
      (b) => b.days <= Math.max(account.value.streakRecord, chain.value.record),
    )
    .at(-1),
);
export const nextTrophy = computed(() =>
  trophies.find(
    (b) => b.days > Math.max(account.value.streakRecord, chain.value.record),
  ),
);
type Line = {
  id: string;
  day: string;
  label: string;
  detail: string;
  amount: number;
  path?: string;
};
const reasons = computed<Record<string, string>>(() => ({
  article: t('points.article'),
  project: t('points.project'),
  paper: t('points.paper'),
  program: t('points.program'),
  lesson: t('points.lesson'),
  course: t('points.completedCourse'),
  quiz: t('common.finalQuiz'),
  streak: t('points.streak'),
  redeem: t('points.redemption'),
  freeze: t('points.streakFreeze'),
  like: t('points.likes'),
  share: t('points.shares'),
}));

export const ledger = computed(() => {
  if (connected)
    return (wallet.value?.entries || []).map(
      (x): Line => ({
        id: [x.kind, x.reason, x.source_id].join('/'),
        day: new Date((x.created_on + 28800) * 1000).toISOString().slice(0, 10),
        label: reasons.value[x.reason] || x.reason,
        detail: x.title || '',
        amount: x.amount,
        path: ['article', 'project', 'paper'].includes(x.kind)
          ? routeFor(x.kind, x.source_id)
          : x.kind === 'program'
            ? '/programs/' + x.source_id
            : x.kind === 'course'
              ? '/learn/' + x.source_id
              : undefined,
      }),
    );
  const rows: Line[] = [];
  const learner = account.value;
  const courseCaps = new Map<number, number>();
  // Import old progress without inventing a calendar day for records which predate the activity log.
  const completed = new Map(learned.value);
  for (const key of learner.done) {
    const id = key.split('@')[0];
    if (!completed.has(id) && !id.endsWith('/quiz')) completed.set(id, '');
  }
  for (const [key, day] of completed) {
    const [id, unit] = key.split('/');
    if (unit === 'quiz') continue;
    const c = courses.find((x) => x.id === Number(id));
    const u = c && units(c).find((x) => x.id === unit);
    const count = courseCaps.get(Number(id)) || 0;
    if (count >= 15) continue;
    courseCaps.set(Number(id), count + 1);
    rows.push({
      id: 'learn/' + key,
      day,
      label: t('points.lessonCompleted'),
      detail:
        c && u
          ? localize(c.title) + ' · ' + localize(u.title)
          : t('points.archivedLesson'),
      amount: 5,
      path: u ? '/learn/' + key : undefined,
    });
  }
  const caps = new Map<string, number>();
  for (const { item, day } of publications.value) {
    const work = item.kind === 'work';
    const key = item.kind + day;
    const count = caps.get(key) || 0;
    caps.set(key, count + 1);
    if (count < (work ? 1 : 2))
      rows.push({
        id: item.key,
        day,
        label: work
          ? item.workType === 'paper'
            ? t('points.publishedPaper')
            : t('points.publishedProject')
          : t('points.publishedStory'),
        detail: item.title,
        amount: work ? (item.workType === 'paper' ? 350 : 200) : 50,
        path: item.url,
      });
    // The read-only snapshot provides aggregate votes. Local votes can be attributed by profile.
    const otherLikes = localRoles.value.filter(
      (r) => r !== state.role && state[r].liked.includes(item.key),
    ).length;
    const likes = Math.max(0, item.likes) + otherLikes;
    if (likes)
      rows.push({
        id: 'likes/' + item.key,
        day,
        label: t('points.likesReceived'),
        detail: item.title,
        amount: likes * 10,
        path: item.url,
      });
    const shares = localRoles.value.filter(
      (r) => r !== state.role && state[r].shares.includes(item.key),
    ).length;
    if (shares)
      rows.push({
        id: 'shares/' + item.key,
        day,
        label: t('points.sharesReceived'),
        detail: item.title,
        amount: shares * 15,
        path: item.url,
      });
  }
  for (const [id, credit] of Object.entries(learner.credits)) {
    if (credit.day > today.value || !credit.amount) continue;
    const labels = {
      course: t('points.courseCompleted'),
      quiz: t('points.passedQuiz'),
      event: t('points.programParticipation'),
    };
    rows.push({
      id,
      day: credit.day,
      label: labels[credit.kind],
      detail: localize(credit.title),
      amount: credit.amount,
      path: credit.path,
    });
  }
  for (const [day, length] of chain.value.lengths) {
    if (length === 3 || length % 7 === 0)
      rows.push({
        id: 'streak/' + day,
        day,
        label: t('points.streakBonus'),
        detail: t('points.lengthCheckIns', { length }),
        amount: length === 3 ? 5 : 10,
      });
  }
  learner.cards.forEach((c, i) => {
    if (c.day <= today.value)
      rows.push({
        id: 'card/' + i,
        day: c.day,
        label: t('points.redeemFreeze'),
        detail: t('points.value1Card'),
        amount: -c.price,
      });
  });
  return rows.reverse().sort((a, b) => b.day.localeCompare(a.day));
});
export const earned = computed(() =>
  connected
    ? wallet.value?.earned || 0
    : ledger.value.reduce((sum, l) => sum + Math.max(l.amount, 0), 0),
);
export const balance = computed(() =>
  connected
    ? wallet.value?.balance || 0
    : Math.max(
        0,
        ledger.value.reduce((sum, l) => sum + l.amount, 0),
      ),
);
// Redemptions and a later withdrawn like never take away an unlocked title.
watch(
  [earned, () => state.role],
  ([value, role]) => {
    if (!connected && role && account.value.levelRecord < value)
      account.value.levelRecord = value;
  },
  { immediate: true },
);
export const recordPoints = computed(() =>
  connected
    ? wallet.value?.record || 0
    : Math.max(earned.value, account.value.levelRecord),
);
export const tierIndex = computed(
  () => tiers.filter((x) => x.min <= recordPoints.value).length - 1,
);
export const tier = computed(() => tiers[tierIndex.value]);
export const nextTier = computed(() => tiers[tierIndex.value + 1]);
export const tierPercent = computed(() =>
  nextTier.value
    ? ((recordPoints.value - tier.value.min) /
        (nextTier.value.min - tier.value.min)) *
      100
    : 100,
);
export function purchaseCard() {
  refreshDay();
  if (
    connected ||
    !state.role ||
    balance.value < FREEZE_PRICE ||
    chain.value.stock >= FREEZE_LIMIT
  )
    return false;
  account.value.cards.push({ price: FREEZE_PRICE, day: today.value });
  return true;
}
export function creditOnce(id: string, credit: Credit) {
  if (!state.role || account.value.credits[id]) return false;
  account.value.credits[id] = credit;
  return true;
}
export function confirmParticipation(
  id: string,
  target: 'student' | 'member' = 'student',
) {
  refreshDay();
  const event = programs.find((p) => p.id === id);
  if (!event || status(event, Date.now()) === 'next') return false;
  const amount = state.eventPoints[id] ?? 0;
  if (target === 'member' && !state.member.consent) return false;
  const learner = state[target];
  if (
    state.role !== 'admin' ||
    !Number.isInteger(amount) ||
    amount < 0 ||
    amount > 150 ||
    learner.credits['event/' + id]
  )
    return false;
  learner.credits['event/' + id] = {
    kind: 'event',
    day: today.value,
    amount,
    title: event.title,
    path: '/programs/' + id,
  };
  return true;
}

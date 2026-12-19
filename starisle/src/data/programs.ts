import { connected } from '../service/env';
import { computed, onBeforeUnmount, ref } from 'vue';
import { account, words as w, type Pair } from '../store';
import { t } from '../locales';
import { derive, type EventRecord } from './catalog';
export type Program = {
  remote?: import('../service/client').Program;
  id: string;
  kind: string;
  title: Pair;
  format: Pair;
  person?: import('./catalog').Person;
  location: Pair;
  starts: string;
  ends: string;
  summary: Pair;
  body: Pair;
  path: string;
  more: Pair;
  record?: boolean;
};
export const calendarDate = (iso: string) =>
  new Date(Date.parse(iso) + 8 * 3600000).toISOString().slice(0, 10);
const dates = (sec: number) => new Date(sec * 1000).toISOString();
const names: Record<string, Pair> = {
  talk: w('老师分享', 'Talk'),
  hackathon: w('黑客松', 'Hackathon'),
  meetup: w('共学', 'Meetup'),
  contest: w('竞赛', 'Contest'),
};
const text: Record<number, [string, string, string, string, string]> = connected
  ? {}
  : {
      2: [
        'A class project becomes an open-source repository',
        'Online',
        'Zhiyuan Lin shares how to turn coursework into a useful open-source project.',
        'A one-hour session followed by 30 minutes of Q&A.',
        '/columns/readme',
      ],
      3: [
        'Friday evening study room',
        'Online',
        'Work together on homework or projects. Every hour, take ten minutes to catch up.',
        'No lecture, just a shared study room. Come and go at any time.',
        '/courses',
      ],
      1: [
        'Starisle winter hackathon',
        'Online + Zhongguancun Academy, Building 3',
        'Turn an idea into a working demo in 48 hours.',
        '- Day one, morning. Opening and team formation.\n- Day two, afternoon. Presentations and judging.\n\nBring an existing project or meet your team at the event.',
        '/projects',
      ],
    };
function event(e: EventRecord): Program {
  const copy = text[e.id];
  return {
    id: 'event-' + e.id,
    kind: e.kind,
    title: w(e.title, copy?.[0] || e.title),
    format: names[e.kind] || w('活动', 'Program'),
    location: w(e.location, copy?.[1] || e.location),
    starts: dates(e.starts_on),
    ends: dates(e.ends_on),
    summary: w(e.summary, copy?.[2] || e.summary),
    body: w(
      e.body.replace(/^## 日程\s*/, '').trim() || e.summary,
      copy?.[3] || e.body,
    ),
    path: copy?.[4] || '/projects',
    more:
      e.id === 2
        ? w('阅读 README 指南', 'Read the README guide')
        : e.id === 3
          ? w('查看课程', 'Browse courses')
          : w('浏览项目', 'Browse projects'),
  };
}
export const programs = derive<Program>((db) => {
  const list = db.events.map(event);
  const hackathon = db.posts.find((p) => p.id === 1080018025);
  if (hackathon)
    list.push({
      id: 'hackathon-review',
      record: true,
      kind: 'report',
      format: w('老师复盘', 'Teacher recap'),
      person: hackathon.author,
      location: w(hackathon.author.name, 'Mo Chen'),
      title: w(
        '48 小时黑客松，17 支队伍的取舍',
        'What 17 teams learned in 48 hours',
      ),
      starts: dates(hackathon.created_on),
      ends: dates(hackathon.created_on),
      summary: w(
        '陈默记录了参赛团队如何缩小范围、准备演示、调整方向。',
        'Mo Chen looks at scoping, demos and changing direction in a short hackathon.',
      ),
      body: w(hackathon.body, hackathon.body),
      path: '/columns/post-' + hackathon.id,
      more: w('查看原始动态', 'Read the original post'),
    });
  const recap = db.columns.find((a) => a.id === 3);
  if (recap)
    list.push({
      id: 'robot-review',
      record: true,
      kind: 'robot',
      format: w('体验营回顾', 'Camp recap'),
      person: recap.author,
      location: w(recap.author.name, 'Yu Zhou'),
      title: w(
        recap.title,
        'Three weeks of robotics: from simulation to hardware',
      ),
      starts: dates(recap.published_on),
      ends: dates(recap.published_on),
      summary: w(
        recap.summary,
        'How nine teams moved from a simulation to hardware.',
      ),
      body: w(
        recap.body.split('## 坑一')[0].split('## 进度概览')[1] || recap.body,
        recap.body.split('## 坑一')[0].split('## 进度概览')[1] || recap.body,
      ),
      path: '/columns/robotics',
      more: w('读完整复盘', 'Read the full recap'),
    });
  const week = db.posts.find((p) => p.id === 1080018006);
  if (week)
    list.push({
      id: 'camp-review',
      record: true,
      kind: 'camp',
      format: w('体验营周报', 'Camp report'),
      person: week.author,
      location: w(week.author.name, week.author.name),
      title: w('冬季体验营第一周小结', 'Winter camp week one'),
      starts: dates(week.created_on),
      ends: dates(week.created_on),
      summary: w(
        '第一周的选题进度、老师答疑和下一轮分享。',
        'Team progress, questions and the next session.',
      ),
      body: w(week.body, week.body),
      path: '/columns/post-' + week.id,
      more: w('阅读原文', 'View original post'),
    });
  return list;
});
export const status = (p: Program, at: number) =>
  p.record || at >= Date.parse(p.ends)
    ? 'past'
    : at < Date.parse(p.starts)
      ? 'next'
      : 'now';
export const attended = (p: Program) =>
  p.remote?.attended ?? !!account.value.credits['event/' + p.id];
export const involved = (p: Program) =>
  attended(p) || (p.remote?.joined ?? account.value.joined.includes(p.id));
export const schedule = computed(() =>
  programs
    .filter(involved)
    .sort(
      (a, b) =>
        Date.parse(a.starts) - Date.parse(b.starts) ||
        Date.parse(a.ends) - Date.parse(b.ends),
    ),
);
export function useProgramClock() {
  const now = ref(Date.now());
  const update = () => {
    now.value = Date.now();
  };
  const clock = window.setInterval(update, 30000);
  window.addEventListener('focus', update);
  document.addEventListener('visibilitychange', update);
  onBeforeUnmount(() => {
    window.clearInterval(clock);
    window.removeEventListener('focus', update);
    document.removeEventListener('visibilitychange', update);
  });
  return now;
}
export function urgency(p: Program, at: number) {
  const phase = status(p, at);
  const hours = (Date.parse(p.starts) - at) / 3600000;
  if (phase === 'past') return { id: 'past', text: t('program.ended') };
  if (phase === 'now') return { id: 'live', text: t('program.live') };
  if (hours <= 24) return { id: 'soon', text: t('program.within24h') };
  if (hours <= 72) return { id: 'near', text: t('program.within3d') };
  return { id: 'later', text: t('program.later') };
}
export const phase = (p: Program, at: number) =>
  p.record
    ? t('program.recap')
    : {
        past: t('program.past'),
        now: t('program.inProgress'),
        next: t('program.upcoming'),
      }[status(p, at)];
export const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
export const dateOnly = (p: Program) =>
  !!p.remote &&
  (p.remote.starts_on + 8 * 3600) % 86400 === 0 &&
  p.remote.ends_on - p.remote.starts_on === 86399;
export function programTime(p: Program, local = false) {
  if (dateOnly(p)) return calendarDate(p.starts);
  if (p.record) return t('program.published') + calendarDate(p.starts);
  const fmt = new Intl.DateTimeFormat(t('common.enGb'), {
    timeZone: local ? localZone : 'Asia/Shanghai',
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  });
  return (
    fmt.formatRange(new Date(p.starts), new Date(p.ends)) +
    (local ? ' (' + localZone.replaceAll('_', ' ') + ')' : ' (UTC+8)')
  );
}

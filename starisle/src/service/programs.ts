import { named } from './operations';
import { computed, ref, onBeforeUnmount } from 'vue';
import { api, can, type Page, type Program, problem } from './client';
import { notify, words as w } from '../store';

import type { Program as Event } from '../data/programs';
export function eventFrom(p: Program): Event {
  const two = (s: string) => w(s, s);
  const date = (s: number) => new Date(s * 1000).toISOString();
  const kind = (
    {
      老师分享: 'talk',
      共学: 'meetup',
      黑客松: 'hackathon',
      体验营: 'camp',
    } as Record<string, string>
  )[p.category];
  return {
    remote: p,
    id: String(p.id),
    kind: typeof kind === 'string' ? kind : 'event',
    title: two(p.title),
    format: named('program', p.category),
    location: two(p.location),
    starts: date(p.starts_on),
    ends: date(p.ends_on),
    summary: two(p.summary || p.description || ''),
    body: two(p.description || ''),
    path: '',
    more: two(''),
  };
}
export function usePrograms(id: number) {
  const stop = new AbortController();
  onBeforeUnmount(() => stop.abort());
  const items = ref<Program[]>([]);
  const loading = ref(true),
    busy = ref(false),
    error = ref(''),
    rosterOpen = ref(false);
  const roster = ref<
    { nickname: string; user_id: number; attended_on: number }[]
  >([]);
  const current = computed(() => items.value.find((x) => x.id === id));

  const today = () => Math.floor(Date.now() / 1000);
  const allowed = computed(() => can('content.manage'));
  async function all<T>(endpoint: string) {
    const rows: T[] = [];
    for (let i = 0; i <= 10000; i += 60) {
      const page = await api<Page<T>>(
        endpoint + '&offset=' + i,
        undefined,
        stop.signal,
      );
      rows.push(...(page.items || []));
      if (!page.has_more) break;
    }
    return rows;
  }
  async function load() {
    loading.value = true;
    error.value = '';
    try {
      if (!Number.isSafeInteger(id) || id < 0) {
        items.value = [];
        return;
      }
      items.value = await all<Program>('community/programs?id=' + id);
    } catch (e) {
      error.value = problem(e);
    } finally {
      loading.value = false;
    }
  }
  async function participants() {
    try {
      roster.value = await all('admin/community/roster?program_id=' + id);
      rosterOpen.value = true;
    } catch (e) {
      notify(problem(e));
    }
  }
  async function apply(action: 'join' | 'confirm' | 'leave', uid?: number) {
    if (busy.value) return;
    busy.value = true;
    try {
      await api('community/participation', {
        program_id: id,
        action,
        user_id: uid,
      });
      if (uid) await participants();
      else await load();
    } catch (e) {
      notify(problem(e));
    } finally {
      busy.value = false;
    }
  }
  void load();

  return {
    today,
    allowed,
    rosterOpen,
    roster,
    current,
    items: computed(() => items.value.map(eventFrom)),
    loading,
    busy,
    error,
    load,
    apply,
    participants,
  };
}

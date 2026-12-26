import { computed, ref, onBeforeUnmount } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { account, notify, toggle, words } from '../store';
import { t } from '../locales';
import { user } from '../data/catalog';
import {
  api,
  can,
  courses,
  getCourses,
  problem,
  signed,
  type Course,
} from './client';
import { sameOriginMedia } from './env';
import type { Resume } from './useDashboard';

export const canManageCourses = computed(
  () => can('course.manage') || can('course.manage_own'),
);
export type ShelfItem = ReturnType<typeof shelfItem>;
function shelfItem(c: Course, prior?: Resume) {
  const data = c.shelf;
  const saved = data?.saved ?? account.value.saved.includes('course/' + c.id);
  const started = data?.started ?? !!(prior || account.value.last[c.id]);
  const lessons = data?.lessons ?? prior?.lessons;
  const passed = data?.passed ?? prior?.passed ?? 0;
  const final = data?.has_final ?? prior?.has_final ?? false;
  const finished = data?.completed ?? !!prior?.awarded_on;
  const last =
    data?.last_lesson_id ??
    Number(account.value.last[c.id] || prior?.next_id || 0);
  const unit = finished
    ? ''
    : lessons && passed === lessons && final
      ? 'final'
      : last || '';
  const to = '/learn/' + c.id + (unit ? '/' + unit : '');
  const progress = finished
    ? 100
    : lessons
      ? Math.round((100 * passed) / (lessons + Number(final)))
      : 0;

  const person = user(c.teacher);
  return {
    source: c,
    id: c.id,
    group: c.group_id,
    title: words(c.title, c.title),
    topic: words(c.group_name, c.group_name),
    lead: words(c.intro, c.intro),
    teacherId: person.id,
    teacher: words(person.name, person.name),
    face: person.avatar,
    teacherBadge: person.badge,
    cover: sameOriginMedia(c.cover),
    level: null,
    saved,
    started,
    to,
    info: { percent: progress, total: lessons },
    certificate: data?.certificate ?? !!prior?.certificate,
  };
}
// Enrollment is a server-side choice shared across devices. Opening the
// syllabus, loading media metadata and bookmarking must not enroll anyone.
export async function enrollCourse(course: Course) {
  await api('course/library', { course_id: course.id, action: 'enroll' });
  const data = await api<{ course: Course }>('course?id=' + course.id);
  if (!data.course.shelf?.started) throw new Error('Enrollment unavailable');
  courses.value = courses.value.map((c) =>
    c.id === course.id ? data.course : c,
  );
  return shelfItem(data.course);
}
export function useLibrary() {
  const route = useRoute();
  const router = useRouter();
  const loading = ref(true),
    error = ref('');
  const busy = ref(new Set<number>());
  const legacyProgress = ref<Resume[]>([]);
  const groups = computed(() =>
    Array.from(
      new Map(
        courses.value
          .filter((c) => c.group_id && c.group_name)
          .map((c) => [c.group_id, c.group_name]),
      ).entries(),
    ).map(([id, name]) => ({ id, name })),
  );
  const items = computed(() =>
    courses.value.map((c) =>
      shelfItem(
        c,
        legacyProgress.value.find((x) => x.id === c.id),
      ),
    ),
  );
  async function enroll(item: ShelfItem) {
    if (busy.value.has(item.id)) return;
    if (!signed.value) {
      void router.push({ path: '/login', query: { next: item.to } });
      return;
    }
    if (!can('course.view')) {
      notify(t('common.courseAccessIsRequired'));
      return;
    }
    busy.value.add(item.id);
    try {
      const enrolled = await enrollCourse(item.source);
      if (!controller.signal.aborted) await router.push(enrolled.to);
    } catch (e) {
      notify(problem(e));
    } finally {
      busy.value.delete(item.id);
    }
  }
  async function save(c: Course, saved: boolean) {
    if (!signed.value) {
      void router.push({ path: '/login', query: { next: route.fullPath } });
      return;
    }
    if (busy.value.has(c.id)) return;
    if (!can('community.interact')) {
      notify(t('course.youDoNotHavePermissionSaveCourses'));
      return;
    }
    busy.value.add(c.id);
    try {
      if (c.shelf) {
        await api('course/library', {
          course_id: c.id,
          action: saved ? 'unsave' : 'save',
        });
        courses.value = courses.value.map((item) =>
          item.id === c.id
            ? { ...item, shelf: { ...c.shelf!, saved: !saved } }
            : item,
        );
      } else {
        toggle(account.value.saved, 'course/' + c.id);
      }
      notify(
        saved
          ? t('common.removedFromSaved')
          : c.shelf
            ? t('course.saved')
            : t('course.savedOnThisDevice'),
      );
    } catch (e) {
      notify(problem(e));
    } finally {
      busy.value.delete(c.id);
    }
  }
  const controller = new AbortController();
  onBeforeUnmount(() => controller.abort());
  async function load() {
    loading.value = true;
    error.value = '';
    try {
      if (!can('course.catalog')) {
        error.value = t('course.courseCatalogAccessIsRequired');
        return;
      }
      await getCourses();
      if (
        !controller.signal.aborted &&
        signed.value &&
        can('post.view') &&
        courses.value.some((c) => !c.shelf)
      ) {
        const summary = await api<{ courses: Resume[] | null }>(
          'community/dashboard',
          undefined,
          controller.signal,
        );
        legacyProgress.value = summary.courses || [];
      }
    } catch (e) {
      error.value = problem(e);
    } finally {
      loading.value = false;
    }
  }
  void load();

  return { loading, error, load, groups, items, busy, save, enroll };
}

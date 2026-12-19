import { siteRouter, mountSite } from './routes';
import { refreshCatalog } from './data/catalog';
import Classroom from './pages/Classroom.vue';
import { classroom, courses, units } from './data/courses';
import { state, localize } from './store';

const router = siteRouter(Classroom);
router.beforeEach((to) => {
  // Validate parameter-only changes too, including links copied from another local demo.
  if (to.name === 'lesson') {
    const course = courses.find((c) => String(c.id) === to.params.id);
    if (!course) return '/courses';
    if (!units(course).some((unit) => unit.id === to.params.unit))
      return classroom(course);
  }
  if (to.name === 'studio') {
    if (!state.role)
      return { path: '/login', query: { next: to.fullPath, as: 'admin' } };
    if (state.role !== 'admin') return '/courses';
    const id = String(to.params.id || '');
    if (
      id &&
      id !== 'new' &&
      !courses.some((c) => String(c.id) === id) &&
      !state.drafts[Number(id)]
    )
      return '/studio';
  }
  if (!state.role && to.meta.account)
    return { path: '/login', query: { next: to.fullPath } };
});
void mountSite(router, (path) => {
  const course = courses.find((c) => path.startsWith('/learn/' + c.id + '/'));
  return course ? localize(course.title) : undefined;
}).then(() => refreshCatalog());

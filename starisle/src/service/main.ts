import { startUpdates } from './updates';
import { watchBrowserSession } from './browser-session';
import { siteRouter, mountSite } from '../routes';
import './service.css';
import Classroom from './Classroom.vue';
import Login from '../pages/Login.vue';
import Post from '../pages/Post.vue';
import Review from './Review.vue';
import ReviewDetail from './ReviewDetail.vue';
import ProgramEditor from './ProgramEditor.vue';
import Manage from '../pages/Manage.vue';
import { canOperate, loadLabels } from './operations';
import { canManageCourses } from './library';
import {
  readIdentity,
  identity,
  verificationPath,
  can,
  signed,
  canReview,
  offline,
  canCreateWork,
  getWallet,
  getCourses,
  problem,
} from './client';
import { notify } from '../store';
import { t } from '../locales';
const router = siteRouter(Classroom, [
  { path: '/github-auth', component: Login },
  {
    path: '/programs/new',
    component: ProgramEditor,
    meta: { account: true, programEditor: true },
  },
  {
    path: '/programs/:id/edit',
    component: ProgramEditor,
    meta: { account: true, programEditor: true },
  },
  { path: '/posts/:id', component: Post },
  { path: '/manage', component: Manage, meta: { account: true } },
  { path: '/review', component: Review, meta: { account: true } },
  {
    path: '/review/:id',
    component: ReviewDetail,
    meta: { account: true, reviewDetail: true },
  },
]);
router.beforeEach(async (to, from) => {
  if (to.path === '/columns' && to.query.tab === 'saved')
    return {
      path: '/columns',
      query: { ...to.query, tab: undefined, saved: '1' },
      replace: true,
    };
  // Keep room switches responsive. Initial entry and deep links still load
  // identity, and the server authorizes each history and send request.
  const withinInbox =
    from.name === 'messages' &&
    to.name === 'messages' &&
    signed.value &&
    !offline.value;
  if (
    !withinInbox &&
    (!from.matched.length ||
      to.meta.account ||
      (from.path !== to.path && signed.value))
  )
    await readIdentity();
  if (to.path === '/github-auth') return;
  if (identity.value.oauth_phone_pending && to.path !== '/agreement') {
    if (to.path !== '/settings' || to.query.tab !== 'account')
      return verificationPath('/settings');
    return;
  }
  if (to.meta.account && !signed.value)
    return { path: '/login', query: { next: to.fullPath } };
  if (
    identity.value.needs_contact_verification &&
    ((to.path === '/courses' && !can('course.catalog')) ||
      (to.path.startsWith('/learn/') && !can('course.view')) ||
      (to.path.startsWith('/messages') &&
        !can('message.reply') &&
        !can('message.initiate')))
  )
    return verificationPath(to.fullPath);
  if (
    (to.name === 'new-work' && !canCreateWork.value) ||
    (to.path === '/write' && !can('column.publish')) ||
    (to.meta.programEditor && !can('content.manage')) ||
    (to.path === '/manage' && !canOperate.value) ||
    (to.path === '/review' && !canReview.value) ||
    (to.meta.reviewDetail &&
      !can('content.review') &&
      !can('audit.view_all')) ||
    (to.name === 'studio' && !canManageCourses.value)
  ) {
    notify(t('common.permissionDenied'));
    return '/profile';
  }
  // Typing /#/ in an open tab can change only the hash. Keep landing
  // section links and the landing footer's back-to-top action in place.
  const enteringRoot =
    to.fullPath === '/' && (!from.matched.length || from.path !== '/');
  if (signed.value && (to.path === '/login' || enteringRoot)) return '/home';
  if (
    to.path === '/courses' &&
    !offline.value &&
    !signed.value &&
    !can('course.catalog')
  )
    return { path: '/login', query: { next: to.fullPath } };
  if (to.path.startsWith('/learn/') && !signed.value && !can('course.view'))
    return { path: '/login', query: { next: to.fullPath } };
  if (
    !offline.value &&
    (!from.matched.length ||
      to.meta.programEditor ||
      (to.path !== from.path &&
        [
          '/projects',
          '/columns',
          '/home',
          '/programs',
          '/manage',
          '/settings',
          '/write',
          '/projects/new',
        ].includes(to.path)))
  ) {
    try {
      await loadLabels();
    } catch (e) {
      notify(problem(e));
    }
  }
  if (offline.value) notify(t('nav.cannotReachTheCommunityService'));
});
router.afterEach((to, from) => {
  if (identity.value.oauth_phone_pending || to.path === '/github-auth') return;
  if (to.name === 'messages' && from.name === 'messages') return;
  if (signed.value && to.path !== from.path) void getWallet();
  if (
    (to.path === '/' ||
      (to.path === '/home' && from.path !== '/home') ||
      to.meta.writer ||
      to.path.startsWith('/members/')) &&
    can('course.catalog')
  )
    void getCourses().catch((e) => notify(problem(e)));
});
watchBrowserSession();
startUpdates();
void mountSite(router);
if ('serviceWorker' in navigator && window.isSecureContext) {
  window.addEventListener('load', () => {
    // Refresh a legacy registration. A new install needs no background
    // worker: Starisle is online-only and never caches private API data.
    void navigator.serviceWorker
      .getRegistration('/')
      .then((registration) => registration?.update())
      .catch(() => undefined);
  });
}

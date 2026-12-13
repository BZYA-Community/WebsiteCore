import { createRouter, createWebHashHistory } from 'vue-router';
import { useStoreUser } from '@/store/user';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUIBundle } from '@/store/uiBundle';

const routes = [
  { path: '/columns', name: 'columns', meta: { titleKey: 'nav.columns' }, component: () => import('@/views/Columns.vue') },
  {
    path: '/',
    name: 'home',
    meta: {
      titleKey: 'nav.home',
      keepAlive: true,
    },
    component: () => import('@/views/Home.vue'),
  },
  {
    path: '/post',
    name: 'post',
    meta: {
      titleKey: 'nav.postDetail',
    },
    component: () => import('@/views/Post.vue'),
  },
  {
    path: '/compose-md',
    name: 'compose-md',
    meta: {
      titleKey: 'nav.composeMd',
    },
    component: () => import('@/views/ComposeMd.vue'),
  },
  {
    path: '/courses',
    name: 'courses',
    meta: {
      titleKey: 'nav.courses',
    },
    component: () => import('@/views/Courses.vue'),
  },
  {
    path: '/projects',
    name: 'projects',
    meta: {
      titleKey: 'nav.projects',
    },
    component: () => import('@/views/Projects.vue'),
  },
  {
    path: '/project',
    name: 'project',
    meta: {
      titleKey: 'nav.projectDetail',
    },
    component: () => import('@/views/ProjectDetail.vue'),
  },
  {
    path: '/image-host',
    name: 'image-host',
    meta: { titleKey: 'nav.imageHost' },
    component: () => import('@/views/ImageHost.vue'),
  },
  {
    path: '/course',
    name: 'course',
    meta: {
      titleKey: 'nav.courseDetail',
    },
    component: () => import('@/views/CourseDetail.vue'),
  },
  {
    path: '/topic',
    name: 'topic',
    meta: {
      titleKey: 'nav.topic',
    },
    component: () => import('@/views/Topic.vue'),
  },
  {
    path: '/profile',
    name: 'profile',
    meta: {
      titleKey: 'nav.profile',
    },
    component: () => import('@/views/Profile.vue'),
  },
  {
    path: '/u',
    name: 'user',
    meta: {
      titleKey: 'nav.userDetail',
    },
    component: () => import('@/views/User.vue'),
  },
  {
    path: '/messages',
    name: 'messages',
    meta: {
      titleKey: 'nav.messages',
    },
    component: () => import('@/views/Chat.vue'),
  },
  {
    path: '/collection',
    name: 'collection',
    meta: {
      titleKey: 'nav.collection',
    },
    component: () => import('@/views/Collection.vue'),
  },
  {
    path: '/following',
    name: 'following',
    meta: {
      titleKey: 'nav.following',
    },
    component: () => import('@/views/Following.vue'),
  },
  {
    path: '/setting',
    name: 'setting',
    meta: {
      titleKey: 'nav.setting',
    },
    component: () => import('@/views/Setting.vue'),
  },
  {
    path: '/personal-frontend',
    name: 'personal-frontend',
    meta: { titleKey: 'uiBundle.pageTitle', hideSidebar: true },
    component: () => import('@/views/PersonalFrontend.vue'),
  },
  {
    path: '/admin/settings',
    name: 'admin-settings',
    meta: {
      titleKey: 'nav.adminSettings',
    },
    component: () => import('@/views/AdminSettings.vue'),
  },
  {
    path: '/admin/users',
    name: 'admin-users',
    meta: {
      titleKey: 'nav.adminUsers',
    },
    component: () => import('@/views/AdminUsers.vue'),
  },
  {
    path: '/admin/audit',
    name: 'admin-audit',
    meta: {
      titleKey: 'nav.adminAudit',
    },
    component: () => import('@/views/AdminAudit.vue'),
  },
  {
    path: '/github-auth',
    name: 'github-auth',
    meta: { titleKey: 'githubOAuth.callbackTitle', hideSidebar: true },
    component: () => import('@/views/OAuthAuth.vue'),
  },
  {
    path: '/codeberg-auth',
    name: 'codeberg-auth',
    meta: { titleKey: 'codebergOAuth.callbackTitle', hideSidebar: true },
    component: () => import('@/views/OAuthAuth.vue'),
  },
  {
    path: '/external-link',
    name: 'external-link',
    meta: {
      titleKey: 'externalLink.pageTitle',
      hideSidebar: true,
    },
    component: () => import('@/views/ExternalLink.vue'),
  },
  {
    path: '/404',
    name: '404',
    meta: {
      titleKey: 'nav.pageNotFound',
      hideSidebar: true,
    },
    component: () => import('@/views/404.vue'),
  },
  {
    path: '/:pathMatch(.*)',
    redirect: '/404',
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (['courses', 'course', 'projects', 'project'].includes(String(to.name)) || ['courses', 'course', 'projects', 'project'].includes(String(from.name))) {
      return savedPosition || { top: 0 };
    }
  },
});

export const routePermissions: Record<string, string[]> = {
  home: ['post.view'], post: ['post.view'], topic: ['post.view'], user: ['post.view'],
  projects: ['post.view'], project: ['post.view'],
  'personal-frontend': ['post.view'],
  'image-host': ['image_host.upload'],
  'compose-md': ['post.create'], courses: ['course.catalog'], course: ['course.view'],
  collection: ['community.interact'], following: ['community.interact'],
  messages: ['profile.edit'],
  'admin-settings': ['site.manage'], 'admin-users': ['user.manage', 'identity.manage'],
  'admin-audit': ['content.review', 'audit.view_all'],
};

router.beforeEach(async (to) => {
  // An OAuth handoff must complete before the browser fetches guest/session data.
  if (['404', 'external-link', 'github-auth', 'codeberg-auth'].includes(String(to.name))) return true;
  const user = useStoreUser();
  try {
    await Promise.all([user.loadSession(), useStoreProfile().loadSiteProfile()]);
  } catch {
    return { name: '404' };
  }
  if (['courses', 'course'].includes(String(to.name)) && !useStoreProfile().profile.coursesEnabled) return { name: '404' };
  if (['projects', 'project'].includes(String(to.name)) && !useStoreProfile().profile.projectsEnabled) return { name: '404' };
  if (to.name === 'course' && !user.hasPermission('course.view') && user.hasPermission('course.catalog')) {
    return { name: 'courses', query: { course: to.query.id } };
  }
  if ((String(to.name).startsWith('admin-') || ['profile', 'setting', 'personal-frontend', 'messages', 'collection', 'following', 'compose-md', 'image-host'].includes(String(to.name))) && !user.userLogined) {
    useStoreMain().triggerAuth(true);
    useStoreMain().triggerAuthKey('signin');
    return { name: 'home' };
  }
  const required = routePermissions[String(to.name)];
  const forbidden = required && !user.hasAnyPermission(required);
  if (user.needsPhoneVerification && (forbidden || to.name === 'personal-frontend')) {
    return { name: 'setting', query: { onboarding: 'phone' } };
  }
  if (forbidden) return { name: '404' };
  if (user.userLogined && !user.needsPhoneVerification && to.name === 'home' && !to.hash && Object.keys(to.query).length === 0) {
    const bundle = await useStoreUIBundle().ensureLoaded();
    if (bundle?.default_home) return { name: 'personal-frontend' };
  }
  return true;
});

export default router;

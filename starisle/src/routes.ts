import { createApp, watchEffect, type Component } from 'vue'
import { createRouter, createWebHashHistory, type RouteRecordRaw, type Router } from 'vue-router'
import './brand/tokens.css'
import './styles/base.css'
import App from './App.vue'
import Icon from './components/Icon.vue'
import Art from './components/Art.vue'
import Brand from './components/Brand.vue'
import Courses from './pages/Courses.vue'
import Projects from './pages/Projects.vue'
import Project from './pages/Project.vue'
import Landing from './pages/Landing.vue'
import Programs from './pages/Programs.vue'
import Columns from './pages/Columns.vue'
import Writer from './pages/Writer.vue'
import Messages from './pages/Messages.vue'
import Profile from './pages/Profile.vue'
import Home from './pages/Home.vue'
import Settings from './pages/Settings.vue'
import PersonLink from './components/PersonLink.vue'
import Login from './pages/Login.vue'
import Studio from './pages/Studio.vue'
import Points from './pages/Points.vue'
import Legal from './pages/Legal.vue'
import { en, state, t, paths, prefersReducedMotion } from './state'

// Both builds render the same pages and use the same navigation contract.
// Classroom data sources differ, as do the signed-in service tools.
export function siteRouter(Classroom: Component, extra: RouteRecordRaw[] = []) {
  const router = createRouter({
    history: createWebHashHistory(),
    routes: [
      { path: '/', component: Landing },
      { path: '/resources', redirect: { path: '/courses' } },
      { path: '/login', component: Login },
      { path: '/register', redirect: '/login?mode=register' },
      { path: '/agreement', component: Legal },
      { path: '/home', component: Home, meta: { account: true } },
      { path: '/columns/:id?', component: Columns },
      { path: '/projects', component: Projects },
      { path: '/projects/:id', component: Project },
      { path: '/messages/:id?', component: Messages, meta: { account: true } },
      { path: '/profile', component: Profile, meta: { account: true } },
      { path: '/members/:id', component: Profile },
      { path: '/write', component: Writer, meta: { account: true, writer: true } },
      { path: '/projects/new', component: Writer, name: 'new-work', meta: { account: true, writer: true } },
      { path: '/programs/:id?', component: Programs },
      { path: '/courses', component: Courses },
      { path: '/studio/:id?', component: Studio, name: 'studio', meta: { account: true } },
      { path: '/learn/:id/:unit?', component: Classroom, name: 'lesson' },
      { path: '/settings', component: Settings, meta: { account: true } },
      { path: '/points', component: Points, meta: { account: true } },
      ...extra,
      { path: '/:unknown(.*)*', redirect: '/' },
    ],
    scrollBehavior(to, from, saved) {
      if (saved) return saved
      if (
        to.path === '/' &&
        /^#(about|academies|enterprise|schools|media|contact|explore)$/.test(to.hash)
      )
        return { el: to.hash, top: 80, behavior: prefersReducedMotion() ? 'auto' : 'smooth' }
      if (to.path !== from.path || to.path === '/') return { top: 0 }
    },
  })
  router.beforeEach((to) => {
    if (to.path === '/projects' && to.query.new)
      return { name: 'new-work', query: { course: to.query.course, type: to.query.type }, replace: true }
    if (to.path === '/columns' && to.query.new) return { path: '/write', replace: true }
  })
  return router
}
export function mountSite(router: Router, lessonTitle?: (path: string) => string | undefined) {
  watchEffect(() => {
    document.documentElement.lang = en.value ? 'en' : 'zh-CN'
    document.documentElement.classList.toggle('quiet', !state.motion)
    const path = router.currentRoute.value.path
    const heading = paths.find((item) => path.startsWith(item.path))
    const course = lessonTitle?.(path)
    const title =
      path === '/manage'
        ? t('管理', 'Manage')
        : path.startsWith('/review')
          ? t('审核', 'Review')
          : path.startsWith('/posts/')
            ? t('动态', 'Post')
            : router.currentRoute.value.name === 'new-work'
              ? t('发布作品', 'Share work')
              : path === '/write'
                ? t('写文章', 'Write a story')
                : path.startsWith('/members/')
                  ? t('社区主页', 'Community profile')
                  : path.startsWith('/studio')
                    ? t('课程管理', 'Course manager')
                    : path === '/agreement'
                      ? t('协议与保护', 'Terms and safety')
                      : heading
                        ? t(heading.label)
                        : course
                          ? course
                          : path === '/login'
                            ? t('登录', 'Sign in')
                            : t('面向全球少年的 AI 社区', 'A global AI community for young people')
    document.title = title + ' · Starisle 星屿'
  })
  const app = createApp(App)
  app
    .component('PersonLink', PersonLink)
    .component('Brand', Brand)
    .component('Icon', Icon)
    .component('Art', Art)
  app.use(router)
  return router.isReady().then(() => {
    app.mount('#app')
  })
}

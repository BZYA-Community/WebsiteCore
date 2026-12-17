import { computed, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { storeToRefs } from 'pinia';
import { useRoute, useRouter } from 'vue-router';
import Home from '~icons/ph/planet'; import HomeOn from '~icons/ph/planet-fill';
import Topic from '~icons/ph/hash'; import TopicOn from '~icons/ph/hash-bold';
import Columns from '~icons/ph/article-ny-times'; import ColumnsOn from '~icons/ph/article-ny-times-fill';
import Courses from '~icons/ph/graduation-cap'; import CoursesOn from '~icons/ph/graduation-cap-fill';
import Projects from '~icons/ph/rocket-launch'; import ProjectsOn from '~icons/ph/rocket-launch-fill';
import Teams from '~icons/ph/handshake'; import TeamsOn from '~icons/ph/handshake-fill';
import Events from '~icons/ph/calendar-blank'; import EventsOn from '~icons/ph/calendar-blank-fill';
import Digest from '~icons/ph/newspaper'; import DigestOn from '~icons/ph/newspaper-fill';
import Images from '~icons/ph/images'; import ImagesOn from '~icons/ph/images-fill';
import Profile from '~icons/ph/user-circle'; import ProfileOn from '~icons/ph/user-circle-fill';
import Messages from '~icons/ph/chats-circle'; import MessagesOn from '~icons/ph/chats-circle-fill';
import Collection from '~icons/ph/bookmarks-simple'; import CollectionOn from '~icons/ph/bookmarks-simple-fill';
import Setting from '~icons/ph/gear-six'; import SettingOn from '~icons/ph/gear-six-fill';
import Sliders from '~icons/ph/sliders-horizontal'; import SlidersOn from '~icons/ph/sliders-horizontal-fill';
import Users from '~icons/ph/users-three'; import UsersOn from '~icons/ph/users-three-fill';
import Audit from '~icons/ph/shield-check'; import AuditOn from '~icons/ph/shield-check-fill';
import SignOut from '~icons/ph/sign-out';
import { routePermissions } from '@/router';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import type { MenuOption } from '@/ui';

export interface NavOption {
  key: string;
  label: string;
  href: string;
  group: 'discover' | 'mine' | 'manage';
  icon: Component;
  iconOn: Component;
  login?: boolean;
}

/** One source of truth for the sidebar, the phone tab bar and the search palette. */
export function useNavigation() {
  const { t } = useI18n();
  const route = useRoute();
  const router = useRouter();
  const storeMain = useStoreMain();
  const storeUser = useStoreUser();
  const { profile } = storeToRefs(useStoreProfile());
  const { unreadMsgCount } = storeToRefs(storeMain);

  const hasUnreadMsg = computed(() => unreadMsgCount.value > 0);
  const selectedPath = computed(() => {
    if (route.name === 'course') return 'courses';
    if (route.name === 'project') return 'projects';
    if (route.name === 'event') return 'events';
    return String(route.name || '');
  });

  const menuOptions = computed<NavOption[]>(() => ([
    { key: 'home', label: t('nav.home'), href: '/', group: 'discover', icon: Home, iconOn: HomeOn },
    { key: 'topic', label: t('nav.topic'), href: '/topic', group: 'discover', icon: Topic, iconOn: TopicOn },
    { key: 'columns', label: t('nav.columns'), href: '/columns', group: 'discover', icon: Columns, iconOn: ColumnsOn },
    { key: 'courses', label: t('nav.courses'), href: '/courses', group: 'discover', icon: Courses, iconOn: CoursesOn },
    { key: 'projects', label: t('nav.projects'), href: '/projects', group: 'discover', icon: Projects, iconOn: ProjectsOn },
    { key: 'teams', label: t('nav.teams'), href: '/teams', group: 'discover', icon: Teams, iconOn: TeamsOn },
    { key: 'events', label: t('nav.events'), href: '/events', group: 'discover', icon: Events, iconOn: EventsOn },
    { key: 'digest', label: t('nav.digest'), href: '/digest', group: 'discover', icon: Digest, iconOn: DigestOn },
    { key: 'profile', label: t('nav.profile'), href: '/profile', group: 'mine', icon: Profile, iconOn: ProfileOn, login: true },
    { key: 'messages', label: t('nav.messages'), href: '/messages', group: 'mine', icon: Messages, iconOn: MessagesOn, login: true },
    { key: 'collection', label: t('nav.collection'), href: '/collection', group: 'mine', icon: Collection, iconOn: CollectionOn, login: true },
    { key: 'image-host', label: t('nav.imageHost'), href: '/image-host', group: 'mine', icon: Images, iconOn: ImagesOn, login: true },
    { key: 'setting', label: t('nav.setting'), href: '/setting', group: 'mine', icon: Setting, iconOn: SettingOn, login: true },
    { key: 'admin-settings', label: t('nav.adminSettings'), href: '/admin/settings', group: 'manage', icon: Sliders, iconOn: SlidersOn, login: true },
    { key: 'admin-users', label: t('nav.adminUsers'), href: '/admin/users', group: 'manage', icon: Users, iconOn: UsersOn, login: true },
    { key: 'admin-audit', label: t('nav.adminAudit'), href: '/admin/audit', group: 'manage', icon: Audit, iconOn: AuditOn, login: true },
  ] as NavOption[]).filter((option) => (!option.login || storeUser.userLogined) &&
    (option.key !== 'courses' || profile.value.coursesEnabled) &&
    (option.key !== 'projects' || profile.value.projectsEnabled) &&
    (!routePermissions[option.key] || storeUser.hasAnyPermission(routePermissions[option.key]))));

  const groups = computed(() => ([
    { key: 'discover', label: t('shell.discover') },
    { key: 'mine', label: t('shell.mine') },
    { key: 'manage', label: t('shell.manage') },
  ] as const).map((group) => ({ ...group, items: menuOptions.value.filter((option) => option.group === group.key) }))
    .filter((group) => group.items.length));

  const accountMenu = computed<MenuOption[]>(() => [
    { key: 'profile', label: t('nav.profile'), icon: Profile },
    { key: 'setting', label: t('nav.setting'), icon: Setting },
    { key: 'line', type: 'divider' },
    { key: 'logout', label: t('sidebar.logout'), icon: SignOut, danger: true },
  ]);

  function triggerAuth(key: string) {
    storeMain.triggerAuthKey(key);
    storeMain.triggerAuth(true);
  }
  function goHome() {
    if (route.path === '/') storeMain.doRefresh();
    void router.push({ name: 'home', query: {} });
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }
  function openCompose() {
    if (storeUser.userLogined) storeMain.triggerCompose(true);
    else triggerAuth('signin');
  }
  async function onAccount(key: string) {
    if (key !== 'logout') { void router.push({ name: key }); return; }
    storeUser.userLogout();
    await storeUser.loadSession();
    storeMain.doRefresh();
    void router.push({ name: 'home' });
  }

  return { menuOptions, groups, selectedPath, hasUnreadMsg, accountMenu, onAccount, goHome, openCompose, triggerAuth };
}

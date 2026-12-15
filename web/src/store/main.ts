import { defineStore } from 'pinia';
import { computed, onScopeDispose, ref } from 'vue';

export const useStoreMain = defineStore('main', () => {
  const refresh = ref(Date.now());
  const refreshTopicFollow = ref(Date.now());
  const colorScheme = window.matchMedia('(prefers-color-scheme: dark)');
  const systemDark = ref(colorScheme.matches);
  const theme = computed(() => systemDark.value ? 'dark' : 'light');
  const updateTheme = (event: MediaQueryListEvent) => { systemDark.value = event.matches; };
  colorScheme.addEventListener('change', updateTheme);
  onScopeDispose(() => colorScheme.removeEventListener('change', updateTheme));
  const collapsedLeft = ref(window.innerWidth <= 821);
  // 右侧栏较宽(240px), 窄于1140px时布局放不下会右侧被裁切, 提前隐藏
  const collapsedRight = ref(window.innerWidth <= 1140);
  const drawerModelShow = computed(() => collapsedLeft.value);
  const desktopModelShow = computed(() => !collapsedLeft.value);
  const authModalShow = ref(false);
  const authModelTab = ref('signin');
  const unreadMsgCount = ref(0);
  const unreadWhisperCount = ref(0);

  function doRefresh(val?: number) {
    refresh.value = val || Date.now();
  }

  function doRefreshTopicFollow() {
    refreshTopicFollow.value = Date.now();
  }

  function updateUnreadMsgCount(count: number, whisperCount = 0) {
    unreadMsgCount.value = count;
    unreadWhisperCount.value = whisperCount;
  }

  function triggerAuth(status: boolean) {
    authModalShow.value = status;
  }

  function triggerAuthKey(key: string) {
    authModelTab.value = key;
  }

  function triggerCollapsedLeft(status: boolean) {
    collapsedLeft.value = status;
  }

  function triggerCollapsedRight(status: boolean) {
    collapsedRight.value = status;
  }

  return {
    refresh,
    refreshTopicFollow,
    theme,
    collapsedLeft,
    collapsedRight,
    drawerModelShow,
    desktopModelShow,
    authModalShow,
    authModelTab,
    unreadMsgCount,
    unreadWhisperCount,
    doRefresh,
    doRefreshTopicFollow,
    updateUnreadMsgCount,
    triggerAuth,
    triggerAuthKey,
    triggerCollapsedLeft,
    triggerCollapsedRight,
  };
});

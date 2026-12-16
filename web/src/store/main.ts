import { defineStore } from 'pinia';
import { computed, ref } from 'vue';

export const useStoreMain = defineStore('main', () => {
  const refresh = ref(Date.now());
  const refreshTopicFollow = ref(Date.now());
  // Starisle is designed as a light interface; editors and embeds read this.
  const theme = computed<'light' | 'dark'>(() => 'light');
  const collapsedLeft = ref(window.innerWidth <= 821);
  const collapsedRight = ref(window.innerWidth <= 1140);
  const drawerModelShow = computed(() => collapsedLeft.value);
  const desktopModelShow = computed(() => !collapsedLeft.value);
  const authModalShow = ref(false);
  const authModelTab = ref('signin');
  const composeShow = ref(false);
  const searchShow = ref(false);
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

  function triggerCompose(status: boolean) {
    composeShow.value = status;
  }

  function triggerSearch(status: boolean) {
    searchShow.value = status;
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
    composeShow,
    searchShow,
    unreadMsgCount,
    unreadWhisperCount,
    doRefresh,
    doRefreshTopicFollow,
    updateUnreadMsgCount,
    triggerAuth,
    triggerAuthKey,
    triggerCompose,
    triggerSearch,
    triggerCollapsedLeft,
    triggerCollapsedRight,
  };
});

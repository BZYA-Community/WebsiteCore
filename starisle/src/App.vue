<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { state, storageError, storageConflict, t, toast } from './state'
import { connected } from './service/env'
import Navigation from './components/Navigation.vue'
import BreakReminder from './components/BreakReminder.vue'
import PublicHeader from './components/PublicHeader.vue'

const route = useRoute()
const classroom = computed(() => route.path.startsWith('/learn/'))
const bare = computed(() => classroom.value || route.path === '/login' || route.meta.writer)
const sidebar = computed(() => !!state.role && route.path !== '/' && !bare.value)
</script>
<template>
  <div v-if="!bare" :class="{ workspace: sidebar }">
    <Navigation v-if="sidebar" />
    <PublicHeader v-else />
    <main class="app-view" id="content" tabindex="-1">
      <div class="load-line" :key="route.path" aria-hidden="true" />
      <router-view v-slot="{ Component }"
        ><component :is="Component" :key="route.path" class="enter"
      /></router-view>
    </main>
  </div>
  <router-view
    v-else
    :key="route.meta.writer ? route.path : classroom && connected ? 'course-' + route.params.id : undefined"
  />
  <BreakReminder />
  <aside v-if="storageError" class="storage-warning" role="alert">
    {{
      storageConflict
        ? t(
            '其他窗口已更新记录，本页已暂停保存。请先复制未保存的内容，再刷新页面。',
            'Changes in another window paused saving here. Copy any unsaved work, then reload this tab.',
          )
        : t(
            '浏览器无法保存此预览的本地数据。关闭页面后进度可能丢失。',
            'Local storage is unavailable. Changes may be lost when you close this page.',
          )
    }}
  </aside>
  <Transition name="toast"
    ><div v-if="toast" role="status" class="toast">{{ toast }}</div></Transition
  >
</template>
<style>
.app-view {
  min-width: 0;
}
.workspace .app-view {
  padding-left: var(--rail);
}
.enter {
  animation: rise 0.46s var(--ease-out);
}
.load-line {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 3px;
  z-index: 80;
  background: #6684a5;
  pointer-events: none;
  animation: loading 0.68s var(--ease-out) both;
  transform-origin: left;
}
@keyframes loading {
  0% {
    transform: scaleX(0.01);
  }
  70% {
    transform: scaleX(0.83);
    opacity: 1;
  }
  100% {
    transform: scaleX(1);
    opacity: 0;
  }
}
.enter:is(.works, .columns, .course-catalog, .community, .programs) {
  animation: appear 0.18s ease-out;
}
.storage-warning,
.toast {
  position: fixed;
  z-index: 120;
  bottom: 32px;
  left: 50%;
  transform: translateX(-50%);
  padding: 14px 24px;
  background: #14202a;
  color: white;
  border-radius: 15px;
  font-size: 14px;
  width: max-content;
  max-width: 92vw;
  pointer-events: none;
}
.storage-warning {
  background: #854c22;
  bottom: 0;
}
.toast-enter-active,
.toast-leave-active {
  transition: all 0.3s var(--ease-out);
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translate(-50%, 20px);
}
@media (max-width: 900px) {
  .workspace .app-view {
    padding-left: 0;
  }
}
</style>

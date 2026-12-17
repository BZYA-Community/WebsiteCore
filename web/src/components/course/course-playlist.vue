<!-- The lessons of a course. One line marks the lesson being watched and fills as the video plays. -->
<template>
  <div ref="scroller" class="playlist-scroll">
    <ol class="lesson-playlist">
      <li v-for="(item, index) in lessons" :key="item.id">
        <router-link :to="{ name: 'course', query: { id: String(courseId), lesson: String(item.id) } }" :class="{ active: item.id === current }" :aria-current="item.id === current ? 'true' : undefined">
          <span class="playlist-mark num" aria-hidden="true">{{ index + 1 }}</span>
          <span class="playlist-text"><span class="playlist-title">{{ item.title }}</span><span class="playlist-status"><span>{{ item.id === current ? t('courseWatch.currentLesson') : item.attachments.some((file) => file.mime_type?.startsWith('video/')) ? t('courseWatch.videoLesson') : t('courseWatch.readingLesson') }}</span><span v-if="item.id === current && duration" class="num">{{ clock(time) }} / {{ clock(duration) }}</span></span></span>
        </router-link>
      </li>
    </ol>
    <span class="playlist-line" :style="line" aria-hidden="true"><i :style="{ transform: `scaleX(${duration ? Math.min(1, time / duration) : 0})` }" /></span>
  </div>
</template>
<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { CourseLesson } from '@/api/course';
const props = defineProps<{ courseId: number; lessons: CourseLesson[]; current?: number; /** seconds */ time: number; duration: number }>();
const { t } = useI18n();
const scroller = ref<HTMLElement | null>(null);
const line = ref<Record<string, string>>({ opacity: '0' });
let placed = false;
const clock = (value: number) => { const all = Math.floor(value); const pad = (part: number) => String(part).padStart(2, '0'); return all >= 3600 ? `${Math.floor(all / 3600)}:${pad(Math.floor(all / 60) % 60)}:${pad(all % 60)}` : `${Math.floor(all / 60)}:${pad(all % 60)}`; };
function place(follow = false) {
  const list = scroller.value; const row = list?.querySelector<HTMLElement>('[aria-current="true"]');
  if (!list || !row) { line.value = { ...line.value, opacity: '0' }; return; }
  line.value = { transform: `translateY(${row.offsetTop + row.offsetHeight - 3}px)`, ...(placed ? {} : { transition: 'none' }) };
  if (row.offsetHeight) placed = true;
  if (!follow) return;
  // Only the list scrolls; the page stays where the reader left it.
  if (row.offsetTop < list.scrollTop) list.scrollTop = row.offsetTop;
  else if (row.offsetTop + row.offsetHeight > list.scrollTop + list.clientHeight) list.scrollTop = row.offsetTop + row.offsetHeight - list.clientHeight;
}
const sized = new ResizeObserver(() => place());
watch(() => [props.current, props.lessons], () => nextTick(() => place(true)));
onMounted(() => { place(true); if (scroller.value) { sized.observe(scroller.value); sized.observe(scroller.value.children[0]); } });
onBeforeUnmount(() => sized.disconnect());
</script>
<style>
.playlist-scroll { position: relative; overflow: hidden auto; scrollbar-width: thin; } ol.lesson-playlist { border-top: 1px solid var(--label); } .lesson-playlist li { border-bottom: 1px solid var(--line); }
.lesson-playlist a { display: flex; gap: 16px; min-height: 68px; padding: 12px 0 13px; color: var(--label-3); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 460ms var(--ease-out), padding 460ms var(--ease-out), color 160ms ease; } .lesson-playlist a.active { color: var(--label); } .lesson-playlist a:focus-visible { outline-offset: -3px; }
.playlist-mark { flex: none; min-width: 1.25em; font: 600 1.125rem / 1.35 var(--font-display); letter-spacing: -0.015em; } .playlist-text { display: grid; flex: 1; min-width: 0; gap: 3px; } .playlist-title { font: 600 1.125rem / 1.35 var(--font-display); letter-spacing: -0.015em; } .playlist-status { display: flex; justify-content: space-between; gap: 16px; font: 500 0.875rem / 1.4 var(--font); } .active .playlist-status { color: var(--label-2); }
.playlist-line { position: absolute; top: 0; right: 0; left: 0; height: 4px; background: var(--accent); transition: transform 720ms var(--tide), opacity 160ms ease; pointer-events: none; } .playlist-line i { display: block; height: 100%; background: var(--label); transform-origin: 0 50%; transition: transform 300ms linear; }
@media (hover: hover) { .lesson-playlist a:not(.active):hover { padding-inline: 14px; color: var(--label); background-size: 100% 100%; } }
</style>

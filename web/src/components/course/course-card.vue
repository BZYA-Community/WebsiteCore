<!-- One course on a shelf: a large picture, its name, the teacher. -->
<template>
  <div class="course-card">
    <router-link :to="to" draggable="false">
      <course-cover :src="course.cover" :title="course.title" />
      <span class="course-card-text"><strong class="clamp-2">{{ course.title }}</strong><span class="truncate">{{ course.teacher?.nickname || t('course.card.unknownTeacher') }}<template v-if="course.play_count"> · {{ t('course.detail.playCount', { count: prettyQuoteNum(course.play_count) }) }}</template></span></span>
    </router-link>
    <slot />
  </div>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import type { CourseItem } from '@/api/course';
import { prettyQuoteNum } from '@/utils/count';
defineProps<{ course: CourseItem; to: RouteLocationRaw }>();
const { t } = useI18n();
</script>
<style>
.course-card { position: relative; min-width: 0; } .course-card > a { display: block; color: var(--label); } .course-card .course-cover { height: var(--shelf-h); aspect-ratio: auto; } .course-card .s-image img { transition: transform 1400ms var(--ease-out); }
/* The waterline: light green rises behind the words while the picture moves closer. */
.course-card-text { display: grid; gap: 2px; padding: 14px 0 16px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 520ms var(--ease-out), padding 520ms var(--ease-out); } .course-card strong { padding-bottom: 0.06em; font: 650 clamp(1.1875rem, 1.1rem + 0.4vw, 1.375rem) / 1.3 var(--font-display); letter-spacing: -0.02em; text-wrap: balance; } .course-card-text .truncate { color: var(--label-2); font: 400 0.9375rem / 1.5 var(--font); }
.course-card > .s-btn { position: absolute; top: 14px; right: 14px; }
@media (hover: hover) { .course-card > a:hover .course-card-text { padding-inline: 18px; background-size: 100% 100%; } .course-card > a:hover .s-image.is-ready img { transform: scale(1.07); } .course-card > a:hover .course-card-text .truncate { color: var(--label); } }
</style>

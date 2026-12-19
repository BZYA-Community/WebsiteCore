<script setup lang="ts">
import type { ShelfItem } from '../service/library';
import { can, signed } from '../service/client';
import { computed, ref } from 'vue';
import { account, toggle, notify, state, localize } from '../store';
import { t } from '../locales';
import {
  classroom,
  progress,
  certificateFor,
  type Course,
} from '../data/courses';
import Badge from './Badge.vue';
const props = defineProps<{ course: Course | ShelfItem; saving?: boolean }>();
const emit = defineEmits<{
  save: [item: ShelfItem];
  enroll: [item: ShelfItem];
}>();
const failed = ref('');
const info = computed(() =>
  'source' in props.course ? props.course.info : progress(props.course),
);
const key = computed(() => 'course/' + props.course.id);
const saved = computed(() =>
  'source' in props.course
    ? props.course.saved
    : account.value.saved.includes(key.value),
);
function save() {
  if ('source' in props.course) return emit('save', props.course);
  toggle(account.value.saved, key.value);
  notify(
    saved.value
      ? state.role
        ? t('course.savedToProfile')
        : t('common.savedAsGuest')
      : t('common.removedFromSaved'),
  );
}
</script>
<template>
  <article class="course-card">
    <router-link class="card-open" :to="'source' in course ? course.to : classroom(course)">
      <template v-if="'source' in course">
        <img
          v-if="course.cover && failed !== course.cover"
          class="library-cover"
          :src="course.cover"
          alt=""
          @error="failed = course.cover"
        />
        <div v-else class="library-cover cover-fallback" aria-hidden="true" :data-tone="course.id % 3">
          <div class="contours"><i v-for="line in 12" :key="line" :style="{ '--ring': line }" /></div>
          <Icon name="graduation-cap" /><span>{{ localize(course.topic) || t('common.course') }}</span>
        </div>
      </template>
      <Art v-else set="courses" :index="course.cover" />
      <div class="course-copy">
        <div class="byline">
          <span>{{ localize(course.topic) || t('common.course') }}</span
          ><template v-if="course.level"
            ><i class="dot" /><span>{{ localize(course.level) }}</span></template
          ><span
            class="cert-icon"
            v-if="'source' in course ? course.certificate : certificateFor(course).enabled"
            ><Icon name="certificate" />{{ t('common.certificate') }}</span
          >
        </div>
        <h3>{{ localize(course.title) }}</h3>
      </div>
    </router-link>
    <div class="course-foot">
      <div class="byline">
        <PersonLink v-if="course.teacherId" :id="course.teacherId"
          ><Art set="people" :index="course.face" :label="localize(course.teacher)" /><span
            >{{ localize(course.teacher) }} <Badge :badge="course.teacherBadge" /></span
        ></PersonLink>
        <span v-if="info.total != null" class="row"
          ><Icon name="stack" /> {{ info.total }} {{ t('common.lessons') }}</span
        >
      </div>
      <div class="enrollment-row" v-if="'source' in course && course.source.shelf">
        <template v-if="course.started">
          <div
            class="course-track row"
            role="progressbar"
            :aria-label="localize(course.title)"
            :aria-valuenow="info.percent"
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <div class="progress"><i :style="{ width: info.percent + '%' }" /></div>
            {{ info.percent }}%
          </div>
          <router-link class="text-link course-resume" :to="course.to"
            >{{ t('common.continueLearning') }}<Icon name="arrow-right"
          /></router-link>
        </template>
        <button v-else class="btn soft course-enroll" :disabled="saving" @click="emit('enroll', course)">
          {{ t('common.enrollNow') }}<Icon name="arrow-right" />
        </button>
      </div>
      <div v-else-if="'source' in course ? course.started : account.last[course.id]" class="course-track row">
        <div class="progress"><i :style="{ width: info.percent + '%' }" /></div>
        {{ info.percent }}%
      </div>
    </div>
    <button
      v-if="!('source' in course) || !signed || can('community.interact')"
      :disabled="saving"
      class="save icon-btn"
      :aria-pressed="saved"
      :aria-label="t('course.saveCourse') + ' ' + localize(course.title)"
      @click="save"
    >
      <Icon :name="saved ? 'bookmark-simple-fill' : 'bookmark-simple'" />
    </button>
  </article>
</template>
<style src="../styles/course-card.css"></style>
<style scoped>
.enrollment-row {
  min-height: 38px;
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 15px;
  flex-wrap: wrap;
}
.enrollment-row .course-track {
  flex: 1;
  min-width: 75px;
  margin: 0;
  font-size: 12px;
}
.enrollment-row .course-resume {
  min-height: 36px;
  font-size: 13px;
  padding: 0;
  gap: 6px;
}
.enrollment-row .course-enroll {
  min-height: 36px;
  padding: 0 16px;
  font-size: 14px;
  gap: 10px;
}

.library-cover {
  width: 100%;
  aspect-ratio: 16/9;
  object-fit: cover;
  display: block;
}
.cover-fallback {
  position: relative;
  isolation: isolate;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: flex-end;
  background: #244460;
  color: white;
  padding: 8%;
  gap: 7px;
  overflow: hidden;
  font-size: 15px;
  font-weight: 550;
}
.cover-fallback .icon {
  font-size: 26px;
}
.cover-fallback[data-tone='1'] {
  background: #395c5a;
}
.cover-fallback[data-tone='2'] {
  background: #43566a;
}
.cover-fallback span {
  max-width: 72%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.contours {
  position: absolute;
  inset: 0;
  z-index: -1;
  opacity: 0.36;
}
.contours i {
  position: absolute;
  display: block;
  border: 1px solid #d9e6ee99;
  border-radius: 50%;
  height: 118%;
  aspect-ratio: 1;
  top: calc(-34% + var(--ring) * 3%);
  left: calc(50% + var(--ring) * 2%);
}
[data-tone='1'] i {
  border-radius: 25%;
  transform: rotate(calc(var(--ring) * 4deg));
  height: 96%;
  top: calc(-28% + var(--ring) * 4%);
}
[data-tone='2'] i {
  border-radius: 16%;
  transform: rotate(45deg);
  top: -10%;
  left: calc(49% + var(--ring) * 3%);
}
</style>

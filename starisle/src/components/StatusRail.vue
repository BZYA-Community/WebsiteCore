<script setup lang="ts">
import StatusFrame from './StatusFrame.vue';
import { account, localize } from '../store';
import { t } from '../locales';
import { computed, onBeforeUnmount, ref } from 'vue';
import { connected } from '../service/env';
import { api, can, courses, me, problem } from '../service/client';
import { scheduleItems, award, type Info } from '../service/profile';
import type { Resume } from '../service/useDashboard';
import type { Program } from '../data/programs';
import { balance, bestTrophy } from '../data/points';
import { progress, started } from '../data/courses';
import { resumeCourse } from '../data/study';
import ScheduleList from './ScheduleList.vue';
import { viewer } from '../data/people';
import Rank from './Rank.vue';
import Badge from './Badge.vue';
import CertificateShelf from './CertificateShelf.vue';
import StudyStreak from './StudyStreak.vue';
const props = defineProps<{ full?: boolean; learning?: Resume[] }>();
const person = connected ? me : viewer;
const status = ref('');
const events = ref<Program[]>([]);
const scheduleError = ref('');
const signal = new AbortController();
onBeforeUnmount(() => signal.abort());
async function loadAgenda() {
  scheduleError.value = '';
  try {
    events.value = await scheduleItems(signal.signal);
  } catch (e) {
    if (!signal.signal.aborted) scheduleError.value = problem(e);
  }
}
if (connected && can('post.view')) void loadAgenda();
if (connected && can('profile.edit')) {
  void api<Info>('community/profile', undefined, signal.signal)
    .then((data) => {
      status.value = data.about?.status || '';
    })
    .catch(() => {
      status.value = '';
    });
}
const bio = computed(() =>
  connected ? status.value : account.value.profile.status,
);
const awards = computed(() =>
  connected
    ? (props.learning || [])
        .filter((c) => c.awarded_on && c.certificate)
        .map((c) => award(c, me.value.name, me.value.id))
    : undefined,
);
const lesson = computed(() => {
  if (connected) {
    const coursesTaken = props.learning || [];
    const active = coursesTaken.find(
      (c) => c.passed < c.lessons || (c.has_final && !c.awarded_on),
    );
    if (active)
      return {
        started: true,
        title: active.title,
        subtitle: active.next_title || t('common.finalQuiz'),
        url: '/learn/' + active.id + '/' + (active.next_id || 'final'),
        percent: Math.round(
          (active.passed * 100) /
            Math.max(1, active.lessons + Number(active.has_final)),
        ),
      };
    const first = courses.value.find(
      (c) => !coursesTaken.some((r) => r.id === c.id),
    );
    return first
      ? {
          started: false,
          title: first.title,
          subtitle: t('home.startCourse'),
          url: '/learn/' + first.id,
          percent: 0,
        }
      : undefined;
  }
  const resume = resumeCourse.value;
  if (resume.course)
    return {
      started: !!started.value.length,
      title: localize(resume.course.title),
      subtitle: resume.unit ? localize(resume.unit.title) : '',
      percent: progress(resume.course).percent,
      url: resume.url,
    };
  return undefined;
});
</script>
<template>
  <StatusFrame :full="full">
    <template #mobile>
      <StudyStreak compact v-if="!account.profile.quietStreak" /><router-link
        v-else
        to="/points"
        class="text-link"
        >{{ balance }} {{ t('common.points') }}</router-link
      >
    </template>
    <template #overview>
      <div class="status-person">
        <router-link to="/profile" :aria-label="t('common.profile')"
          ><Art set="people" :index="person.avatar" :label="person.name"
        /></router-link>
        <div>
          <router-link to="/profile"
            ><strong>{{ person.name }}</strong> <Badge :badge="person.badge"
          /></router-link>
          <router-link to="/points?tab=rules"><Rank /></router-link>
        </div>
        <router-link to="/points" class="status-balance"
          ><strong>{{ balance }}</strong
          ><span>{{ t('home.points') }}</span></router-link
        >
      </div>
      <p v-if="bio" class="my-status">{{ bio }}</p>
      <StudyStreak inline v-if="!account.profile.quietStreak" />
      <router-link
        class="my-trophy"
        to="/points?tab=activity"
        v-if="bestTrophy && !account.profile.quietStreak"
        ><Icon name="trophy-fill" />{{ localize(bestTrophy.title) }} <Icon name="caret-right"
      /></router-link>
      <router-link v-if="full" to="/profile?tab=drafts" class="text-link to-drafts"
        ><Icon name="folder-open" />{{ t('common.drafts') }} <Icon name="caret-right"
      /></router-link>
      <router-link v-if="connected && full" class="text-link to-drafts" to="/profile?tab=submissions"
        ><Icon name="clipboard-text" />{{ t('home.reviewStatus') }} <Icon name="caret-right"
      /></router-link>
    </template>
    <template #study>
      <section v-if="lesson" class="continue-wrap">
        <div class="side-caption">
          <Icon name="graduation-cap" />{{
            lesson.started ? t('common.continueLearning') : t('home.startLearning')
          }}
        </div>
        <router-link class="resume" :to="lesson.url">
          <strong>{{ lesson.title }}</strong>
          <div class="row resume-progress">
            <div class="progress">
              <i :style="{ width: lesson.percent + '%' }" />
            </div>
            <small>{{ lesson.percent }}%</small>
          </div>
          <span v-if="lesson.subtitle">{{ lesson.subtitle }} <Icon name="arrow-right" /></span>
        </router-link>
      </section>
      <router-link v-else-if="connected && can('course.view')" class="text-link" to="/courses"
        ><Icon name="graduation-cap" />{{ t('home.browseCourses') }}</router-link
      >
      <CertificateShelf compact :records="awards" />
    </template>
    <template #schedule>
      <button v-if="scheduleError" :title="scheduleError" class="text-link" @click="loadAgenda">
        {{ t('home.retrySchedule') }}
      </button>
      <ScheduleList v-else compact :entries="connected ? events : undefined" :expanded="full" />
      <router-link v-if="full" to="/programs?mine=1" class="text-link program-link"
        ><Icon name="calendar-check" />{{ t('home.myPrograms') }} <Icon name="arrow-right"
      /></router-link>
    </template>
  </StatusFrame>
</template>

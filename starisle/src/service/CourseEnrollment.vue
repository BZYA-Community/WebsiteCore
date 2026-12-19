<script setup lang="ts">
import { t } from '../locales';
import type { Course } from './client';
import { lessonFormat as format, type Lesson } from './courseLesson';
import Author from './Author.vue';

defineProps<{ course: Course; lessons: Lesson[]; busy: boolean }>();
const emit = defineEmits<{ enroll: [] }>();
</script>
<template>
  <main class="enroll-preview" :data-course-id="course.id">
    <router-link class="text-link" to="/courses"
      ><Icon name="arrow-left" />{{ t('courseWatch.courses') }}</router-link
    >
    <header>
      <p v-if="course.group_name && course.group_name !== course.title" class="muted">
        {{ course.group_name }}
      </p>
      <h1>{{ course.title }}</h1>
      <Author v-if="course.teacher" :author="course.teacher" />
      <p v-if="course.intro" class="enroll-intro">{{ course.intro }}</p>
      <div class="actions">
        <button class="btn primary course-enroll" :disabled="busy" @click="emit('enroll')">
          {{ busy ? t('courseWatch.enrolling') : t('common.enrollNow') }}<Icon name="arrow-right" />
        </button>
        <span class="muted" v-if="course.shelf?.certificate"
          ><Icon name="certificate" />{{ t('courseWatch.earnCertificate') }}</span
        >
      </div>
    </header>
    <section v-if="lessons.length || course.has_course_video">
      <h2>{{ t('courseWatch.syllabus') }}</h2>
      <div v-if="course.has_course_video" class="outline-preview">
        <Icon name="play-fill" />{{ t('courseWatch.courseVideo') }}
      </div>
      <template v-for="(l, i) of lessons" :key="l.id">
        <h3 v-if="l.module && lessons[i - 1]?.module !== l.module">{{ l.module }}</h3>
        <div class="outline-preview">
          <Icon :name="format(l).icon" /><strong>{{ l.title }}</strong
          ><span>{{ format(l).text }}</span>
        </div>
      </template>
      <div v-if="course.shelf?.has_final" class="outline-preview">
        <Icon name="list-checks" />{{ t('common.finalQuiz') }}
      </div>
    </section>
  </main>
</template>

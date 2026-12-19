<script setup lang="ts">
import { computed, ref } from 'vue'
import { t, download, account } from '../state'
import { type Course, type Unit, evidenceKey, taskFor } from '../data/courses'
import { downloaded } from '../data/learning'
import { useAsset, sizeLabel } from '../data/attachments'
import RichText from './RichText.vue'
import Assignment from './Assignment.vue'
import LessonVideo from './LessonVideo.vue'
import PerceptronDemo from './PerceptronDemo.vue'
import Badge from './Badge.vue'
import { excerpt } from '../data/feed'
import { entries } from '../data/projects'
const props = defineProps<{ course: Course; unit: Unit }>()
function summary(text: string) {
  const clean = excerpt(text)
  return clean.length > 120 ? clean.slice(0, 120) + '…' : clean
}
const emit = defineEmits<{ ended: [] }>()
const video = ref<InstanceType<typeof LessonVideo>>()
const videoTime = ref(0)
const { url, missing } = useAsset(() => (props.unit.kind === 'file' ? props.unit.asset?.id : undefined))
const task = computed(() => taskFor(props.course, props.unit))
const got = (i: number) => account.value.downloads.includes(evidenceKey(props.course, props.unit) + '/' + i)
const related = computed(() => entries.value.filter((p) => p.courseId === props.course.id).slice(0, 3))
function file(handout: boolean) {
  const c = props.course
  downloaded(c, props.unit, handout ? 0 : 1)
  const body = handout
    ? [
        t(c.lead),
        ...c.lessons.flatMap((lesson, i) => ['### ' + (i + 1) + '. ' + t(lesson.title), t(lesson.text)]),
      ]
    : [
        t(c.task),
        t('我的思路', 'My approach'),
        '\n\n',
        t('观察结果', 'Observations'),
        '\n\n',
        t('下一步', 'Next steps'),
      ]
  const label = handout ? t('课程大纲', 'Course outline') : t('练习手册', 'Worksheet')
  download('Starisle-' + c.id + '-' + label + '.md', ['# ' + t(c.title), '## ' + label, ...body].join('\n\n'))
}
</script>
<template>
  <template v-if="unit.custom && (unit.kind === 'read' || unit.kind === 'lab')">
    <RichText v-if="unit.body" :body="t(unit.body)" />
  </template>
  <template v-else-if="unit.id === 'intro'">
    <p class="lesson-lead">{{ t(course.lead) }}</p>
    <template v-if="course.lessons.length">
      <h2>{{ t('这门课会学到什么', 'What you’ll learn') }}</h2>
      <ul class="intro-points">
        <li
          v-for="lesson in [
            course.lessons[0],
            course.lessons[Math.floor(course.lessons.length / 2)],
            course.lessons[course.lessons.length - 1],
          ].filter((x, i, a) => a.indexOf(x) === i)"
          :key="lesson.id"
        >
          <strong>{{ t(lesson.title) }}</strong
          ><br />{{ summary(t(lesson.text)) }}
        </li>
      </ul>
    </template>
    <div class="instructor row">
      <PersonLink :id="course.teacherId" :name="t(course.teacher)"
        ><Art set="people" :index="course.face" :label="t(course.teacher)"
      /></PersonLink>
      <div>
        <strong
          ><PersonLink :id="course.teacherId"
            >{{ t(course.teacher) }} <Badge :badge="course.teacherBadge" /></PersonLink></strong
        ><span>{{ t('授课老师', 'Instructor') }} · {{ t(course.topic) }}</span>
      </div>
    </div>
  </template>
  <template v-else-if="unit.kind === 'video'">
    <LessonVideo ref="video" :course="course" :unit="unit" @at="videoTime = $event" @ended="emit('ended')" />
    <RichText v-if="unit.body" :body="t(unit.body)" />
    <template v-else-if="!unit.asset">
      <h2>{{ t('视频文字稿', 'Transcript') }}</h2>
      <p v-for="(p, i) in course.steps" :key="i">
        <button
          class="stamp"
          :aria-current="Math.min(2, Math.floor(videoTime / 8)) === i ? 'time' : undefined"
          :aria-label="t('从第 ' + i * 8 + ' 秒播放', 'Play from ' + i * 8 + ' seconds')"
          @click="video?.jump(i * 8)"
        >
          00:{{ String(i * 8).padStart(2, '0') }}</button
        >{{ t(p) }}
      </p>
    </template>
  </template>
  <template v-else-if="unit.lesson">
    <RichText class="lesson-lead" :body="t(unit.lesson.text)" />
    <template v-if="unit.lesson.demo">
      <h2>{{ t(course.question) }}</h2>
      <p>{{ t(course.example) }}</p>
      <p v-for="(p, i) in course.steps" :key="i">{{ t(p) }}</p>
      <PerceptronDemo v-if="course.id === 1" />
    </template>
  </template>
  <template v-else-if="unit.kind === 'file' && unit.asset">
    <RichText v-if="unit.body" :body="t(unit.body)" />
    <div class="lesson-file row">
      <Icon name="file-text" />
      <div>
        <strong>{{ unit.asset.name }}</strong
        ><small>{{ sizeLabel(unit.asset.size) }}</small>
      </div>
      <a
        v-if="url"
        class="btn soft"
        :href="url"
        :download="unit.asset.name"
        @click="downloaded(course, unit, 0)"
      >
        <Icon :name="got(0) ? 'check' : 'download-simple'" />{{
          got(0) ? t('再次下载', 'Download again') : t('下载', 'Download')
        }}
      </a>
      <span v-else-if="missing" role="alert">{{ t('本机文件不可用', 'File missing') }}</span>
      <i class="spinner" v-else />
    </div>
  </template>
  <template v-else-if="unit.kind === 'file'">
    <RichText v-if="unit.body" :body="t(unit.body)" />
    <p v-else>
      {{
        t(
          '根据本课目录整理了可下载的大纲，另附一份示例练习手册，用任意文本编辑器就能填写。',
          'Download an outline based on the course catalog and a sample worksheet you can edit as plain text.',
        )
      }}
    </p>
    <div
      class="lesson-file row"
      v-for="(label, i) in [t('课程大纲', 'Course outline'), t('练习手册', 'Worksheet')]"
      :key="i"
    >
      <Icon name="file-text" />
      <div>
        <strong>{{ label }}</strong
        ><small>Markdown · .md</small>
      </div>
      <button class="btn soft" @click="file(i === 0)" :aria-label="t('下载', 'Download') + ' ' + label">
        <Icon :name="got(i) ? 'check' : 'download-simple'" />{{
          got(i) ? t('再次下载', 'Download again') : t('下载', 'Download')
        }}
      </button>
    </div>
  </template>
  <template v-else>
    <p v-if="unit.id === 'review' && course.sample">{{ t(course.steps[2]) }}</p>
    <PerceptronDemo v-if="unit.id === 'review' && course.id === 1" />
  </template>
  <Assignment v-if="task" :course="course" :unit="unit" :task="task" />
  <section v-if="unit.id === 'review'" class="lesson-projects">
    <h2>{{ t('把这节课用在项目里', 'Put this lesson to work') }}</h2>
    <router-link v-for="item in related" :key="item.id" :to="'/projects/' + item.id" class="spread">
      <span>{{ t(item.title) }}</span
      ><Icon name="arrow-up-right" />
    </router-link>
    <router-link :to="{ name: 'new-work', query: { course: course.id } }" class="text-link">
      <Icon name="plus" /> {{ t('分享我的课程作品', 'Share my course work') }}
    </router-link>
  </section>
</template>
<style>
.lesson-projects .spread {
  background: white;
  border-radius: 10px;
  margin: 10px 0;
  padding: 9px 16px;
  gap: 10px;
  font-size: 15px;
  font-weight: 560;
}
.lesson-projects .spread:hover {
  color: var(--link);
}
.lesson-projects .text-link {
  margin-top: 9px;
  color: var(--link);
}
.lesson-lead {
  font-size: 1.1em;
}
.intro-points {
  display: grid;
  gap: 18px;
  padding-left: 1.37em;
  list-style: disc;
}
.intro-points li {
  padding-left: 5px;
}
.intro-points li::marker {
  color: #8390a0;
}
.intro-points strong {
  color: var(--ink);
  font-weight: 680;
}
.instructor {
  --face: 40px;
  font-size: 14px;
  line-height: 1.5;
  margin: 28px 0 6px;
}
.instructor > div > span,
.lesson-file small {
  display: block;
  font-size: 13px;
  color: var(--muted);
}
.lesson-file {
  padding: 18px 20px;
  background: white;
  border-radius: 12px;
  margin-top: 16px;
  font-size: 16px;
}
.lesson-file > .icon {
  font-size: 24px;
  color: var(--link);
}
.lesson-file button {
  margin-left: auto;
}
.stamp[aria-current],
.stamp:hover {
  background: #3a5877;
  color: white;
}
.stamp {
  color: #24334c;
  font-weight: 620;
  vertical-align: middle;
  background: #e8edf2;
  padding: 4px 8px;
  border-radius: 5px;
  margin-right: 12px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.preserve {
  white-space: pre-wrap;
}
</style>

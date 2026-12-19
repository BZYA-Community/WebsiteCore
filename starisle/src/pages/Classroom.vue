<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  courses,
  units,
  kinds,
  progress,
  unitDone,
  canFinish,
  certificateFor,
  quizFor,
} from '../data/courses'
import { account, avatar, name, t, state, notify, download } from '../state'
import { currentStreak } from '../data/study'
import { finishUnit, undoUnit, issue } from '../data/learning'
import { itemMap } from '../data/feed'
import CertificateDialog from '../components/CertificateDialog.vue'
import FinalQuiz from '../components/FinalQuiz.vue'
import CommentThread from '../components/CommentThread.vue'
import MarkdownField from '../components/MarkdownField.vue'
import Dialog from '../components/Dialog.vue'
import LessonBody from '../components/LessonBody.vue'
import ClassroomFrame from '../components/ClassroomFrame.vue'
import LabEditor from '../components/LabEditor.vue'

const route = useRoute()
const router = useRouter()
const course = computed(() => courses.find((c) => c.id === Number(route.params.id)) || courses[0])
const list = computed(() => units(course.value))
const index = computed(() =>
  Math.max(
    0,
    list.value.findIndex((u) => u.id === route.params.unit),
  ),
)
const current = computed(() => list.value[index.value])
const key = computed(() => course.value.id + '/' + current.value.id)
const done = computed(() => unitDone(course.value, current.value))
const allowed = computed(() => canFinish(course.value, current.value))
const discussion = ref(false)
const thread = computed(() => itemMap.value.get('unit/' + key.value))
const required = computed(() => {
  if (allowed.value || current.value.kind === 'quiz') return ''
  if (current.value.kind === 'video')
    return t('请完整观看视频，播放完毕后自动完成。', 'Watch the full video. It completes automatically.')
  if (current.value.kind === 'file')
    return t('下载本节的所有资料后可标记完成。', 'Download all files before marking complete.')
  return t('请先提交本节的作答。', 'Submit your response first.')
})
const certificate = computed(() => account.value.certificates[course.value.id])
const stats = computed(() => progress(course.value))
const notes = ref(false)
const editor = ref(false)
const showCertificate = ref(false)
watch(
  () => route.query.comment,
  (id) => {
    discussion.value = Boolean(id)
  },
  { immediate: true },
)
const link = (id: string) => '/learn/' + course.value.id + '/' + id
function complete() {
  if (!allowed.value || current.value.kind === 'quiz') return
  if (done.value) undoUnit(course.value, current.value)
  else finishUnit(course.value, current.value)
}
function added(id: string) {
  editor.value = false
  router.push(link(id))
}
function exportNotes() {
  const text = list.value
    .map((u) => '## ' + t(u.title) + '\n\n' + (account.value.notes[course.value.id + '/' + u.id] || ''))
    .join('\n\n')
  download('Starisle-' + course.value.id + '-notes.md', '# ' + t(course.value.title) + '\n\n' + text)
}
watch(
  key,
  () => {
    if (!route.path.startsWith('/learn/')) return
    // A newly enabled certificate can also be issued for a course completed earlier.
    const message = issue(course.value)
    if (message) notify(message)
    account.value.recentCourse = course.value.id
    account.value.last[course.value.id] = current.value.id
  },
  { immediate: true },
)
</script>
<template>
  <ClassroomFrame
    :title="t(course.title)"
    :unit-key="key"
    :logged-in="!!state.role"
    :avatar="avatar"
    :name="name"
    :overlay="editor || notes || discussion || showCertificate"
    @notes="notes = true"
    @discuss="discussion = true"
  >
    <template #afterTitle>
      <router-link v-if="state.role === 'admin'" class="text-link edit-course" :to="'/studio/' + course.id"
        ><Icon name="pencil-simple" />{{ t('编辑课程', 'Edit course') }}</router-link
      >
    </template>
    <template #outline="{ close }">
      <router-link
        v-for="u in list"
        :key="u.id"
        :to="link(u.id)"
        :aria-current="u.id === current.id ? 'step' : undefined"
        :class="{ finished: unitDone(course, u) }"
        @click="close()"
      >
        <span class="unit-icon"
          ><Icon :name="unitDone(course, u) ? 'check-bold' : kinds[u.kind].icon"
        /></span>
        <span
          >{{ t(u.title) }}<small>{{ t(kinds[u.kind].label) }} · {{ t(u.duration) }}</small></span
        >
      </router-link>
      <button v-if="state.role === 'admin'" class="add-lab" @click="editor = true">
        <Icon name="plus" /> {{ t('添加实操', 'Add a lab') }}
      </button>
    </template>
    <template #progress>
      <div class="spread">
        <strong>{{ t('课程进度', 'Course progress') }}</strong
        ><strong>{{ stats.percent }}%</strong>
      </div>
      <div class="progress"><i :style="{ width: stats.percent + '%' }" /></div>
      <div class="spread muted">
        <span>{{ stats.count }} / {{ stats.total }} {{ t('项已完成', 'completed') }}</span
        ><router-link
          v-if="state.role && currentStreak && !account.profile.quietStreak"
          to="/points?tab=activity"
          class="mini-streak"
          ><Icon name="fire-fill" />
          {{ t('连续打卡 ' + currentStreak + ' 天', currentStreak + 'd streak') }}</router-link
        ><Icon v-else name="medal" />
      </div>
      <button v-if="certificate" class="text-link earned-certificate" @click="showCertificate = true">
        <Icon name="certificate" />{{ t('查看结业证书', 'View certificate') }}
      </button>
    </template>
    <div class="row lesson-kicker">
      <span><Icon :name="kinds[current.kind].icon" /> {{ t(kinds[current.kind].label) }}</span>
      {{ t(current.duration) }}<i class="dot" /> {{ index + 1 }} / {{ list.length }}
    </div>
    <h1>{{ t(current.title) }}</h1>
    <div v-if="current.id === 'intro'" class="course-terms">
      <span v-if="quizFor(course).enabled"
        ><Icon name="list-checks" />{{ t('含结课测验', 'Final quiz') }}</span
      >
      <span v-if="certificateFor(course).enabled"
        ><Icon name="certificate" />{{ t('结课可获证书', 'Certificate on completion') }}</span
      >
      <span v-if="state.role"
        ><Icon name="coins" />{{ t('结课 +', 'Completion +')
        }}{{ state.editions[course.id]?.points ?? 60 }}</span
      >
    </div>
    <FinalQuiz v-if="current.kind === 'quiz'" :course="course" />
    <div v-else class="prose">
      <LessonBody :course="course" :unit="current" @ended="!done && complete()" />
    </div>
    <p v-if="required" class="finish-hint"><Icon name="lock-simple" /> {{ required }}</p>
    <div v-if="current.kind === 'quiz' && done && stats.percent < 100" class="finish-hint">
      <Icon name="check-circle" />
      {{ t('测验已通过，完成剩余课节即可结课。', 'Quiz passed. Complete all remaining items to graduate.') }}
      <router-link class="text-link" :to="link(list.find((u) => !unitDone(course, u))!.id)"
        >{{ t('继续学习', 'Continue') }}<Icon name="arrow-right"
      /></router-link>
    </div>
    <footer class="lesson-actions">
      <button
        v-if="current.kind !== 'quiz'"
        :disabled="!allowed"
        class="btn large"
        :class="{ primary: !done, soft: done }"
        :aria-pressed="done"
        @click="complete"
      >
        <Icon :name="done ? 'check-circle-fill' : 'check-bold'" />{{
          done ? t('已完成', 'Completed') : t('标记为完成', 'Mark as complete')
        }}
      </button>
      <button class="btn primary view-certificate" v-else-if="certificate" @click="showCertificate = true">
        <Icon name="certificate" />{{ t('查看证书', 'View certificate') }}
      </button>
      <div v-else />
      <div class="row">
        <router-link
          v-if="index > 0"
          class="icon-btn"
          :to="link(list[index - 1].id)"
          :aria-label="t('上一节', 'Previous lesson')"
          ><Icon name="arrow-left"
        /></router-link>
        <router-link v-if="list[index + 1]" class="text-link" :to="link(list[index + 1].id)"
          >{{ t('下一节', 'Next lesson') }} <Icon name="arrow-right"
        /></router-link>
        <router-link v-else class="text-link" to="/courses?tab=mine"
          >{{ t('我的学习', 'My learning') }} <Icon name="arrow-right"
        /></router-link>
      </div>
    </footer>
    <template #overlays>
      <CertificateDialog
        v-if="showCertificate && certificate"
        :record="certificate"
        @close="showCertificate = false"
      />
      <Dialog
        v-if="discussion && thread"
        :title="t('课节讨论区', 'Lesson discussion')"
        @close="discussion = false"
      >
        <div class="class-comments">
          <h3>{{ t(current.title) }}</h3>
          <CommentThread :item="thread" :key="thread.key" />
        </div>
      </Dialog>
      <Dialog v-if="notes" :title="t('课程笔记', 'Course notes')" @close="notes = false">
        <MarkdownField v-model="account.notes[key]" :label="t(current.title)" :rows="10" :max="6000" />
        <p class="muted">
          {{ t('笔记按课节自动保存在本机。', 'Notes for each lesson are saved on this device.') }}
        </p>
        <div class="spread" style="margin-top: 20px">
          <button class="btn soft" @click="exportNotes">
            <Icon name="download-simple" />{{ t('导出全部笔记', 'Export all notes') }}
          </button>
          <button class="btn" @click="notes = false">{{ t('完成', 'Done') }}</button>
        </div>
      </Dialog>
      <LabEditor
        v-if="editor && state.role === 'admin'"
        :course-id="course.id"
        @close="editor = false"
        @added="added"
      />
    </template>
  </ClassroomFrame>
</template>

<script setup lang="ts">
import ListFrame from '../components/ListFrame.vue'
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { connected } from '../service/env'
import { signed } from '../service/client'
import { useLibrary, canManageCourses } from '../service/library'
import { courses, groups, started } from '../data/courses'
import StudyStreak from '../components/StudyStreak.vue'
import { t, includes, account, state } from '../state'
import CourseCard from '../components/CourseCard.vue'
import Search from '../components/Search.vue'
const route = useRoute()
const router = useRouter()
const library = connected ? useLibrary() : null
const tab = computed(() =>
  ['mine', 'saved'].includes(String(route.query.tab)) ? String(route.query.tab) : 'all',
)
const options = computed(() =>
  library
    ? [{ id: 0, name: t(groups[0]) }, ...library.groups.value]
    : groups.map((name, id) => ({ id, name: t(name) })),
)
const group = ref(0)
const query = ref('')
const list = computed(() =>
  (library?.items.value ?? courses).filter((c) => {
    if (group.value && c.group !== group.value) return false
    if (tab.value === 'mine' && !('source' in c ? c.started : started.value.includes(c))) return false
    if (tab.value === 'saved' && !('source' in c ? c.saved : account.value.saved.includes('course/' + c.id)))
      return false
    return includes([c.title, c.topic, c.teacher, c.lead].flat().join(' '), query.value)
  }),
)
function choose(value: string) {
  if (connected && !signed.value && value !== 'all') {
    void router.push({ path: '/login', query: { next: '/courses?tab=' + value } })
    return
  }
  group.value = 0
  query.value = ''
  router.replace({ query: value === 'all' ? {} : { tab: value } })
}
</script>
<template>
  <section class="content course-catalog">
    <header class="page-head">
      <div>
        <h1>{{ t('课程', 'Courses') }}</h1>
      </div>
      <div class="actions">
        <router-link
          to="/studio"
          class="btn soft manage-courses"
          v-if="connected ? canManageCourses : state.role === 'admin'"
          ><Icon name="pencil-simple" />{{ t('管理课程', 'Manage courses') }}</router-link
        >
        <Search v-model="query" :hint="t('搜索课程、主题或老师', 'Search topics or instructors')" />
      </div>
    </header>
    <StudyStreak compact v-if="state.role && !account.profile.quietStreak" class="course-mobile-streak" />
    <div class="menu-tabs">
      <button
        v-for="(label, id) of {
          all: t('课程发现', 'Discover'),
          mine: t('我的学习', 'My learning'),
          saved: t('我的收藏', 'Saved'),
        }"
        :key="id"
        :class="{ active: tab === id }"
        :aria-pressed="tab === id"
        @click="choose(id)"
      >
        {{ label }}
      </button>
    </div>
    <div class="filter-row spread">
      <div class="pills">
        <button
          v-for="{ name, id: i } in options"
          :key="i"
          class="pill"
          :class="{ active: group === i }"
          :aria-pressed="group === i"
          @click="group = i"
        >
          {{ name }}
        </button>
      </div>
      <span class="muted">{{ t('共 ' + list.length + ' 门课程', list.length + ' courses') }}</span>
    </div>
    <div v-if="library?.error.value" class="empty" role="alert">
      {{ library.error.value }}
      <button class="text-link" @click="library.load">{{ t('重试', 'Retry') }}</button>
    </div>
    <ListFrame v-else kind="courses" :count="list.length" :loading="library?.loading.value">
      <div v-if="list.length" class="list-grid" :key="group + tab">
        <CourseCard
          v-for="(item, i) in list"
          :course="item"
          :saving="library?.busy.value.has(item.id)"
          @save="library?.save($event.source, $event.saved)"
          @enroll="library?.enroll($event)"
          :key="item.id"
          :style="{ '--i': i }"
        />
      </div>
      <section v-else class="empty">
        <Icon name="graduation-cap" />
        <h2>
          {{
            query || group
              ? t('没有找到符合条件的课程', 'No matching courses')
              : tab === 'mine'
                ? t('还没有学习记录', 'No courses started yet')
                : tab === 'saved'
                  ? t('还没有收藏课程', 'No saved courses yet')
                  : t('还没有发布的课程', 'No published courses yet')
          }}
        </h2>
        <button v-if="tab !== 'all' || query || group" class="btn primary" @click="choose('all')">
          {{ t('浏览全部课程', 'Browse all courses') }}
        </button>
      </section>
    </ListFrame>
  </section>
</template>
<style>
@media (min-width: 901px) {
  .course-catalog .course-mobile-streak.compact {
    display: none;
  }
}
@media (max-width: 900px) {
  .course-catalog .page-head:has(+ .course-mobile-streak) {
    margin-bottom: 8px;
  }
}
@media (max-width: 760px) {
  .course-catalog .page-head > .actions {
    display: flex;
    flex: 1 1 100%;
    gap: 10px;
    flex-wrap: wrap;
  }
  .course-catalog .page-head .actions .search-field {
    flex: 1;
    min-width: 180px;
  }
  .course-catalog .manage-courses {
    font-size: 13px;
    min-height: 38px;
  }
}
</style>

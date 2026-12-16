<template>
<SPage :title="pageTitle" :large="!opening" :back="!atTop" :back-to="backLink" :back-label="t('courseWatch.backToCatalog')" class="catalog" :class="{ 'is-opening': opening, 'is-inner': !atTop && !focusedCourseId, 'is-course': focusedCourseId }">
    <template v-if="canCreate && !opening" #toolbar><SButton class="manage-toggle" :variant="managing ? 'tinted' : 'gray'" :aria-pressed="managing" @click="toggleManaging"><template #icon><i-ph-check-bold v-if="managing" /><i-ph-sliders-horizontal-bold v-else /></template>{{ managing ? t('courseCatalog.finishManaging') : t('courseCatalog.manage') }}</SButton></template>

    <div class="catalog-page">
      <template v-if="opening">
        <div v-if="groupsLoading" class="catalog-tide" role="status"><span class="sr-only">{{ t('courseCatalog.loading') }}</span><i aria-hidden="true" /></div>
        <course-hero v-else-if="featured" class="course-feature" tall :course="featured" :to="courseLink(featured)">
          <p v-if="featured.intro" class="course-feature-intro clamp-2">{{ featured.intro }}</p>
          <router-link v-if="featured.teacher" class="course-feature-teacher" :to="{ name: 'user', query: { s: featured.teacher.username } }"><SAvatar :src="featured.teacher.avatar" :name="featured.teacher.nickname" :size="40" /><span class="truncate">{{ featured.teacher.nickname || featured.teacher.username }}</span></router-link>
          <div class="course-feature-actions"><SButton variant="prominent" size="lg" :to="{ name: 'course', query: { id: String(featured.id) } }"><template #icon><i-ph-play-fill /></template>{{ t('courseEditor.startLesson') }}</SButton><SButton variant="plain" size="lg" :to="courseLink(featured)">{{ t('courseCatalog.viewLessons') }}</SButton></div>
        </course-hero>
      </template>

      <div v-if="!focusedCourseId" class="catalog-bar" :class="{ 'is-sticky': atTop }">
        <course-tabs class="major-nav" :aria-label="t('courseCatalog.majorCategories')" :items="majorTabs" :current="appliedKeyword ? undefined : selectedPath[0]?.id || 0" />
        <SSearch v-model:value="keyword" class="catalog-search" :placeholder="t('course.list.searchPlaceholder')" @search="(value) => value ? search() : clearSearch()" />
        <SButton v-if="canCreate && opening" class="manage-toggle" :aria-pressed="managing" @click="toggleManaging"><template #icon><i-ph-sliders-horizontal-bold /></template>{{ t('courseCatalog.manage') }}</SButton>
      </div>

      <div v-if="managing && !groupsLoading && !groupsFailed" class="management-bar">
        <p>{{ t('courseCatalog.managementHint') }}</p>
        <div v-if="selectedGroup && canManageGroups && !focusedCourseId && !appliedKeyword" class="category-actions">
          <SConfirm :positive-text="t('common.delete')" @positive-click="removeGroup(selectedGroup)"><template #trigger><SButton variant="plain" tone="danger">{{ t('courseCatalog.deleteGroup') }}</SButton></template>{{ t('course.list.deleteGroupConfirm', { name: selectedGroup.name }) }}</SConfirm>
          <SButton @click="editGroup(selectedGroup)">{{ t('course.list.editGroup') }}</SButton>
        </div>
        <SButton v-if="canManageGroups" variant="tinted" @click="editGroup()"><template #icon><i-ph-folder-plus-bold /></template>{{ selectedGroup ? t('courseCatalog.addSubcategory') : t('courseCatalog.addMajor') }}</SButton>
        <SButton v-if="groups.length" variant="prominent" @click="editCourse()"><template #icon><i-ph-plus-bold /></template>{{ t('course.list.createCourse') }}</SButton>
      </div>

      <div v-if="groupsLoading" class="catalog-loading" role="status"><span v-if="!opening" class="sr-only">{{ t('courseCatalog.loading') }}</span><SSkeleton v-if="!opening" :height="420" /></div>
      <SEmpty v-else-if="groupsFailed" :description="t('courseCatalog.loadFailed')"><template #action><SButton variant="tinted" @click="reloadAll">{{ t('courseCatalog.retry') }}</SButton></template></SEmpty>
      <template v-else>
        <nav v-if="selectedPath.length > 1 && !focusedCourseId" class="catalog-breadcrumb" :aria-label="t('courseCatalog.breadcrumb')">
          <template v-for="(group, index) in selectedPath" :key="group.id"><i-ph-caret-right-bold v-if="index" aria-hidden="true" /><router-link :to="categoryLink(group.id)" :aria-current="group.id === selectedCategory ? 'page' : undefined">{{ group.name }}</router-link></template>
        </nav>
        <SEmpty v-if="selectedCategory && !selectedGroup" :description="t('courseCatalog.categoryMissing')"><template #action><SButton variant="tinted" :to="categoryLink(0)">{{ t('courseCatalog.allCategories') }}</SButton><SButton @click="loadGroups">{{ t('courseCatalog.retry') }}</SButton></template></SEmpty>

        <template v-else-if="atTop">
          <course-shelf v-for="group in roots" :key="group.id" class="major-section">
            <template #heading><h2><router-link :to="categoryLink(group.id)">{{ group.name }}<sup class="num" :title="t('courseCatalog.courseCount', { count: subtreeCount(group.id) })">{{ subtreeCount(group.id) }}</sup></router-link></h2></template>
            <template #actions>
              <nav v-if="childrenOf(group.id).length" class="subcategory-links" :aria-label="t('courseCatalog.subcategories')"><router-link v-for="child in childrenOf(group.id)" :key="child.id" class="subcategory-link" :to="categoryLink(child.id)"><span class="tide-link">{{ child.name }}</span><small class="num">{{ subtreeCount(child.id) }}</small></router-link></nav>
              <div v-if="managing && canManageGroups" class="category-actions">
                <SButton size="sm" @click="editGroup(undefined, group.id)">{{ t('courseCatalog.addSubcategory') }}</SButton>
                <SButton size="sm" @click="editGroup(group)">{{ t('common.edit') }}</SButton>
                <SConfirm :positive-text="t('common.delete')" @positive-click="removeGroup(group)"><template #trigger><SButton size="sm" variant="plain" tone="danger">{{ t('common.delete') }}</SButton></template>{{ t('course.list.deleteGroupConfirm', { name: group.name }) }}</SConfirm>
              </div>
            </template>
            <li v-for="item in shelfCourses(group.id).slice(0, shelfSize)" :key="item.id"><course-card :course="item" :to="courseLink(item)"><SButton v-if="managing && canManageCourse(item)" icon variant="tinted" :aria-label="t('courseCatalog.editNamedCourse', { title: item.title })" @click="editCourse(item)"><i-ph-pencil-simple-bold /></SButton></course-card></li>
            <li v-if="subtreeCount(group.id) > Math.min(shelfCourses(group.id).length, shelfSize)"><router-link class="course-shelf-more" :to="categoryLink(group.id)"><span>{{ t('courseCatalog.seeAll') }}</span><i-ph-arrow-right aria-hidden="true" /></router-link></li>
            <li v-else-if="!subtreeCount(group.id)" class="course-shelf-none"><p>{{ t('courseCatalog.emptyCategory') }}</p></li>
          </course-shelf>
          <SEmpty v-if="!roots.length" :title="t('course.list.noGroups')" :description="managing ? t('courseCatalog.createFirstCategory') : t('courseCatalog.comingSoon')"><template v-if="managing && canManageGroups" #action><SButton variant="tinted" @click="editGroup()">{{ t('courseCatalog.addMajor') }}</SButton></template></SEmpty>
        </template>

        <template v-else>
          <course-tabs v-if="minorTabs.length && !appliedKeyword && !focusedCourseId" class="minor-nav" item-class="subcategory-link" :aria-label="t('courseCatalog.subcategories')" :items="minorTabs" :current="selectedCategory" />
          <template v-if="showOutlines">
            <div v-if="loading" class="catalog-loading" role="status"><span class="sr-only">{{ t('courseCatalog.loading') }}</span><SSkeleton :height="focusedCourseId ? 620 : 420" /></div>
            <SEmpty v-else-if="listFailed" :description="t('courseCatalog.loadFailed')"><template #action><SButton variant="tinted" @click="loadCourses">{{ t('courseCatalog.retry') }}</SButton></template></SEmpty>
            <template v-else>
              <article v-for="course in courses" :id="'course-' + course.id" :key="course.id" class="course-outline" :class="{ 'is-focused': focusedCourseId }">
                <course-hero v-if="focusedCourseId" :course="course" tag="h1" title-class="outline-title">
                  <template #above><router-link class="course-category" :to="categoryLink(course.group_id)">{{ pathFor(course.group_id).map(group => group.name).join(' / ') }}</router-link></template>
                  <SButton v-if="storeUser.hasPermission('course.view') && !managing" class="outline-start" variant="prominent" size="lg" :to="{ name: 'course', query: { id: String(course.id) } }"><template #icon><i-ph-play-fill /></template>{{ t('courseEditor.startLesson') }}</SButton>
                  <p class="course-teacher">{{ t('course.detail.teacher') }} · {{ course.teacher?.nickname || t('course.card.unknownTeacher') }}</p>
                  <div v-if="managing && canManageCourse(course)" class="category-actions">
                    <SButton @click="editCourse(course)">{{ t('course.list.editCourse') }}</SButton>
                    <SConfirm :positive-text="t('common.delete')" @positive-click="removeCourse(course)"><template #trigger><SButton variant="plain" tone="danger">{{ t('common.delete') }}</SButton></template>{{ t('course.card.deleteConfirm', { title: course.title }) }}</SConfirm>
                  </div>
                </course-hero>
                <router-link v-else class="outline-cover" :to="courseLink(course)" tabindex="-1" aria-hidden="true"><course-cover :src="course.cover" :title="course.title" /></router-link>
                <div class="outline-body">
                  <header class="outline-heading">
                    <template v-if="!focusedCourseId">
                      <router-link v-if="appliedKeyword" class="course-category" :to="categoryLink(course.group_id)">{{ pathFor(course.group_id).map(group => group.name).join(' / ') }}</router-link>
                      <h2 class="outline-title"><router-link :to="courseLink(course)">{{ course.title }}</router-link></h2>
                      <p class="course-teacher">{{ t('course.detail.teacher') }} · {{ course.teacher?.nickname || t('course.card.unknownTeacher') }}</p>
                    </template>
                    <p v-if="course.intro" class="outline-intro">{{ course.intro }}</p>
                    <div v-if="!focusedCourseId && managing && canManageCourse(course)" class="category-actions">
                      <SButton size="sm" @click="editCourse(course)">{{ t('course.list.editCourse') }}</SButton>
                      <SConfirm :positive-text="t('common.delete')" @positive-click="removeCourse(course)"><template #trigger><SButton size="sm" variant="plain" tone="danger">{{ t('common.delete') }}</SButton></template>{{ t('course.card.deleteConfirm', { title: course.title }) }}</SConfirm>
                    </div>
                  </header>
                  <course-lessons :course="course" :managing="managing" />
                </div>
              </article>
              <template v-if="!courses.length">
                <SEmpty v-if="focusedCourseId && !storeUser.hasPermission('course.view')" :description="storeUser.userLogined ? t('courseEditor.verifyHelp') : t('courseEditor.signInHelp')"><template #action><SButton v-if="storeUser.userLogined" variant="tinted" :to="{ name: 'setting' }">{{ t('courseEditor.verifyContact') }}</SButton><SButton v-else variant="prominent" @click="signIn">{{ t('course.action.login') }}</SButton></template></SEmpty>
                <SEmpty v-else-if="appliedKeyword" :title="t('course.list.noSearchResult')" :description="t('courseCatalog.noSearchHelp')"><template #action><SButton variant="tinted" @click="clearSearch">{{ t('courseCatalog.clearSearch') }}</SButton></template></SEmpty>
                <SEmpty v-else :description="t('courseCatalog.emptyCategory')"><template #action><SButton v-if="managing" variant="tinted" @click="editCourse()">{{ t('course.list.createCourse') }}</SButton><SButton v-else variant="tinted" :to="{ name: 'courses' }">{{ t('courseCatalog.allCategories') }}</SButton></template></SEmpty>
              </template>
              <SPagination v-if="total > pageSize" :page="page" :page-size="pageSize" :item-count="total" @update:page="changePage" />
            </template>
          </template>
        </template>
      </template>
    </div>

    <SSheet v-model:show="groupEditor" :title="groupDraft.id ? t('course.list.editGroup') : t('course.list.createGroup')" :width="460" :closable="!savingGroup" :mask-closable="!savingGroup">
      <SForm id="course-group-form" @submit.prevent="saveGroup">
        <SField :label="t('course.list.groupName')" required><SInput v-model:value="groupDraft.name" :input-props="{ 'aria-label': t('course.list.groupName') }" :maxlength="64" /></SField>
        <SField :label="t('course.list.parentCategory')"><SSelect v-model:value="groupDraft.parent_id" :aria-label="t('course.list.parentCategory')" :options="parentOptions" /></SField>
        <SField :label="t('course.list.sortOrder')" :hint="t('courseCatalog.orderHelp')"><SNumber v-model:value="groupDraft.sort" :aria-label="t('course.list.sortOrder')" :min="0" :precision="0" /></SField>
      </SForm>
      <template #footer><SButton :disabled="savingGroup" @click="groupEditor = false">{{ t('common.cancel') }}</SButton><SButton type="submit" form="course-group-form" variant="prominent" :loading="savingGroup">{{ t('common.save') }}</SButton></template>
    </SSheet>
    <SSheet v-model:show="courseEditor" :title="courseDraft.id ? t('course.list.editCourse') : t('course.list.createCourse')" :width="640" :closable="!savingCourse" :mask-closable="!savingCourse && !coverBusy">
      <SForm id="course-form" @submit.prevent="saveCourse">
        <SField :label="t('courseCatalog.cover')"><course-cover-field v-model:value="courseDraft.cover" v-model:busy="coverBusy" :title="courseDraft.title" :disabled="savingCourse" /></SField>
        <SField :label="t('course.list.courseTitle')" required><SInput v-model:value="courseDraft.title" :input-props="{ 'aria-label': t('course.list.courseTitle') }" :maxlength="128" /></SField>
        <SField :label="t('course.list.belongGroup')" required><SSelect v-model:value="courseDraft.group_id" :aria-label="t('course.list.belongGroup')" :options="categoryOptions" :placeholder="t('course.list.selectGroup')" /></SField>
        <SField :label="t('course.list.courseIntro')"><SInput v-model:value="courseDraft.intro" :input-props="{ 'aria-label': t('course.list.courseIntro') }" type="textarea" :maxlength="2000" :autosize="{ minRows: 3, maxRows: 6 }" /></SField>
        <SField :label="t('course.list.courseTeacher')" required>
          <SSelect v-model:value="courseDraft.teacher_id" :aria-label="t('course.list.courseTeacher')" :disabled="!storeUser.hasPermission('course.manage') || !storeUser.hasPermission('user.manage')" filterable remote :options="teacherOptions" :loading="teacherLoading" @search="searchTeachers" @focus="searchTeachers('')" />
        </SField>
        <SField :label="t('course.list.teacherIntro')"><SInput v-model:value="courseDraft.teacher_intro" :input-props="{ 'aria-label': t('course.list.teacherIntro') }" type="textarea" :maxlength="2000" :autosize="{ minRows: 2, maxRows: 5 }" /></SField>
        <p class="footnote">{{ t('courseCatalog.lessonHelp') }}</p>
      </SForm>
      <template #footer><SButton :disabled="savingCourse" @click="courseEditor = false">{{ t('common.cancel') }}</SButton><SButton type="submit" form="course-form" variant="prominent" :loading="savingCourse" :disabled="coverBusy">{{ t('common.save') }}</SButton></template>
    </SSheet>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { useStoreUser } from '@/store/user';
import { useStoreMain } from '@/store/main';
import { Api } from '@/utils/request';
import { hasUnsafeTextFormat, nameInputError } from '@/utils/text-input';
import CourseHero from '@/components/course/course-hero.vue';
import CourseTabs from '@/components/course/course-tabs.vue';
import CourseLessons from '@/components/course/course-lessons.vue';
import CourseCoverField from '@/components/course/course-cover-field.vue';
import { getCourse, getCourseGroups, getCourseList, createCourseGroup, updateCourseGroup, deleteCourseGroup, createCourse, updateCourse, deleteCourse, type CourseGroup, type CourseItem } from '@/api/course';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeUser = useStoreUser();
const storeMain = useStoreMain();
function signIn() { storeMain.triggerAuthKey('signin'); storeMain.triggerAuth(true); }
const canCreate = computed(() => storeUser.hasAnyPermission(['course.manage', 'course.manage_own']));
const canManageGroups = computed(() => storeUser.hasPermission('course.manage'));
const managing = computed(() => canCreate.value && route.query.manage === '1');
const canManageCourse = (course: CourseItem) => canManageGroups.value || (storeUser.hasPermission('course.manage_own') && course.teacher_id === storeUser.userInfo.id);
const groups = ref<CourseGroup[]>([]);
const directoryCourses = ref<CourseItem[]>([]);
const groupsLoading = ref(true);
const groupsFailed = ref(false);
const selectedCategory = computed(() => Number(route.query.category) || 0);
const focusedCourseId = computed(() => Number(route.query.course) || 0);
const selectedGroup = computed(() => groups.value.find(group => group.id === selectedCategory.value));
const roots = computed(() => groups.value.filter(group => !groups.value.some(parent => parent.id === group.parent_id)));
const childrenOf = (id: number) => groups.value.filter(group => group.parent_id === id);
const childGroups = computed(() => childrenOf(selectedCategory.value));
const siblings = computed(() => selectedGroup.value?.parent_id ? childrenOf(selectedGroup.value.parent_id) : []);
function pathFor(id: number) {
  const path: CourseGroup[] = [];
  const visited = new Set<number>();
  let group = groups.value.find(item => item.id === id);
  while (group && !visited.has(group.id)) {
    path.unshift(group); visited.add(group.id);
    group = groups.value.find(item => item.id === group!.parent_id);
  }
  return path;
}
const selectedPath = computed(() => pathFor(selectedCategory.value));
const subtreeCount = (id: number) => groups.value.reduce((sum, group) => sum + (pathFor(group.id).some(parent => parent.id === id) ? group.course_count : 0), 0);
const categoryOptions = computed(() => groups.value.map(group => ({ label: pathFor(group.id).map(parent => parent.name).join(' / '), value: group.id })));
// A shelf holds everything below its subject, however deep the subcategories go.
const shelfSize = 12;
const shelfCourses = (id: number) => {
  const list = directoryCourses.value.filter(course => pathFor(course.group_id).some(parent => parent.id === id));
  // The course already filling the opening goes to the end of its own row.
  return opening.value && featured.value ? [...list.filter(course => course !== featured.value), ...list.filter(course => course === featured.value)] : list;
};
const featured = computed(() => [...directoryCourses.value].sort((a, b) => b.play_count - a.play_count || b.created_on - a.created_on)[0]);
// The catalog opens on one course across the whole window; every other view has a title.
const atTop = computed(() => !selectedCategory.value && !appliedKeyword.value && !focusedCourseId.value);
const opening = computed(() => atTop.value && !managing.value && !groupsFailed.value && Boolean(groupsLoading.value || featured.value));
const categoryLink = (id: number) => ({ name: 'courses', query: { ...(id ? { category: String(id) } : {}), ...(managing.value ? { manage: '1' } : {}) } });
const courseLink = (course: CourseItem) => ({ name: 'courses', query: { ...categoryLink(course.group_id).query, course: String(course.id) } });
const majorTabs = computed(() => [{ key: 0, label: t('courseCatalog.allCategories'), to: categoryLink(0) }, ...roots.value.map(group => ({ key: group.id, label: group.name, count: subtreeCount(group.id), to: categoryLink(group.id) }))]);
const minorTabs = computed(() => {
  const list = childGroups.value.length ? childGroups.value : siblings.value.length > 1 ? siblings.value : [];
  return list.map(group => ({ key: group.id, label: group.name, count: subtreeCount(group.id), to: categoryLink(group.id) }));
});
function toggleManaging() { void router.replace({ query: { ...route.query, manage: managing.value ? undefined : '1' } }); }
async function loadGroups() {
  groupsLoading.value = true; groupsFailed.value = false;
  try {
    const [categories, preview] = await Promise.all([getCourseGroups(), getCourseList({ page: 1, page_size: 100 })]);
    directoryCourses.value = preview.list || [];
    groups.value = categories.groups || [];
  }
  catch { groupsFailed.value = true; }
  finally { groupsLoading.value = false; }
}
const appliedKeyword = computed(() => typeof route.query.q === 'string' ? route.query.q : '');
const keyword = ref(appliedKeyword.value);
const pageTitle = computed(() => focusedCourseId.value ? '' : appliedKeyword.value ? t('courseCatalog.searchFor', { keyword: appliedKeyword.value }) : selectedGroup.value?.name || t('courseCatalog.title'));
const backLink = computed(() => categoryLink(focusedCourseId.value ? selectedCategory.value : appliedKeyword.value ? 0 : selectedGroup.value?.parent_id || 0));
const page = computed(() => Math.max(1, Math.floor(Number(route.query.page) || 1)));
const pageSize = 10;
const showOutlines = computed(() => Boolean(focusedCourseId.value || appliedKeyword.value || (selectedGroup.value && (!childGroups.value.length || selectedGroup.value.course_count))));
const courses = ref<CourseItem[]>([]);
const total = ref(0);
const loading = ref(false);
const listFailed = ref(false);
let listRevision = 0;
async function loadCourses() {
  const revision = ++listRevision;
  courses.value = []; total.value = 0; listFailed.value = false;
  if (!showOutlines.value) { loading.value = false; return; }
  loading.value = true;
  try {
    if (focusedCourseId.value) {
      const course = storeUser.hasPermission('course.view') ? (await getCourse({ id: focusedCourseId.value })).course : directoryCourses.value.find(item => item.id === focusedCourseId.value);
      if (revision !== listRevision) return;
      courses.value = course ? [course] : [];
      if (course && selectedCategory.value !== course.group_id) await router.replace({ query: { ...route.query, category: String(course.group_id) } });
      return;
    }
    const result = await getCourseList({ group_id: selectedCategory.value || undefined, keyword: appliedKeyword.value, page: page.value, page_size: pageSize });
    if (revision !== listRevision) return;
    courses.value = result.list || []; total.value = result.pager?.total_rows || 0;
  } catch { if (revision === listRevision) listFailed.value = true; }
  finally { if (revision === listRevision) loading.value = false; }
}
async function reloadAll() { await loadGroups(); await loadCourses(); }
function search() { void router.push({ name: 'courses', query: { ...route.query, course: undefined, q: keyword.value.trim() || undefined, page: undefined } }); }
function clearSearch() { keyword.value = ''; search(); }
function changePage(value: number) { void router.push({ query: { ...route.query, page: value > 1 ? String(value) : undefined } }); }
watch(appliedKeyword, value => { keyword.value = value; });
// The router keeps the scroll position for query changes; here each one is a different page.
watch([selectedCategory, focusedCourseId, appliedKeyword, page], () => window.scrollTo(0, 0));
watch([selectedCategory, focusedCourseId, appliedKeyword, page, showOutlines, () => storeUser.hasPermission('course.view')], () => { void loadCourses(); });
const groupEditor = ref(false);
const savingGroup = ref(false);
const groupDraft = reactive({ id: 0, name: '', parent_id: 0, sort: 0 });
const parentOptions = computed(() => [{ label: t('course.list.rootCategory'), value: 0 }, ...categoryOptions.value.filter(option => !pathFor(option.value).some(group => group.id === groupDraft.id))]);
function editGroup(group?: CourseGroup, parentID = selectedGroup.value?.id || 0) {
  Object.assign(groupDraft, { id: group?.id || 0, name: group?.name || '', parent_id: group?.parent_id ?? parentID, sort: group?.sort || 0 });
  groupEditor.value = true;
}
async function saveGroup() {
  if (savingGroup.value) return;
  const error = nameInputError(groupDraft.name);
  if (error) return window.$message.warning(t(error));
  savingGroup.value = true;
  try {
    const data = { ...groupDraft, name: groupDraft.name.trim(), sort: groupDraft.sort || 0 };
    if (data.id) await updateCourseGroup(data); else await createCourseGroup(data);
    groupEditor.value = false; await loadGroups(); window.$message.success(t('common.operationSuccess'));
  } catch { /* Retain the draft for retry. */ }
  finally { savingGroup.value = false; }
}
async function removeGroup(group: CourseGroup) {
  try { await deleteCourseGroup({ id: group.id }); if (selectedCategory.value === group.id) await router.replace(categoryLink(group.parent_id)); await loadGroups(); }
  catch { return false; }
}
const courseEditor = ref(false);
const savingCourse = ref(false);
const courseDraft = reactive({ id: 0, group_id: null as number | null, teacher_id: 0, title: '', intro: '', teacher_intro: '', cover: '' });
const coverBusy = ref(false);
const teacherOptions = ref<{ label: string; value: number }[]>([]);
const teacherLoading = ref(false);
async function searchTeachers(keyword: string) {
  if (!storeUser.hasPermission('user.manage')) return;
  teacherLoading.value = true;
  try { teacherOptions.value = (await Api.v1.admin.get.user.list({ keyword, page: 1, page_size: 20 })).list.map((user) => ({ label: `${user.nickname} (@${user.username})`, value: user.id })); }
  catch { /* Retain existing selections. */ }
  finally { teacherLoading.value = false; }
}
function editCourse(course?: CourseItem) {
  Object.assign(courseDraft, { id: course?.id || 0, group_id: course?.group_id || selectedGroup.value?.id || null, teacher_id: course?.teacher_id || storeUser.userInfo.id, title: course?.title || '', intro: course?.intro || '', teacher_intro: course?.teacher_intro || '', cover: course?.cover || '' });
  const teacher = course?.teacher || storeUser.userInfo;
  teacherOptions.value = [{ label: `${teacher.nickname} (@${teacher.username})`, value: courseDraft.teacher_id }];
  courseEditor.value = true;
}
async function saveCourse() {
  if (savingCourse.value || coverBusy.value) return;
  if (!courseDraft.group_id) return window.$message.warning(t('course.list.selectGroupRequired'));
  const error = nameInputError(courseDraft.title)
    || ([courseDraft.intro, courseDraft.teacher_intro].some(hasUnsafeTextFormat) ? 'errors.codes.E30029' : undefined);
  if (error) return window.$message.warning(t(error));
  if (!courseDraft.teacher_id) return window.$message.warning(t('course.list.selectTeacherRequired'));
  savingCourse.value = true;
  try {
    const data = { ...courseDraft, group_id: courseDraft.group_id, title: courseDraft.title.trim() };
    if (data.id) await updateCourse(data); else await createCourse(data);
    courseEditor.value = false; await loadGroups(); await router.push({ name: 'courses', query: { category: String(data.group_id), manage: '1' } }); await loadCourses(); window.$message.success(t('common.operationSuccess'));
  } catch { /* Retain the draft for retry. */ }
  finally { savingCourse.value = false; }
}
async function removeCourse(course: CourseItem) {
  try {
    await deleteCourse({ id: course.id });
    courses.value = courses.value.filter(item => item.id !== course.id);
    if (focusedCourseId.value === course.id) await router.replace(categoryLink(course.group_id));
    await loadGroups(); await loadCourses(); window.$message.success(t('course.deleteSuccess'));
  }
  catch { return false; }
}
onMounted(reloadAll);
</script>

<style>
.catalog { --edge: max(var(--gutter), calc(50vw - var(--appearance-max-width, var(--content-max)) / 2)); }
/* Opening: one course across the window. */
.catalog.is-opening > .s-page-tools { display: none; }
.catalog-tide { position: relative; height: clamp(520px, calc(var(--view-h-full) - 84px), 900px); margin: 0 calc(var(--edge) * -1); overflow: hidden; background: var(--accent); } .catalog-tide i { position: absolute; bottom: 0; left: 0; width: 30%; height: 4px; background: var(--label); animation: catalog-tide 1.5s var(--tide) infinite alternate; } @keyframes catalog-tide { to { transform: translateX(234%); } } @media (max-width: 821px) { .catalog-tide { height: 84svh; } }
.course-feature-intro { flex: 1 0 100%; max-width: 34em; font: 500 1.0625rem / 1.55 var(--font); } .course-feature-teacher { display: flex; align-items: center; gap: 12px; min-width: 0; min-height: 44px; color: var(--label); font: 600 1rem / 1.4 var(--font); } .course-feature-teacher:hover .truncate { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .course-feature-actions { display: flex; flex-wrap: wrap; gap: 6px; margin-left: auto; margin-right: -24px; }

.catalog-bar { z-index: 30; display: flex; align-items: center; gap: 24px 40px; padding: 16px 0 12px; background: var(--surface); } .catalog-bar.is-sticky { position: sticky; top: var(--nav-h); } .catalog-bar .major-nav { flex: 1; } .catalog-search.s-search { flex: none; width: min(280px, 26vw); }
.management-bar { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin-top: 12px; padding: 16px 0; border-top: 1px solid var(--label); border-bottom: 1px solid var(--line); } .management-bar p { flex: 1 1 220px; color: var(--label-2); font: var(--text-callout); } .category-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; } .course-shelf > .category-actions { margin-top: 14px; }

.course-shelf-head h2 { min-width: 0; font: 700 clamp(1.625rem, 1.4rem + 0.7vw, 2rem) / 1.2 var(--font-display); letter-spacing: -0.03em; } .course-shelf-head h2 a { color: inherit; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 0% 0.26em no-repeat; transition: background-size 620ms var(--tide); } .course-shelf-head h2 a:hover { background-size: 100% 0.26em; } .course-shelf-head sup { margin-left: 0.3em; font-size: 0.875rem; font-weight: 600; letter-spacing: 0; vertical-align: 0.8em; line-height: 0; }
.subcategory-links { display: flex; flex-wrap: wrap; gap: 0 28px; margin-top: 2px; } .subcategory-links .subcategory-link { display: inline-flex; align-items: center; gap: 6px; min-height: 44px; color: var(--label); font: 500 1rem / 1.5 var(--font); } .subcategory-link small { align-self: flex-start; margin-top: 9px; font-size: 0.6875rem; }
.course-shelf-more { display: flex; flex-direction: column; justify-content: space-between; height: var(--shelf-h); padding: 20px 24px; color: var(--label); background: var(--accent); font: 650 1.375rem / 1.3 var(--font-display); letter-spacing: -0.02em; } .course-shelf-more svg { align-self: flex-end; transition: transform 520ms var(--ease-out); } .course-shelf-more:hover svg { transform: translateX(10px); } .course-shelf-none { color: var(--label-2); font: var(--text-body); }

/* A category opens as one plane of green with its name on it. */
.catalog.is-inner > .s-page-head { margin: 0 calc(var(--edge) * -1); padding: clamp(28px, 4vw, 64px) var(--edge) clamp(16px, 1.6vw, 24px); background: var(--accent); } .catalog.is-inner > .s-page-head h1 { font-size: clamp(2.5rem, 1.6rem + 3vw, 4.5rem); line-height: 1.12; letter-spacing: -0.04em; overflow-wrap: anywhere; }
.minor-nav { margin-top: 4px; border-top: 1px solid var(--line); } .minor-nav.course-tabs > a { min-height: 48px; font-size: 1rem; font-weight: 500; letter-spacing: 0; } .catalog-breadcrumb { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 10px 0; font: var(--text-callout); } .catalog-breadcrumb > svg { color: var(--label-3); font-size: 11px; } .catalog-breadcrumb a { color: var(--label-2); } .catalog-breadcrumb a:hover { text-decoration: underline; text-underline-offset: 4px; } .catalog-breadcrumb a[aria-current] { color: var(--label); font-weight: 600; }

/* A course in a list: the picture holds still while its lessons go by. */
.course-outline:not(.is-focused) { display: grid; grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); gap: clamp(24px, 4vw, 64px); margin-top: clamp(28px, 3.4vw, 52px); padding-bottom: clamp(48px, 6vw, 96px); scroll-margin-top: calc(var(--nav-h) + 76px); } .course-outline:not(.is-focused) + .course-outline { padding-top: clamp(28px, 3.4vw, 52px); border-top: 1px solid var(--label); margin-top: 0; }
@media (min-width: 822px) { .course-outline:not(.is-focused):nth-of-type(even) { grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); } .course-outline:nth-of-type(even) > .outline-cover { order: 1; } }
.outline-cover { position: sticky; top: calc(var(--nav-h) + 84px); display: block; align-self: start; } .outline-cover .course-cover { aspect-ratio: 4 / 3; } .outline-cover .s-image img { transition: transform 1400ms var(--ease-out); } @media (hover: hover) { .outline-cover:hover .s-image.is-ready img { transform: scale(1.05); } }
h2.outline-title { font: 700 clamp(1.5rem, 1.3rem + 0.7vw, 2rem) / 1.2 var(--font-display); letter-spacing: -0.03em; } h2.outline-title a { color: inherit; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 0% 0.26em no-repeat; transition: background-size 520ms var(--tide); } h2.outline-title a:hover { background-size: 100% 0.26em; }
.course-category { display: inline-flex; align-items: center; min-height: 44px; color: var(--label); font: 600 1rem / 1.4 var(--font); } .course-category:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .course-hero .course-category { margin: -8px 0 -4px; } .outline-heading .course-teacher { margin-top: 8px; } .course-teacher { font: 500 1rem / 1.5 var(--font); } .outline-intro { max-width: 34em; margin-top: 10px; color: var(--label-2); white-space: pre-wrap; } .outline-heading .category-actions { margin-top: 16px; }
.is-focused .course-hero-picture { view-transition-name: course-stage; } .is-focused .outline-body { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 32px clamp(24px, 4vw, 64px); padding-top: clamp(28px, 3.6vw, 56px); } .is-focused .outline-heading { position: sticky; top: calc(var(--nav-h) + 92px); align-self: start; } .is-focused .outline-intro { margin: 0; color: var(--label); font-size: 1.125rem; }
.is-focused .lesson-section { margin: 0; } .is-focused .lesson-title, .is-focused .lesson-number { font-size: clamp(1.25rem, 1.15rem + 0.4vw, 1.5rem); } .is-focused .lesson-link { min-height: 84px; }
.catalog-loading { margin-top: 28px; } .is-course .catalog-loading { margin: 0 calc(var(--edge) * -1); }

@media (max-width: 821px) {
  .catalog-bar { flex-wrap: wrap; gap: 4px 12px; padding: 8px 0 12px; } .catalog-bar.is-sticky { position: static; } .catalog-bar .major-nav { flex: 1 0 calc(100% + var(--gutter) * 2); margin: 0 calc(var(--gutter) * -1); padding: 0 var(--gutter); } .catalog-search.s-search { flex: 1; width: auto; }
  .course-feature-actions { width: 100%; margin: 0; } .course-feature-actions .is-prominent, .outline-start { flex: 1; } .management-bar p { flex-basis: 100%; }
  .course-outline:not(.is-focused), .is-focused .outline-body { grid-template-columns: minmax(0, 1fr); } .outline-cover, .is-focused .outline-heading { position: static; } .outline-cover { margin: 0 calc(var(--gutter) * -1); }
}
@media (max-width: 480px) { .catalog:not(.is-inner, .is-course) > .s-page-head { grid-template-columns: minmax(0, 1fr); } .catalog:not(.is-inner, .is-course) > .s-page-head .s-page-tools { grid-area: auto; justify-content: flex-start; } }
</style>

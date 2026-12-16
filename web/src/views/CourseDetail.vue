<template>
<SPage back :back-to="catalogLocation" :back-label="t('courseWatch.backToCatalog')" class="course-page">
    <template v-if="canManage" #toolbar><SButton class="manage-link" :to="{ ...catalogLocation, query: { ...catalogLocation.query, manage: '1' } }"><template #icon><i-ph-sliders-horizontal-bold /></template>{{ t('courseWatch.manage') }}</SButton></template>
    <div class="course-watch">
      <div v-if="loading" class="watch-top" role="status"><span class="sr-only">{{ t('courseWatch.loading') }}</span><div class="player-stage"><div class="player-state is-loading"><span class="player-wait" aria-hidden="true" /></div></div></div>
      <SEmpty v-else-if="!course" :title="t('courseWatch.courseUnavailable')" :description="t('courseWatch.courseUnavailableHelp')"><template #action><SButton variant="tinted" @click="loadCourse">{{ t('courseWatch.retry') }}</SButton><SButton :to="{ name: 'courses' }">{{ t('courseWatch.courses') }}</SButton></template></SEmpty>

      <template v-else>
        <div class="watch-top">
        <section class="watch-screen" :aria-label="t('courseWatch.player')" :aria-busy="videoLoading">
          <!-- Media events do not bubble, but they can be captured on the way down. -->
          <div class="player-stage" @play.capture="playing = true" @pause.capture="playing = false" @emptied.capture="playing = false" @timeupdate.capture="onTime" @loadedmetadata.capture="onTime">
            <video-player v-if="videoUrl && !videoError" :key="`${lesson?.id}-${selectedVideo?.id}-${videoRevision}`" :src="videoUrl" :poster="course.cover" :start-at="resumeAt" @play="onFirstPlay" @error="onVideoError" />
            <div v-else class="player-state" :class="{ 'is-loading': videoLoading }" role="status">
              <course-cover :src="course.cover" :title="course.title" />
              <div v-if="videoLoading" class="player-wait"><span class="sr-only">{{ t('courseWatch.videoLoading') }}</span></div>
              <div v-else class="player-note">
                <template v-if="videoError"><h2>{{ t('courseWatch.videoError') }}</h2><p>{{ t('courseWatch.videoErrorHelp') }}</p><SButton variant="prominent" @click="retryVideo"><template #icon><i-ph-arrow-clockwise-bold /></template>{{ t('courseWatch.retryVideo') }}</SButton></template>
                <template v-else-if="!lesson"><h2>{{ lessons.length ? t('courseWatch.lessonUnavailable') : t('courseWatch.noLessons') }}</h2><p>{{ lessons.length ? t('courseWatch.chooseFromList') : t('courseWatch.noLessonsHelp') }}</p></template>
                <template v-else><h2>{{ t('courseWatch.noVideo') }}</h2><p>{{ t('courseWatch.noVideoHelp') }}</p><SButton v-if="lesson.attachments.length" variant="prominent" @click="goSection('attachments')">{{ t('courseWatch.viewAttachments') }}</SButton></template>
              </div>
            </div>
          </div>
          <div v-if="videos.length > 1" class="video-options" role="group" :aria-label="t('courseWatch.videos')">
            <button v-for="file in videos" :key="file.id" type="button" :title="file.name" :aria-pressed="file.id === selectedVideo?.id" @click="selectVideo(file)"><span class="truncate">{{ file.name }}</span></button>
          </div>
        </section>
          <aside class="lesson-sidebar" :aria-label="t('courseWatch.outline')">
            <header class="playlist-heading">
              <h2>{{ t('courseWatch.outline') }}</h2>
              <span class="num">{{ lesson ? t('courseWatch.progress', { current: lessonIndex + 1, total: lessons.length }) : t('courseWatch.lessonCount', { count: lessons.length }) }}</span>
              <SButton icon variant="plain" tone="neutral" :disabled="lessonIndex <= 0" :aria-label="t('courseWatch.previous')" @click="goLesson(lessonIndex - 1)"><i-ph-arrow-left /></SButton>
              <SButton icon variant="plain" tone="neutral" :disabled="lessonIndex < 0 || lessonIndex >= lessons.length - 1" :aria-label="t('courseWatch.next')" @click="goLesson(lessonIndex + 1)"><i-ph-arrow-right /></SButton>
            </header>
            <course-playlist v-if="lessons.length" :course-id="courseId" :lessons="lessons" :current="lesson?.id" :time="playTime" :duration="playLength" :class="{ 'is-playing': playing }" />
            <p v-else class="outline-empty">{{ t('courseWatch.noLessons') }}</p>
          </aside>
        </div>

        <header class="watch-heading">
          <course-title :key="lesson?.id || 0" tag="h1" :text="lesson?.title || t('courseWatch.chooseLesson')" :max="48" :rows="2" />
          <nav class="watch-breadcrumb" :aria-label="t('courseWatch.breadcrumb')">
            <router-link :to="{ name: 'courses', query: { ...catalogLocation.query, course: String(course.id) } }" class="course-name tide-link">{{ course.title }}</router-link>
            <router-link :to="catalogLocation">{{ course.group_name || t('courseWatch.catalog') }}</router-link>
            <span v-if="course.play_count">{{ t('course.detail.playCount', { count: prettyQuoteNum(course.play_count) }) }}</span>
          </nav>
        </header>

        <div class="watch-bar">
          <course-tabs class="watch-sections" :aria-label="t('courseWatch.lessonDetails')" :items="detailTabs" :current="activeTab" @select="goSection" />
        </div>

        <div ref="details" class="lesson-details">
          <section id="course-panel-intro" data-section="intro" class="lesson-copy" :aria-label="t('courseWatch.introduction')">
            <h2>{{ t('courseWatch.lessonIntro') }}</h2><p>{{ lesson?.intro || t('courseWatch.noIntro') }}</p>
            <template v-if="course.intro"><h2>{{ t('courseWatch.aboutCourse') }}</h2><p>{{ course.intro }}</p></template>
          </section>

          <section id="course-panel-attachments" data-section="attachments" class="watch-section" aria-labelledby="course-attachments-title">
            <h2 id="course-attachments-title">{{ t('courseWatch.lessonAttachments') }}</h2>
            <div>
              <SNotice v-if="downloadError" tone="red" class="download-error">{{ downloadError }}</SNotice>
              <ul v-if="lesson?.attachments.length" class="file-list">
                <li v-for="file in lesson.attachments" :key="file.id"><span class="file-info"><strong>{{ file.name }}</strong><span class="num">{{ formatSize(file.file_size) }}<template v-if="isVideo(file)"> · {{ t('courseWatch.videoFile') }}</template></span></span><SButton variant="gray" :loading="downloadingFile === file.id" :disabled="downloadingFile !== 0" @click="downloadFile(file)"><template #icon><i-ph-download-simple-bold /></template><span>{{ t('courseWatch.openFile') }}</span></SButton></li>
              </ul>
              <p v-else class="empty-copy">{{ t('courseWatch.noAttachments') }}</p>
            </div>
          </section>

          <section id="course-panel-teacher" data-section="teacher" class="teacher-panel" aria-labelledby="course-teacher-title">
            <h2 id="course-teacher-title">{{ t('courseWatch.teacher') }}</h2>
            <div class="teacher-row"><router-link v-if="course.teacher" class="teacher-link" :to="{ name: 'user', query: { s: course.teacher.username } }"><SAvatar :size="88" :src="course.teacher.avatar" :name="course.teacher.nickname || course.teacher.username" /><span><strong>{{ course.teacher.nickname || course.teacher.username }}</strong><small>@{{ course.teacher.username }}</small></span></router-link><p>{{ course.teacher_intro || t('courseWatch.noTeacherIntro') }}</p></div>
          </section>

          <section id="course-panel-questions" data-section="questions" class="watch-section question-panel" aria-labelledby="course-questions-title">
            <div class="question-head"><h2 id="course-questions-title">{{ t('courseWatch.courseQuestions') }}</h2><p class="review-notice"><span>{{ t('courseWatch.questionsHelp') }}</span> <span>{{ t('course.detail.reviewNotice') }}</span></p></div>
            <div>
              <course-compose-comment :key="course.id" :course-id="course.id" @post-success="reloadComments" />
              <div v-if="comments.length" class="question-list"><course-comment-item v-for="comment in comments" :key="comment.id" :comment="comment" @reload="reloadComments" /></div>
              <p v-if="!commentLoading && !commentError && commentsLoaded && !comments.length" class="empty-copy">{{ t('course.detail.noComments') }}</p>
              <SNotice v-if="commentError" tone="red">{{ t('courseWatch.questionsError') }}</SNotice>
              <div v-if="commentLoading || commentError || (commentsLoaded && hasMoreComments)" class="load-comments"><SButton :loading="commentLoading" @click="loadComments">{{ commentError ? t('courseWatch.retry') : t('courseWatch.moreQuestions') }}</SButton></div>
            </div>
          </section>
        </div>
      </template>
    </div>
  </SPage>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import VideoPlayer from '@/components/video-player.vue';
import CourseTabs from '@/components/course/course-tabs.vue';
import CoursePlaylist from '@/components/course/course-playlist.vue';
import CourseTitle from '@/components/course/course-title.vue';
import { useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';
import { getCourse, getCourseLessons, getCourseAttachment, getCourseComments, playCourse, type CourseItem, type CourseLesson, type LessonAttachment, type CourseComment } from '@/api/course';
import { resolveExternalWarningHref } from '@/utils/external-link';
import { prettyQuoteNum } from '@/utils/count';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const courseId = computed(() => Number(route.query.id));
const loading = ref(true);
const course = ref<CourseItem | null>(null);
const lessons = ref<CourseLesson[]>([]);
const lesson = computed(() => lessons.value.find((item) => item.id === Number(route.query.lesson)) || null);
const lessonIndex = computed(() => lessons.value.findIndex((item) => item.id === lesson.value?.id));
const canManage = computed(() => storeUser.hasPermission('course.manage') || (storeUser.hasPermission('course.manage_own') && course.value?.teacher_id === storeUser.userInfo.id));
const catalogLocation = computed(() => ({ name: 'courses', query: { category: String(course.value?.group_id || '') } }));
const lessonLocation = (id: number) => ({ name: 'course', query: { id: String(courseId.value), lesson: String(id) } });
const isVideo = (file: LessonAttachment) => file.mime_type?.startsWith('video/');
const videos = computed(() => lesson.value?.attachments.filter(isVideo) || []);
const selectedVideo = ref<LessonAttachment>();
const videoUrl = ref('');
const videoLoading = ref(false);
const videoError = ref(false);
const videoRevision = ref(0);
const playing = ref(false);
const playTime = ref(0);
const playLength = ref(0);
function onTime(event: Event) {
  const video = event.target as HTMLVideoElement;
  playTime.value = video.currentTime || 0;
  playLength.value = Number.isFinite(video.duration) ? video.duration : 0;
}
// Position to resume from after a re-sign, and whether this source has already
// been retried (#227: one retry, then surface the error).
const resumeAt = ref(0);
const videoRetried = ref(false);
const activeTab = ref('intro');
const detailTabs = computed(() => [
  { key: 'intro', label: t('courseWatch.introduction') },
  { key: 'attachments', label: t('courseWatch.attachments', { count: lesson.value?.attachments.length || 0 }) },
  { key: 'teacher', label: t('courseWatch.teacher') },
  { key: 'questions', label: t('courseWatch.questions') },
]);
const details = ref<HTMLElement>();
let courseRevision = 0;
let playCounted = false;

async function loadCourse() {
  const revision = ++courseRevision;
  const id = courseId.value;
  loading.value = true;
  course.value = null;
  lessons.value = [];
  activeTab.value = 'intro';
  playCounted = false;
  resetComments();
  try {
    if (!Number.isSafeInteger(id) || id <= 0) return;
    const [result, outline] = await Promise.all([getCourse({ id }), getCourseLessons(id)]);
    if (revision !== courseRevision) return;
    course.value = result.course;
    lessons.value = outline.lessons || [];
    if (!route.query.lesson && lessons.value[0]) await router.replace(lessonLocation(lessons.value[0].id));
  } catch { /* The page provides a retry action in addition to the request error. */ }
  finally { if (revision === courseRevision) loading.value = false; }
}

function goLesson(index: number) { if (lessons.value[index]) router.push(lessonLocation(lessons.value[index].id)); }
function safeSignedUrl(value: string) {
  if (!value.trim()) throw new Error('Missing resource URL');
  const url = new URL(value, window.location.origin);
  if (!['http:', 'https:'].includes(url.protocol)) throw new Error('Invalid resource URL');
  return url.href;
}
async function loadVideo(resumeFrom = 0) {
  const revision = ++videoRevision.value;
  videoUrl.value = '';
  videoError.value = false;
  videoLoading.value = false;
  playing.value = false;
  playTime.value = resumeFrom;
  playLength.value = 0;
  resumeAt.value = resumeFrom;
  const file = selectedVideo.value;
  if (!file) return;
  videoLoading.value = true;
  try {
    const result = await getCourseAttachment(file.id);
    if (revision === videoRevision.value) videoUrl.value = safeSignedUrl(result.signed_url);
  } catch { if (revision === videoRevision.value) videoError.value = true; }
  finally { if (revision === videoRevision.value) videoLoading.value = false; }
}
// A signed URL expires after an hour (#227). Re-sign once and resume where the
// viewer stopped; a second failure is surfaced instead of retrying forever.
function onVideoError(position: number) {
  if (videoRetried.value) {
    videoError.value = true;
    return;
  }
  videoRetried.value = true;
  loadVideo(position);
}
function retryVideo() {
  videoRetried.value = false;
  void loadVideo(resumeAt.value);
}
function selectVideo(file: LessonAttachment) {
  if (selectedVideo.value?.id === file.id) return;
  selectedVideo.value = file;
  videoRetried.value = false; // a different source gets its own retry budget
  loadVideo();
}
function onFirstPlay() {
  if (playCounted || !course.value) return;
  playCounted = true;
  const id = course.value.id;
  playCourse({ id }).then((result) => { if (course.value?.id === id) course.value.play_count = result.play_count; }).catch(() => {});
}
// A chosen section stays marked while the page glides to it, even if the page is too short to bring it to the top.
let chosen = 0;
function holdChoice(delay: number) { window.clearTimeout(chosen); chosen = window.setTimeout(() => { chosen = 0; }, delay); }
function goSection(key: string | number) {
  activeTab.value = String(key);
  holdChoice(400);
  const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  details.value?.querySelector(`#course-panel-${key}`)?.scrollIntoView({ block: 'start', behavior: still ? 'auto' : 'smooth' });
}
// The section being read is the last one whose top has passed the upper part of the window.
function followScroll() {
  const root = details.value;
  if (!root) return;
  const sections = Array.from(root.querySelectorAll<HTMLElement>('[data-section]'));
  const atEnd = window.scrollY > 0 && window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4;
  const passed = atEnd ? sections : sections.filter((section) => section.getBoundingClientRect().top < window.innerHeight * 0.4);
  if (chosen) holdChoice(160);
  else activeTab.value = passed.at(-1)?.dataset.section || 'intro';
  // Questions are fetched shortly before they come into view.
  const last = sections.at(-1);
  if (last && last.getBoundingClientRect().top < window.innerHeight + 240 && !commentsLoaded.value && !commentError.value) void loadComments();
}

const formatSize = (size: number) => size >= 1024 ** 3 ? `${(size / 1024 ** 3).toFixed(1)} GB` : size >= 1024 ** 2 ? `${(size / 1024 ** 2).toFixed(1)} MB` : size >= 1024 ? `${(size / 1024).toFixed(1)} KB` : `${size} B`;
const downloadingFile = ref(0);
const downloadError = ref('');
let downloadRevision = 0;
async function downloadFile(file: LessonAttachment) {
  if (downloadingFile.value) return;
  // Open during the click to avoid popup blocking; storage requests never receive the session token.
  const tab = window.open('about:blank', '_blank');
  if (!tab) { downloadError.value = t('courseWatch.popupBlocked'); return; }
  tab.opener = null;
  const revision = ++downloadRevision;
  downloadingFile.value = file.id;
  downloadError.value = '';
  try {
    const result = await getCourseAttachment(file.id, true);
    const resourceUrl = safeSignedUrl(result.signed_url);
    const destination = resolveExternalWarningHref(
      router,
      resourceUrl,
      window.location.origin,
      storeProfile.profile.trustedExternalDomains,
    ) || resourceUrl;
    if (revision === downloadRevision) tab.location.replace(destination);
    else tab.close();
  } catch { tab.close(); if (revision === downloadRevision) downloadError.value = t('courseWatch.downloadError'); }
  finally { if (revision === downloadRevision) downloadingFile.value = 0; }
}

const comments = ref<CourseComment[]>([]);
const commentPage = ref(1);
const commentTotal = ref(0);
const commentLoading = ref(false);
const commentError = ref(false);
const commentsLoaded = ref(false);
const hasMoreComments = computed(() => !commentsLoaded.value || comments.value.length < commentTotal.value);
let commentsRevision = 0;
function resetComments() {
  commentsRevision++;
  comments.value = [];
  commentPage.value = 1;
  commentTotal.value = 0;
  commentLoading.value = false;
  commentError.value = false;
  commentsLoaded.value = false;
}
async function loadComments() {
  if (!course.value || commentLoading.value || !hasMoreComments.value) return;
  const revision = commentsRevision;
  commentLoading.value = true;
  commentError.value = false;
  try {
    const result = await getCourseComments({ id: course.value.id, page: commentPage.value, page_size: 20 });
    if (revision !== commentsRevision) return;
    comments.value.push(...(result.list || []));
    commentTotal.value = result.pager?.total_rows || 0;
    commentPage.value++;
    commentsLoaded.value = true;
  } catch { if (revision === commentsRevision) commentError.value = true; }
  finally { if (revision === commentsRevision) commentLoading.value = false; }
}
function reloadComments() { resetComments(); loadComments(); }

watch(courseId, loadCourse, { immediate: true });
watch(lesson, () => {
  if (!route.query.lesson && course.value?.id === courseId.value && lessons.value[0]) void router.replace(lessonLocation(lessons.value[0].id));
  selectedVideo.value = videos.value[0];
  videoRetried.value = false;
  loadVideo();
  downloadRevision++;
  downloadingFile.value = 0;
  downloadError.value = '';
});
watch(details, (root) => {
  window.clearTimeout(chosen); chosen = 0;
  window.removeEventListener('scroll', followScroll);
  if (root) { window.addEventListener('scroll', followScroll, { passive: true }); void nextTick(followScroll); }
});
watch(activeTab, (tab) => { if (tab === 'questions' && !commentsLoaded.value) loadComments(); });
onBeforeUnmount(() => { if (chosen) window.clearTimeout(chosen); window.removeEventListener?.('scroll', followScroll); courseRevision++; videoRevision.value++; commentsRevision++; downloadRevision++; });
</script>

<style>
.course-page { --edge: max(var(--gutter), calc(50vw - var(--appearance-max-width, var(--content-max)) / 2)); --bleed: calc(var(--edge) * -1); --bar-h: 64px; } .course-page.s-page { padding-bottom: 0; } .course-page > .s-topbar { position: relative; top: 0; }
/* Player and outline share the first screen: the picture runs to the edge of the window, the list stands beside it. */
.watch-top { --side: clamp(260px, 27vw, 400px); display: grid; grid-template-columns: minmax(0, 1fr) var(--side); gap: 0 clamp(20px, 2.4vw, 36px); margin-left: var(--bleed); } .watch-screen { min-width: 0; background: var(--label); } .player-stage { background: var(--label); view-transition-name: course-stage; } .player-stage .video-player-wrap { background: var(--label); }
.player-state { position: relative; aspect-ratio: 16 / 9; max-height: min(72vh, 800px); width: 100%; overflow: hidden; } .player-state .course-cover { height: 100%; aspect-ratio: auto; } .player-wait { position: absolute; inset: auto 0 0; height: 5px; overflow: hidden; background: var(--accent); } .player-wait::after { content: ''; position: absolute; inset: 0 70% 0 0; background: var(--label); animation: player-wait 1.4s var(--tide) infinite alternate; } @keyframes player-wait { to { transform: translateX(234%); } }
/* What the player has to say stands on a plane that bites into the cover. */
.player-note { position: absolute; bottom: 0; left: 0; display: grid; justify-items: start; gap: 10px; max-width: min(100%, calc(var(--edge) + 460px)); padding: 20px 32px 24px var(--edge); background: var(--accent); animation: s-unmask 800ms var(--tide) both; } .player-note h2 { font: 700 1.5rem / 1.25 var(--font-display); letter-spacing: -0.025em; } .player-note p { max-width: 34em; } .player-note .s-btn { margin-top: 8px; }
.video-options { display: flex; gap: 8px 28px; padding: 4px var(--edge); overflow-x: auto; background: var(--label); scrollbar-width: none; } .video-options button { flex: none; max-width: 320px; min-height: 48px; color: rgb(255 255 255 / 0.72); font: 600 1rem / 1.4 var(--font); } .video-options button:hover { color: #fff; } .video-options button span { display: block; padding: 2px 0 5px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 0% 3px no-repeat; transition: background-size 460ms var(--tide); } .video-options button[aria-pressed='true'] { color: #fff; } .video-options button[aria-pressed='true'] span { background-size: 100% 3px; } .video-options button:focus-visible { outline-color: var(--accent); outline-offset: -3px; }

.lesson-sidebar { display: flex; flex-direction: column; min-width: 0; min-height: 0; contain: size; } .playlist-heading { display: flex; align-items: center; min-height: 56px; margin-right: -10px; } .playlist-heading h2 { flex: 1; font: 650 1.1875rem / 1.4 var(--font-display); letter-spacing: -0.015em; } .playlist-heading span.num { margin-right: 6px; color: var(--label-2); font: 400 0.9375rem / 1.4 var(--font); } .playlist-scroll { flex: 0 1 auto; min-height: 0; } .outline-empty { padding-top: 16px; border-top: 1px solid var(--label); } .outline-empty, .empty-copy { color: var(--label-2); }
.watch-heading { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 8px 40px; padding: clamp(18px, 2vw, 28px) 0 clamp(8px, 1vw, 14px); } .watch-heading .course-title { flex: 1 1 520px; min-width: 0; font-weight: 750; letter-spacing: -0.035em; }
.watch-breadcrumb { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 22px; font: 400 1rem / 1.6 var(--font); } .watch-breadcrumb > * { min-width: 0; } .watch-breadcrumb .course-name { font-weight: 600; } .watch-breadcrumb > :not(.course-name) { color: var(--label-2); } .watch-breadcrumb a:not(.course-name):hover { text-decoration: underline; text-underline-offset: 4px; }
.watch-bar { position: sticky; z-index: 30; top: var(--nav-h); margin: 0 var(--bleed); padding: 0 var(--edge); background: var(--surface); } .watch-sections.course-tabs > button { min-height: var(--bar-h); font-size: 1rem; font-weight: 600; letter-spacing: 0; }

/* Below, one grid for everything: headings on the left, content on the right. */
.lesson-details { --cols: minmax(0, 4fr) minmax(0, 8fr); --gap: clamp(24px, 4vw, 64px); } .lesson-details [data-section] { scroll-margin-top: calc(var(--nav-h) + var(--bar-h)); }
.lesson-details h2 { font: 700 clamp(1.5rem, 1.35rem + 0.5vw, 1.75rem) / 1.25 var(--font-display); letter-spacing: -0.028em; }
.lesson-copy { display: grid; grid-template-columns: var(--cols); gap: 28px var(--gap); padding: clamp(24px, 2.4vw, 36px) 0 clamp(48px, 5vw, 80px); border-top: 1px solid var(--label); } .lesson-copy h2:not(:first-child) { font: 600 1rem / 1.75 var(--font); letter-spacing: 0; } .lesson-copy p { max-width: 42em; font-size: 1.0625rem; line-height: 1.7; white-space: pre-wrap; }
.watch-section { display: grid; grid-template-columns: var(--cols); gap: 20px var(--gap); padding: clamp(24px, 2.4vw, 36px) 0 clamp(56px, 6vw, 96px); border-top: 1px solid var(--label); } .watch-section .empty-copy { padding: 4px 0; }
.file-list { margin-top: -18px; } .file-list li { display: flex; align-items: center; gap: 24px; padding: 16px 0; border-bottom: 1px solid var(--line); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 460ms var(--ease-out), padding 460ms var(--ease-out); } .file-info { display: grid; flex: 1; min-width: 0; gap: 2px; } .file-info strong { font: 600 1.125rem / 1.4 var(--font); letter-spacing: -0.01em; } .file-info > span { color: var(--label-2); font: 400 0.9375rem / 1.4 var(--font); } .file-list .s-btn { flex: none; } .download-error { margin-bottom: 14px; } @media (hover: hover) { .file-list li:hover { padding-inline: 16px; background-size: 100% 100%; } }
.teacher-panel { display: grid; grid-template-columns: var(--cols); gap: 20px var(--gap); margin: 0 var(--bleed); padding: clamp(32px, 4vw, 64px) var(--edge); background: var(--accent); } .teacher-link { display: inline-flex; align-items: center; gap: 22px; color: var(--label); } .teacher-link strong, .teacher-link small { display: block; } .teacher-link strong { font: 750 clamp(1.75rem, 1.5rem + 1vw, 2.5rem) / 1.2 var(--font-display); letter-spacing: -0.03em; } .teacher-link small { margin-top: 2px; font: 400 1rem / 1.5 var(--font); } .teacher-link:hover strong { text-decoration: underline; text-decoration-thickness: 3px; text-underline-offset: 6px; } .teacher-row p { max-width: 38em; margin-top: 22px; font-size: 1.0625rem; line-height: 1.7; white-space: pre-wrap; }
.question-panel { padding-top: clamp(32px, 4vw, 64px); border-top: 0; } .question-head { align-self: start; } @media (min-width: 822px) { .question-head { position: sticky; top: calc(var(--nav-h) + var(--bar-h) + 24px); } } .review-notice { max-width: 24em; margin-top: 12px; color: var(--label-2); font: var(--text-callout); } .load-comments { padding-top: 20px; }

/* Phones: player, title, lessons, then the rest. */
@media (max-width: 821px) {
  .course-page.s-page { padding-bottom: calc(var(--tabbar-h) + var(--safe-b)); } .course-watch { display: flex; flex-direction: column; } .watch-top, .watch-screen { display: contents; } .player-stage, .video-options { margin: 0 var(--bleed); } .player-state { min-height: 240px; } .course-watch > * { min-width: 0; }
  .watch-heading { order: 1; padding: 18px 0 8px; } .watch-heading .course-title { flex-basis: 100%; } .lesson-sidebar { order: 2; contain: none; max-height: 440px; } .watch-bar { order: 3; position: relative; top: 0; margin-top: 20px; } .lesson-details { order: 4; }
  .lesson-copy, .watch-section, .teacher-panel { grid-template-columns: minmax(0, 1fr); } .lesson-copy { gap: 10px; } .lesson-copy h2:not(:first-child) { margin-top: 16px; } .file-list { margin-top: -8px; } .lesson-details [data-section] { scroll-margin-top: calc(56.25vw + 8px); }
}
/* On phones the picture stays on top while you read. */
@media (max-width: 821px) and (min-height: 520px) { .player-stage:has(.video-player-wrap) { position: sticky; z-index: 35; top: calc(var(--nav-h) + var(--safe-t)); } }
@media (max-width: 520px) { .file-list li { gap: 14px; } .file-list .s-btn { width: 44px; height: 44px; padding: 0; } .file-list .s-btn-body > span { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); } }
</style>

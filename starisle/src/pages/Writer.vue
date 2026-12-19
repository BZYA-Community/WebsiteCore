<script setup lang="ts">
import { curated, named } from '../service/operations'
import { computed, reactive, ref, onMounted, onBeforeUnmount, nextTick, watch, toRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  account,
  avatar,
  name,
  notify,
  state,
  storageError,
  t,
  prefersReducedMotion,
  type StoryDraft,
  type StoryAsset,
  type WorkDraft,
} from '../state'
import { maxCopy, toolGroups, mobileWorkTools, useWriting } from '../data/writing'
import { storySlots } from '../data/markdown'
import { accepted, abandon, stage, saveFiles, readAsset, type FileKind } from '../data/attachments'
import { dateKey } from '../data/study'
import { excerpt } from '../data/feed'
import { warnOnUnload } from '../data/unsaved'
import StoryOptions from '../components/StoryOptions.vue'
import RichText from '../components/RichText.vue'
import WorkLinkFields from '../components/WorkLinkFields.vue'
import WorkLinks from '../components/WorkLinks.vue'
import { githubRepository, safeLink, workTypes, subjects } from '../data/projects'
import { connected } from '../service/env'
import { submitPublication } from '../service/submit'
import { problem, me } from '../service/client'
import { courses } from '../data/courses'

const router = useRouter()
const route = useRoute()
const owner = account.value
const isWork = route.name === 'new-work'
const saved = isWork ? owner.workDraft : owner.articleDraft
const common = {
  title: saved?.title || '',
  body: saved?.body || '',
  tags: [...(saved?.tags || [])],
  assets: [...(saved?.assets || [])],
  summary: saved?.summary || '',
}
const draft = reactive<StoryDraft | WorkDraft>(
  isWork
    ? {
        ...common,
        type: owner.workDraft?.type ?? (route.query.type === 'paper' ? 'paper' : 'project'),
        creatorRole: owner.workDraft?.creatorRole || 'first',
        invites: (owner.workDraft?.invites || []).map((x) => ({ ...x })),
        github: owner.workDraft?.github || '',
        url: owner.workDraft?.url || '',
        subject: owner.workDraft?.subject || 0,
        courseId:
          owner.workDraft?.courseId ?? courses.find((c) => c.id === Number(route.query.course))?.id ?? 0,
      }
    : { ...common, category: owner.articleDraft?.category || (curated('article')?.[0]?.code ?? 'note') },
)
const work = 'type' in draft ? draft : undefined
const paperMode = computed(() => work?.type === 'paper')
const workKinds = ['project', 'paper'] as const
const workFields = ref<InstanceType<typeof WorkLinkFields>>()
const titleLabel = computed(() =>
  !work
    ? t('文章标题', 'Title')
    : paperMode.value
      ? t('论文标题', 'Paper title')
      : t('项目名称', 'Project name'),
)
const prompt = computed(() =>
  !work
    ? t('请输入正文…', 'Start writing…')
    : paperMode.value
      ? t(
          '介绍研究问题、方法和结论，或附上论文原文…',
          'Describe your question, methods and findings, or attach your paper…',
        )
      : t('介绍你的项目、实现过程和成果…', 'Describe what you built, how it works and what you learned…'),
)
function setTitle(event: Event) {
  const el = event.currentTarget as HTMLTextAreaElement
  const next = el.value.replace(/[\r\n]+/g, ' ')
  if (next !== el.value) el.value = next
  draft.title = next
}
const title = ref<HTMLTextAreaElement>()
const copy = ref<HTMLTextAreaElement>()
const paper = ref<HTMLElement>()
const sidebar = ref<InstanceType<typeof StoryOptions>>()
const picker = ref<HTMLInputElement>()
const tools = ref<HTMLElement>()
const overflowTools = ref(false)
const atFirst = ref(true),
  atLast = ref(false)
function measureTools() {
  const bar = tools.value
  if (!bar?.parentElement) return
  overflowTools.value = bar.scrollWidth > bar.parentElement.clientWidth + 1
  atFirst.value = bar.scrollLeft <= 1
  atLast.value = bar.scrollLeft + bar.clientWidth >= bar.scrollWidth - 1
}
function pageTools(direction: number) {
  const bar = tools.value
  if (bar)
    bar.scrollBy({
      left: direction * bar.clientWidth * 0.82,
      behavior: prefersReducedMotion() ? 'auto' : 'smooth',
    })
}
const preview = ref(false)
const uploading = ref(false)
const dragging = ref(false)
const publishing = ref(false)
const updated = ref(saved?.updated || 0)
const size = window.matchMedia('(max-width:840px)')
const compact = ref(size.matches)
const toolbar = computed(() => (work && compact.value ? mobileWorkTools : toolGroups))
const panel = ref(!compact.value)
const writing = useWriting(toRef(draft, 'body'), copy)
const length = computed(() => Array.from(draft.body.replace(/\s+/gu, '')).length)
const valid = computed(
  () =>
    !!draft.title.trim() &&
    !!(draft.body.trim() || work?.summary?.trim() || work?.github.trim() || work?.url.trim()) &&
    !uploading.value &&
    !publishing.value &&
    !storageError.value,
)
const hasDraft = computed(
  () =>
    !!(
      draft.title ||
      draft.body ||
      draft.tags?.length ||
      draft.summary ||
      ('type' in draft
        ? draft.invites?.length ||
          draft.creatorRole !== 'first' ||
          draft.github ||
          draft.url ||
          draft.subject ||
          draft.courseId ||
          draft.type === 'paper'
        : draft.category !== 'note')
    ),
)
const time = computed(() =>
  updated.value
    ? new Date(updated.value).toLocaleTimeString(state.lang === 'zh' ? 'zh-CN' : 'en-GB', {
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
      })
    : '',
)
const legacyLimit = Math.max(100, draft.title.length)
const previewSlots = computed(() => (preview.value ? storySlots(draft.body) : new Set<number>()))
// Follow the order of the Markdown, so moving a photo above the others also changes the cover.
function linkedAssets(slots: Set<number>) {
  const bySlot = new Map(draft.assets?.map((a) => [a.slot, a]))
  return Array.from(slots).flatMap((slot) => bySlot.get(slot) ?? [])
}
const visibleAssets = computed(() => linkedAssets(previewSlots.value))
let nextSlot = Math.max(0, ...(draft.assets || []).map((a) => a.slot)) + 1
let alive = true
let pickerKind: FileKind | 'import' = 'image'
let priorScroll = 0
function resize() {
  if (preview.value || (compact.value && panel.value) || CSS.supports('field-sizing: content')) return
  for (const el of [title.value, copy.value]) {
    if (!el) continue
    el.style.height = 'auto'
    el.style.height = el.scrollHeight + 'px'
  }
}
function device() {
  compact.value = size.matches
  panel.value = !size.matches
}
function togglePanel() {
  panel.value = !panel.value
}
function editTags() {
  panel.value = true
  nextTick(() => sidebar.value?.openTags())
}
function jump(position: number, end?: number) {
  if (compact.value) panel.value = false
  preview.value = false
  writing.select(position, end)
}
function reinsert(asset: StoryAsset) {
  if (uploading.value || publishing.value) return
  if (compact.value) panel.value = false
  preview.value = false
  // Preserve a selection made by locating another file.
  const position = copy.value?.selectionEnd ?? draft.body.length
  copy.value?.setSelectionRange(position, position)
  writing.insertAssets([asset])
}
function togglePreview() {
  if (!preview.value && !validLinks()) return
  if (paper.value) priorScroll = preview.value ? priorScroll : paper.value.scrollTop
  preview.value = !preview.value
  if (compact.value) panel.value = false
  nextTick(() => {
    resize()
    if (paper.value) paper.value.scrollTop = preview.value ? 0 : priorScroll
  })
}
function validLinks() {
  if (!work || workFields.value?.commit()) return true
  if (compact.value) panel.value = false
  return false
}
function esc() {
  if (compact.value && panel.value) panel.value = false
  else if (preview.value) togglePreview()
}
function record() {
  if (publishing.value) return
  updated.value = hasDraft.value ? Date.now() : 0
  const snapshot = {
    ...draft,
    tags: [...(draft.tags || [])],
    assets: draft.assets?.map((a) => ({ ...a })),
    updated: updated.value,
  }
  if ('type' in snapshot) owner.workDraft = hasDraft.value ? snapshot : undefined
  else owner.articleDraft = hasDraft.value ? snapshot : undefined
}
watch(draft, record)
watch([() => draft.title, () => draft.body, preview, panel], resize, { flush: 'post' })
warnOnUnload(() => uploading.value || (storageError.value && hasDraft.value))
let observer: ResizeObserver | undefined
onMounted(() => {
  size.addEventListener('change', device)
  observer = new ResizeObserver(() => {
    resize()
    measureTools()
  })
  if (paper.value) observer.observe(paper.value)
  if (tools.value) observer.observe(tools.value)
  if (tools.value?.parentElement) observer.observe(tools.value.parentElement)
  measureTools()
  resize()
})
onBeforeUnmount(() => {
  alive = false
  observer?.disconnect()
  size.removeEventListener('change', device)
})
function saveText() {
  if (!draft.title && !draft.body) return
  const link = document.createElement('a')
  link.href = URL.createObjectURL(
    new Blob([(draft.title ? '# ' + draft.title + '\n\n' : '') + draft.body], {
      type: 'text/markdown;charset=utf-8',
    }),
  )
  link.download =
    (draft.title
      .trim()
      .slice(0, 72)
      .replace(/[\\/:*?"<>|]/g, '_') || 'Starisle') + '.md'
  link.click()
  window.setTimeout(() => URL.revokeObjectURL(link.href), 2500)
  if (draft.assets?.length)
    notify(
      t('已导出 Markdown 文字，附件仍保存在本机。', 'Markdown exported. Attachments stay on this device.'),
    )
}
function importFile(kind: typeof pickerKind) {
  if (!picker.value || uploading.value) return
  pickerKind = kind
  picker.value.multiple = kind !== 'import'
  picker.value.accept = kind === 'import' ? '.md,.markdown,.txt' : accepted[kind]
  picker.value.click()
}
function fileKind(file: File): FileKind {
  if (file.type.startsWith('image/')) return 'image'
  if (file.type.startsWith('video/')) return 'video'
  return 'file'
}
async function loadFiles(files: File[], kind: typeof pickerKind | 'auto') {
  if (!files.length || uploading.value || publishing.value || preview.value) return
  uploading.value = true
  const pending: StoryAsset[] = []
  try {
    if (kind === 'import') {
      const file = files[0]
      if (!/\.(md|markdown|txt)$/i.test(file.name) || file.size > maxCopy * 4)
        throw Error(
          t(
            '请导入 8 万字符以内的 Markdown 或文本文件。',
            'Import Markdown or text up to 80,000 characters.',
          ),
        )
      const text = (await file.text()).replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n')
      if (!alive) return
      if (!text.trim() || text.length > maxCopy)
        throw Error(t('文件为空或超过 8 万字符。', 'The file is empty or exceeds 80,000 characters.'))
      const heading = !draft.title && !draft.body && text.match(/^#\s+([^\n]{1,100})\n+/)
      if (heading) draft.title = heading[1].trim()
      writing.insert((draft.body ? '\n\n' : '') + (heading ? text.slice(heading[0].length) : text))
    } else {
      for (const file of files) {
        const format = kind === 'auto' ? fileKind(file) : kind
        const asset = await stage(file, format)
        pending.push({ ...asset, kind: format, slot: nextSlot + pending.length })
        if (!alive) return
      }
      await saveFiles(pending)
      if (!alive) return
      if (writing.insertAssets(pending)) {
        nextSlot += pending.length
        draft.assets = [...(draft.assets || []), ...pending]
      }
    }
  } catch (error) {
    if (alive)
      notify(
        error instanceof Error && !(error instanceof DOMException)
          ? error.message
          : t('附件保存失败，请检查浏览器空间。', 'Could not save this file. Check browser storage.'),
      )
  } finally {
    pending.forEach((asset) => abandon(asset.id))
    uploading.value = false
    if (picker.value) picker.value.value = ''
  }
}
function paste(ev: ClipboardEvent) {
  const files = Array.from(ev.clipboardData?.files || [])
  if (!files.length) return
  ev.preventDefault()
  void loadFiles(files, 'auto')
}
function drag(ev: DragEvent) {
  if (!ev.dataTransfer?.types.includes('Files')) return
  ev.preventDefault()
  dragging.value = !preview.value && !uploading.value && !publishing.value
  ev.dataTransfer.dropEffect = dragging.value ? 'copy' : 'none'
}
function drop(ev: DragEvent) {
  dragging.value = false
  if (!ev.dataTransfer?.files.length) return
  ev.preventDefault()
  void loadFiles(Array.from(ev.dataTransfer.files), 'auto')
}
function disabled(key: string) {
  if (key === 'export') return !draft.title && !draft.body
  if (preview.value || uploading.value) return true
  return (key === 'undo' && !writing.canUndo.value) || (key === 'redo' && !writing.canRedo.value)
}
function tool(key: string) {
  if (compact.value && key !== 'export') panel.value = false
  if (key === 'export') saveText()
  else if (key === 'import' || key === 'image' || key === 'file' || key === 'video') importFile(key)
  else writing.apply(key)
}
function shortcuts(ev: KeyboardEvent) {
  if (!ev.isComposing && (ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === 's') {
    ev.preventDefault()
    record()
    if (!storageError.value && hasDraft.value) notify(t('草稿已保存到本机', 'Draft saved on this device'))
  }
}
async function publish() {
  if (!valid.value || !state.role || account.value !== owner || !validLinks()) return
  if (!sidebar.value?.commit()) {
    editTags()
    return
  }
  const body = draft.body.replace(/^(?:[ \t]*\r?\n)+/, '').trimEnd()
  const slots = storySlots(body)
  const assets = linkedAssets(slots)
  if (slots.size !== assets.length) {
    notify(
      t(
        '有附件未插入，请补充对应文件或移除失效引用。',
        'Insert the missing attachment or remove its reference.',
      ),
    )
    return
  }
  publishing.value = true
  // Draft text and file blobs live in separate browser stores. A restored draft can outlive a file.
  for (const asset of assets) {
    const file = await readAsset(asset.id).catch(() => undefined)
    if (!alive) return
    if (!file || file.size !== asset.size) {
      publishing.value = false
      record()
      notify(
        t('请重新上传文件或删除正文中的引用。', 'Reattach the file or remove its reference.') +
          ' ' +
          asset.name,
      )
      return
    }
  }
  const id = crypto.randomUUID()
  const github = githubRepository(work?.github)
  const external = safeLink(work?.url.trim() || '')
  const intro =
    draft.summary?.trim() ||
    excerpt(body.replace(/!\[[^\]]*\]\(#asset-\d+\)/g, '')).slice(0, 145) ||
    (github && new URL(github).pathname.slice(1)) ||
    assets[0]?.name ||
    (external && external.slice(8).split(/[?#]/)[0].slice(0, 145)) ||
    draft.title.trim()
  const publication = {
    id,
    title: draft.title.trim(),
    body,
    tags: [...(draft.tags || [])],
    assets,
    date: dateKey(),
    created: Date.now(),
    shared: true,
  }
  if (connected) {
    try {
      await submitPublication(draft, body, intro, assets, github || '', external || '')
      if (work) owner.workDraft = undefined
      else owner.articleDraft = undefined
      await nextTick()
      notify(t('投稿已提交，可在我的投稿查看审核进度。', 'Submitted. Track the review in your submissions.'))
      await router.replace('/profile?tab=submissions')
    } catch (e) {
      publishing.value = false
      record()
      notify(problem(e))
    }
    return
  }
  if ('type' in draft) {
    owner.works.unshift({
      ...publication,
      type: draft.type,
      url: external,
      github: github || undefined,
      creatorRole: draft.creatorRole,
      invites: draft.invites,
      summary: intro,
      autoSummary: !draft.summary?.trim(),
      subject: draft.subject,
      courseId: draft.courseId || undefined,
    })
    owner.workDraft = undefined
  } else {
    owner.blogs.unshift({ ...publication, intro, category: draft.category })
    owner.articleDraft = undefined
  }
  await nextTick()
  if (storageError.value) {
    if (work) owner.works = owner.works.filter((w) => w.id !== id)
    else owner.blogs = owner.blogs.filter((b) => b.id !== id)
    publishing.value = false
    record()
    return
  }
  notify(
    work
      ? t('已发布到本机作品集和动态', 'Shared in the local portfolio and feed')
      : t('已发布到本机专栏和动态', 'Shared in local stories and feed'),
  )
  await router.replace((work ? '/projects/' : '/columns/') + id)
}
</script>
<template>
  <main
    class="writer"
    :inert="publishing"
    :aria-busy="uploading || publishing"
    :class="{ 'with-side': panel, 'is-preview': preview, 'work-writer': work }"
    @keydown="shortcuts"
    @keydown.esc="esc"
  >
    <header class="writer-top">
      <div class="writer-frame spread">
        <div class="row">
          <Brand />
          <h1>{{ work ? t('发布作品', 'Share work') : t('写文章', 'Write a story') }}</h1>
        </div>
        <div class="row top-tools">
          <span v-if="storageError" class="save-error">{{ t('未能保存', 'Not saved') }}</span>
          <span v-else-if="uploading" class="row"
            ><i class="spinner" />{{ t('读取附件…', 'Attaching…') }}</span
          >
          <span class="draft-state" v-else-if="hasDraft && updated"
            ><Icon name="check-circle" />{{ t('本机草稿已保存', 'Saved locally') }}
            <time>{{ time }}</time></span
          >
          <span class="draft-state" v-else>{{
            t('草稿自动保存到本机', 'Drafts autosave on this device')
          }}</span>
          <router-link class="text-link back-stories" :to="work ? '/projects' : '/columns'"
            ><Icon name="arrow-left" />{{
              work ? t('返回项目', 'Projects') : t('返回专栏', 'Stories')
            }}</router-link
          >
          <router-link to="/profile" class="writer-avatar" :aria-label="name"
            ><Art set="people" :index="connected ? me.avatar : avatar" :label="name"
          /></router-link>
        </div>
      </div>
    </header>
    <div class="writer-ribbon">
      <button
        v-if="overflowTools"
        class="pan-tools"
        :disabled="atFirst"
        :aria-label="t('上一组工具', 'Previous tools')"
        @click="pageTools(-1)"
      >
        <Icon name="caret-left" />
      </button>
      <div
        class="all-tools"
        ref="tools"
        @scroll="measureTools"
        role="group"
        :aria-label="t('编辑工具栏', 'Editor tools')"
      >
        <div class="tool-group" v-for="(group, i) in toolbar" :key="i">
          <button
            type="button"
            v-for="[key, icon, label] in group"
            :key="key"
            :data-key="key"
            :disabled="disabled(key)"
            :title="
              key === 'export'
                ? t('导出 Markdown 文本', 'Export Markdown text')
                : key === 'import'
                  ? t('插入 Markdown 或文本文件', 'Insert Markdown or text')
                  : t(label)
            "
            @mousedown.prevent
            @click="tool(key)"
          >
            <Icon :name="icon" /><span>{{ t(label) }}</span>
          </button>
        </div>
      </div>
      <button
        v-if="overflowTools"
        class="pan-tools next-tools"
        :disabled="atLast"
        :aria-label="t('下一组工具', 'More tools')"
        @click="pageTools(1)"
      >
        <Icon name="caret-right" />
      </button>
      <input
        ref="picker"
        type="file"
        :aria-label="t('插入附件', 'Insert attachment')"
        hidden
        @change="loadFiles(Array.from(picker?.files || []), pickerKind)"
      />
    </div>
    <div class="write-shell writer-frame">
      <div
        class="paper-scroll"
        ref="paper"
        v-show="!compact || !panel"
        :class="{ 'is-dragging': dragging }"
        @dragover="drag"
        @dragleave.self="dragging = false"
        @drop="drop"
      >
        <div v-if="dragging" class="drop-prompt">
          <Icon name="upload-simple" />{{ t('松开鼠标，插入到正文', 'Drop to insert files') }}
        </div>
        <article class="write-paper">
          <div class="edit-surface" v-show="!preview">
            <div class="kind-row" v-if="work">
              <div class="work-kind" role="group" :aria-label="t('作品类型', 'Work type')">
                <button
                  type="button"
                  v-for="kind of workKinds"
                  :key="kind"
                  :data-kind="kind"
                  :aria-pressed="work.type === kind"
                  @click="work.type = kind"
                >
                  <Icon :name="kind === 'paper' ? 'file-text' : 'cube'" />{{ t(workTypes[kind]) }}
                </button>
              </div>
              <button v-if="compact" class="mobile-tags" @click="editTags">
                <Icon name="tag" />{{
                  draft.tags?.length
                    ? t(
                        draft.tags.length + ' 个标签',
                        draft.tags.length === 1 ? '1 tag' : draft.tags.length + ' tags',
                      )
                    : t('添加标签', 'Add tags')
                }}
              </button>
            </div>
            <div class="headline">
              <textarea
                ref="title"
                :value="draft.title"
                :aria-label="titleLabel"
                class="write-title"
                rows="1"
                :maxlength="legacyLimit"
                :placeholder="
                  work ? t('请输入' + titleLabel, titleLabel) : t('请输入标题', 'Give your story a title')
                "
                @keydown.enter="!$event.isComposing && ($event.preventDefault(), copy?.focus())"
                @input="setTitle"
              ></textarea>
              <span :class="{ 'at-limit': draft.title.length === legacyLimit }"
                >{{ draft.title.length }} / {{ legacyLimit }}</span
              >
            </div>
            <WorkLinkFields v-if="work" ref="workFields" :draft="work" />
            <button v-if="compact && !work" class="mobile-tags" @click="editTags">
              <Icon name="tag" />{{
                draft.tags?.length ? draft.tags.map((v) => '#' + v).join('  ') : t('添加标签', 'Add tags')
              }}
            </button>
            <textarea
              ref="copy"
              class="write-body"
              :value="draft.body"
              :aria-label="work ? t('正文', 'Description') : t('正文', 'Story')"
              :placeholder="prompt"
              :maxlength="maxCopy"
              :readOnly="uploading || publishing"
              rows="1"
              @keydown="writing.shortcut"
              @beforeinput="writing.beforeInput"
              @input="writing.sync"
              @compositionstart="writing.composition(true)"
              @compositionend="writing.composition(false)"
              @paste="paste"
            ></textarea>
          </div>
          <div v-if="preview" class="draft-preview story">
            <div v-if="work" class="row preview-type">
              <span class="tag blue">{{ t(workTypes[work.type]) }}</span>
              <span v-if="work.subject" class="muted">{{
                t(named('subject', work.subject, subjects[work.subject]))
              }}</span>
            </div>
            <h2>
              {{ draft.title.trim() || (work ? t('未命名作品', 'Untitled') : t('未命名文章', 'Untitled')) }}
            </h2>
            <div class="byline">
              <PersonLink
                ><Art set="people" :index="connected ? me.avatar : avatar" :label="name" />{{
                  name
                }}</PersonLink
              ><i class="dot" />{{ work ? t('作品预览', 'Preview') : t('文章预览', 'Preview') }}
            </div>
            <div v-if="draft.tags?.length" class="story-tags row">
              <span v-for="tag of draft.tags" :key="tag">#{{ tag }}</span>
            </div>
            <p
              v-if="work?.summary?.trim() && work.summary.trim() !== draft.body.trim()"
              class="project-abstract"
            >
              {{ work.summary.trim() }}
            </p>
            <div class="actions preview-links" v-if="work && (work.url.trim() || work.github.trim())">
              <WorkLinks :work="work" />
            </div>
            <RichText v-if="draft.body.trim()" :body="draft.body" :assets="visibleAssets" />
            <p class="muted" v-else-if="!work || !valid">
              {{ t('还没有正文。', 'Nothing to preview yet.') }}
            </p>
          </div>
        </article>
      </div>
      <StoryOptions
        ref="sidebar"
        v-show="panel"
        :draft="draft"
        @jump="jump"
        @insert="reinsert"
        @close="panel = false"
      />
    </div>
    <footer class="writer-bottom">
      <div class="writer-frame spread">
        <div class="row draft-count">
          <span>{{ t('字数 ' + length.toLocaleString(), length.toLocaleString() + ' chars') }}</span>
          <span class="format-name"><Icon name="file-md" />Markdown</span>
          <span
            class="mobile-draft"
            v-if="hasDraft && updated && !storageError"
            :aria-label="t('本机草稿已保存', 'Saved locally')"
            ><Icon name="check-circle" /> {{ time }}</span
          >
        </div>
        <div class="row publish-row">
          <button class="panel-toggle" :aria-pressed="panel" @click="togglePanel">
            <Icon name="sidebar-simple" />{{
              compact && panel ? t('返回正文', 'Back') : t('发布设置', 'Settings')
            }}
          </button>
          <button class="btn border preview-toggle" :disabled="uploading" @click="togglePreview">
            <Icon :name="preview ? 'pencil-simple' : 'eye'" />{{
              preview ? t('编辑', 'Edit') : t('预览', 'Preview')
            }}
          </button>
          <button
            class="btn primary publish-story"
            :class="{ 'publish-work': work }"
            :disabled="!valid"
            @click="publish"
          >
            {{
              connected
                ? t('提交审核', 'Submit for review')
                : !work
                  ? t('发布', 'Publish')
                  : paperMode
                    ? t('发布论文', 'Publish')
                    : t('发布项目', 'Publish')
            }}
          </button>
        </div>
      </div>
    </footer>
  </main>
</template>
<style scoped>
.writer {
  --frame: 1210px;
  --gutter: clamp(16px, 4vw, 56px);
  --card-pad: clamp(24px, 3.4vw, 52px);
  height: 100dvh;
  display: grid;
  grid-template-rows: auto auto minmax(0, 1fr) auto;
  grid-template-columns: minmax(0, 1fr);
  background: #f5f6f8;
}
.writer-frame {
  width: min(calc(100% - 2 * var(--gutter)), var(--frame));
  margin: 0 auto;
}
.writer-top,
.writer-ribbon,
.writer-bottom {
  background: #fff;
}
.writer-top {
  border-bottom: 1px solid var(--edge);
}
.writer-top .writer-frame {
  height: 64px;
  flex-wrap: nowrap;
}
.writer-top h1 {
  padding-left: 20px;
  border-left: 1px solid #dfe3e8;
  margin-left: 10px;
  font-size: 18px;
  font-weight: 640;
}
.writer-top :deep(.brand .mark) {
  font-size: 34px;
}
.writer-top :deep(.brand .word) {
  height: 22px;
}
.writer-top :deep(.brand span) {
  font-size: 18px;
}
.top-tools {
  font-size: 13px;
  gap: 23px;
}
.back-stories {
  font-size: 14px;
}
.writer-avatar {
  --face: 34px;
  display: flex;
}
.draft-state,
.save-error,
.mobile-draft {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.save-error {
  color: #983d34;
}
.draft-state .icon,
.mobile-draft .icon {
  color: #327164;
  font-size: 17px;
}
.writer-ribbon {
  display: flex;
  align-items: stretch;
  min-width: 0;
  border-bottom: 1px solid #e3e6ea;
  box-shadow: 0 2px 8px #23395504;
  z-index: 1;
}
.pan-tools {
  width: 32px;
  min-width: 31px;
  display: grid;
  place-items: center;
  flex: none;
  font-size: 14px;
  color: var(--action);
  border-right: 1px solid var(--edge);
  background: linear-gradient(90deg, #fff, #f7f9fc);
}
.next-tools {
  border-left: 1px solid var(--edge);
  border-right: none;
  background: linear-gradient(270deg, #fff, #f7f9fc);
}
.pan-tools:disabled {
  opacity: 0.28;
}
.pan-tools:focus-visible {
  outline-offset: -4px;
}
.all-tools {
  display: flex;
  min-width: 0;
  scrollbar-width: none;
  width: fit-content;
  max-width: 100%;
  margin: auto;
  overflow-x: auto;
  align-items: center;
  padding: 7px 12px;
  overscroll-behavior-x: contain;
}
.tool-group {
  display: flex;
  gap: clamp(0px, 0.36vw, 8px);
  align-items: center;
  flex: none;
}
.tool-group + .tool-group::before {
  content: '';
  height: 27px;
  width: 1px;
  background: var(--edge);
  margin: 0 clamp(5px, 0.78vw, 15px);
}
.tool-group button {
  border-radius: 6px;
  min-width: clamp(39px, 3.65vw, 55px);
  height: 52px;
  padding: 3px 4px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  color: #313a46;
  font-weight: 490;
  line-height: 1.3;
}
.tool-group .icon {
  font-size: 22px;
}
.tool-group button:not(:disabled):hover,
.tool-group button:focus-visible {
  background: var(--accent);
  color: var(--action);
}
.write-shell {
  display: grid;
  gap: 14px;
  grid-template-columns: minmax(0, 880px);
  justify-content: center;
  min-height: 0;
  margin: 16px auto;
}
.with-side .write-shell {
  grid-template-columns: minmax(0, 1fr) clamp(270px, 24vw, 314px);
}
.paper-scroll {
  min-width: 0;
  overflow: auto;
  scrollbar-width: thin;
  border: 1px solid var(--edge);
  border-radius: 5px;
  background: white;
  overscroll-behavior: contain;
}
.paper-scroll.is-dragging {
  outline: 2px dashed var(--link);
  outline-offset: -4px;
}
.is-dragging .write-paper {
  pointer-events: none;
}
.drop-prompt {
  pointer-events: none;
  position: sticky;
  top: 0;
  z-index: 2;
  height: 0;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  padding: 25px 0;
  margin-bottom: -50px;
  color: var(--link);
  font-size: 15px;
  font-weight: 580;
  background: var(--accent);
}
.write-paper {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  padding: 30px var(--card-pad) 20px;
}
.edit-surface {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.work-writer .edit-surface {
  container: editor / inline-size;
}
.kind-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}
.work-kind {
  display: inline-flex;
  align-items: center;
  padding: 3px;
  border-radius: 9px;
  background: #f0f2f5;
  gap: 3px;
}
.work-kind button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 17px;
  font-size: 14px;
  color: var(--muted);
  font-weight: 540;
  border-radius: 7px;
}
.work-kind button:hover {
  color: var(--ink);
}
.work-kind button[aria-pressed='true'] {
  background: white;
  box-shadow:
    0 1px 4px #293b531c,
    0 0 0 1px #293b5309;
  color: var(--action);
  font-weight: 660;
}
.work-kind .icon {
  font-size: 16px;
}
.preview-type {
  margin-bottom: 14px;
}
.preview-links {
  margin-block: 12px 24px;
}
.work-writer .headline {
  border: 0;
  padding-bottom: 0;
}
.work-writer .write-body {
  border-top: 1px solid var(--edge);
  padding-top: 22px;
  margin-top: 22px;
}
.headline {
  display: flex;
  align-items: center;
  gap: 15px;
  border-bottom: 1px solid var(--edge);
  padding-bottom: 22px;
}
.headline span {
  color: var(--muted);
  font-size: 13px;
  flex: none;
  font-variant-numeric: tabular-nums;
}
.headline span.at-limit {
  color: #96491a;
}
.write-paper textarea {
  display: block;
  width: 100%;
  padding: 0;
  border: none;
  outline: none;
  resize: none;
  overflow: hidden;
  border-radius: 0;
  background: none;
}
@supports (field-sizing: content) {
  .write-paper textarea {
    field-sizing: content;
    min-width: 0;
    min-height: 1lh;
  }
  .write-paper .write-body {
    min-height: 240px;
    flex-basis: auto;
  }
}
.write-paper textarea:focus-visible {
  box-shadow: none;
}
.write-paper textarea::placeholder {
  color: #788597;
  opacity: 0.87;
}
.write-paper .write-title,
.draft-preview > h2 {
  font-size: clamp(29px, 2.65vw, 40px);
  line-height: 1.43;
  letter-spacing: -0.023em;
  font-weight: 710;
  overflow-wrap: anywhere;
}
.write-body {
  margin-top: 27px;
  font-size: 17px;
  line-height: 1.94;
  min-height: 240px;
  flex-grow: 1;
  flex-shrink: 0;
}
.draft-preview {
  width: 100%;
  margin: 0 auto;
  overflow-wrap: anywhere;
}
.draft-preview .byline {
  margin-bottom: 28px;
}
.draft-preview .prose {
  font-size: 17px;
  line-height: 1.9;
}
.writer-bottom {
  border-top: 1px solid var(--edge);
  padding-bottom: env(safe-area-inset-bottom);
}
.writer-bottom .writer-frame {
  height: 68px;
  flex-wrap: nowrap;
}
.draft-count,
.panel-toggle {
  font-size: 14px;
  font-weight: 470;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.format-name,
.panel-toggle,
.mobile-tags {
  display: flex;
  align-items: center;
  gap: 7px;
}
.format-name {
  border-left: 1px solid var(--edge);
  padding-left: 15px;
  margin-left: 5px;
}
.format-name .icon,
.panel-toggle .icon {
  font-size: 18px;
}
.panel-toggle {
  padding: 8px 10px;
  margin-right: 6px;
  font-size: 14px;
  font-weight: 570;
}
.panel-toggle[aria-pressed='true'],
.panel-toggle:hover,
.mobile-tags {
  color: var(--link);
}
.publish-row .btn {
  min-width: 100px;
  border-radius: 7px;
  font-size: 15px;
}
.publish-story:disabled {
  opacity: 1;
  color: #667483;
  background: #e6ebf0;
  box-shadow: none;
}
.mobile-draft,
.mobile-tags {
  display: none;
}
@media (max-width: 1120px) {
  .writer {
    --gutter: 24px;
  }
  .tool-group {
    gap: 1px;
  }
  .tool-group + .tool-group::before {
    margin: 0 6px;
  }
  .tool-group button {
    min-width: 40px;
  }
}
@media (max-width: 840px) {
  .work-kind button {
    padding: 6px 12px;
    gap: 5px;
  }
  .kind-row .mobile-tags {
    align-self: center;
    padding: 8px 0;
  }
  .kind-row {
    margin-bottom: 15px;
  }
  .work-writer .write-body {
    margin-top: 16px;
    padding-top: 16px;
  }
  .writer {
    --gutter: 18px;
  }
  .draft-state {
    display: none;
  }
  .mobile-draft {
    display: inline-flex;
  }
  .writer-top .writer-frame {
    height: 55px;
  }
  .top-tools {
    gap: 12px;
  }
  .writer-top :deep(.brand span) {
    display: none;
  }
  .writer-top h1 {
    font-size: 16px;
    margin-left: 3px;
    padding-left: 13px;
  }
  .write-shell.writer-frame {
    width: 100%;
    margin: 0;
    grid-template-columns: minmax(0, 1fr);
  }
  .paper-scroll {
    border: none;
    border-radius: 0;
  }
  .write-paper {
    padding: 25px 6vw 18px;
  }
  .writer-top :deep(.brand .mark) {
    font-size: 30px;
  }
  .writer-top :deep(.brand .word) {
    height: 20px;
  }
  .tool-group button {
    height: 45px;
    min-width: 42px;
    font-size: 11.5px;
  }
  .tool-group .icon {
    font-size: 20px;
  }
  .all-tools {
    padding: 6px 6px;
  }
  .writer-bottom .writer-frame {
    height: 60px;
  }
  .writer-bottom .btn {
    min-width: 0;
    font-size: 14px;
    padding: 0 16px;
    min-height: 38px;
  }
  .headline {
    padding-bottom: 16px;
  }
  .write-paper .write-title,
  .draft-preview > h2 {
    font-size: 26px;
  }
  .write-body {
    margin-top: 18px;
    font-size: 16px;
  }
  .mobile-tags {
    display: flex;
    align-self: flex-start;
    color: var(--link);
    text-align: left;
    padding: 12px 0 4px;
    font-size: 13px;
    line-height: 1.65;
    overflow-wrap: anywhere;
  }
  .mobile-tags .icon {
    flex: none;
  }
  .format-name {
    display: none;
  }
}
@media (max-width: 590px) {
  .writer {
    --gutter: 15px;
  }
  .writer-top :deep(.brand .word) {
    display: none;
  }
  .writer-top :deep(.brand) {
    gap: 0;
  }
  .writer-top h1 {
    padding-left: 0;
    border: none;
    margin-left: 0;
  }
  .writer-avatar {
    --face: 29px;
  }
  .back-stories {
    font-size: 13px;
    gap: 4px;
  }
  .writer-bottom .writer-frame {
    gap: 6px;
  }
  .writer-bottom .row {
    gap: 8px;
  }
  .writer-bottom .draft-count {
    font-size: 12px;
    flex-direction: column;
    gap: 1px;
    align-items: start;
  }
  .writer-bottom .draft-count > span {
    white-space: nowrap;
  }
  .writer-bottom .draft-count .mobile-draft {
    font-size: 11px;
    gap: 3px;
  }
  .mobile-draft .icon {
    font-size: 13px;
  }
  .writer-bottom .panel-toggle {
    font-size: 13px;
    padding: 8px 2px;
    gap: 5px;
    margin-right: 3px;
  }
  .preview-toggle .icon {
    display: none;
  }
  .writer-bottom .btn {
    font-size: 14px;
    padding: 0 13px;
  }
  .headline {
    gap: 8px;
  }
  .headline span {
    font-size: 12px;
  }
}
@media (max-width: 365px) {
  .work-kind button {
    padding-inline: 9px;
    font-size: 13px;
  }
  .writer {
    --gutter: 10px;
  }
  .writer-bottom .row {
    gap: 5px;
  }
  .writer-bottom .panel-toggle .icon {
    display: none;
  }
  .writer-bottom .btn {
    font-size: 13px;
    padding: 0 10px;
  }
  .top-tools {
    gap: 8px;
  }
  .writer-top :deep(.brand .mark) {
    font-size: 26px;
  }
  .save-error {
    font-size: 11px;
  }
}
</style>

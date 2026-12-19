<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { words as w, localize } from '../store';
import { t } from '../locales';
import type { Edition, Quiz } from '../data/config';
import { createUnit } from '../data/editor';
import { newQuestion } from '../data/quizzes';
import { kinds, type Unit } from '../data/courses';
import { accepted, abandon, stage, sizeLabel } from '../data/attachments';
import { courseFileError, handouts } from './courseFiles';
import { can } from './client';
import Materials from './Materials.vue';
import MarkdownField from '../components/MarkdownField.vue';
import QuizEditor from '../components/QuizEditor.vue';

const form = defineModel<Edition>({ required: true });
const index = defineModel<number>('index', { required: true });
const emit = defineEmits<{ pending: [value: boolean] }>();
const list = computed(() => form.value.outline);
const current = computed(() =>
  index.value > 0 ? list.value[index.value] : undefined,
);
const formats = ['video', 'file', 'read', 'lab', 'quiz'] as const;
const moduleForm = ref<HTMLInputElement>();
const moduleInput = ref('');
const creating = ref(false);
const pendingSection = ref('');
const renaming = ref<string>();
const alert = ref('');
const busy = ref(false);
const error = ref('');
const filePicker = ref<HTMLInputElement>();
const heading = ref<HTMLInputElement>();
const dragging = ref(0);
const draggedOver = ref(0);
const sections = computed(() => {
  const map = new Map<string, number[]>();
  list.value.forEach((u, i) => {
    if (!i) return;
    const name = u.module || '';
    if (!map.has(name)) map.set(name, []);
    map.get(name)!.push(i);
  });
  if (pendingSection.value && !map.has(pendingSection.value))
    map.set(pendingSection.value, []);
  return [...map].map(([name, entries]) => ({ name, entries }));
});
const selected = computed(
  () =>
    current.value?.module || (!current.value ? pendingSection.value : '') || '',
);
const label = (name: string) => name || t('courseEditor.ungrouped');
const length = computed(() =>
  list.value.slice(1).reduce((sum, u) => sum + (Number(u.minutes) || 0), 0),
);
const content = computed({
  get: () => current.value?.body?.[0] || '',
  set: (s: string | undefined) => {
    if (current.value) current.value.body = w(s || '', '');
  },
});
const quiz = (enabled = false): Quiz => ({
  enabled,
  questions: enabled ? [newQuestion()] : [],
  threshold: 100,
  points: 5,
  version: '0',
});
function ensureTest(u: Unit) {
  if (!u.checkpoint) u.checkpoint = quiz();
  if (u.kind === 'quiz' || u.kind === 'lab') {
    u.checkpoint.enabled = true;
    if (!u.checkpoint.questions.length)
      u.checkpoint.questions.push(newQuestion());
  }
}
watch(
  current,
  (u) => {
    error.value = '';
    if (u) ensureTest(u);
  },
  { immediate: true },
);
if (!current.value && list.value.length > 1) index.value = 1;
function select(i: number) {
  index.value = i;
  creating.value = false;
  alert.value = '';
}
function add(kind: Unit['kind'] = 'read') {
  const module = selected.value;
  const pos =
    sections.value.find((x) => x.name === module)?.entries.at(-1) ??
    list.value.length - 1;
  const unit = {
    ...createUnit(kind),
    module,
    checkpoint: quiz(kind === 'quiz' || kind === 'lab'),
  };
  list.value.splice(pos + 1, 0, unit);
  if (pendingSection.value === module) pendingSection.value = '';
  select(pos + 1);
  void nextTick(() => heading.value?.focus());
}
function openModule(previous?: string) {
  renaming.value = previous;
  creating.value = true;
  moduleInput.value = previous || '';
  alert.value = '';
  void nextTick(() => moduleForm.value?.focus());
}
function saveModule() {
  const name = moduleInput.value.trim();
  if (
    !name ||
    sections.value.some((s) => s.name === name && s.name !== renaming.value)
  ) {
    alert.value = t('courseEditor.enterAUniqueModuleName');
    return;
  }
  if (renaming.value !== undefined) {
    for (const unit of list.value.slice(1))
      if ((unit.module || '') === renaming.value) unit.module = name;
    if (pendingSection.value === renaming.value) pendingSection.value = name;
  } else {
    pendingSection.value = name;
    index.value = 0;
  }
  creating.value = false;
  alert.value = '';
}
function remove() {
  const u = current.value;
  if (!u || !window.confirm(t('courseEditor.removeThisLessonWhenYouPublish')))
    return;
  abandon(u.asset?.id);
  u.uploads?.forEach((f) => abandon(f.id));
  list.value.splice(index.value, 1);
  select(Math.min(index.value, list.value.length - 1));
}
function move(from: number, to: number) {
  if (from < 1 || to < 1 || to >= list.value.length || from === to) return;
  const dest = list.value[to];
  const [u] = list.value.splice(from, 1);
  u.module = dest.module;
  list.value.splice(to, 0, u);
  select(to);
}
function changeModule(name: string) {
  const u = current.value;
  if (!u || (u.module || '') === name) return;
  list.value.splice(index.value, 1);
  u.module = name;
  const end =
    sections.value.find((s) => s.name === name)?.entries.at(-1) ??
    list.value.length - 1;
  list.value.splice(end + 1, 0, u);
  if (pendingSection.value === name) pendingSection.value = '';
  select(end + 1);
}
function shiftModule(which: number, offset: number) {
  const groups = sections.value.filter((g) => g.entries.length);
  const next = which + offset;
  if (next < 0 || next >= groups.length) return;
  const focus = current.value;
  const [entry] = groups.splice(which, 1);
  groups.splice(next, 0, entry);
  const order = groups.flatMap((g) => g.entries.map((i) => list.value[i]));
  list.value.splice(1, list.value.length - 1, ...order);
  if (focus) select(list.value.indexOf(focus));
}
function changeKind(e: Event) {
  const u = current.value;
  if (!u) return;
  u.kind = (e.target as HTMLSelectElement).value as Unit['kind'];
  ensureTest(u);
}
function drop(i: number) {
  if (dragging.value) move(dragging.value, i);
  dragging.value = draggedOver.value = 0;
}
async function attach(files: FileList | null) {
  const unit = current.value;
  if (!unit || busy.value || !files?.length) return;
  const selection = Array.from(files);
  if (filePicker.value) filePicker.value.value = '';
  error.value = '';
  busy.value = true;
  emit('pending', true);
  try {
    const all = [...(unit.uploads || [])];
    for (const f of selection) {
      const film = /\.(mp4|webm)$/i.test(f.name);
      const why = courseFileError(f, film);
      if (why) throw new Error(why);
      if (all.some((a) => a.name === f.name && a.size === f.size)) continue;
      all.push(await stage(f, film ? 'video' : 'file'));
      unit.uploads = [...all];
    }
  } catch (e) {
    error.value =
      e instanceof Error ? e.message : t('courseEditor.failedToReadFiles');
  } finally {
    busy.value = false;
    emit('pending', false);
  }
}
</script>
<template>
<div class="builder">
 <aside class="course-outline" :inert="busy">
  <header class="spread"><h3>{{t('courseEditor.outline')}}</h3><span>{{list.length-1}} {{t('courseEditor.lessons')}} · {{length}} min</span></header>
  <div class="section-list">
   <section v-for="(s,si) in sections" :key="s.name" class="module-group">
    <header class="row">
     <button class="module-name" @click="openModule(s.name)" :title="t('courseEditor.renameModule')">{{label(s.name)}} <Icon name="pencil-simple" /></button>
     <template v-if="s.entries.length">
      <button class="move" :disabled="!si" :aria-label="t('courseEditor.moveSectionUp')" @click="shiftModule(si,-1)"><Icon name="arrow-up" /></button>
      <button class="move" :disabled="!sections[si+1]?.entries.length" :aria-label="t('courseEditor.moveSectionDown')" @click="shiftModule(si,1)"><Icon name="arrow-down" /></button>
     </template>
     <button v-else class="move" @click="pendingSection='';select(list.length-1)" :aria-label="t('courseEditor.removeEmptyModule')"><Icon name="x"/></button>
    </header>
    <button v-for="i in s.entries" :key="list[i].id" class="outline-row" :aria-pressed="index===i" :class="{drop:draggedOver===i}" @click="select(i)" draggable="true"
     @dragstart="dragging=i; $event.dataTransfer?.setData('text/plain',String(i))" @dragover.prevent="draggedOver=i" @dragend="dragging=draggedOver=0" @drop.prevent="drop(i)">
     <Icon :name="kinds[list[i].kind].icon" />
     <span>{{list[i].title[0]||t('courseEditor.untitledLesson')}}<small>{{localize(kinds[list[i].kind].label)}} <template v-if="list[i].minutes">· {{list[i].minutes}} min</template></small></span>
    </button>
    <button v-if="!s.entries.length" class="outline-row" :aria-pressed="!index" @click="select(0)"><Icon name="plus" />{{t('courseEditor.chooseALessonType')}}</button>
   </section>
   <p v-if="!sections.length" class="empty-list">{{t('courseEditor.startWithModuleOrAddLessonDirectly')}}</p>
  </div>
  <form v-if="creating" class="rename" @submit.prevent="saveModule">
   <label class="field">{{renaming!==undefined?t('courseEditor.renameModule'):t('courseEditor.newModule')}}<input ref="moduleForm" v-model="moduleInput" maxlength="120" :placeholder="t('courseEditor.moduleName')" @keydown.esc.prevent="creating=false"/></label>
   <p role="alert" v-if="alert">{{alert}}</p>
   <div class="row"><button type="submit" class="btn primary confirm-section">{{t('courseEditor.confirm')}}</button><button type="button" class="btn soft" @click="creating=false">{{t('common.cancel')}}</button></div>
  </form>
  <div class="add-group" v-else>
   <button class="text-link add-module" @click="openModule()" :disabled="!!pendingSection"><Icon name="plus"/>{{t('courseEditor.addModule')}}</button>
   <button class="text-link new-unit" @click="add()"><Icon name="plus"/>{{t('courseEditor.addLesson')}}</button>
  </div>
 </aside>
 <div class="author-pane">
  <div class="add-kinds">
   <div class="spread"><h3>{{t('courseEditor.addLesson')}}</h3><span v-if="selected">{{selected}}</span></div>
   <div class="kind-list">
    <button v-for="kind in formats" :key="kind" :data-add="kind" :disabled="busy" @click="add(kind)"><Icon :name="kinds[kind].icon"/>{{localize(kinds[kind].label)}}</button>
   </div>
  </div>
  <div v-if="!current" class="start-builder">
    <Icon name="book-open-text" :size="32"/>
    <h3>{{selected?t('courseEditor.startThisModule'):t('courseEditor.buildYourFirstLesson')}}</h3>
    <p>{{t('courseEditor.chooseTypeAboveEachLessonCanInclude')}}</p>
  </div>
  <section class="edit-unit" v-else :key="current.id">
    <div class="spread editor-line">
     <strong>{{t('common.lessonNumber', { index })}}</strong>
     <div class="row">
      <button class="icon-btn" :disabled="index<2||busy" @click="move(index,index-1)" :aria-label="t('common.moveUp')"><Icon name="arrow-up"/></button>
      <button class="icon-btn" :disabled="index>=list.length-1||busy" @click="move(index,index+1)" :aria-label="t('common.moveDown')"><Icon name="arrow-down"/></button>
      <button class="icon-btn" :disabled="busy" @click="remove" :aria-label="t('courseEditor.removeLesson')"><Icon name="trash"/></button>
     </div>
    </div>
    <label class="field pair-field">{{t('courseEditor.lessonTitle')}}<input ref="heading" v-model="current.title[0]" maxlength="128" :placeholder="t('courseEditor.lessonTitlePlaceholder')"/></label>
    <div class="properties">
     <label class="field">{{t('courseEditor.module')}}<select :value="selected" @change="changeModule(($event.target as HTMLSelectElement).value)">
      <option v-for="s in sections" :key="s.name" :value="s.name">{{label(s.name)}}</option></select></label>
     <label class="field">{{t('courseEditor.type')}}<select class="unit-type" :value="current.kind" @change="changeKind"><option v-for="k in formats" :key="k" :value="k">{{localize(kinds[k].label)}}</option></select></label>
     <label class="field">{{t('courseEditor.minutes')}}<input type="number" min="0" max="1440" v-model.number="current.minutes" /></label>
    </div>
    <MarkdownField v-model="content" :label="current.kind==='lab'?t('courseEditor.practiceSteps'):current.kind==='read'?t('courseEditor.reading'):t('courseEditor.learningNotes')" :max="32000" :rows="current.kind==='read'?8:4" :placeholder="t('courseEditor.markdownCodeBlocksAndLinks')"/>
    <section class="lesson-resources">
     <h3>{{t('courseEditor.videosAndHandouts')}}</h3>
     <div v-for="(file,j) in current.materials" :key="file.attachment_id" class="current-asset row">
      <Icon :name="file.mime_type.startsWith('video/')?'play-fill':'file-text'"/><span>{{file.name}}</span>
      <button class="icon-btn" :aria-label="t('common.remove')+file.name" @click="current.materials?.splice(j,1)"><Icon name="x"/></button>
     </div>
     <div v-if="current.asset" class="current-asset row"><span>{{current.asset.name}}</span><button class="icon-btn" :aria-label="t('common.remove')" @click="abandon(current.asset.id);current.asset=undefined"><Icon name="x"/></button></div>
     <div class="current-asset row" v-for="(file,j) in current.uploads" :key="file.id"><Icon :name="file.type.startsWith('video/')?'play-fill':'file-text'"/><span>{{file.name}} · {{sizeLabel(file.size)}}</span>
       <button class="icon-btn" :disabled="busy" :aria-label="t('common.remove')+file.name" @click="abandon(file.id);current.uploads?.splice(j,1)"><Icon name="x"/></button>
     </div>
     <div v-if="can('course.upload')" class="file-bar" @dragover.prevent @drop.prevent="attach($event.dataTransfer?.files||null)">
      <input type="file" multiple hidden ref="filePicker" :accept="accepted.video+','+handouts" @change="attach(filePicker?.files||null)" :aria-label="t('courseEditor.selectCourseFiles')" />
      <div class="actions"><button class="btn border" :disabled="busy" @click="filePicker?.click()"><i v-if="busy" class="spinner"/><Icon v-else name="upload-simple"/>{{t('courseEditor.uploadFiles')}}</button>
       <Materials :unit="current" :key="current.kind" @attach="current.materials = $event" />
      </div>
      <small>{{t('courseEditor.dropVideosPdfsDocumentsSpreadsheetsOrZip')}}</small>
     </div>
     <p v-else>{{t('courseEditor.youNeedCourseUploadAccess')}}</p>
     <p v-if="error" role="alert">{{error}}</p>
    </section>
    <QuizEditor v-if="current.checkpoint" v-model="current.checkpoint" :locale="0" inline :mandatory="current.kind==='lab'||current.kind==='quiz'" />
  </section>
 </div>
</div>
</template>
<style scoped>
.builder{display:grid;grid-template-columns:minmax(208px,28%) minmax(0,1fr);gap:clamp(20px,3vw,48px);align-items:start}
.course-outline{position:sticky;top:18px;border:1px solid var(--edge);border-radius:15px;overflow:hidden;background:white;min-width:0}
.course-outline>header{padding:18px 16px;border-bottom:1px solid var(--edge);gap:6px;flex-wrap:wrap}
.course-outline>header span,.add-kinds span,.outline-row small,.file-bar small,.empty-list,.start-builder p{font-size:12px;color:var(--muted);line-height:1.7}
.section-list{max-height:55vh;overflow:auto;padding:5px 9px}
.module-group header{gap:2px;padding:9px 5px 5px}
.module-name{flex:1;text-align:left;min-width:0;overflow-wrap:anywhere;font-weight:650;font-size:13px;line-height:1.5}
.module-name i,.module-name svg{color:var(--muted)}
.move{height:26px;width:25px;color:var(--muted);border-radius:6px}
.move:hover,.outline-row:hover,.kind-list button:hover{background:var(--wash);color:var(--action)}
.move:disabled{opacity:.25}
.outline-row{display:flex;align-items:flex-start;width:100%;padding:11px 10px;gap:9px;line-height:1.45;text-align:left;border-radius:9px;font-size:14px;overflow-wrap:anywhere}
.outline-row small{display:block;margin-top:4px;font-weight:400}
.outline-row :deep(svg){flex:none;margin-top:2px}
.outline-row[aria-pressed=true]{background:#eaf0f6;color:var(--action);font-weight:650}
.outline-row.drop{box-shadow:inset 0 2px var(--action)}
.add-group{display:flex;justify-content:space-around;flex-wrap:wrap;gap:10px;padding:15px 8px;border-top:1px solid var(--edge)}
.add-group .text-link {font-size:13px}
.rename,.empty-list{padding:14px}
.rename .field{margin:0 0 10px}
.rename .btn,.file-bar .btn{min-height:36px;font-size:13px}
.author-pane,.edit-unit,.properties>*,.kind-list button{min-width:0}
.add-kinds{border-bottom:1px solid var(--edge);padding:3px 0 20px}
.add-kinds span{max-width:60%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.kind-list{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:8px;margin-top:15px}
.kind-list button{display:flex;align-items:center;justify-content:center;gap:7px;border:1px solid var(--edge);border-radius:10px;padding:13px 5px;font-weight:550;font-size:14px;color:var(--action)}
.start-builder{margin-top:18px;text-align:center;padding:60px 18px;background:var(--wash);border-radius:15px;color:var(--action)}
.start-builder h3{margin:15px 0 8px;color:var(--ink)}
.start-builder p,.file-bar small{font-size:13px}
.editor-line{margin-top:16px}
.properties{display:grid;grid-template-columns:1.4fr 1fr 1fr;gap:15px}
.properties .field{margin:0 0 20px}
.lesson-resources{padding:25px 0;border-bottom:1px solid var(--edge);margin-bottom:20px}
.current-asset{gap:8px;margin:10px 0;font-size:14px}
.current-asset span{min-width:0;flex:1;overflow-wrap:anywhere}
.file-bar{margin-top:14px;padding:14px 16px;border:1px dashed #c4ceda;border-radius:12px}
.file-bar small{display:block;margin-top:8px}
[role=alert]{color:#993b31;font-size:14px;margin:12px 0}
@media(max-width:1200px){.kind-list button{flex-direction:column;font-size:13px}}
@media(max-width:930px){.builder{grid-template-columns:1fr}.course-outline{position:static}.section-list{max-height:245px}}
@media(max-width:540px){.properties{grid-template-columns:1fr 1fr;gap:0 14px}.properties .field:first-child{grid-column:1/-1}.kind-list{gap:4px}.kind-list button{padding:10px 1px;font-size:12px}}
</style>

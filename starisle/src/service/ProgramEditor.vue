<script setup lang="ts">
import { storagePrefix } from './env';
import { computed, ref, watch, onBeforeUnmount } from 'vue';
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router';
import { api, me, can, problem, type Page, type Program } from './client';
import { curated, pair } from './operations';
import { sameOriginMedia } from './env';
import { notify, localize } from '../store';
import { t } from '../locales';
import { warnOnUnload } from '../data/unsaved';
import { validFile, accepted } from '../data/attachments';
import { storySlots } from '../data/markdown';
import MarkdownField from '../components/MarkdownField.vue';
import ProgramStory from './ProgramStory.vue';
const route = useRoute(),
  router = useRouter();
const maxProgramImages = 100;
const id = route.params.id ? Number(route.params.id) : 0;
const back = id ? '/programs/' + id : '/programs';
const key = storagePrefix + 'program.draft.v1.' + me.value.id + '.' + id;
const now = () => Math.floor(Date.now() / 1000);
const field = (stamp: number) =>
  stamp > 0 ? new Date((stamp + 28800) * 1000).toISOString().slice(0, 16) : '';
const epoch = (s: string, original?: number) =>
  !s
    ? 0
    : original && field(original) === s
      ? original
      : Math.floor(Date.parse(s + ':00+08:00') / 1000);
const start = Math.ceil((now() + 3600) / 1800) * 1800;
const initial: Program = {
  id,
  title: '',
  description: '',
  category: '',
  location: '',
  mode: 'online',
  organizer: '',
  audience: '',
  summary: '',
  cover: '',
  images: [],
  agenda: [],
  more_url: '',
  points: 60,
  capacity: 0,
  participants: 0,
  starts_on: start,
  ends_on: start + 3600,
  opens_on: 0,
  closes_on: 0,
  revision: 0,
  attended: false,
  joined: false,
};
const original = ref<Program>();
const edit = (x: Program) => ({
  ...x,
  starts: field(x.starts_on),
  ends: field(x.ends_on),
  opens: field(x.opens_on),
  closes: field(x.closes_on),
});
const draft = ref(edit(initial));
const phase = ref<'load' | 'failed' | 'ready'>('load');
const preview = ref(false),
  busy = ref(false),
  uploading = ref(false),
  saved = ref(false),
  restored = ref(false),
  error = ref(''),
  dirty = ref(false);
const editor = ref<InstanceType<typeof MarkdownField>>();
const cover = ref<HTMLInputElement>(),
  image = ref<HTMLInputElement>();
const categories = computed(() => curated('program') || []);
const locked = computed(
  () => !!original.value && original.value.starts_on <= now(),
);
const content = computed<Program>(() => {
  const { starts, ends, opens, closes, ...p } = draft.value,
    old = original.value;
  return {
    ...p,
    starts_on: epoch(starts, old?.starts_on),
    ends_on: epoch(ends, old?.ends_on),
    opens_on: epoch(opens, old?.opens_on),
    closes_on: epoch(closes, old?.closes_on),
  };
});
const formatted = (v: number) => field(v).replace('T', ' ');
let timer = 0;
let published = false;
async function load() {
  phase.value = 'load';
  error.value = '';
  try {
    if (id) {
      const page = await api<Page<Program>>('community/programs?id=' + id);
      const item = page.items?.find((p) => p.id === id);
      if (!item) {
        phase.value = 'failed';
        error.value = t('program.missingProgram');
        return;
      }
      original.value = item;
      draft.value = edit(item);
    }
    try {
      const cached = localStorage.getItem(key);
      if (cached) {
        const value = JSON.parse(cached);
        if (value.revision === draft.value.revision) {
          draft.value = value;
          restored.value = true;
          saved.value = true;
        } else {
          localStorage.setItem(key + '.' + value.revision, cached);
          error.value = t(
            'program.programWasUpdatedPreviousDraftStoredSeparately',
          );
        }
      }
    } catch {
      error.value = t('program.localStorageIsUnavailable');
    }
    phase.value = 'ready';
  } catch (e) {
    phase.value = 'failed';
    error.value = problem(e);
  }
}
function saveDraft(manual = false) {
  clearTimeout(timer);
  if (published || phase.value !== 'ready') return;
  try {
    localStorage.setItem(key, JSON.stringify(draft.value));
    dirty.value = false;
    saved.value = true;
    if (manual) notify(t('program.draftSaved'));
  } catch {
    saved.value = false;
    error.value = t('program.couldNotSaveLocalDraftCheckAvailable');
  }
}
watch(
  draft,
  () => {
    if (phase.value !== 'ready' || published) return;
    dirty.value = true;
    saved.value = false;
    restored.value = false;
    clearTimeout(timer);
    timer = window.setTimeout(() => saveDraft(), 500);
  },
  { deep: true, flush: 'sync' },
);
warnOnUnload(() => busy.value || uploading.value || dirty.value);
onBeforeRouteLeave(() => {
  if (published) return true;
  if (busy.value || uploading.value) return false;
  if (dirty.value) saveDraft();
  return !dirty.value || window.confirm(t('program.leaveWithoutSaving'));
});
onBeforeUnmount(() => clearTimeout(timer));
function toggle() {
  preview.value = !preview.value;
  window.scrollTo(0, 0);
}
function addSession() {
  draft.value.agenda.push({ time: '', title: '', speaker: '', detail: '' });
}
function move(i: number, n: number) {
  const list = draft.value.agenda;
  list.splice(i + n, 0, ...list.splice(i, 1));
}
function fail(hint: string) {
  error.value = hint;
  preview.value = false;
  window.scrollTo(0, 0);
}
async function upload(el: HTMLInputElement | undefined, inline = false) {
  const f = el?.files?.[0];
  if (!f || !el || uploading.value) return;
  el.value = '';
  const issue = validFile(f, 'image');
  if (issue) return fail(issue);
  const d = draft.value;
  const slots = storySlots(d.description);
  const slot = Math.max(0, ...d.images.map((i) => i.slot)) + 1;
  if (inline && (slots.size >= maxProgramImages || slot > 99999))
    return fail(t('program.imageLimit', { limit: maxProgramImages }));
  uploading.value = true;
  error.value = '';
  try {
    const payload = new FormData();
    payload.append('type', 'public/image');
    payload.append(
      'file',
      new Blob([await f.arrayBuffer()], { type: f.type }),
      f.name,
    );
    const result = await api<{ content: string }>('attachment', payload);
    const url = sameOriginMedia(result.content);
    if (!url) return fail(t('program.invalidImageAddress'));
    if (inline) {
      const added = await editor.value?.insertBlock(
        '![' + t('program.programImage') + '](#asset-' + slot + ')',
      );
      if (!added) return fail(t('program.bodyIsTooLong'));
      d.images.push({ slot, url });
    } else d.cover = url;
  } catch (e) {
    fail(problem(e));
  } finally {
    uploading.value = false;
  }
}
function validate(p: Program) {
  if (!p.title.trim() || !p.category || !p.location.trim())
    return t('program.enterANameTypeAndLocation');
  if (!(p.starts_on > 0 && p.ends_on > p.starts_on))
    return t('program.theEndMustFollowTheStart');
  if (
    p.opens_on >= p.ends_on ||
    (p.closes_on && (p.closes_on <= p.opens_on || p.closes_on > p.ends_on))
  )
    return t('program.registrationMustCloseAfterOpensAndBefore');
  if (!Number.isInteger(p.points) || p.points < 0 || p.points > 150)
    return t('program.set0150AttendancePoints');
  if (
    !Number.isInteger(p.capacity) ||
    p.capacity < 0 ||
    p.capacity > 100000 ||
    (p.capacity && p.capacity < p.participants)
  )
    return t('program.checkTheCapacityAgainstCurrentRegistrations');
  if (p.agenda.some((a) => !a.title.trim()))
    return t('program.enterATitleForEachSession');
  if (p.more_url)
    try {
      const u = new URL(p.more_url);
      if (u.protocol !== 'https:' || u.username || u.password) throw Error();
    } catch {
      return t('program.useAnHttpsLink');
    }
  const slots = storySlots(p.description);
  if (slots.size > maxProgramImages)
    return t('program.imageLimit', { limit: maxProgramImages });
  if ([...slots].some((slot) => !p.images.some((x) => x.slot === slot)))
    return t('program.referencedImageMissingInsertAgain');
}
async function publish() {
  if (busy.value || uploading.value) return;
  const p = content.value;
  const hint = validate(p);
  if (hint) return fail(hint);
  busy.value = true;
  error.value = '';
  const slots = storySlots(p.description);
  try {
    const result = await api<Program>('admin/community/program', {
      ...p,
      images: p.images.filter((i) => slots.has(i.slot)),
    });
    published = true;
    clearTimeout(timer);
    try {
      localStorage.removeItem(key);
    } catch {
      notify(t('program.checkYourLocalDraft'));
    }
    notify(t('program.programPublished'));
    await router.replace(id ? '/programs/' + result.id : '/programs');
  } catch (e) {
    fail(problem(e));
    saveDraft();
  } finally {
    busy.value = false;
  }
}
void load();
</script>
<template>
<section class="content program-editor">
 <router-link :to="back" class="text-link"><Icon name="arrow-left"/>{{t('program.backToPrograms')}}</router-link>
 <div v-if="phase==='load'" class="core-skeleton"><i/><i/><i/></div>
 <div v-else-if="phase==='failed'" class="empty" role="alert">{{error}} <button class="text-link" @click="load">{{t('common.retry')}}</button></div>
 <template v-else>
  <header class="page-head">
   <h1>{{id?t('program.editProgram'):t('program.newProgram')}}</h1>
   <div class="actions">
    <small class="muted" role="status">{{uploading?t('program.uploading'):restored?t('program.draftRestored'):saved?t('program.savedLocally'):''}}</small>
    <button class="save-event btn soft" :disabled="busy||uploading" @click="saveDraft(true)">{{t('program.saveDraft')}}</button>
    <button class="preview-event btn border" @click="toggle" :disabled="uploading||busy"><Icon :name="preview?'pencil-simple':'eye'"/>{{preview?t('program.resumeEditing'):t('common.preview')}}</button>
    <button class="publish-event btn primary" :disabled="busy||uploading" @click="publish"><i v-if="busy" class="spinner"/>{{id?t('program.saveChanges'):t('program.publish')}}</button>
   </div>
  </header>
  <p role="alert" v-if="error">{{error}}</p>
  <article v-if="preview" class="event-preview">
    <small>{{t('program.programPreview')}}</small>
    <h1>{{draft.title||t('program.untitledProgram')}}</h1>
    <p>{{formatted(content.starts_on)}} – {{formatted(content.ends_on)}} (UTC+8)</p>
    <p>{{draft.location}} <template v-if="draft.points">· {{t('program.confirmedAttendance')}}{{draft.points}} {{t('program.points')}}</template></p>
    <ProgramStory :program="content"/>
  </article>
  <div v-else class="event-workspace" :inert="busy">
   <main class="event-main">
    <input class="event-title" name="title" :aria-label="t('program.programTitle')" v-model="draft.title" maxlength="120" :placeholder="t('program.titlePlaceholder')"/>
    <textarea class="event-summary" name="summary" v-model="draft.summary" maxlength="240" :aria-label="t('program.summary')" :placeholder="t('program.shortIntroductionOptional')" rows="2"></textarea>
    <MarkdownField ref="editor" v-model="draft.description" :rows="15" :max="32000" :images="draft.images" :label="t('program.story')" :placeholder="t('program.introduceTheEventGuestsAndPreparations')">
     <template #tools v-if="can('content.upload')">
      <button type="button" class="inline-image" :disabled="uploading" :aria-label="t('program.insertImage')" :title="t('program.insertImage')" @click="image?.click()"><Icon name="image"/></button>
      <input type="file" ref="image" hidden :accept="accepted.image" :aria-label="t('program.storyImage')" @change="upload(image,true)" />
     </template>
    </MarkdownField>
    <small class="muted">{{t('program.placeOneImagePerLineMakeGallery')}}</small>
    <div class="spread agenda-head">
      <h2>{{t('program.agenda')}}</h2>
      <button class="add-session text-link" :disabled="draft.agenda.length>=40" @click="addSession"><Icon name="plus"/>{{t('program.addSession')}}</button>
    </div>
    <section v-for="(slot,i) in draft.agenda" :key="i" class="slot">
     <header class="spread"><strong>{{t('program.session')}}{{i+1}}</strong>
      <div class="row">
       <button class="icon-btn" :disabled="!i" @click="move(i,-1)" :aria-label="t('common.moveUp')"><Icon name="arrow-up"/></button>
       <button class="icon-btn" :disabled="i===draft.agenda.length-1" @click="move(i,1)" :aria-label="t('common.moveDown')"><Icon name="arrow-down"/></button>
       <button class="icon-btn" @click="draft.agenda.splice(i,1)" :aria-label="t('program.remove')"><Icon name="trash"/></button>
      </div>
     </header>
     <label class="field">{{t('program.title')}}<input v-model="slot.title" name="topic" maxlength="120"/></label>
     <div class="two">
      <label class="field">{{t('program.time')}}<input v-model="slot.time" placeholder="14:00 – 14:30" maxlength="48"/></label>
      <label class="field">{{t('program.speaker')}}<input v-model="slot.speaker" maxlength="100"/></label>
     </div>
     <label class="field">{{t('program.details')}}<textarea rows="2" v-model="slot.detail" maxlength="480"></textarea></label>
    </section>
    <label class="field more-url">{{t('program.originalLinkOptional')}}<input type="url" v-model.trim="draft.more_url" placeholder="https://" maxlength="1024"/></label>
   </main>
   <aside class="event-side">
    <section v-if="can('content.upload')||draft.cover">
     <h2>{{t('program.cover')}}</h2>
     <input type="file" ref="cover" :accept="accepted.image" hidden :aria-label="t('program.coverImage')" @change="upload(cover)"/>
     <button class="event-art" :disabled="uploading||!can('content.upload')" @click="cover?.click()">
      <img v-if="sameOriginMedia(draft.cover)" :src="sameOriginMedia(draft.cover)" :alt="t('common.changeCover')"/>
      <template v-else><Icon name="image-square" :size="24"/>{{t('program.uploadACover')}}<small>16 ∶ 9</small></template>
     </button>
     <button class="text-link clear" v-if="draft.cover" @click="draft.cover=''">{{t('program.removeCover')}}</button>
    </section>
    <section>
     <h2>{{t('program.eventDetails')}}</h2>
     <div class="two">
      <label class="field">{{t('program.type')}}
       <select name="category" v-if="curated('program')" v-model="draft.category">
        <option disabled value="">{{t('common.choose')}}</option>
        <option v-if="draft.category&&!categories.some(x=>x.code===draft.category)" :value="draft.category">{{draft.category}}</option>
        <option v-for="item in categories" :key="item.id" :value="item.code">{{localize(pair(item))}}</option>
       </select>
       <input v-else name="category" v-model="draft.category" maxlength="40"/>
      </label>
      <label class="field">{{t('program.format')}}<select v-model="draft.mode"><option v-if="!draft.mode" value="">{{t('program.unspecified')}}</option><option value="online">{{t('program.online')}}</option><option value="onsite">{{t('program.inPerson')}}</option><option value="hybrid">{{t('program.hybrid')}}</option></select></label>
     </div>
     <label class="field">{{t('program.location')}}<input name="location" v-model="draft.location" maxlength="160" :placeholder="t('program.venueOrOnlinePlatform')"/></label>
     <label class="field">{{t('program.organizer')}}<input name="organizer" v-model="draft.organizer" maxlength="120"/></label>
     <label class="field">{{t('program.audience')}}<input v-model="draft.audience" maxlength="200"/></label>
    </section>
    <section>
     <h2>{{t('program.eventSchedule')}}<small>UTC+8</small></h2>
     <label class="field">{{t('program.starts')}}<input name="starts" type="datetime-local" v-model="draft.starts" :disabled="locked"/></label>
     <label class="field">{{t('program.ends')}}<input name="ends" type="datetime-local" v-model="draft.ends" :disabled="locked"/></label>
     <p v-if="locked">{{t('program.scheduleAndPointsAreLockedAfterStart')}}</p>
    </section>
    <section>
     <h2>{{t('program.registration')}}<small>UTC+8</small></h2>
     <label class="field">{{t('program.opens')}}<input name="opens" type="datetime-local" v-model="draft.opens"/></label>
     <label class="field">{{t('program.closes')}}<input name="closes" type="datetime-local" v-model="draft.closes"/></label>
     <p>{{t('program.leaveBlankAcceptRegistrationsThroughEvent')}}</p>
     <div class="two">
      <label class="field">{{t('program.capacity')}}<input name="capacity" type="number" min="0" max="100000" v-model.number="draft.capacity"/></label>
      <label class="field">{{t('program.participationPoints')}}<input name="points" type="number" min="0" max="150" :disabled="locked" v-model.number="draft.points"/></label>
     </div>
     <p>{{t('program.zeroMeansUnlimitedPlacesAttendanceEarnsPoints')}}</p>
    </section>
   </aside>
  </div>
 </template>
</section>
</template>
<style scoped>
.program-editor{max-width:1280px}
.program-editor .page-head{position:sticky;top:0;z-index:2;gap:12px;background:white;padding:20px 0;border-bottom:1px solid var(--edge);margin:6px 0 26px}
.actions{gap:8px}
.actions .btn{padding:0 16px;white-space:nowrap}
.event-workspace{display:grid;grid-template-columns:minmax(0,1fr) clamp(268px,29%,321px);gap:clamp(22px,3vw,55px);align-items:start}
.event-main,.event-side,.two>.field{min-width:0}
.event-title,.event-summary{display:block;width:100%;border:0;background:none;box-shadow:none;padding:12px 3px;border-radius:0;outline-offset:2px}
.event-title{font-size:clamp(22px,2.5vw,30px);font-weight:680;border-bottom:1px solid var(--edge)}
.event-summary{resize:vertical;margin:10px 0;font-size:16px;line-height:1.7}
h2{font-size:17px;display:flex;justify-content:space-between;align-items:center;gap:12px}
.event-side{padding-left:24px;border-left:1px solid var(--edge)}
.event-side section+section,.agenda-head,.more-url{border-top:1px solid var(--edge);padding-top:23px;margin-top:24px}
.event-side section p,.event-side small,.event-preview>p,.event-preview>small{font-size:13px;color:var(--muted);line-height:1.65;font-weight:400}
.event-art{width:100%;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;background:var(--wash);color:var(--link);border:1px dashed #bdcad6;border-radius:12px;margin-top:16px;aspect-ratio:16/9;font-size:14px;overflow:hidden}
.event-art img{object-fit:cover;width:100%;height:100%}
.clear{margin-top:10px}
.field{margin:15px 0;font-size:14px}
.field input,.field select,.field textarea{width:100%;min-width:0;max-width:100%;font-size:14px;padding:10px}
.two{display:grid;gap:12px;grid-template-columns:repeat(2,minmax(0,1fr))}
.two .field{margin-bottom:0}
.slot .two>.field{margin-top:0}
.slot{margin:18px 0;background:var(--wash);padding:14px 20px 6px;border-radius:12px}
.slot header{font-size:14px}
.event-preview{max-width:700px;margin:35px auto}
.event-preview h1{font-size:30px;margin:13px 0;overflow-wrap:anywhere}
[role=alert]{margin:0 0 16px;color:#923619;font-size:14px}
@media(max-width:1000px){.event-side{padding-left:16px}.actions .muted{display:none}}
@media(max-width:900px){.event-workspace{grid-template-columns:1fr}.program-editor .page-head{position:static}.event-side{border:0;padding:0;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:20px}.event-side section+section{margin:0;padding:0;border:0}}
@media(max-width:600px){.event-side{display:block}.event-side section+section{border-top:1px solid var(--edge);margin-top:20px;padding-top:20px}.program-editor .page-head{display:flex;flex-wrap:wrap}.actions .btn{padding:0 12px;font-size:13px}.event-art{max-width:350px}}
</style>

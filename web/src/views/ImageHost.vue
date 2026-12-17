<!--
  Image hosting. The first screen is one plane to drop a picture on: water stands
  at the foot of it, rises when a picture is held over it, and stays up once it has one.
-->
<template>
  <SPage class="host">
    <template #heading>
      <form ref="planeRef" class="host-plane" data-plane :class="{ 'is-over': over, 'is-ready': !!picked, 'is-busy': uploading, 'is-again': images.length > 0 }" @submit.prevent="submit" @dragover.prevent="over = !uploading" @dragleave="onLeave" @drop.prevent="onDrop">
        <span class="host-water" aria-hidden="true" />
        <div class="host-top"><h1 class="lift"><span>{{ t('nav.imageHost') }}</span></h1><p>{{ t('imageHost.publicNotice') }}</p></div>
        <SUpload ref="uploadRef" v-model:file-list="files" list="none" :accept="acceptedTypes" :disabled="uploading" :max="1" @before-upload="checkFile">
          <template #default="{ open }">
            <div v-if="picked" class="host-ready">
              <div class="host-stage"><img :src="picked.thumbnailUrl ?? ''" :alt="t('imageHost.selected')"></div>
              <div class="host-file">
                <b class="clamp-3">{{ picked.name }}</b><span class="num">{{ sizeText(picked.file?.size ?? 0) }}</span>
                <div class="row wrap">
                  <SButton type="submit" variant="prominent" size="lg" :loading="uploading">{{ t('imageHost.upload') }}</SButton>
                  <SButton variant="gray" size="lg" :disabled="uploading" @click="replace(open)">{{ t('imageHost.replace') }}</SButton>
                  <SButton variant="plain" size="lg" :disabled="uploading" @click="clearPicked">{{ t('imageHost.remove') }}</SButton>
                </div>
              </div>
            </div>
            <button v-else type="button" class="host-empty" @click="open">
              <Transition name="host-word" mode="out-in"><b :key="String(over)"><span>{{ over ? t('imageHost.drop') : t('imageHost.choose') }}</span></b></Transition>
              <span class="host-hint"><span>{{ t('imageHost.chooseHint') }}</span><span>{{ t('imageHost.requirements', { limit: sizeLimitMiB }) }}</span></span>
            </button>
          </template>
        </SUpload>
        <p v-if="error" class="host-error" role="alert"><i-ph-warning-circle-fill />{{ error }}</p>
      </form>
    </template>

    <section class="host-results" data-plane-cover aria-live="polite">
      <template v-if="images.length">
        <header><h2>{{ t('imageHost.results') }}</h2><p>{{ t('imageHost.resultsHint') }}</p></header>
        <TransitionGroup name="list" tag="ul" class="host-list">
          <li v-for="image in images" :key="image.url" class="host-result">
            <a class="host-thumb" :href="image.url" target="_blank" rel="noopener noreferrer" :aria-label="t('imageHost.open')"><img :src="image.url" :alt="t('imageHost.preview')"></a>
            <div class="host-info">
              <p><b class="clamp-2">{{ image.name }}</b><span class="num">{{ image.width }} × {{ image.height }}</span></p>
              <SInput :value="image.url" :aria-label="t('imageHost.url')" readonly @focus="(event: FocusEvent) => (event.target as HTMLInputElement).select()" />
              <div class="host-actions">
                <SButton variant="prominent" @click="copyLink(image.url)"><template #icon><i-ph-check-bold v-if="copied === image.url" /><i-ph-link-simple-bold v-else /></template>{{ t('imageHost.copy') }}</SButton>
                <SButton variant="gray" @click="copyMarkdown(image)"><template #icon><i-ph-check-bold v-if="copied === markdownOf(image)" /><i-ph-markdown-logo-bold v-else /></template>{{ t('imageHost.copyMarkdown') }}</SButton>
                <SButton class="host-open" icon variant="plain" :href="image.url" target="_blank" rel="noopener noreferrer" :aria-label="t('imageHost.open')"><i-ph-arrow-up-right-bold /></SButton>
              </div>
            </div>
          </li>
        </TransitionGroup>
      </template>
    </section>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import copy from 'copy-to-clipboard';
import { uploadImage, type HostedImage } from '@/api/image-host';
import { useStoreProfile } from '@/store/profile';
import { useMessage, type UploadFileInfo, type UploadInst } from '@/ui';

type NamedImage = HostedImage & { name: string };

const { t } = useI18n();
const message = useMessage();
const storeProfile = useStoreProfile();
const acceptedTypes = 'image/png,image/jpeg,image/gif,image/webp,.png,.jpg,.jpeg,.gif,.webp';
const sizeLimit = computed(() => storeProfile.profile.uploadLimits.attachment_max_bytes);
const sizeLimitMiB = computed(() => sizeLimit.value / 1024 ** 2);
const uploadRef = ref<UploadInst>();
const planeRef = ref<HTMLFormElement>();
const files = ref<UploadFileInfo[]>([]);
const picked = computed(() => files.value[0]);
const images = ref<NamedImage[]>([]);
const uploading = ref(false);
const over = ref(false);
const error = ref('');
const copied = ref('');
let copiedTimer = 0;

const sizeText = (bytes: number) => (bytes < 1024 ** 2 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 ** 2).toFixed(1)} MB`);

function sizeProblem(file: File) {
  return file.size === 0 || file.size > sizeLimit.value ? t('imageHost.sizeError', { limit: sizeLimitMiB.value }) : '';
}

/** Say what is wrong while the file is still in hand, not after pressing upload. */
function checkFile({ file }: { file: UploadFileInfo }) {
  const raw = file.file;
  if (!raw) return false;
  error.value = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(raw.type) ? sizeProblem(raw) : t('imageHost.typeError');
  return !error.value;
}

async function submit() {
  const file = files.value[0]?.file;
  if (!file || uploading.value) return;
  error.value = sizeProblem(file);
  if (error.value) return;

  uploading.value = true;
  try {
    const image = await uploadImage(file);
    images.value = [{ ...image, name: file.name }, ...images.value.filter((item) => item.url !== image.url)];
    await clearPicked();
    planeRef.value?.scrollIntoView({ block: 'start', behavior: 'smooth' });
  } catch {
    error.value = t('imageHost.uploadError');
  } finally {
    uploading.value = false;
  }
}

async function clearPicked() {
  error.value = '';
  if (picked.value) await uploadRef.value?.remove(picked.value);
}

// The old picture stays until a new one is chosen, so cancelling the file dialog loses nothing.
function replace(open: () => void) {
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = acceptedTypes;
  input.onchange = () => { void take([...(input.files ?? [])]); };
  if (picked.value) input.click(); else open();
}

async function take(list: File[]) {
  const file = list[0];
  if (!file || uploading.value) return;
  if (!checkFile({ file: { id: '', name: file.name, status: 'pending', file } })) return;
  await clearPicked();
  await uploadRef.value?.add([file]);
}

function onLeave(event: DragEvent) {
  if (!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node)) over.value = false;
}
function onDrop(event: DragEvent) {
  over.value = false;
  void take([...(event.dataTransfer?.files ?? [])]);
}
function onPaste(event: ClipboardEvent) {
  const list = [...(event.clipboardData?.files ?? [])];
  // A sheet on top (the composer) owns its own paste.
  if (!list.length || document.querySelector('[role="dialog"]')) return;
  event.preventDefault();
  void take(list);
}

const markdownOf = (image: NamedImage) => `![${image.name.replace(/\.[^.]+$/, '').replace(/[[\]\\]/g, '')}](${image.url})`;

function copyText(text: string, done: string) {
  if (!copy(text)) { message.error(t('imageHost.copyError')); return; }
  message.success(done);
  copied.value = text;
  window.clearTimeout(copiedTimer);
  copiedTimer = window.setTimeout(() => { copied.value = ''; }, 1600);
}
function copyLink(url: string) { copyText(url, t('imageHost.copied')); }
function copyMarkdown(image: NamedImage) { copyText(markdownOf(image), t('imageHost.copiedMarkdown')); }

onMounted(() => window.addEventListener('paste', onPaste));
onBeforeUnmount(() => {
  window.removeEventListener('paste', onPaste);
  window.clearTimeout(copiedTimer);
  if (picked.value?.thumbnailUrl) URL.revokeObjectURL(picked.value.thumbnailUrl);
});
</script>

<style>
.host.s-page { display: flex; flex-direction: column; min-height: calc(100dvh - var(--credit-h)); }
.host-plane { position: relative; display: flex; flex-direction: column; height: 100svh; min-height: 560px; margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + clamp(16px, 2.4vw, 36px)) calc(50vw - 50%) clamp(20px, 2.8vw, 44px); overflow: clip; isolation: isolate; background: color-mix(in srgb, var(--accent) 42%, #fff); } .host-plane.is-again { height: 46svh; min-height: 380px; }
.host-water { position: absolute; z-index: -1; inset: 0; background: var(--accent); transform: translateY(62%); transition: transform 900ms var(--tide); animation: host-fill 1200ms var(--tide); } @keyframes host-fill { from { transform: translateY(100%); } }
.host-plane.is-again .host-water { transform: translateY(40%); } @media (hover: hover) { .host-plane:has(.host-empty:hover) .host-water { transform: translateY(36%); } } .host-plane:is(.is-over, .is-ready):is(form) .host-water { transform: none; transition-duration: 620ms; } .host-plane.is-busy .host-water { animation: host-tide 1800ms var(--ease-in-out) infinite alternate; } @keyframes host-tide { from { transform: none; } to { transform: translateY(34%); } }
.host-top { display: flex; align-items: baseline; justify-content: space-between; gap: 32px; } .host-top h1 { flex: none; font: var(--text-title-3); } .host-top p { max-width: 30em; font: 500 1rem / 1.5 var(--font); text-align: end; }
.host-plane > .s-upload { flex: 1; display: flex; min-height: 0; } .host-empty { display: flex; flex: 1; flex-direction: column; justify-content: flex-end; gap: clamp(14px, 2vw, 28px); min-width: 0; text-align: start; } .host-empty:focus-visible { outline-offset: -6px; }
.host-empty > b { display: block; overflow: hidden; margin-left: -0.07em; padding: 0 0 0.06em 0.04em; font: 800 clamp(3rem, 1.5rem + 5.4vw, 6.5rem) / 1.08 var(--font-display); letter-spacing: -0.04em; white-space: nowrap; } .host-empty > b > span { display: inline-block; } .is-again .host-empty > b { font: var(--text-title-1); letter-spacing: -0.03em; }
.host-word-enter-active > span, .host-word-leave-active > span { transition: transform 420ms var(--ease-out); } .host-word-leave-active > span { transition: transform 180ms var(--ease-in-out); } .host-word-enter-active, .host-word-leave-active { transition: opacity 420ms linear; } .host-word-leave-active { transition-duration: 180ms; } .host-word-enter-from > span { transform: translateY(108%); } .host-word-leave-to > span { transform: translateY(-108%); }
.host-hint { display: flex; justify-content: space-between; gap: 8px 40px; padding-top: 14px; border-top: 1px solid var(--label); font: 500 1rem / 1.5 var(--font); }
.host-ready { display: grid; flex: 1; gap: clamp(28px, 5vw, 88px); grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); min-height: 0; padding-top: clamp(16px, 2vw, 32px); } .host-stage { display: flex; min-width: 0; min-height: 0; } .host-stage img { max-height: 100%; margin: auto auto 0 0; object-fit: contain; animation: s-unmask 820ms var(--tide) both; } .host-file { align-self: end; display: grid; gap: 14px; min-width: 0; } .host-file > b { padding-bottom: 0.08em; font: 700 1.5rem / 1.25 var(--font-display); letter-spacing: -0.02em; overflow-wrap: anywhere; } .host-file > span { font: 500 1.0625rem / 1.4 var(--font); } .host-file > .row { margin-top: 14px; } .host-file .s-btn.is-plain { padding: 0 12px; } .host-plane .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); } .host-plane .s-btn.is-prominent { background-image: linear-gradient(#fff, #fff); }
.host-error { display: flex; align-items: center; gap: 10px; margin-top: 16px; padding-top: 14px; border-top: 2px solid var(--red); font: 600 1rem / 1.5 var(--font); } .host-error svg { flex: none; color: var(--red); font-size: 22px; }
.host-results { flex: 1; position: relative; } .host-results > header { display: flex; align-items: baseline; justify-content: space-between; gap: 12px 32px; padding: clamp(32px, 4vw, 60px) 0 clamp(20px, 2vw, 32px); } .host-results h2 { font: var(--text-title-2); } .host-results > header p { color: var(--label-2); }
.host-list { position: relative; } .host-list .list-leave-active { width: 100%; } .host-result { display: grid; gap: clamp(24px, 5vw, 88px); grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr); padding: 24px 0; border-top: 1px solid var(--line); } .host-result:first-child { grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); border-color: var(--label); }
.host-thumb { align-self: start; overflow: hidden; background: var(--mint-200); } .host-thumb img { width: 100%; max-height: 240px; object-fit: cover; transition: transform 1200ms var(--ease-out); animation: s-unmask 900ms var(--tide) both; } .host-result:first-child .host-thumb img { max-height: 520px; } @media (hover: hover) { .host-thumb:hover img { transform: scale(1.04); } }
.host-info { display: flex; flex-direction: column; gap: 14px; min-width: 0; } .host-info p { display: grid; gap: 4px; margin-bottom: auto; } .host-info p b { padding-bottom: 0.14em; font: 650 1.1875rem / 1.35 var(--font-display); letter-spacing: -0.01em; overflow-wrap: anywhere; } .host-result:first-child .host-info p b { font-size: 1.5rem; } .host-info p span { color: var(--label-2); } .host-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; } .host-open { margin-left: auto; }
@media (max-width: 821px) {
  .host-plane { height: calc(100svh - var(--tabbar-h) - var(--safe-b)); padding-top: calc(28px + var(--safe-t)); } .host-top, .host-hint, .host-results > header { flex-direction: column; gap: 4px; } .host-top p { text-align: start; }
  .host-ready { display: flex; flex-direction: column; gap: 18px; } .host-stage { flex: 1; } .host-file { align-self: stretch; } .host-file > b { font-size: 1.25rem; -webkit-line-clamp: 2; line-clamp: 2; } .host-result:nth-child(n) { gap: 16px; grid-template-columns: minmax(0, 1fr); } .host-actions .s-btn:not(.is-icon) { flex: 1; min-height: var(--tap); padding: 0 8px; }
}
</style>

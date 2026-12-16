<!--
  Appearance. The JSON text stays the single source of truth: the visual
  controls read from it and write back to it, and the whole page previews the
  draft until it is saved or abandoned.
-->
<template>
    <div class="custom-ui-settings">
        <!-- A real post, set in the look being chosen. Without a picture the words carry it alone. -->
        <section class="look" :class="{ 'is-type': !sample?.photo }" :aria-label="t('customUI.preview')">
            <SImage v-if="sample?.photo" class="look-photo" plain :src="sample.photo" alt="" />
            <div class="look-plane">
                <strong>{{ sample?.tag || t('customUI.sampleTag') }}</strong>
                <p class="clamp-3">{{ sample?.text || t('customUI.sampleText') }}</p>
                <div class="look-act" aria-hidden="true"><span class="s-btn is-prominent"><span class="s-btn-body">{{ t('customUI.samplePrimary') }}</span></span><span class="s-btn is-gray"><span class="s-btn-body">{{ t('customUI.sampleSecondary') }}</span></span></div>
            </div>
            <p class="look-by"><SAvatar :src="sample?.avatar ?? user.userInfo.avatar" :name="sample?.name ?? user.userInfo.nickname" :size="28" /><b class="truncate">{{ sample?.name ?? user.userInfo.nickname }}</b><span class="hash-link">#{{ sample?.tag || t('customUI.sampleTag') }}</span></p>
        </section>

        <section class="look-color">
            <header><h3>{{ t('customUI.accent') }}</h3><span>{{ accentName }}</span></header>
            <div class="look-accents" role="radiogroup" :aria-label="t('customUI.accent')">
                <button
                    v-for="item in accents" :key="item.key" type="button" role="radio" class="look-ink" :style="{ '--ink': item.value ? accentPlane(item.value) : '#bff09d' }"
                    :aria-checked="sameColor(item.value)" :aria-label="t(`customUI.colors.${item.key}`)" :title="t(`customUI.colors.${item.key}`)" @click="change('accentLight', item.value)"
                ><i-ph-check-bold v-if="sameColor(item.value)" /></button>
                <label class="look-ink is-custom" :class="{ 'is-on': customAccent }" :style="customAccent ? { '--ink': accentPlane(customAccent) } : undefined" :title="t('customUI.customColor')">
                    <input type="color" :value="draft?.accentLight || '#bff09d'" :aria-label="t('customUI.customColor')" @input="change('accentLight', ($event.target as HTMLInputElement).value.toUpperCase())"><i-ph-check-bold v-if="customAccent" /><i-ph-eyedropper v-else />
                </label>
            </div>
        </section>

        <SList>
            <div class="s-row look-row">
                <span class="s-row-main">{{ t('customUI.radius') }}</span>
                <SSegmented :label="t('customUI.radius')" :value="draft?.radius ?? 'sharp'" :options="radiusOptions" @update:value="change('radius', $event as CustomUIConfig['radius'])" />
            </div>
            <div class="s-row look-row">
                <span class="s-row-main">{{ t('customUI.density') }}</span>
                <SSegmented :label="t('customUI.density')" :value="draft?.density ?? 'comfortable'" :options="densityOptions" @update:value="change('density', $event as CustomUIConfig['density'])" />
            </div>
            <div class="s-row look-row">
                <span class="s-row-main"><span class="s-row-title">{{ t('customUI.width') }}</span><span class="s-row-sub">{{ t('customUI.widthHelp') }}</span></span>
                <SSegmented :label="t('customUI.width')" :value="draft?.contentWidth ?? 'standard'" :options="widthOptions" @update:value="change('contentWidth', $event as CustomUIConfig['contentWidth'])" />
            </div>
            <div class="s-row">
                <span class="s-row-main"><span class="s-row-title">{{ t('customUI.paper') }}</span><span class="s-row-sub">{{ t('customUI.paperHelp') }}</span></span>
                <SSwitch :value="draft?.surfaceStyle === 'paper'" :aria-label="t('customUI.paper')" @update:value="change('surfaceStyle', $event ? 'paper' : undefined)" />
            </div>
            <div class="s-row">
                <span class="s-row-main"><span class="s-row-title">{{ t('customUI.share') }}</span><span class="s-row-sub">{{ t('customUI.shareHelp') }}</span></span>
                <SSwitch v-model:value="shared" :disabled="!source.trim()" :aria-label="t('customUI.share')" />
            </div>
            <SListRow v-if="store.preference.config" button danger :chevron="false" :disabled="saving || store.loading" :title="t('customUI.reset')" @click="confirmReset" />
        </SList>

        <SDisclosure :title="t('customUI.jsonTitle')">
            <div class="look-json">
                <div class="official-example">
                    <h3>{{ t('customUI.officialName') }}</h3><p>{{ t('customUI.officialDescription') }}</p>
                    <div class="custom-ui-actions">
                        <SButton variant="tinted" :disabled="saving || store.loading" @click="loadExample">{{ t('customUI.loadExample') }}</SButton>
                        <SButton @click="copyExample">{{ t('customUI.copyExample') }}</SButton>
                        <a class="s-btn is-gray" :href="exampleDownload" download="paper-appearance.json"><span class="s-btn-body">{{ t('customUI.downloadExample') }}</span></a>
                    </div>
                </div>
                <SInput
                    ref="editor" v-model:value="source" type="textarea" class="config-editor" :autosize="{ minRows: 6, maxRows: 16 }" :invalid="invalid || !valid"
                    :placeholder="t('customUI.paste')" :input-props="{ 'aria-label': t('customUI.paste'), spellcheck: false }"
                />
                <SNotice v-if="invalid || !valid" tone="red">{{ t('customUI.invalid') }}</SNotice>
                <div class="custom-ui-actions">
                    <label class="s-btn is-gray look-file" for="custom-ui-file"><span class="s-btn-body"><i-ph-upload-simple-bold />{{ t('customUI.upload') }}</span><input id="custom-ui-file" type="file" class="sr-only" accept=".json,application/json" @change="readFile"></label>
                    <SButton @click="copyPrompt"><i-ph-copy-bold />{{ t('customUI.copyPrompt') }}</SButton>
                    <SButton variant="plain" :aria-expanded="showGuide" @click="showGuide = !showGuide">{{ t('customUI.guide') }}</SButton>
                </div>
                <Transition name="expand">
                    <div v-if="showGuide"><section class="custom-ui-guide"><p>{{ t('customUI.schemaVersion') }}</p><p>{{ t('customUI.schemaFields') }}</p><pre>{{ example }}</pre></section></div>
                </Transition>
            </div>
        </SDisclosure>

        <Transition name="look-save">
            <div v-if="dirty" class="look-save" role="region" :aria-label="t('customUI.unsaved')">
                <span>{{ t('customUI.unsaved') }}</span>
                <SButton variant="plain" :disabled="saving" @click="restore">{{ t('customUI.discard') }}</SButton>
                <SButton variant="tinted" :loading="saving" :disabled="store.loading || !source.trim() || !valid" @click="apply">{{ t('customUI.apply') }}</SButton>
            </div>
        </Transition>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import copy from 'copy-to-clipboard';
import { customUIFileLimit, customUIFromJSON, type CustomUIConfig } from '@/api/custom-ui';
import { getPosts } from '@/api/post';
import exampleSource from '@/assets/ui-examples/paper-appearance.json?raw';
import exampleDownload from '@/assets/ui-examples/paper-appearance.json?url';
import { accentPlane } from '@/composables/useAppearance';
import { useStoreCustomUI } from '@/store/customUI';
import { useStoreUser } from '@/store/user';
import { useDialog, useMessage, type Focusable } from '@/ui';
import { PostItemTypeEnum, VisibilityEnum } from '@/utils/IEnum';

const emit = defineEmits<{ working: [value: boolean] }>();
const { t } = useI18n();
const message = useMessage();
const dialog = useDialog();
const store = useStoreCustomUI();
const user = useStoreUser();
const showGuide = ref(false);
const source = ref('');
const editor = ref<Focusable>();
const shared = ref(false);
const invalid = ref(false);
const saving = ref(false);
const example = exampleSource.trim();

const accents = [
    { key: 'mint' }, { key: 'teal', value: '#7CD6DA' }, { key: 'sky', value: '#8EC5FA' }, { key: 'lilac', value: '#C2AEF5' },
    { key: 'rose', value: '#F7A9BF' }, { key: 'apricot', value: '#F8C07F' }, { key: 'lemon', value: '#EBDC6E' }, { key: 'umber', value: '#765428' },
] as { key: 'mint' | 'teal' | 'sky' | 'lilac' | 'rose' | 'apricot' | 'lemon' | 'umber'; value?: string }[];
const radiusOptions = computed(() => (['sharp', 'soft', 'rounded'] as const).map(value => ({ value, label: t(`customUI.radiusOptions.${value}`) })));
const densityOptions = computed(() => (['compact', 'comfortable'] as const).map(value => ({ value, label: t(`customUI.densityOptions.${value}`) })));
const widthOptions = computed(() => (['narrow', 'standard', 'wide'] as const).map(value => ({ value, label: t(`customUI.widthOptions.${value}`) })));

// The preview borrows a post from the forum, the member's own if there is one.
const sample = ref<{ photo: string; text: string; tag: string; name: string; avatar: string }>();
async function findSample() {
    if (!user.hasPermission('post.view')) return;
    try {
        const { list } = await getPosts({ query: null, type: 'search', style: 'newest', page: 1, page_size: 20 });
        const content = (post: Item.PostProps, type: PostItemTypeEnum) => post.contents?.find(item => Number(item.type) === type)?.content ?? '';
        const usable = (list ?? []).filter(post => post.visibility === VisibilityEnum.PUBLIC && content(post, PostItemTypeEnum.IMAGEURL) && content(post, PostItemTypeEnum.TEXT));
        const post = usable.find(item => item.user_id === user.userInfo.id) ?? usable[0];
        if (!post) return;
        const tags = typeof post.tags === 'string' ? post.tags.split(',') : Object.keys(post.tags ?? {});
        sample.value = {
            photo: content(post, PostItemTypeEnum.IMAGEURL), text: content(post, PostItemTypeEnum.TEXT).replace(/#[^\s#]+/g, '').trim(),
            tag: tags[0]?.trim() ?? '', name: post.user.nickname, avatar: post.user.avatar,
        };
    } catch { /* The words alone are a complete preview. */ }
}
onMounted(findSample);

const savedSource = computed(() => store.preference.config ? JSON.stringify(store.preference.config, null, 2) : '');
const dirty = computed(() => source.value.trim() !== savedSource.value || (!!source.value.trim() && shared.value !== store.preference.shared));
const valid = ref(true);
/** Last configuration that parsed, so a half-typed edit neither breaks nor resets the preview. */
const draft = ref<CustomUIConfig | null>(null);

watch(() => store.preference, restore, { immediate: true });
watch(source, (text) => {
    invalid.value = false;
    try {
        draft.value = text.trim() ? customUIFromJSON(text) : null;
        valid.value = true;
    } catch { valid.value = false; }
    store.preview = dirty.value ? draft.value : undefined;
}, { immediate: true });
watch(saving, value => emit('working', value));
onBeforeUnmount(() => { store.preview = undefined; });

const customAccent = computed(() => {
    const color = draft.value?.accentLight;
    return color && !accents.some(item => sameColor(item.value)) ? color : '';
});
function sameColor(value?: string) {
    return (draft.value?.accentLight ?? '').toUpperCase() === (value ?? '');
}

const accentName = computed(() => {
    const preset = accents.find(item => sameColor(item.value));
    return preset ? t(`customUI.colors.${preset.key}`) : customAccent.value;
});

function restore() {
    source.value = savedSource.value;
    shared.value = store.preference.shared;
}

function change<K extends keyof CustomUIConfig>(key: K, value: CustomUIConfig[K] | undefined) {
    const next: CustomUIConfig = { ...(draft.value ?? { version: 1 }) };
    if (value === undefined) delete next[key];
    else next[key] = value as CustomUIConfig[K];
    // Back to nothing but a version number on an account that never saved one: not a change.
    source.value = !store.preference.config && Object.keys(next).length === 1 ? '' : JSON.stringify(next, null, 2);
}

function loadExample() {
    source.value = example;
    invalid.value = false;
    void nextTick(() => editor.value?.focus());
}

function copyExample() {
    if (copy(example)) message.success(t('customUI.copied'));
}

function copyPrompt() {
    if (copy(`${t('customUI.prompt')}\n${t('customUI.schemaFields')}\n\n${example}`)) message.success(t('customUI.copied'));
}

async function readFile(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    try {
        if (file.size > customUIFileLimit) throw new Error('File too large');
        const text = await file.text();
        customUIFromJSON(text);
        source.value = text;
        invalid.value = false;
    } catch { invalid.value = true; }
}

async function persist(config: CustomUIConfig | null) {
    if (saving.value) return;
    saving.value = true;
    try {
        await store.save({ config, shared: Boolean(config && shared.value) });
        store.preview = undefined;
        message.success(t('common.operationSuccess'));
    } catch { /* The API client reports errors. */ }
    finally { saving.value = false; }
}

function apply() {
    try { void persist(customUIFromJSON(source.value)); }
    catch { invalid.value = true; }
}

function confirmReset() {
    dialog.warning({
        title: t('customUI.reset'), content: t('customUI.resetConfirm'),
        positiveText: t('customUI.resetAction'), negativeText: t('common.cancel'), danger: true,
        onPositiveClick: reset,
    });
}

function reset() { return persist(null); }
</script>

<style>
.custom-ui-settings { display: grid; grid-template-columns: minmax(0, 1fr); gap: clamp(40px, 5cqi, 60px); }
/* Picture and plane overlap on one corner, so colour, corners, type and buttons all show at once. */
.look { display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); grid-template-rows: 44px auto 44px auto; }
.look-photo { grid-area: 1 / 4 / 4 / 13; min-height: 340px; height: 100%; } .look-photo img { position: absolute; inset: 0; }
.look-plane { position: relative; display: flex; flex-direction: column; grid-area: 2 / 1 / 5 / 6; align-items: flex-start; min-width: 0; min-height: 250px; padding: clamp(18px, 3.4cqi, 30px); border-radius: var(--r-lg); background: var(--accent); transition: background-color 420ms ease, border-radius 420ms var(--ease-out); animation: s-unmask 900ms var(--tide) 160ms both; }
.look-plane strong { max-width: 100%; font: 750 1.75rem / 1.2 var(--font-display); letter-spacing: -0.03em; } .look-plane p { margin: 12px 0 24px; font: 500 1rem / 1.6 var(--font); } .look-act { display: flex; flex-wrap: wrap; gap: 8px; margin-top: auto; } .look-act .s-btn { pointer-events: none; } .look-act .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
.look-by { display: flex; grid-area: 4 / 7 / 5 / 13; justify-content: flex-end; align-items: center; align-self: start; gap: 9px; min-width: 0; padding: 14px 0 0 16px; font: var(--text-subhead); } .look-by b { font-weight: 600; } .look-by .hash-link { flex: none; }
.look.is-type { grid-template-rows: auto auto; } .look.is-type .look-plane { grid-area: 1 / 1 / 2 / 13; } .look.is-type .look-by { grid-area: 2 / 1 / 3 / 13; justify-content: flex-start; padding-left: 0; }

/* Colours stand like strips on a chart; the chosen one is the one the water reached. */
.look-color header { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-bottom: 14px; } .look-color h3 { font: var(--text-title-3); } .look-color header span { color: var(--label-2); font: var(--text-body); }
.look-accents { display: grid; grid-template-columns: repeat(9, minmax(0, 1fr)); border-bottom: 1px solid var(--label); }
.look-ink { position: relative; display: grid; align-items: end; justify-items: center; height: 84px; padding-bottom: 10px; overflow: hidden; color: #0e150d; font-size: 20px; cursor: pointer; } .look-ink::before { content: ''; position: absolute; inset: 0; background: var(--ink); transform: translateY(50%); transition: transform 620ms var(--tide), background-color 260ms ease; } .look-ink > svg { position: relative; animation: s-fade 300ms ease 200ms both; }
.look-ink:is([aria-checked='true'], .is-on)::before { transform: none; } .look-ink.is-custom { --ink: var(--surface-3); color: var(--label); } .look-ink.is-custom.is-on { color: #0e150d; } .look-ink input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer; } .look-ink:focus-visible, .look-ink:has(input:focus-visible) { outline: 2px solid var(--label); outline-offset: -4px; }
@media (hover: hover) { .look-ink:not([aria-checked='true'], .is-on):hover::before { transform: translateY(30%); } }

.look-row { flex-wrap: wrap; gap: 2px 24px; } .look-row .s-row-main { flex: 1 1 140px; } .look-row .s-seg { flex: none; }
.look-json { display: grid; gap: 28px; grid-template-columns: minmax(0, 1fr); } .custom-ui-actions { display: flex; flex-wrap: wrap; gap: 8px; } .official-example h3 { font: var(--text-title-3); } .official-example p { margin: 4px 0 16px; color: var(--label-2); font: var(--text-callout); }
.s-input textarea.config-editor { font: 0.875rem / 1.6 var(--font-mono); } @media (pointer: coarse) { .s-input textarea.config-editor { font-size: 1rem; } } .look-file { cursor: pointer; } .look-file:focus-within { outline: 2px solid var(--label); outline-offset: 3px; }
.custom-ui-guide { display: grid; gap: 14px; grid-template-columns: minmax(0, 1fr); color: var(--label-2); font: var(--text-callout); } .custom-ui-guide pre { margin: 0; padding: 18px 0; overflow: auto; border-block: 1px solid var(--line); color: var(--label); font: 0.8125rem / 1.6 var(--font-mono); }

.look-save { position: sticky; z-index: 20; bottom: 0; display: flex; align-items: center; gap: 6px; min-height: 72px; padding: 12px 16px 12px 24px; color: var(--surface); background: var(--label); } .look-save > span { flex: 1; min-width: 0; font: 600 1rem / 1.35 var(--font); } .look-save .s-btn.is-plain { color: inherit; } .look-save .s-btn.is-plain:hover { background: rgb(255 255 255 / 0.14) !important; }
.look-save-enter-active { transition: clip-path 560ms var(--tide); } .look-save-leave-active { transition: clip-path 300ms var(--tide); } .look-save-enter-from, .look-save-leave-to { clip-path: inset(100% 0 0 0); } .look-save-enter-to, .look-save-leave-from { clip-path: inset(0); }
@container pane (max-width: 560px) {
    .look { grid-template-rows: auto 40px auto auto; } .look-photo { grid-area: 1 / 1 / 3 / 11; min-height: 0; height: auto; aspect-ratio: 5 / 4; } .look-plane { grid-area: 2 / 3 / 4 / 13; min-height: 200px; } .look-by { grid-area: 4 / 1 / 5 / 13; justify-content: flex-start; padding-left: 0; }
    .look-accents { grid-template-columns: repeat(5, minmax(0, 1fr)); border: 0; row-gap: 10px; } .look-ink { height: 76px; padding-bottom: 8px; border-bottom: 1px solid var(--label); }
    .look-row { padding-bottom: 4px !important; }
}
@media (max-width: 821px) { .look-save { bottom: calc(var(--tabbar-h) + var(--safe-b)); margin-inline: calc(var(--gutter) * -1); padding-inline: var(--gutter) calc(var(--gutter) - 4px); } }
</style>

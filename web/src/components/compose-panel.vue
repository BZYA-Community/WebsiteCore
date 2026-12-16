<!-- Writing the interactive part of a post: answers to choose from, or the people a team still needs. -->
<template>
  <section class="cpanel" :aria-label="t(`panel.kind.${draft.kind}`)">
    <header><h3>{{ t(`panel.compose.${draft.kind}`) }}</h3><button type="button" :aria-label="`${t('common.delete')} ${t(`panel.kind.${draft.kind}`)}`" @click="emit('remove')"><i-ph-x-bold /></button></header>
    <template v-if="draft.kind === 'poll'">
      <TransitionGroup name="list" tag="ul">
        <li v-for="(option, i) in draft.options" :key="option.key"><input v-model="option.text" :maxlength="40" :placeholder="t('panel.optionPlaceholder', { n: i + 1 })" :aria-label="t('panel.optionPlaceholder', { n: i + 1 })" @keydown.enter.prevent="addOption(i)"><button v-if="draft.options.length > 2" type="button" :aria-label="`${t('common.delete')} ${option.text || i + 1}`" @click="draft.options.splice(i, 1)"><i-ph-minus-bold /></button></li>
      </TransitionGroup>
      <button v-if="draft.options.length < 10" type="button" class="cpanel-add" @click="addOption()"><i-ph-plus-bold />{{ t('panel.addOption') }}</button>
      <label class="cpanel-switch"><span>{{ t('panel.allowMultiple') }}</span><SSwitch v-model:value="draft.multiple" :aria-label="t('panel.allowMultiple')" /></label>
    </template>
    <template v-else-if="draft.kind === 'team'">
      <TransitionGroup name="list" tag="ul">
        <li v-for="(role, i) in draft.roles" :key="role.key"><input v-model="role.text" :maxlength="40" :placeholder="t(`panel.roleExample.${Math.min(i, 3)}`)" :aria-label="t('panel.roleName', { n: i + 1 })" @keydown.enter.prevent="addRole(i)"><SNumber v-model:value="role.seats" :min="1" :max="20" :precision="0" :aria-label="t('panel.seats')" /><button v-if="draft.roles.length > 1" type="button" :aria-label="`${t('common.delete')} ${role.text || i + 1}`" @click="draft.roles.splice(i, 1)"><i-ph-minus-bold /></button></li>
      </TransitionGroup>
      <button v-if="draft.roles.length < 8" type="button" class="cpanel-add" @click="addRole()"><i-ph-plus-bold />{{ t('panel.addRole') }}</button>
    </template>
    <p v-else-if="draft.kind === 'question'">{{ t('panel.questionHint') }}</p>
    <template v-else>
      <p>{{ t('panel.updateFor', { name: draft.projectTitle }) }}</p>
      <ul><li><input v-model="draft.version" :maxlength="64" :placeholder="t('panel.versionPlaceholder')" :aria-label="t('panel.versionPlaceholder')"></li></ul>
    </template>
    <div v-if="draft.kind === 'poll' || draft.kind === 'team'" class="cpanel-until"><span>{{ t('panel.deadline') }}</span><SSegmented v-model:value="draft.days" variant="pills" :options="spans" :label="t('panel.deadline')" /></div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { panelLine, type PanelDraft, type PanelLine } from '@/utils/panel';

const draft = defineModel<PanelDraft>('draft', { required: true });
const emit = defineEmits<{ remove: [] }>();
const { t } = useI18n();
const spans = computed(() => [...(draft.value.kind === 'team' ? [7, 14, 30] : [1, 3, 7]).map((n) => ({ value: n, label: t('panel.days', { n }) })), { value: 0, label: t('panel.noLimit') }]);
async function add(list: PanelLine[], most: number, after?: number) {
  if (list.length >= most) return;
  const next = panelLine();
  list.splice(after === undefined ? list.length : after + 1, 0, next);
  await nextTick();
  document.querySelectorAll<HTMLInputElement>('.cpanel li > input')[list.indexOf(list.find((item) => item.key === next.key)!)]?.focus();
}
const addOption = (after?: number) => add(draft.value.options, 10, after);
const addRole = (after?: number) => add(draft.value.roles, 8, after);
</script>

<style>
.cpanel { display: grid; grid-template-columns: minmax(0, 1fr); align-content: start; gap: 4px; } .cpanel > header { display: flex; align-items: center; justify-content: space-between; min-height: 48px; } .cpanel h3 { font: var(--text-title-3); } .cpanel > header button, .cpanel li > button { display: grid; place-items: center; flex: none; width: 44px; height: 44px; margin-right: -12px; } .cpanel > p { font: var(--text-body); }
.cpanel ul { position: relative; margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--label); } .cpanel li { display: flex; align-items: center; gap: 12px; min-height: 56px; border-bottom: 1px solid color-mix(in srgb, var(--label) 24%, transparent); transition: border-color 200ms ease; } .cpanel li:focus-within { border-color: var(--label); } .cpanel li > input { flex: 1; min-width: 0; min-height: 55px; border: 0; outline: 0; color: var(--label); background: none; font: 600 1.125rem / 1.4 var(--font); }
.cpanel .s-number { flex: none; width: 136px; border: 0; }
.cpanel-add { display: inline-flex; align-items: center; justify-self: start; gap: 10px; min-height: 52px; font: 600 1rem / 1.4 var(--font); } .cpanel-switch { display: flex; align-items: center; justify-content: space-between; min-height: 52px; border-top: 1px solid color-mix(in srgb, var(--label) 24%, transparent); font: 500 1rem / 1.4 var(--font); }
.cpanel-until { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0 20px; border-top: 1px solid color-mix(in srgb, var(--label) 24%, transparent); font: 500 1rem / 1.4 var(--font); } .cpanel .s-seg button { color: color-mix(in srgb, var(--label) 76%, var(--accent)); } .cpanel .s-seg button[aria-selected='true'] { color: var(--label); } .cpanel .s-seg-thumb::after { bottom: 6px; height: 2px; background: var(--label); }
</style>

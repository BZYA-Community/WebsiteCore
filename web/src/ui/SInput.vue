<template>
  <div class="s-input" :class="[`is-${size}`, { 'is-area': type === 'textarea', 'is-disabled': disabled, 'is-invalid': invalid, 'is-bare': bare }]">
    <span v-if="$slots.prefix" class="s-input-fix"><slot name="prefix" /></span>
    <textarea
      v-if="type === 'textarea'" ref="el" :value="value ?? ''" :rows="minRows" :placeholder="placeholder" :disabled="disabled" :readonly="readonly" :maxlength="maxlength" v-bind="{ ...$attrs, ...inputProps }"
      :aria-invalid="invalid || undefined" @input="onInput" @change="emit('change', ($event.target as HTMLTextAreaElement).value)"
    />
    <input
      v-else ref="el" :value="value ?? ''" :type="type === 'password' && peek ? 'text' : type" :placeholder="placeholder" :disabled="disabled" :readonly="readonly" :maxlength="maxlength" v-bind="{ ...$attrs, ...inputProps }"
      :aria-invalid="invalid || undefined" @input="onInput" @change="emit('change', ($event.target as HTMLInputElement).value)"
    >
    <span v-if="showCount && maxlength" class="s-input-count num">{{ [...(value ?? '')].length }}/{{ maxlength }}</span>
    <button v-if="clearable && value && !disabled" type="button" class="s-input-btn" :aria-label="t('common.clear')" @click="clear"><i-ph-x-circle-fill /></button>
    <button v-if="type === 'password'" type="button" class="s-input-btn" :aria-label="t(peek ? 'common.hidePassword' : 'common.showPassword')" :aria-pressed="peek" @click="peek = !peek"><i-ph-eye-slash v-if="peek" /><i-ph-eye v-else /></button>
    <span v-if="$slots.suffix" class="s-input-fix"><slot name="suffix" /></span>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{
  value?: string | null; type?: string; size?: 'sm' | 'md' | 'lg'; placeholder?: string; disabled?: boolean; readonly?: boolean; maxlength?: number; clearable?: boolean; showCount?: boolean;
  /** textarea grows between these row counts */
  autosize?: boolean | { minRows?: number; maxRows?: number }; invalid?: boolean; bare?: boolean; inputProps?: Record<string, unknown>;
}>(), { value: '', type: 'text', size: 'md', placeholder: '', maxlength: undefined, autosize: true, inputProps: () => ({}) });
const emit = defineEmits<{ 'update:value': [value: string]; change: [value: string]; clear: [] }>();
const { t } = useI18n();
const el = ref<HTMLInputElement | HTMLTextAreaElement | null>(null);
const peek = ref(false);
const minRows = computed(() => (typeof props.autosize === 'object' && props.autosize.minRows) || (props.autosize === true ? 2 : 3));
const maxRows = computed(() => (typeof props.autosize === 'object' && props.autosize.maxRows) || 14);
function fit() {
  const node = el.value;
  if (props.type !== 'textarea' || !node || !props.autosize) return;
  node.style.height = 'auto';
  if (!node.scrollHeight) return; // mounted inside a hidden tab: keep the natural height
  const line = Number.parseFloat(getComputedStyle(node).lineHeight) || 24;
  node.style.height = `${Math.min(node.scrollHeight, line * maxRows.value + 20)}px`;
}
async function onInput(event: Event) {
  const node = event.target as HTMLInputElement;
  emit('update:value', node.value);
  await nextTick();
  // A controlled parent may reject or trim the value.
  if (props.value !== undefined && props.value !== null && node.value !== props.value) node.value = props.value;
}
function clear() { emit('update:value', ''); emit('clear'); el.value?.focus(); }
watch(() => props.value, () => nextTick(fit));
onMounted(fit);
defineExpose({ focus: () => el.value?.focus(), blur: () => el.value?.blur(), select: () => el.value?.select(), el });
</script>
<style>
/* A field is a line to write on. Focus draws the line in ink. */
.s-input { position: relative; display: flex; align-items: center; gap: 10px; width: 100%; min-width: 0; min-height: var(--control-lg); padding: 0; border-bottom: 1px solid var(--line-strong); background: linear-gradient(var(--label), var(--label)) 0 100% / 0% 2px no-repeat; font: var(--text-body); transition: background-size 460ms var(--ease-out), border-color 160ms ease; }
.s-input.is-sm { min-height: 44px; } .s-input.is-lg { min-height: 60px; font: 500 1.25rem / 1.4 var(--font); }
.s-input input, .s-input textarea { flex: 1; width: 100%; min-width: 0; padding: 0; border: 0; border-radius: 0; outline: 0; background: none; appearance: none; } .s-input input { align-self: center; min-height: 44px; line-height: 1.4; } .s-input input[type='search']::-webkit-search-cancel-button { display: none; }
.s-input.is-area { align-items: flex-end; } .s-input textarea { display: block; padding: 12px 0; resize: none; line-height: 1.6; }
@media (hover: hover) { .s-input:hover:not(.is-disabled) { border-color: var(--label); } } .s-input:focus-within:not(.is-disabled) { background-size: 100% 2px; }
.s-input.is-invalid { border-color: var(--red); background-image: linear-gradient(var(--red), var(--red)); } .s-input.is-disabled { opacity: 0.5; }
.s-input.is-bare { border: 0; background: none; }
.s-input-fix { display: inline-flex; align-items: center; flex: none; color: var(--label-2); font-size: 1.15em; } .s-input-btn { display: grid; flex: none; place-items: center; width: 32px; height: 32px; color: var(--label-3); font-size: 18px; } .s-input-btn:hover { color: var(--label); } .s-input-count { flex: none; align-self: flex-end; padding-bottom: 14px; color: var(--label-3); font: var(--text-footnote); } .s-input:not(.is-area) .s-input-count { align-self: center; padding: 0; }
input:-webkit-autofill { -webkit-text-fill-color: var(--label); transition: background-color 99999s; }
</style>

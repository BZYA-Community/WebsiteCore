<script setup lang="ts">
import { computed, ref } from 'vue';
import { api, readIdentity, problem } from './client';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
import Badge from '../components/Badge.vue';
import { badgeToken, type BadgeStyle } from '../data/catalog';

const props = defineProps<{
  id: number;
  name: string;
  current?: BadgeStyle;
  operator?: boolean;
}>();
const emit = defineEmits<{ saved: [] }>();
const form = ref<BadgeStyle>();
const mode = ref<'auto' | 'custom' | 'hidden'>('custom');
const busy = ref(false);
const failure = ref('');
const preview = computed(() => badgeToken(form.value));
const colors = [
  '#6242A0',
  '#107063',
  '#CE920C',
  '#2878C5',
  '#903C52',
  '#3F5065',
];
function open() {
  const current = props.current;
  failure.value = '';
  mode.value = current?.hidden ? 'hidden' : 'custom';
  form.value = {
    label: current?.label || props.name.slice(0, 24),
    color: current?.color || colors[0],
    priority: current?.priority || (props.operator ? 100 : 50),
  };
}
async function save() {
  if (!form.value || busy.value) return;
  busy.value = true;
  failure.value = '';
  try {
    await api('admin/identity/badge', {
      id: props.id,
      operator: !!props.operator,
      expected: props.current,
      mode: mode.value,
      badge: mode.value === 'auto' ? undefined : form.value,
    });
    form.value = undefined;
    notify(t('identity.badgeUpdated'));
    await readIdentity();
    emit('saved');
  } catch (e) {
    failure.value = problem(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <button
    class="btn soft group-seal"
    type="button"
    :aria-label="t('identity.setBadge') + ' · ' + name"
    @click="open"
  >
    <Badge v-if="badgeToken(current)" :badge="badgeToken(current)" expanded />
    <template v-else
      ><Icon name="seal-check-fill" />{{
        current?.hidden ? t('identity.hidden') : t('identity.badge')
      }}</template
    >
  </button>
  <Dialog v-if="form" :title="t('identity.badge') + ' · ' + name" @close="!busy && (form = undefined)">
    <form class="ops-form seal-form" @submit.prevent="save">
      <label class="field"
        >{{ t('identity.display') }}
        <select v-model="mode" name="badgeMode">
          <option value="custom">{{ t('identity.custom') }}</option>
          <option value="auto">{{ t('identity.defaultForRole') }}</option>
          <option value="hidden">{{ t('identity.hideBadge') }}</option>
        </select>
      </label>
      <template v-if="mode === 'custom'">
        <label class="field"
          >{{ t('identity.publicLabel')
          }}<input required maxlength="24" name="badgeLabel" v-model.trim="form.label"
        /></label>
        <div class="field">
          <label for="badgeColor">{{ t('identity.badgeColor') }}</label>
          <div class="seal-picker">
            <button
              v-for="color of colors"
              :key="color"
              type="button"
              :aria-label="color"
              :aria-pressed="form.color.toUpperCase() === color"
              :style="{ background: color }"
              @click="form.color = color"
            ></button>
            <input
              type="color"
              name="badgeColor"
              id="badgeColor"
              :aria-label="t('identity.customColor')"
              v-model="form.color"
            />
            <input
              type="text"
              name="badgeHex"
              :aria-label="t('identity.hexColor')"
              pattern="#[0-9A-Fa-f]{6}"
              required
              maxlength="7"
              v-model.trim="form.color"
            />
          </div>
        </div>
        <div class="seal-preview">
          <strong>{{ t('identity.preview') }}</strong
          ><Badge :badge="preview" expanded />
        </div>
      </template>
      <label class="field" v-if="mode !== 'auto' && !operator"
        >{{ t('identity.priority1100') }}
        <input
          name="badgePriority"
          type="number"
          min="1"
          max="100"
          step="1"
          required
          v-model.number="form.priority"
        />
      </label>
      <p class="muted">
        {{
          operator
            ? t('identity.onlyOperatorsDoesNotGrantOperatorAccess')
            : t('identity.highestCustomPriorityWinsThenOldestGroup')
        }}
      </p>
      <p v-if="failure" role="alert">{{ failure }}</p>
      <footer class="row">
        <button class="btn border" type="button" :disabled="busy" @click="form = undefined">
          {{ t('common.cancel') }}
        </button>
        <button class="btn primary" :disabled="busy || (mode === 'custom' && !preview)">
          {{ t('identity.saveBadge') }}
        </button>
      </footer>
    </form>
  </Dialog>
</template>
<style>
.group-seal .identity {
  min-width: 0;
  max-width: 11em;
}
.group-seal .identity > span {
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}
.seal-picker,
.seal-preview {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.seal-picker button,
.seal-form .seal-picker input[type='color'] {
  height: 28px;
  width: 28px;
  border-radius: 50%;
  padding: 0;
  cursor: pointer;
}
.seal-picker button[aria-pressed='true'] {
  outline: 2px solid #8998a7;
  outline-offset: 2px;
}
.seal-form .seal-picker input[type='color']::-webkit-color-swatch-wrapper {
  padding: 0;
}
.seal-form .seal-picker input[type='color']::-webkit-color-swatch {
  border: 0;
  border-radius: 50%;
}
.seal-form .seal-picker input[type='text'] {
  width: 100px;
  font: 14px monospace;
}
.seal-form.ops-form {
  gap: 15px;
}
.seal-form .field {
  margin: 0;
}
.seal-preview {
  background: var(--wash);
  padding: 14px;
  border-radius: 10px;
  font-size: 14px;
}
.seal-preview .identity {
  flex: 1;
  overflow-wrap: anywhere;
}
.seal-form footer {
  justify-content: flex-end;
  gap: 10px;
}
</style>

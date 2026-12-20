<script setup lang="ts">
import { computed, useId } from 'vue';
import { t } from '../locales';
import Badge from '../components/Badge.vue';
import { badgeToken } from '../data/catalog';
import { type BadgeDraft, badgeValue } from './group-badge';

const props = defineProps<{ name: string; operator?: boolean }>();
const form = defineModel<BadgeDraft>({ required: true });
const colorId = useId();
const preview = computed(() => badgeToken(badgeValue(form.value, props.name)));
const colors = [
  '#6242A0',
  '#107063',
  '#CE920C',
  '#2878C5',
  '#903C52',
  '#3F5065',
];
</script>
<template>
  <div class="badge-fields">
    <label class="field"
      >{{ t('identity.badgeSettings') }}
      <select v-model="form.mode" name="badgeMode">
        <option value="custom">{{ t('identity.custom') }}</option>
        <option value="auto">{{ t('identity.defaultForRole') }}</option>
        <option value="hidden">{{ t('identity.hideBadge') }}</option>
      </select>
    </label>
    <template v-if="form.mode === 'custom'">
      <label class="field"
        >{{ t('identity.publicLabel')
        }}<input
          maxlength="24"
          name="badgeLabel"
          :placeholder="name || t('identity.useGroupName')"
          v-model.trim="form.label"
      /></label>
      <div class="field">
        <label :for="colorId">{{ t('identity.badgeColor') }}</label>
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
            :id="colorId"
            :aria-label="t('identity.customColor')"
            :value="/^#[0-9a-f]{6}$/i.test(form.color) ? form.color : '#6242A0'"
            @input="form.color = ($event.target as HTMLInputElement).value"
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
    <label class="field" v-if="form.mode !== 'auto' && !operator"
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
  </div>
</template>
<style>
.seal-picker,
.seal-preview {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.seal-picker button,
.badge-fields .seal-picker input[type='color'] {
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
.badge-fields .seal-picker input[type='color']::-webkit-color-swatch-wrapper {
  padding: 0;
}
.badge-fields .seal-picker input[type='color']::-webkit-color-swatch {
  border: 0;
  border-radius: 50%;
}
.badge-fields .seal-picker input[type='text'] {
  width: 100px;
  font: 14px monospace;
}
.badge-fields {
  display: grid;
  min-width: 0;
  gap: 15px;
}
.badge-fields .field {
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
.badge-fields > .muted {
  font-size: 13px;
  line-height: 1.6;
}
.badge-fields .seal-picker input[type='color'] {
  min-height: 28px;
}
</style>

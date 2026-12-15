<template>
  <div class="settings-index">
    <section v-for="group in groups" :key="group.id" class="settings-group"
        :aria-labelledby="'settings-group-' + group.id">
      <h2 :id="'settings-group-' + group.id">{{ group.title }}</h2>
      <ul class="settings-list">
        <li v-for="row in group.rows" :key="row.id">
          <button type="button" class="settings-row" aria-haspopup="dialog" @click="emit('open', row.id)">
            <span class="settings-label">
              {{ row.title }}
              <span v-if="row.expression" class="row-expression" aria-hidden="true">{{ row.expression }}</span>
            </span>
            <n-avatar v-if="row.id === 'avatar'" :size="30" :src="avatar" round />
            <n-text v-else-if="row.detail" depth="3" class="row-detail">{{ row.detail }}</n-text>
            <n-icon :component="ChevronRight" :size="18" class="row-chevron" aria-hidden="true" />
          </button>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup lang="ts" generic="Key extends string">
import { ChevronRight } from '@vicons/tabler';

defineProps<{
  avatar?: string;
  groups: { id: string; title: string; rows: { id: Key; title: string; detail?: string; expression?: string }[] }[];
}>();
const emit = defineEmits<{ open: [id: Key] }>();
</script>

<style scoped>
.settings-index {
  display: grid;
  gap: 24px;
  min-width: 0;
  padding-block: 20px 24px;
}
.settings-group {
  min-width: 0;
}
.settings-group h2 {
  color: var(--paper-ink, inherit);
  font-family: var(--paper-heading, inherit);
  font-size: 0.9rem;
  font-weight: 600;
  margin: 0 0 8px;
  padding-inline: var(--settings-inset, 16px);
}
.settings-list {
  border-block: 1px solid var(--settings-rule);
  list-style: none;
  margin: 0;
  padding: 0;
}
.settings-list li + li {
  border-block-start: 1px solid var(--settings-rule);
}
.settings-row {
  align-items: center;
  background: transparent;
  border: 0;
  border-radius: 0;
  color: inherit;
  cursor: pointer;
  display: grid;
  font: inherit;
  gap: 10px;
  grid-template-columns: minmax(0, 1fr) minmax(0, auto) 18px;
  min-height: 52px;
  padding: 8px var(--settings-inset, 16px);
  text-align: start;
  width: 100%;
}
.settings-row:hover {
  background: color-mix(in srgb, currentColor 6%, transparent);
}
.settings-row:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: -3px;
}
.settings-label, .row-detail {
  min-width: 0;
  overflow-wrap: anywhere;
}
.row-expression {
  font-size: 0.82em;
  margin-inline-start: 4px;
  opacity: 0.65;
  white-space: nowrap;
}
.row-detail {
  font-size: 0.85rem;
  max-width: min(38vw, 240px);
  text-align: end;
}
.row-chevron {
  grid-column: 3;
  opacity: 0.65;
}
</style>

<script setup lang="ts">
import { computed, reactive, ref, nextTick } from 'vue';
import { type WorkDraft } from '../store';
import { t } from '../locales';
import { githubRepository, safeLink } from '../data/projects';

const props = defineProps<{ draft: WorkDraft }>();
const emit = defineEmits<{ patch: [fields: Partial<WorkDraft>] }>();
function link(key: 'github' | 'url') {
  return computed({
    get: () => props.draft[key],
    set: (value: string) => emit('patch', { [key]: value }),
  });
}
const links = reactive({ github: link('github'), url: link('url') });
const fields = [
  { key: 'github', icon: 'github-logo', validate: githubRepository },
  { key: 'url', icon: 'link-simple', validate: safeLink },
] as const;
type Field = (typeof fields)[number]['key'];
const container = ref<HTMLElement>();
const touched = ref({ github: false, url: false });
const paper = computed(() => props.draft.type === 'paper');
const label = (field: Field) =>
  field === 'github'
    ? t('writer.githubRepository')
    : paper.value
      ? t('writer.paperLink')
      : t('writer.demoLink');
const invalid = computed(() =>
  fields
    .filter(({ key, validate }) => {
      const value = props.draft[key].trim();
      return value && !validate(value);
    })
    .map(({ key }) => key),
);
const showError = (key: Field) =>
  touched.value[key] && invalid.value.includes(key);

function commit() {
  if (!invalid.value.length) return true;
  touched.value = { github: true, url: true };
  nextTick(() => {
    const el = container.value?.querySelector<HTMLInputElement>(
      '[aria-invalid="true"]',
    );
    el?.scrollIntoView({ block: 'center' });
    el?.focus({ preventScroll: true });
  });
  return false;
}
defineExpose({ commit });
</script>
<template>
  <div class="work-links" ref="container">
    <div v-for="{ key, icon } in fields" :key="key" class="link-field">
      <label :class="{ invalid: showError(key) }">
        <Icon :name="icon" />
        <span>{{ key === 'github' ? t('common.githubRepo') : label(key) }}</span>
        <input
          :name="key"
          v-model="links[key]"
          :title="draft[key] || t('writer.optional')"
          :aria-label="label(key)"
          :aria-invalid="showError(key)"
          :aria-describedby="showError(key) ? 'issue-' + key : undefined"
          :placeholder="key === 'github' ? t('writer.ownerRepo') : 'https://'"
          inputmode="url"
          autocomplete="off"
          autocapitalize="none"
          spellcheck="false"
          maxlength="1600"
          @blur="touched[key] = true"
          @keydown.enter.prevent="touched[key] = true"
        />
      </label>
      <p v-if="showError(key)" :id="'issue-' + key" role="alert">
        {{
          key === 'github'
            ? t('writer.enterGithubRepositoryUrlOrOwnerRepo')
            : t('writer.enterFullHttpsUrlWithoutCredentials')
        }}
      </p>
    </div>
  </div>
</template>
<style scoped>
.work-links {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin-top: 20px;
}
.link-field label {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 13px;
  background: #f7f8fa;
  border: 1px solid #e8ebef;
  border-radius: 7px;
  color: #465466;
  font-size: 14px;
  white-space: nowrap;
}
.link-field label:focus-within {
  border-color: var(--link);
  background: white;
  box-shadow: 0 0 0 2px #365b8024;
}
.link-field .icon {
  font-size: 17px;
}
.link-field span {
  font-weight: 560;
}
.link-field input {
  flex: 1;
  width: 100%;
  padding: 0 0 0 10px;
  color: var(--ink);
  border: none;
  border-left: 1px solid #dce1e7;
  border-radius: 0;
  outline: none;
  background: transparent;
}
.link-field input::placeholder {
  color: #697482;
}
.link-field input:not(:focus) {
  text-overflow: ellipsis;
}
.link-field label.invalid {
  border-color: #a14734;
}
.link-field p {
  margin-top: 5px;
  font-size: 13px;
  color: #993c34;
}
@container editor (max-width:560px) {
  .work-links {
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
    margin-top: 16px;
  }
  .link-field span {
    min-width: 6.2em;
  }
  .link-field label:focus-within span {
    display: none;
  }
  .link-field label:focus-within input {
    border: 0;
    padding-left: 0;
  }
  .link-field span:lang(en) {
    min-width: 6.75em;
  }
}
@media (max-width: 840px) {
  .link-field input {
    font-size: 16px;
  }
  .link-field label {
    font-size: 13px;
    min-height: 42px;
    padding: 0 10px;
    gap: 7px;
  }
}
</style>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { policies, references, version } from '../data/agreements';
import { localize } from '../store';
import { t } from '../locales';
const props = defineProps<{ initial?: string }>();
const selected = ref(props.initial || 'terms');
watch(
  () => props.initial,
  (id) => (selected.value = id || 'terms'),
);
const policy = computed(
  () => policies.find((p) => p.id === selected.value) || policies[0],
);
</script>
<template>
  <section class="policies">
    <div class="menu-tabs">
      <button
        v-for="p of policies"
        :key="p.id"
        :aria-pressed="p.id === policy.id"
        :class="{ active: p.id === policy.id }"
        @click="selected = p.id"
        type="button"
      >
        {{ localize(p.name) }}
      </button>
    </div>
    <div class="legal-version">
      {{
        t('auth.starisleCommunityRules')
      }}
      · {{ version }}
    </div>
    <section v-for="(section, i) in policy.sections" :key="i">
      <h3>{{ i + 1 }}. {{ localize(section.heading) }}</h3>
      <p>{{ localize(section.body) }}</p>
    </section>
    <details>
      <summary>{{ t('auth.legalReferencesChinese') }}</summary>
      <a v-for="[zh, en, url] of references" :key="url" :href="url" target="_blank" rel="noopener noreferrer"
        >{{ localize([zh, en]) }} <Icon name="arrow-up-right"
      /></a>
    </details>
  </section>
</template>
<style>
dialog:has(.policies) {
  max-width: min(95vw, 760px);
  width: 100%;
  overscroll-behavior: contain;
}
dialog:has(.policies) .dialog-body > header {
  position: sticky;
  top: 0;
  background: white;
  padding: 18px 0 12px;
  z-index: 3;
  margin: 0;
}
dialog:has(.policies) .dialog-body {
  padding-top: 0;
}
.policies {
  overflow-wrap: anywhere;
}
.policies .menu-tabs {
  gap: 22px;
}
.policies .legal-version {
  font-size: 13px;
  color: var(--muted);
  margin: 18px 0 26px;
}
.policies h3 {
  font-size: 17px;
  margin: 25px 0 10px;
}
.policies p {
  color: #414c59;
  line-height: 1.95;
  font-size: 15px;
}
.policies details {
  margin-top: 25px;
  border-top: 1px solid var(--edge);
  padding: 20px 0;
}
.policies summary {
  cursor: pointer;
  font-weight: 570;
}
.policies details a {
  display: block;
  margin-top: 12px;
  color: var(--link);
  font-size: 14px;
}
.policies details a:hover {
  text-decoration: underline;
}
@media (max-width: 460px) {
  .policies .menu-tabs {
    gap: 14px;
  }
  .policies .menu-tabs button {
    font-size: 13px;
  }
  .policies p {
    font-size: 14px;
  }
}
</style>

<script setup lang="ts">
import { curated, pair } from '../service/operations';
import ListFrame from '../components/ListFrame.vue';
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { includes, account, localize } from '../store';
import { t } from '../locales';
import { connected } from '../service/env';
import { canCreateWork, signed } from '../service/client';
import { useFeed } from '../service/useFeed';
import { projectEntry } from '../service/publications';
import { entries as localEntries, subjects } from '../data/projects';
import { tagKey } from '../data/tags';
import ProjectCard from '../components/ProjectCard.vue';
import Search from '../components/Search.vue';
const route = useRoute();
const router = useRouter();
const query = ref('');
const tab = computed(() => String(route.query.tab || 'all'));
const directions = computed(() => {
  const rows = curated('subject');
  return rows
    ? [
        { i: 0, s: subjects[0] },
        ...rows.map((r) => ({ i: Number(r.code), s: pair(r) })),
      ]
    : subjects.map((s, i) => ({ i, s }));
});
const group = ref(0);
const tag = computed(() =>
  typeof route.query.tag === 'string' ? route.query.tag : '',
);
const limit = ref(12);
const source = connected
  ? useFeed(
      computed(() => (tab.value === 'saved' ? 'saved' : '')),
      'projects',
    )
  : undefined;
const entries = computed(() =>
  source
    ? source.items.value.map((row) => projectEntry(row))
    : localEntries.value,
);
const loading = computed(
  () => !!source?.loading.value && !entries.value.length,
);
const filtered = computed(() =>
  entries.value.filter((e) => {
    if (group.value !== 0 && e.subject !== group.value) return false;
    if (
      tab.value === 'saved' &&
      !(e.remote?.saved ?? account.value.saved.includes('work/' + e.id))
    )
      return false;
    if (
      (tab.value === 'paper' || tab.value === 'project') &&
      e.type !== tab.value &&
      e.type !== 'both'
    )
      return false;
    if (tag.value && !e.tags.some((v) => tagKey(v) === tagKey(tag.value)))
      return false;
    const q = query.value.trim();
    if (/^[#＃]/.test(q))
      return e.tags.some((v) => tagKey(v).includes(tagKey(q.slice(1))));
    return includes(
      [e.title, e.author, e.tags, e.summary, e.github].flat().join(' '),
      q,
    );
  }),
);
function select(value: string, clearTag = false) {
  router.replace({
    query: {
      tab: value === 'all' ? undefined : value,
      tag: clearTag ? undefined : tag.value || undefined,
    },
  });
  query.value = '';
  group.value = 0;
}
watch([query, tab, group, tag], () => {
  limit.value = 12;
});
</script>
<template>
  <section class="content works">
    <header class="page-head">
      <h1>{{ t('project.projects') }}</h1>
      <div class="actions">
        <Search v-model="query" :hint="t('project.titleAuthorOrTag')" />
        <router-link
          v-if="!connected || !signed || canCreateWork"
          class="btn primary"
          :to="{ name: 'new-work', query: { type: tab === 'paper' ? 'paper' : undefined } }"
        >
          <Icon :name="account.workDraft ? 'pencil-simple' : 'plus-bold'" />{{
            account.workDraft ? t('project.resumeDraft') : t('common.shareWork')
          }}
        </router-link>
      </div>
    </header>
    <div class="menu-tabs">
      <button
        v-for="(label, id) of {
          all: t('project.allWork'),
          project: t('project.projects'),
          paper: t('project.papers'),
          saved: t('common.myBookmarks'),
        }"
        :key="id"
        :class="{ active: tab === id }"
        :aria-pressed="tab === id"
        v-show="!connected || signed || id !== 'saved'"
        @click="select(id)"
      >
        {{ label }}
      </button>
    </div>
    <div class="filter-row spread">
      <div class="pills">
        <button
          v-if="tag"
          class="pill active tag-filter-chip"
          @click="router.replace({ query: { ...route.query, tag: undefined } })"
          :aria-label="t('project.removeTagFilter') + tag"
        >
          #{{ tag }} <Icon name="x" />
        </button>
        <button
          v-for="{ s, i } in directions"
          :key="i"
          class="pill"
          :class="{ active: group === i }"
          :aria-pressed="group === i"
          @click="group = i"
        >
          {{ localize(s) }}
        </button>
      </div>
      <span class="muted">{{
        t('project.countWork', filtered.length)
      }}</span>
    </div>
    <ListFrame kind="projects" :loading="loading" :count="filtered.length">
      <div v-if="filtered.length" :key="group + tab" class="list-grid">
        <ProjectCard
          v-for="(entry, i) in filtered.slice(0, limit)"
          :key="entry.id"
          :item="entry"
          :tag-filter="tag"
          :style="{ '--i': i }"
        />
      </div>
      <div v-else-if="!loading && !source?.error.value" class="empty">
        <Icon name="stack" />
        <h2>
          {{
            tab === 'saved' && !group && !query && !tag
              ? t('project.noSavedWorkYet')
              : t('project.noResults')
          }}
        </h2>
        <button class="btn primary" @click="select('all', true)">
          {{ t('project.seeAllWork') }}
        </button>
      </div>
    </ListFrame>
    <div v-if="source?.error.value" class="empty" role="alert">
      {{ source.error.value }}
      <button class="text-link" @click="source.load()">{{ t('common.retry') }}</button>
    </div>
    <button
      v-else-if="source?.more.value && limit >= filtered.length"
      :disabled="source.loading.value"
      class="btn soft more"
      @click="source.load(true)"
    >
      {{ t('common.loadMore') }}
    </button>
    <button class="btn soft more" v-if="filtered.length > limit" @click="limit += 12">
      {{ t('common.loadMore') }}
    </button>
  </section>
</template>
<style>
.works .page-head {
  margin-bottom: 26px;
}
.works .tag-filter-chip {
  max-width: 100%;
  overflow-wrap: anywhere;
  white-space: normal;
}
.more {
  display: flex;
  margin: 36px auto 0;
}
@media (max-width: 790px) {
  .works .page-head {
    gap: 14px;
    margin-bottom: 10px;
  }
  .works .page-head .actions {
    display: contents;
  }
  .works .page-head .search-field {
    order: 3;
    flex: 1 0 100%;
  }
  .works .page-head h1 {
    font-size: 26px;
  }
  .works .page-head .btn {
    font-size: 13px;
    padding: 0 12px;
    min-height: 37px;
  }
}
</style>

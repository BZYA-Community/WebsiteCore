<script setup lang="ts">
import ReportActions from '../service/ReportActions.vue';
import { named, registry, curated, pair } from '../service/operations';
import ListFrame from '../components/ListFrame.vue';
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { connected } from '../service/env';
import { can, signed } from '../service/client';
import { feedback, blocked } from '../service/feedback';
import { useFeed } from '../service/useFeed';
import {
  articleEntry,
  feedItem,
  usePublication,
} from '../service/publications';
import { rankedTags } from '../data/tags';
import {
  reading,
  articles as offlineArticles,
  categoryIds,
  storyCategories,
  type Story,
} from '../data/stories';
import { tagKey } from '../data/tags';
import { account, toggle, includes, localize } from '../store';
import { t } from '../locales';
import RichText from '../components/RichText.vue';
import { storySlots } from '../data/markdown';
import Gallery from '../components/Gallery.vue';
import Badge from '../components/Badge.vue';
import Search from '../components/Search.vue';
import CommentThread from '../components/CommentThread.vue';
import ItemLike from '../components/ItemLike.vue';
import ItemShare from '../components/ItemShare.vue';
import EntryActions from '../components/EntryActions.vue';
import { itemMap, stream } from '../data/feed';
const route = useRoute();
const router = useRouter();
const detail =
  connected && route.params.id
    ? usePublication(Number(route.params.id), 'article')
    : undefined;
const story = computed(() =>
  detail
    ? detail.record.value
      ? articleEntry(detail.record.value, detail.detail.value)
      : undefined
    : reading.value.find((x) => x.id === route.params.id),
);
const illustrations = computed(() => {
  const item = story.value;
  const files = detail?.detail.value?.articlePhotos;
  if (!item || !files?.length || !item.body.includes('#asset-')) return [];
  const slots = storySlots(item.body);
  return files
    .map((url, i) => ({ slot: i + 1, url }))
    .filter((x) => x.url && slots.has(x.slot));
});
const gallery = computed(() => {
  const item = story.value;
  if (!item || item.assets?.length) return [];
  const placed = new Set(illustrations.value.map((x) => x.url));
  return item.images.filter((url) => !placed.has(url));
});
const key = (x: Story) => 'story/' + x.id;
const entryFor = (x: Story) =>
  x.remote
    ? feedItem(x.remote)
    : itemMap.value.get(key(x)) ||
      (x.postId
        ? stream.value.find((item) => item.postId === x.postId)
        : undefined);
const discussion = computed(() => story.value && entryFor(story.value));
const saved = (x: Story) =>
  x.remote?.saved ?? account.value.saved.includes(key(x));
function save(x: Story) {
  if (x.remote) return feedback(x.remote, x.remote.saved ? 'unsave' : 'save');
  toggle(account.value.saved, key(x));
}
const classified = (s: Story) => !s.remote || !!s.remote.category;
const activeIds = computed(() =>
  (
    registry.value?.filter((r) => r.scope === 'article').map((r) => r.code) ||
    categoryIds
  ).filter((id) =>
    articles.value.some((s) => classified(s) && s.category === id),
  ),
);
function filter(name: string) {
  return computed({
    get: () =>
      typeof route.query[name] === 'string' ? String(route.query[name]) : '',
    set: (value: string) => {
      void router.replace({
        path: '/columns',
        query: { ...route.query, [name]: value || undefined },
      });
    },
  });
}
const query = filter('q');
const category = filter('category');
const tag = filter('tag');
const savedOnly = filter('saved');
const source =
  connected && !route.params.id
    ? useFeed(
        computed(() => (savedOnly.value ? 'saved' : '')),
        'columns',
        tag,
      )
    : undefined;
const articles = computed(() =>
  source
    ? source.items.value.map((row) => articleEntry(row))
    : offlineArticles.value,
);
const interview = computed(() =>
  curated('article_tag')?.find(
    (r) => r.code === 'interview' || r.name === '个人专访',
  ),
);
const isInterview = computed(
  () => !!interview.value && tagKey(tag.value) === tagKey(interview.value.name),
);
const storyTags = computed(() => {
  const tags = rankedTags(articles.value);
  for (const label of curated('article_tag') || [])
    if (!tags.some((x) => tagKey(x.text) === tagKey(label.name)))
      tags.push({ text: label.name, count: 0 });
  if (tag.value && !tags.some((x) => x.text === tag.value))
    tags.push({ text: tag.value, count: 0 });
  return tags;
});
function selectCategory(id: string) {
  if (isInterview.value)
    void router.replace({
      path: '/columns',
      query: { ...route.query, category: id || undefined, tag: undefined },
    });
  else category.value = category.value === id ? '' : id;
}
function interviews() {
  if (interview.value)
    void router.replace({
      path: '/columns',
      query: {
        ...route.query,
        category: undefined,
        tag: isInterview.value ? undefined : interview.value.name,
      },
    });
}
const loading = computed(
  () => !!source?.loading.value && !articles.value.length,
);
const results = computed(() => {
  const q = query.value.trim().replace(/^[#＃]+/, '');
  const rank = (s: Story) =>
    q && /^[#＃]/.test(query.value.trim())
      ? s.tags.some((v) => tagKey(v).includes(tagKey(q)))
        ? 3
        : 0
      : !q || localize(s.author) === q
        ? 3
        : includes(localize(s.title), q) ||
            includes(localize(s.author), q) ||
            s.tags.some((v) => includes(v, q))
          ? 2
          : includes(localize(s.intro) + ' ' + s.body, q)
            ? 1
            : 0;
  return articles.value
    .filter(
      (s) =>
        (!category.value || (classified(s) && s.category === category.value)) &&
        (!tag.value || s.tags.some((t) => tagKey(t) === tagKey(tag.value))) &&
        (!savedOnly.value || saved(s)),
    )
    .map((s) => ({ s, score: rank(s) }))
    .filter((x) => x.score)
    .sort((a, b) => b.score - a.score)
    .map((x) => x.s);
});
function toggleTag(value: string) {
  tag.value = tagKey(tag.value) === tagKey(value) ? '' : value;
}
</script>
<template>
  <section class="content columns">
    <template v-if="!route.params.id">
      <header class="page-head">
        <h1>{{ t('columns.stories') }}</h1>
        <div class="actions">
          <Search v-model="query" :hint="t('columns.titleAuthorOrTag')" />
          <router-link v-if="!connected || !signed || can('column.publish')" class="btn primary" to="/write">
            <Icon name="note-pencil" />{{ t('common.writeAStory') }}
          </router-link>
        </div>
      </header>
      <div class="column-filters spread">
        <div class="pills" role="group" :aria-label="t('common.category')">
          <button
            class="pill"
            :aria-pressed="!category && !isInterview"
            :class="{ active: !category && !isInterview }"
            @click="selectCategory('')"
          >
            {{ t('columns.allStories') }}
          </button>
          <button
            v-if="interview"
            class="pill interview-tag"
            :aria-pressed="isInterview"
            :class="{ active: isInterview }"
            @click="interviews"
          >
            {{ localize(pair(interview)) }}
          </button>
          <button
            v-for="id in activeIds"
            :key="id"
            class="pill"
            :aria-pressed="category === id"
            :class="{ active: category === id }"
            @click="selectCategory(id)"
          >
            {{ localize(named('article', id, storyCategories[id])) }}
          </button>
        </div>
        <div class="filter-tools row">
          <label class="tag-filter" :class="{ active: tag }">
            <Icon name="tag" />
            <select v-model="tag" :aria-label="t('columns.filterByTag')">
              <option value="">{{ t('columns.allTags') }}</option>
              <option v-for="topic in storyTags" :key="topic.text" :value="topic.text">
                {{ topic.text }}{{ topic.count ? ' · ' + topic.count : '' }}
              </option>
            </select>
            <Icon name="caret-down" />
          </label>
          <button
            v-if="!connected || signed"
            class="only-saved"
            :aria-pressed="!!savedOnly"
            @click="savedOnly = savedOnly ? '' : '1'"
          >
            <Icon :name="savedOnly ? 'bookmark-simple-fill' : 'bookmark-simple'" />{{
              t('common.myBookmarks')
            }}
          </button>
        </div>
      </div>
      <div class="spread column-reset" v-if="query || category || tag || savedOnly">
        <span role="status">{{
          t('columns.countStory', results.length)
        }}</span>
        <button class="text-link" @click="router.replace('/columns')">
          <Icon name="x" />{{ t('common.clearFilters') }}
        </button>
      </div>
      <ListFrame :loading="loading" kind="columns" :count="results.length">
        <div class="column-list">
          <article class="blog-line" data-kind="article" v-for="s in results" :key="s.id">
            <div class="blog-info">
              <div class="byline">
                <PersonLink :id="s.person.id"
                  ><Art set="people" :index="s.face" :label="localize(s.author)" />
                  <span>{{ localize(s.author) }} <Badge :badge="s.person.badge" /></span
                ></PersonLink>
                <span v-if="s.kind === 'official'" class="official-note">{{
                  t('columns.official')
                }}</span>
                <i class="dot" /><time>{{ s.date }}</time>
              </div>
              <router-link :to="{ path: '/columns/' + s.id, query: route.query }">
                <h2>{{ localize(s.title) }}</h2>
                <p class="muted clamp">{{ localize(s.intro) }}</p>
              </router-link>
            </div>
            <Art v-if="s.images.length" set="editorial" :index="s.images[0]" />
            <div class="story-end">
              <div class="story-tags row">
                <button v-if="classified(s)" class="story-type" @click="category = s.category">
                  {{ localize(named('article', s.category, storyCategories[s.category])) }}
                </button>
                <button
                  v-for="v in s.tags"
                  :key="v"
                  :aria-pressed="tagKey(v) === tagKey(tag)"
                  @click="toggleTag(v)"
                >
                  #{{ v }}
                </button>
              </div>
              <EntryActions v-if="entryFor(s)" :item="entryFor(s)!" />
            </div>
          </article>
          <div v-if="!results.length && !loading && !source?.error.value" class="empty">
            <Icon name="magnifying-glass" />
            <h2>{{ t('columns.noMatchingStories') }}</h2>
            <button class="btn soft" @click="router.replace('/columns')">
              {{ t('columns.allStories') }}
            </button>
          </div>
        </div>
      </ListFrame>
      <div v-if="source?.error.value" class="empty" role="alert">
        {{ source.error.value }}
        <button class="text-link" @click="source.load()">{{ t('common.retry') }}</button>
      </div>
      <button
        v-else-if="source?.more.value"
        class="btn soft more"
        :disabled="source.loading.value"
        @click="source.load(true)"
      >
        {{ t('common.loadMore') }}
      </button>
    </template>
    <div v-else-if="detail?.loading.value" class="core-skeleton" role="status"><i /><i /></div>
    <div v-else-if="detail?.error.value" class="empty" role="alert">
      {{ detail.error.value }}
      <button class="text-link" @click="detail.load()">{{ t('common.retry') }}</button>
    </div>
    <article v-else-if="story" class="story">
      <header class="spread">
        <router-link :to="{ path: '/columns', query: route.query }" class="text-link"
          ><Icon name="arrow-left" />{{ t('columns.stories') }}</router-link
        >
        <div class="row">
          <ItemLike v-if="discussion" :item="discussion" />
          <ItemShare v-if="discussion" :item="discussion" />
          <button
            class="btn soft"
            :aria-pressed="saved(story)"
            @click="save(story)"
            :disabled="blocked(story.remote)"
          >
            <Icon :name="saved(story) ? 'bookmark-simple-fill' : 'bookmark-simple'" />{{
              saved(story) ? t('common.bookmarked') : t('common.saveStory')
            }}
          </button>
        </div>
      </header>
      <h1>{{ localize(story.title) }}</h1>
      <div class="byline">
        <PersonLink :id="story.person.id"
          ><Art set="people" :index="story.face" :label="localize(story.author)" />
          <span>{{ localize(story.author) }} <Badge :badge="story.person.badge" expanded /></span
        ></PersonLink>
        <span v-if="story.kind === 'official'" class="official-note">{{ t('columns.official') }}</span>
        <i class="dot" /><time>{{ story.date }}</time
        ><ReportActions
          v-if="detail?.record.value"
          kind="article"
          :target="detail.record.value.id"
          :author="detail.record.value.author_id"
          back="/columns"
        />
      </div>
      <div class="story-tags row">
        <router-link
          v-if="classified(story)"
          class="story-type"
          :to="{ path: '/columns', query: { category: story.category } }"
          >{{ localize(named('article', story.category, storyCategories[story.category])) }}</router-link
        >
        <router-link v-for="v in story.tags" :key="v" :to="{ path: '/columns', query: { tag: v } }"
          >#{{ v }}</router-link
        >
      </div>
      <RichText :body="story.body" :assets="story.assets" :images="illustrations" />
      <Gallery v-if="gallery.length" :images="gallery" :title="localize(story.title)" />
      <router-link v-if="story.link" :to="story.link" class="btn primary" style="margin-top: 24px"
        >{{
          story.link.startsWith('/learn')
            ? t('columns.exploreTheCourse')
            : story.link.startsWith('/projects')
              ? t('columns.viewRelatedProject')
              : t('columns.seeProgramRecap')
        }}<Icon name="arrow-right"
      /></router-link>
      <CommentThread v-if="discussion" :key="discussion.key" :item="discussion" />
    </article>
    <div v-else class="empty">
      <router-link class="btn" to="/columns">{{ t('columns.backToStories') }}</router-link>
    </div>
  </section>
</template>
<style>
.columns {
  max-width: 1120px;
}
.columns .search-field {
  width: clamp(200px, 21vw, 285px);
}
.column-filters {
  gap: 14px;
  margin-bottom: 20px;
}
.column-filters .pills {
  flex-wrap: wrap;
}
.filter-tools {
  flex-wrap: wrap;
  gap: 12px;
}
.tag-filter,
.only-saved {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
  font-size: 14px;
  font-weight: 550;
  min-height: 36px;
}
.tag-filter {
  position: relative;
  max-width: min(185px, 100%);
}
.tag-filter > .icon {
  position: absolute;
  pointer-events: none;
  left: 11px;
  font-size: 16px;
}
.tag-filter > .icon:last-child {
  left: auto;
  right: 10px;
  font-size: 13px;
}
.tag-filter select {
  appearance: none;
  border: 1px solid var(--edge);
  border-radius: 20px;
  padding: 6px 28px 6px 34px;
  max-width: 100%;
  width: 124px;
  cursor: pointer;
  color: inherit;
  background: white;
  text-overflow: ellipsis;
  font-size: 14px;
  line-height: 1.55;
  font-weight: 550;
}
.tag-filter.active select {
  width: auto;
  max-width: min(185px, 100%);
  border-color: var(--accent-strong);
  background: var(--accent);
  color: var(--action);
}
.tag-filter:hover,
.only-saved:hover,
.only-saved[aria-pressed='true'] {
  color: var(--action);
}
.column-reset {
  font-size: 13px;
  color: var(--muted);
  margin-bottom: 16px;
}
.story-tags {
  position: relative;
  width: fit-content;
  flex-wrap: wrap;
  font-size: 13px;
  gap: 5px 15px;
  color: var(--muted);
  margin-top: 13px;
}
.story-tags :is(button, a) {
  padding: 2px 0;
  overflow-wrap: anywhere;
  min-width: 0;
}
.story-tags :is(button, a):hover,
.story-tags button[aria-pressed='true'] {
  color: var(--link);
  text-decoration: underline;
  text-underline-offset: 4px;
}
.story-tags .story-type {
  font-weight: 540;
  color: var(--action);
  padding: 2px 8px;
  border-radius: 5px;
  background: var(--wash);
}
.story .story-tags {
  margin: -5px 0 24px;
  font-size: 14px;
}
.blog-info > a::after {
  content: '';
  position: absolute;
  inset: 0;
}
.blog-line > .art {
  pointer-events: none;
  align-self: center;
}
.story-end {
  grid-column: 1 / -1;
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 18px;
}
.story-end .entry-actions {
  flex-wrap: wrap;
  gap: clamp(12px, 1.35vw, 20px);
}
.blog-line .story-end .story-tags {
  margin-top: 0;
}
.story header .row {
  flex-wrap: wrap;
}
.story header.spread {
  flex-wrap: wrap;
  gap: 12px;
}
@media (max-width: 500px) {
  .story header .row .btn {
    min-height: 36px;
    font-size: 13px;
    gap: 5px;
    padding-inline: 10px;
  }
  .story header .row {
    gap: 5px;
  }
  .story-end .entry-actions {
    width: 100%;
    gap: 20px;
  }
}
.blog-info > a:focus-visible::after {
  outline: 2px solid var(--link);
  outline-offset: 3px;
}
.blog-line .blog-info h2 {
  margin: 11px 0 6px;
}
@media (max-width: 720px) {
  .column-filters {
    gap: 10px;
    margin-bottom: 14px;
  }
  .tag-filter.active select {
    max-width: 151px;
  }
  .story-tags {
    gap: 5px 11px;
    font-size: 12px;
  }
  .blog-line .blog-info h2 {
    margin-top: 13px;
  }
  .blog-line .story-tags {
    margin-top: 9px;
  }
}

.column-list {
  border-top: 1px solid var(--edge);
}
.blog-line {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  border-bottom: 1px solid var(--edge);
  padding: 22px 0 18px;
  column-gap: 3%;
}
@media (min-width: 721px) {
  .blog-line:has(> .art.editorial) {
    grid-template-columns: minmax(0, 1fr) max(156px, 21%);
  }
}
.blog-info {
  min-width: 0;
  max-width: 100%;
}
.blog-line h2 {
  font-size: clamp(18px, 1.6vw, 23px);
  margin: 13px 0 9px;
  line-height: 1.45;
}
.blog-line:hover h2,
.blog-line button[aria-pressed='true'] {
  color: var(--link);
}
.blog-line .clamp {
  font-size: 15px;
  line-height: 1.75;
}
.blog-line .art.editorial {
  aspect-ratio: 1.7;
  border-radius: 9px;
  width: 100%;
  box-shadow: 0 0 0 1px var(--edge);
}
.blog-line .byline,
.story .byline {
  flex-wrap: wrap;
}
.official-note {
  font-size: 12px;
  font-weight: 550;
  color: var(--link);
}
.story {
  max-width: 770px;
  margin: auto;
}
.story h1 {
  margin-top: 46px;
  line-height: 1.4;
}
.story > .byline {
  margin: 20px 0 26px;
  font-size: 14px;
  --face: 36px;
}
.story > .prose {
  font-size: 18px;
  margin: 34px 0;
}

@media (max-width: 720px) {
  .columns .page-head {
    margin-bottom: 18px;
    gap: 16px;
  }
  .columns .page-head .actions {
    display: contents;
  }
  .columns .search-field {
    order: 2;
    width: 100%;
  }
  .blog-line {
    padding: 22px 0;
  }
  .blog-info {
    width: 100%;
  }
  .blog-info .byline {
    font-size: 12px;
    gap: 6px;
  }
  .blog-line .clamp {
    font-size: 14px;
  }
  .blog-line .art.editorial {
    display: none;
  }
  .story > .prose {
    font-size: 16px;
  }
}
</style>

<script setup lang="ts">
import { computed } from 'vue';
import { localize } from '../store';
import { t } from '../locales';
import { itemMap } from '../data/feed';
import EntryActions from './EntryActions.vue';
import { labelFor, type Entry } from '../data/projects';
import Badge from './Badge.vue';
import { feedItem } from '../service/publications';
const props = defineProps<{ item: Entry; tagFilter?: string }>();
const entry = computed(() =>
  props.item.remote
    ? feedItem(props.item.remote)
    : itemMap.value.get('work/' + props.item.id),
);
</script>
<template>
  <article class="project-tile" :data-kind="item.type">
    <router-link :to="{ path: '/projects/' + item.id, query: { tag: tagFilter || undefined } }">
      <div v-if="item.images.length" class="project-visual">
        <Art set="community" :index="item.images[0]" />
      </div>
      <div v-else class="project-title-only" :class="'cover-' + item.id.slice(0, 12)">
        <Icon :name="item.type === 'paper' ? 'file-text' : 'code-block'" />
        <strong>{{
          item.type !== 'paper' && (item.github || item.url?.startsWith('https://github.com/'))
            ? t('common.githubRepo')
            : labelFor(item)
        }}</strong>
      </div>
      <div class="project-meta">
        <div class="tile-kind">
          <Icon :name="item.type === 'paper' ? 'file-text' : 'cube'" />{{ labelFor(item) }}
          <span v-if="item.images.length > 1">
            · {{ t('common.countImages', { count: item.images.length }) }}</span
          >
        </div>
        <h3>{{ localize(item.title) }}</h3>
        <p class="clamp">{{ localize(item.summary) }}</p>
      </div>
    </router-link>
    <div class="byline work-author">
      <PersonLink :id="item.person.id"
        ><Art set="people" :index="item.face" :label="localize(item.author)" /><span class="truncate">{{
          localize(item.author)
        }}</span
        ><Badge :badge="item.person.badge"
      /></PersonLink>
      <div class="meta-tags">
        <span class="tag" v-for="tag in item.tags.slice(0, 2)" :title="tag" :key="tag">{{ tag }}</span>
      </div>
    </div>
    <EntryActions v-if="entry" :item="entry" />
  </article>
</template>
<style>
.project-tile {
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  border-radius: 17px;
  border: 1px solid var(--edge);
  background: white;
  transition:
    box-shadow 0.38s,
    translate 0.38s var(--ease-out);
}
.project-tile > a {
  border-radius: inherit;
  display: flex;
  flex-direction: column;
  flex: 1;
}
.project-visual,
.project-title-only {
  aspect-ratio: 1.88;
  display: grid;
  place-items: center;
  overflow: hidden;
  position: relative;
  border-radius: 16px 16px 0 0;
  background: #f4f5f6;
  isolation: isolate;
}
.project-tile .art.community {
  width: 100%;
  height: 100%;
  aspect-ratio: auto;
  background: transparent;
}
.project-title-only {
  background: #2e4356;
  color: #e4e9ef;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
}
.project-title-only .icon {
  font-size: 40px;
}
.project-title-only strong {
  font-family: var(--font-mono);
  font-weight: 550;
  font-size: 14px;
  letter-spacing: 0.04em;
}
.project-title-only.cover-starcraft {
  background: #e6ebef;
  color: #314e6d;
}
.project-title-only.cover-shuihu {
  background: #f3eee7;
  color: #754832;
}
.project-title-only::before {
  content: '';
  position: absolute;
  inset: 0;
  background-image: radial-gradient(currentColor 1px, transparent 1px);
  background-size: 14px 14px;
  mask-image: linear-gradient(125deg, #0003, transparent 60%, #0004);
  z-index: -1;
}
.project-tile .entry-actions {
  border-top: 1px solid var(--edge);
  margin: 0 15px;
  justify-content: space-between;
  gap: 4px;
  padding: 5px 0 6px;
}
.project-tile .entry-actions .entry-save {
  margin: 0 -4px 0 0;
}
.tile-kind {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #627184;
  min-height: 22px;
  flex-wrap: wrap;
}
.project-meta {
  padding: 17px 19px 13px;
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 8px;
}
.project-meta h3 {
  font-size: clamp(18px, 1.4vw, 23px);
  line-height: 1.42;
}
.project-meta p {
  color: #536176;
  line-height: 1.65;
  font-size: 14px;
  margin-bottom: 3px;
}
.work-author {
  padding: 0 19px 13px;
}
.meta-tags {
  margin-left: auto;
  display: flex;
  gap: 5px;
  max-width: 52%;
  min-width: 0;
}
.meta-tags .tag {
  display: block;
  flex: 0 1 auto;
  text-overflow: ellipsis;
  white-space: nowrap;
  overflow: hidden;
  min-width: 0;
}
.project-tile:hover {
  box-shadow: 0 13px 32px -16px #0e1e3b43;
  translate: 0 -4px;
}
.project-tile:hover h3 {
  color: var(--link);
}
@media (min-width: 1021px) and (max-width: 1250px) {
  .meta-tags span + span {
    display: none;
  }
  .work-author {
    padding-inline: 15px;
  }
  .project-meta {
    padding: 15px;
  }
}
@media (max-width: 365px) {
  .meta-tags span + span {
    display: none;
  }
}
</style>

<script setup lang="ts">
import { computed } from 'vue';
import { blocked, feedback } from '../service/feedback';
import { usePublication } from '../service/publications';
import { account, toggle, notify } from '../store';
import { t } from '../locales';
import CommentThread from './CommentThread.vue';
import ItemShare from './ItemShare.vue';
import { type FeedItem, itemMap, countLikes, excerpt } from '../data/feed';
import { dateKey } from '../data/study';
import Dialog from './Dialog.vue';
import Badge from './Badge.vue';
import Gallery from './Gallery.vue';
import RichText from './RichText.vue';
const props = defineProps<{ item: FeedItem; comment?: boolean }>();
const emit = defineEmits<{ close: []; tag: [name: string]; commented: [] }>();
const card = props.item.remote;
const source = card
  ? usePublication(
      card.id,
      card.kind === 'article'
        ? 'article'
        : card.kind === 'post'
          ? 'post'
          : 'work',
    )
  : null;
const liked = computed(() =>
  card ? card.preference === 1 : account.value.liked.includes(props.item.key),
);
const saved = computed(() =>
  card ? card.saved : account.value.saved.includes(props.item.key),
);
const related = computed(() =>
  card
    ? source?.detail.value?.linked || props.item.linked
    : props.item.attachment
      ? itemMap.value.get(props.item.attachment)
      : undefined,
);
const media = computed(() =>
  source?.detail.value?.images.length
    ? source.detail.value.images
    : props.item.images.length
      ? props.item.images
      : related.value?.images || [],
);
const body = computed(() => source?.detail.value?.body || props.item.body);
function like() {
  if (card) return feedback(card, liked.value ? 'neutral' : 'like');
  toggle(account.value.liked, props.item.key);
}
function save() {
  if (card) return feedback(card, saved.value ? 'unsave' : 'save');
  toggle(account.value.saved, props.item.key);
  notify(saved.value ? t('common.saved') : t('comment.removedFromSaved'));
}
</script>
<template>
  <Dialog :title="item.label" @close="emit('close')">
    <article class="discussion" :class="{ 'with-media': media.length }">
      <Gallery
        v-if="media.length"
        :title="item.title || related?.title || excerpt(item.body).slice(0, 24)"
        :images="media"
      />
      <div class="conversation">
        <div class="discussion-scroll" tabindex="0" :aria-label="t('comment.postAndComments')">
          <div class="byline">
            <PersonLink :id="item.person.id"
              ><Art set="people" :index="item.person.avatar" :label="item.person.name" />
              <strong>{{ item.person.name }}</strong
              ><Badge :badge="item.person.badge" expanded
            /></PersonLink>
            <time>{{ item.date || dateKey(new Date(item.created)) }}</time>
          </div>
          <h3 v-if="item.title">{{ item.title }}</h3>
          <button type="button" class="text-link" v-if="source?.error.value" @click="source.load()">
            {{ source.error.value }} · {{ t('common.retry') }}
          </button>
          <p class="message-copy" v-if="item.local || card?.kind === 'post'">{{ body }}</p>
          <RichText v-else :body="body" />
          <div class="thread-tags" v-if="item.tags.length">
            <button v-for="tag in item.tags" :key="tag" @click="emit('tag', tag)"># {{ tag }}</button>
          </div>
          <router-link v-if="item.url && item.kind !== 'post'" :to="item.url" class="thread-link">
            <Icon :name="item.kind === 'story' ? 'newspaper' : 'cube'" />
            {{ item.kind === 'story' ? t('comment.readTheFullStory') : t('comment.viewWork') }}
            <Icon name="arrow-right" />
          </router-link>
          <router-link v-if="related?.url" :to="related.url" class="thread-link">
            <Icon name="paperclip" /><span class="truncate">{{ related.title }}</span
            ><Icon name="arrow-right" />
          </router-link>
          <CommentThread :item="item" :focus="comment" @commented="emit('commented')" />
        </div>
        <div class="reply-box">
          <div class="row reply-head">
            <button
              type="button"
              class="reaction like"
              :aria-pressed="liked"
              :disabled="blocked(card)"
              @click="like"
            >
              <Icon :name="liked ? 'heart-fill' : 'heart'" />{{ countLikes(item) || t('common.like') }}
            </button>
            <button
              type="button"
              class="reaction"
              :aria-pressed="saved"
              :disabled="blocked(card)"
              @click="save"
            >
              <Icon :name="saved ? 'bookmark-simple-fill' : 'bookmark-simple'" />{{
                saved ? t('common.bookmarked') : t('common.bookmark')
              }}
            </button>
            <ItemShare
              v-if="item.url && (card || item.kind === 'work' || item.kind === 'story')"
              :item="item"
              compact
            />
            <small v-else>{{ t('comment.localPreview') }}</small>
          </div>
        </div>
      </div>
    </article>
  </Dialog>
</template>
<style>
dialog:has(> .dialog-body > .discussion) {
  width: 590px;
  max-width: 95vw;
  border-radius: 18px;
  overflow: hidden;
}
dialog:has(> .dialog-body > .discussion.with-media) {
  width: 1070px;
}
.dialog-body:has(> .discussion) {
  padding: 0;
}
.dialog-body:has(> .discussion) > header {
  padding: 8px 15px 8px 23px;
  margin: 0;
  border-bottom: 1px solid var(--edge);
}
.dialog-body:has(> .discussion) > header h2 {
  font-size: 16px;
  font-weight: 600;
}
.discussion {
  display: flex;
  max-height: calc(90dvh - 57px);
  overflow-wrap: anywhere;
}
.discussion > .gallery {
  width: 54%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 12px 20px;
  background: #f4f5f6;
}
.discussion .gallery-main .art {
  aspect-ratio: 1.28;
  max-height: 52dvh;
  margin: auto;
  border-radius: 8px;
  background: white;
  width: 100%;
}
.discussion .gallery-row button {
  max-width: 82px;
}
.conversation {
  min-width: 0;
  display: flex;
  flex-direction: column;
  max-height: min(78dvh, 740px);
  width: 100%;
  flex: 1;
}
.discussion-scroll {
  padding: 23px 24px 16px;
  min-height: 0;
  overflow: auto;
  overscroll-behavior: contain;
  flex: 1 1 auto;
  scrollbar-width: thin;
}
.discussion-scroll > .byline {
  --face: 34px;
  font-size: 14px;
  flex-wrap: wrap;
}
.discussion .byline strong {
  color: var(--ink);
}
.discussion-scroll > .byline time {
  font-size: 12px;
  margin-left: auto;
  color: var(--muted);
}
.discussion h3 {
  margin-top: 18px;
  line-height: 1.5;
}
.discussion .rich-copy,
.discussion .message-copy {
  font-size: 15px;
  color: #333e4b;
  line-height: 1.8;
  margin: 14px 0;
}
.discussion .rich-copy h2 {
  margin-top: 8px;
  font-size: 18px;
}
.discussion .message-copy {
  white-space: pre-wrap;
}

.thread-tags {
  display: flex;
  gap: 7px 15px;
  flex-wrap: wrap;
}
.thread-tags button {
  font-size: 13px;
  color: var(--link);
}
.thread-link {
  display: flex;
  gap: 6px;
  align-items: center;
  border-radius: 8px;
  color: var(--action);
  background: var(--wash);
  font-weight: 560;
  font-size: 14px;
  padding: 10px 12px;
  margin-top: 12px;
}
.thread-link > .icon:last-child {
  margin-left: auto;
}
.thread-link:hover {
  background: var(--accent);
}
.reply-box {
  flex: none;
  padding: 12px 22px;
  border-top: 1px solid var(--edge);
}
.reply-head {
  gap: 16px;
  margin-bottom: 0;
}
.reply-head button {
  font-size: 13px;
}
.reply-head small {
  margin-left: auto;
  font-size: 12px;
  color: var(--muted);
}
@media (max-width: 800px) {
  dialog:has(> .dialog-body > .discussion) {
    overflow-y: auto;
  }
  .discussion {
    display: block;
    max-height: none;
  }
  .discussion > .gallery {
    width: 100%;
    padding: 14px;
  }
  .discussion .gallery-main .art {
    aspect-ratio: 1.7;
    max-height: 38dvh;
  }
  .discussion .gallery-row button {
    max-width: 56px;
  }
  .dialog-body:has(> .discussion) > header {
    position: sticky;
    top: 0;
    z-index: 2;
    background: white;
  }
  .conversation {
    max-height: none;
  }
  .discussion-scroll {
    overflow: visible;
    padding: 16px;
    flex: none;
  }
  .reply-box {
    position: sticky;
    bottom: 0;
    background: white;
    padding: 5px 14px 14px;
  }
}
</style>

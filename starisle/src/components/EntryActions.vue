<script setup lang="ts">
import { computed, ref } from 'vue';
import { account, state, toggle, notify } from '../store';
import { t } from '../locales';
import { countReplies, type FeedItem } from '../data/feed';
import Badge from './Badge.vue';
import CommentThread from './CommentThread.vue';
import Dialog from './Dialog.vue';
import ItemLike from './ItemLike.vue';
import ItemShare from './ItemShare.vue';

import { blocked, feedback } from '../service/feedback';
const props = defineProps<{ item: FeedItem }>();
const preview = ref(false);
const saved = computed(
  () =>
    props.item.remote?.saved ?? account.value.saved.includes(props.item.key),
);
const saveLabel = computed(() =>
  props.item.kind === 'story' ? t('common.saveStory') : t('common.bookmark'),
);
function save() {
  if (props.item.remote)
    return feedback(props.item.remote, saved.value ? 'unsave' : 'save');
  toggle(account.value.saved, props.item.key);
  notify(
    saved.value
      ? state.role
        ? t('common.savedToProfile')
        : t('common.savedAsGuest')
      : t('common.removedFromSaved'),
  );
}
</script>
<template>
  <div class="entry-actions" role="group" :aria-label="item.title">
    <ItemLike :item="item" compact />
    <button
      class="entry-action entry-comments"
      type="button"
      :title="t('common.previewComments')"
      :aria-label="t('common.previewComments') + ' ' + item.title + ' · ' + countReplies(item)"
      aria-haspopup="dialog"
      @click="preview = true"
    >
      <Icon name="chat-circle" />{{ countReplies(item) }}
    </button>
    <ItemShare :item="item" compact />
    <button
      type="button"
      :disabled="blocked(item.remote)"
      class="entry-action entry-save icon-btn save"
      :aria-label="saveLabel + ' ' + item.title"
      :title="saved ? t('common.removeFromSaved') : saveLabel"
      :aria-pressed="saved"
      @click="save"
    >
      <Icon :name="saved ? 'bookmark-simple-fill' : 'bookmark-simple'" />
    </button>
  </div>
  <Teleport to="body">
    <Dialog v-if="preview" class="comment-drawer" :title="t('common.commentPreview')" @close="preview = false">
      <section class="preview-context">
        <div class="byline">
          <PersonLink :id="item.person.id"
            ><Art set="people" :index="item.person.avatar" :label="item.person.name" />
            <span>{{ item.person.name }}</span
            ><Badge :badge="item.person.badge"
          /></PersonLink>
          <i class="dot" /><time>{{ item.date }}</time>
        </div>
        <router-link v-if="item.url" :to="item.url">
          <div>
            <h3>{{ item.title }}</h3>
            <p v-if="item.body" class="clamp">{{ item.body }}</p>
          </div>
          <Art v-if="item.images[0]" set="community" :index="item.images[0]" />
        </router-link>
        <div class="preview-controls">
          <ItemLike :item="item" compact />
          <ItemShare :item="item" compact />
          <router-link v-if="item.url" :to="item.url" class="text-link">
            {{ item.kind === 'story' ? t('common.readStory') : t('common.openProject')
            }}<Icon name="arrow-up-right" />
          </router-link>
        </div>
      </section>
      <CommentThread :key="item.key" :item="item" />
    </Dialog>
  </Teleport>
</template>
<style>
.entry-actions,
.preview-controls {
  display: flex;
  align-items: center;
  gap: clamp(10px, 1.7vw, 24px);
  position: relative;
}
.entry-action,
.entry-actions .entry-save.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 36px;
  min-width: 32px;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: #576577;
  padding: 0 3px;
  border-radius: 8px;
  transition: color 0.22s;
}
.entry-action .icon {
  font-size: 18px;
  transition: transform 0.25s var(--spring);
}
.entry-action:hover .icon {
  transform: scale(1.1);
}
.entry-action:active .icon {
  transform: scale(0.92);
}
.entry-action:hover,
.entry-actions .entry-save[aria-pressed='true'] {
  color: var(--action);
}
.entry-actions .entry-save.icon-btn {
  margin: 0 0 0 auto;
  width: 34px;
  position: static;
  background: transparent;
}
.entry-actions .entry-save:hover {
  background: var(--wash);
}
.entry-action.entry-like[aria-pressed='true'],
.entry-action.entry-like:hover {
  color: #a04142;
}
.entry-like[aria-pressed='true'] .icon {
  animation: heart-pop 0.36s var(--spring);
}
@keyframes heart-pop {
  0% {
    transform: scale(0.84);
  }
  52% {
    transform: scale(1.22);
  }
  100% {
    transform: none;
  }
}

dialog.comment-drawer {
  position: fixed;
  inset: 0 auto 0 0;
  margin: 0;
  max-width: 100vw;
  width: clamp(500px, 44vw, 670px);
  height: 100dvh;
  max-height: 100dvh;
  border-radius: 0;
  box-shadow: 16px 0 64px #12223520;
  animation: thread-slide 0.36s var(--ease-out);
}
dialog.comment-drawer::backdrop {
  background: #11243b44;
  backdrop-filter: blur(7px);
}
.comment-drawer .dialog-body {
  --drawer-pad: clamp(22px, 2.75vw, 42px);
  min-height: 100%;
  padding: 0 var(--drawer-pad) 28px;
}
.comment-drawer .dialog-body > header {
  position: sticky;
  top: 0;
  z-index: 2;
  margin: 0 calc(-1 * var(--drawer-pad));
  background: white;
  border-bottom: 1px solid var(--edge);
  padding: 13px calc(var(--drawer-pad) - 8px) 13px var(--drawer-pad);
}
.comment-drawer .dialog-body > header h2 {
  font-size: 17px;
}
.comment-drawer .preview-context {
  margin-top: 23px;
  overflow-wrap: anywhere;
}
.preview-context .byline {
  flex-wrap: wrap;
}
.preview-context > a {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 14px;
}
.preview-context h3 {
  font-size: 19px;
  line-height: 1.5;
}
.preview-context > a:hover h3 {
  color: var(--action);
}
.preview-context .clamp {
  line-height: 1.7;
  color: var(--muted);
  font-size: 14px;
  margin: 6px 0 0;
}
.preview-context .art.community {
  width: 25%;
  border-radius: 7px;
  aspect-ratio: 1.65;
  flex: none;
}
.preview-controls {
  margin: 10px 0 16px;
}
.preview-controls .text-link {
  margin-left: auto;
  font-size: 13px;
}
.comment-drawer .dialog-body .comment-thread {
  margin-top: 0;
  padding-top: 17px;
}
.comment-drawer .dialog-body .thread-head h2 {
  font-size: 17px;
}
@keyframes thread-slide {
  from {
    translate: -100% 0;
  }
  to {
    translate: 0;
  }
}
@media (max-width: 540px) {
  dialog.comment-drawer {
    width: 96vw;
  }
  .comment-drawer .dialog-body {
    --drawer-pad: 17px;
  }
  .comment-drawer .dialog-body > header {
    padding-block: 8px;
  }
  .preview-context h3 {
    font-size: 17px;
  }
  .preview-context .art.community {
    display: none;
  }
}
</style>

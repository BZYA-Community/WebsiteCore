<script setup lang="ts">
import ReportActions from '../service/ReportActions.vue';
import { commentType } from '../service/reporting';
import { computed, ref } from 'vue';
import { blocked, feedback } from '../service/feedback';
import ItemShare from './ItemShare.vue';
import { account, toggle } from '../store';
import { t } from '../locales';
import {
  type FeedItem,
  excerpt,
  cleanText,
  itemMap,
  countLikes,
  countReplies,
} from '../data/feed';
import manifest from '../data/assets.json';
import { memberPath } from '../data/profile';
import Badge from './Badge.vue';
const props = defineProps<{ item: FeedItem; dated?: boolean }>();
const emit = defineEmits<{
  open: [comments: boolean];
  tag: [name: string];
  removed: [];
}>();
const related = computed(
  () =>
    props.item.linked ||
    (!props.item.remote &&
      props.item.attachment &&
      itemMap.value.get(props.item.attachment)),
);
const media = computed(() =>
  props.item.images.length
    ? props.item.images
    : related.value
      ? related.value.images
      : [],
);
const cover = computed(() => media.value[0] || '');
const sizes: Record<string, number[]> = manifest.sizes;
const aspect = computed(() => sizes[cover.value]?.join(' / ') || '16 / 9');
const date = computed(() => {
  const stamp = new Date(props.item.created);
  const now = new Date();
  if (stamp.toDateString() === now.toDateString())
    return stamp.toLocaleTimeString('en-GB', {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    });
  return stamp.toLocaleDateString(t('common.enGb'), {
    day: 'numeric',
    month: 'short',
    year: stamp.getFullYear() === now.getFullYear() ? undefined : 'numeric',
  });
});
const liked = computed(() =>
  props.item.remote
    ? props.item.remote.preference === 1
    : account.value.liked.includes(props.item.key),
);
const options = ref(false);
function like() {
  if (props.item.remote)
    return feedback(props.item.remote, liked.value ? 'neutral' : 'like');
  toggle(account.value.liked, props.item.key);
}
function option(action: 'save' | 'unsave' | 'neutral' | 'dislike') {
  if (props.item.remote) void feedback(props.item.remote, action);
  options.value = false;
}
const text = computed(() => {
  const row = props.item;
  if (row.title) return { title: row.title, body: excerpt(row.body) };
  const full = cleanText(row.body);
  const [head, ...lines] = full.split(/\n+/);
  if (!head) return { title: row.body, body: '' };
  const question = head.match(/「([^「」]{3,32}[？?])」$/u);
  if (question && lines.length)
    return { title: question[1], body: lines.join(' ') };
  const compact = head.replace(/^【[^】]+】\s*/u, '').trim();
  if (lines.length && head.length < 72)
    return {
      title: /[\p{L}\p{N}]/u.test(compact)
        ? compact
        : head.replace(/[【】]/gu, ''),
      body: lines.join(' '),
    };
  if (head.startsWith('【') && compact && head.length > 48)
    return { title: head.slice(1, head.indexOf('】')), body: compact };
  return { title: '', body: full };
});
const removed = ref(false);
function onRemoved() {
  removed.value = true;
  emit('removed');
}
const topic = computed(() => props.item.tags[0] || '');
const label = computed(() => text.value.title || text.value.body.slice(0, 70));
const isResource = computed(() =>
  ['course', 'program'].includes(props.item.kind),
);
</script>
<template>
  <div class="post-wrap" v-if="!removed">
    <article v-if="item.ownerCopy" class="feed-card activity-card own-post" :data-key="item.key">
      <div class="post-inside">
        <div class="post-genre">
          <span :class="{ returned: item.ownerCopy.audit_status === 2 }"
            ><Icon :name="item.ownerCopy.audit_status === 0 ? 'clock' : 'info'" />{{ item.label }}</span
          ><div class="row">
            <time>{{ date }}</time>
            <ReportActions
              kind="post"
              :target="item.ownerCopy.id"
              :author="item.person.id"
              compact
              @removed="onRemoved"
            />
          </div>
        </div>
        <p>{{ item.body || t('common.post') }}</p>
        <small class="muted">{{
          item.ownerCopy.reason ||
          (item.ownerCopy.audit_status === 0
            ? t('home.onlyYouCanSeeUntilApproved')
            : t('home.onlyYouCanSeeThisPost'))
        }}</small>
      </div>
    </article>
    <article v-else-if="item.activity || item.response" class="feed-card activity-card" :data-key="item.key">
      <div class="post-inside">
        <div class="post-genre">
          <span
            ><Icon name="chat-circle-text" />
            {{
              item.response
                ? item.label
                : item.activity?.replyTo
                  ? t('home.repliedTo') + item.activity.replyTo
                  : t('home.myComment')
            }}</span
          ><div class="row">
            <time>{{ date }}</time>
            <ReportActions
              v-if="item.response"
              :kind="commentType(item.response.kind, item.response.reply)"
              :target="item.response.comment_id"
              :author="item.person.id"
              compact
              @removed="onRemoved"
            />
          </div>
        </div>
        <button class="post-text" @click="emit('open', true)">
          <span class="clamp">{{ item.body }}</span>
        </button>
        <button class="comment-origin" @click="emit('open', true)">
          <span class="clamp">{{ item.title }}</span
          ><Icon name="arrow-up-right" />
        </button>
      </div>
    </article>
    <article
      v-else
      class="feed-card"
      :data-kind="item.remote?.kind"
      :class="{ 'has-cover': cover, 'is-message': !text.title }"
      :data-key="item.key"
    >
      <button v-if="cover" class="post-cover" :aria-label="label" tabindex="-1" @click="emit('open', false)">
        <Art set="community" :style="{ aspectRatio: aspect }" :index="cover" />
        <span class="photo-count" v-if="media.length > 1"><Icon name="images" />{{ media.length }}</span>
      </button>
      <div class="post-inside">
        <div class="post-genre" v-if="dated || (!cover && topic) || item.kind !== 'post'">
          <span v-if="item.kind !== 'post'">{{ item.label }}</span>
          <button v-if="!cover && topic && !isResource" @click="emit('tag', topic)"># {{ topic }}</button>
          <span v-if="isResource && item.date">{{ item.date }}</span>
          <time v-if="dated && item.created">{{ date }}</time>
        </div>
        <button class="post-text" :aria-label="label" @click="emit('open', false)">
          <strong v-if="text.title" class="clamp">{{ text.title }}</strong>
          <span
            class="clamp"
            v-if="text.body && (!cover || !text.title || item.kind === 'work') && text.body !== text.title"
            >{{ text.body }}</span
          >
        </button>
        <button
          v-if="cover && topic && item.kind === 'post'"
          class="post-tag truncate"
          @click="emit('tag', topic)"
        >
          # {{ topic }}
        </button>
        <router-link v-if="related && related.url" :to="related.url" class="post-attachment">
          <Icon name="paperclip" /><span class="truncate">{{ related.title }}</span>
        </router-link>
        <div class="post-byline">
          <component
            :is="memberPath(item.person.id) ? 'a' : 'span'"
            :href="memberPath(item.person.id) ? '#' + memberPath(item.person.id) : undefined"
            class="byline"
            @click.stop
          >
            <Art set="people" :index="item.person.avatar" :label="item.person.name" />
            <span class="truncate">{{ item.person.name }}</span
            ><Badge :badge="item.person.badge" />
          </component>
          <template v-if="!isResource">
            <button
              class="reaction like"
              :aria-label="t('common.like') + ' ' + label"
              :aria-pressed="liked"
              :disabled="blocked(item.remote)"
              @click="like"
            >
              <Icon :name="liked ? 'heart-fill' : 'heart'" />{{ countLikes(item) || '' }}
            </button>
            <button
              class="reaction comment"
              :aria-label="t('common.comments') + ' ' + label"
              @click="emit('open', true)"
            >
              <Icon name="chat-circle" />{{ countReplies(item) || '' }}
            </button>
            <button
              v-if="item.remote"
              class="reaction card-more"
              type="button"
              :aria-label="t('home.moreActions')"
              :aria-expanded="options"
              @click="options = !options"
            >
              <Icon :name="options ? 'caret-up' : 'dots-three-bold'" />
            </button>
          </template>
          <Icon v-else name="arrow-up-right" />
        </div>
        <div v-if="options && item.remote" class="post-options">
<ReportActions :kind="item.remote.kind" :target="item.remote.id" :post-id="item.remote.post_id" :author="item.remote.author_id" @removed="onRemoved" />
          <button
            class="reaction card-save"
            :aria-pressed="item.remote.saved"
            :disabled="blocked(item.remote)"
            @click="option(item.remote.saved ? 'unsave' : 'save')"
          >
            <Icon :name="item.remote.saved ? 'bookmark-simple-fill' : 'bookmark-simple'" />{{
              item.remote.saved ? t('common.bookmarked') : t('common.bookmark')
            }}
          </button>
          <ItemShare :item="item" compact />
          <button
            class="reaction card-dislike"
            :disabled="blocked(item.remote)"
            :aria-pressed="item.remote.preference === -1"
            @click="option(item.remote.preference === -1 ? 'neutral' : 'dislike')"
          >
            <Icon :name="item.remote.preference === -1 ? 'thumbs-down-fill' : 'thumbs-down'" />{{
              item.remote.preference === -1 ? t('home.restore') : t('home.showLess')
            }}
          </button>
        </div>
      </div>
    </article>
  </div>
</template>
<style>
.activity-card .post-inside {
  padding-bottom: 16px;
}
.activity-card .post-text span {
  font-size: 15px;
  color: var(--ink);
  white-space: pre-wrap;
}
.activity-card .post-genre span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.activity-card .comment-origin {
  margin-top: 12px;
  border-radius: 9px;
  background: var(--wash);
  width: 100%;
  padding: 10px 11px;
  color: var(--link);
  text-align: left;
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.activity-card .comment-origin:hover {
  background: var(--accent);
}
.activity-card .comment-origin .icon {
  flex: none;
}

.post-wrap {
  container-type: inline-size;
  overflow-wrap: anywhere;
}
.feed-card {
  position: relative;
  border-radius: 15px;
  background: white;
  box-shadow: 0 0 0 1px var(--edge);
  transition: box-shadow 0.28s;
}
.feed-card:hover {
  box-shadow:
    0 0 0 1px #d5dce3,
    0 6px 22px #172c4410;
}
.post-cover {
  display: block;
  position: relative;
  width: 100%;
  border-radius: 15px 15px 0 0;
  overflow: hidden;
  border-bottom: 1px solid #162f4d0c;
}
.post-cover .art.community {
  width: 100%;
  border-radius: 0;
}
.post-cover .art img {
  transition:
    scale 0.52s var(--ease-out),
    opacity 0.2s;
}
.post-cover:active:not(:disabled) {
  transform: none;
}
.photo-count {
  position: absolute;
  top: 9px;
  right: 9px;
  display: flex;
  align-items: center;
  gap: 3px;
  background: #1a2533ab;
  color: white;
  border-radius: 14px;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 560;
  backdrop-filter: blur(8px);
}
.post-inside {
  padding: 17px 17px 11px;
}
.has-cover .post-inside {
  padding-top: 13px;
}
.post-text {
  display: block;
  text-align: left;
  width: 100%;
  line-height: 1.56;
  overflow-wrap: anywhere;
}
.post-text strong,
.is-message .post-text span {
  font-size: 16px;
  font-weight: 650;
  letter-spacing: -0.01em;
  color: var(--ink);
}
.post-text span {
  color: #55606e;
  font-size: 14px;
  line-height: 1.72;
  -webkit-line-clamp: 4;
}
.post-text strong + span {
  margin-top: 6px;
}
.has-cover:not(.is-message) .post-text span {
  -webkit-line-clamp: 2;
}
.is-message .post-text span {
  font-size: 16px;
  font-weight: 520;
  line-height: 1.74;
  -webkit-line-clamp: 6;
}
.post-text:hover strong,
.post-text:hover span:only-child {
  color: var(--link);
}
.post-genre,
.post-tag {
  font-size: 12px;
  color: var(--muted);
  font-weight: 500;
  max-width: 100%;
  overflow-wrap: anywhere;
}
.post-genre {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.activity-card .post-genre > .row {
  margin-left: auto;
  gap: 5px;
}
.post-genre time {
  margin-left: auto;
  font-size: 11px;
}
.post-genre button,
.post-tag {
  color: var(--link);
  text-align: left;
}
.post-tag {
  margin-top: 7px;
}
.post-genre button:hover,
.post-tag:hover {
  text-decoration: underline;
  text-underline-offset: 4px;
}
.post-attachment {
  display: flex;
  align-items: center;
  gap: 4px;
  color: var(--link);
  font-size: 13px;
  margin-top: 8px;
}
.post-attachment:hover {
  text-decoration: underline;
}
.own-post p {
  font-size: 15px;
  line-height: 1.7;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.own-post small {
  display: block;
  line-height: 1.65;
  margin-top: 10px;
  overflow-wrap: anywhere;
}
.own-post .post-genre span {
  color: #815218;
}
.own-post .post-genre .returned {
  color: #a34239;
}
.post-options {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 8px;
  border-top: 1px solid var(--edge);
  padding-top: 7px;
  margin-top: 8px;
}
.post-options .entry-action {
  font-size: 12px;
  padding: 0;
}
.post-byline .card-more {
  min-width: 18px;
}
.post-byline .byline {
  min-width: 0;
}
.post-byline {
  display: flex;
  align-items: center;
  color: var(--muted);
  margin-top: 13px;
  gap: 7px;
}
.post-byline a.byline:hover {
  color: var(--link);
}
.post-byline .byline {
  margin-right: auto;
  gap: 5px;
  --face: 24px;
  font-size: 12px;
}
.reaction {
  color: var(--muted);
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  min-height: 32px;
  min-width: 26px;
  justify-content: center;
  font-variant-numeric: tabular-nums;
}
.reaction .icon {
  font-size: 15px;
  transition: scale 0.36s var(--spring);
}
.reaction:hover {
  color: var(--action);
}
.reaction.like[aria-pressed='true'] {
  color: #ac552d;
}
.reaction.like[aria-pressed='true'] .icon {
  animation: pulse-heart 0.42s var(--spring);
}
@keyframes pulse-heart {
  40% {
    scale: 1.19;
  }
}
@media (hover: hover) {
  .post-cover:hover img {
    scale: 1.026;
  }
  .reaction:hover .icon {
    scale: 1.08;
  }
}
@container (max-width:239px) {
  .post-inside {
    padding: 13px 11px 8px;
  }
  .has-cover .post-inside {
    padding-top: 10px;
  }
  .post-text strong,
  .is-message .post-text span {
    font-size: 14px;
  }
  .post-text span {
    font-size: 13px;
  }
  .post-byline {
    gap: 4px;
    margin-top: 8px;
  }
  .post-byline .byline {
    --face: 21px;
    font-size: 11px;
    gap: 4px;
  }
  .post-byline .reaction {
    font-size: 11px;
    gap: 2px;
    min-width: 20px;
  }
  .post-byline .reaction .icon {
    font-size: 14px;
  }
  .post-genre,
  .post-tag {
    font-size: 11px;
    gap: 6px;
  }
  .post-genre {
    margin-bottom: 6px;
  }
  .post-attachment {
    font-size: 12px;
  }
  .photo-count {
    font-size: 10px;
    top: 6px;
    right: 6px;
  }
}
@container (max-width:204px) {
  .post-byline .comment {
    display: none;
  }
  .feed-card {
    border-radius: 11px;
  }
  .post-cover {
    border-radius: 11px 11px 0 0;
  }
}
</style>

<script setup lang="ts">
import { commentType } from '../service/reporting';
import ReportActions from '../service/ReportActions.vue';
import { computed, onBeforeUnmount, ref, watchPostEffect } from 'vue';
import { voteComment } from '../service/comments';
import { can, signed } from '../service/client';
import { account, state } from '../store';
import { t } from '../locales';
import { localRoles } from '../data/people';
import { type Reply } from '../data/discussion';
import { memberPath } from '../data/profile';
import Badge from './Badge.vue';
const props = defineProps<{
  entry: Reply;
  thread: string;
  highlighted?: boolean;
  author: number;
}>();
const emit = defineEmits<{ reply: []; signin: [] }>();
const expanded = ref(false);
const long = ref(false);
const body = ref<HTMLElement>();
const id = computed(() => props.thread + '/' + props.entry.id);
const vote = computed(
  () => props.entry.server?.vote ?? account.value.votes[id.value],
);
const likes = computed(
  () =>
    props.entry.server?.likes ??
    localRoles.value.filter((r) => state[r].votes[id.value] === 1).length,
);
function react(value: 1 | -1) {
  if (!state.role) {
    emit('signin');
    return;
  }
  if (props.entry.server) return voteComment(props.entry.server, value);
  if (vote.value === value) delete account.value.votes[id.value];
  else account.value.votes[id.value] = value;
}
function measure() {
  const el = body.value;
  if (el && !expanded.value) long.value = el.scrollHeight > el.clientHeight + 1;
}
const observer = new ResizeObserver(measure);
watchPostEffect(() => {
  observer.disconnect();
  if (body.value) {
    observer.observe(body.value);
    measure();
  }
});
onBeforeUnmount(() => observer.disconnect());
const date = computed(() =>
  new Date(props.entry.created).toLocaleDateString(t('common.enGb'), {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  }),
);
</script>
<template>
  <section class="reply" :data-comment-id="entry.id" tabindex="-1" :class="{ highlighted }">
    <PersonLink :id="entry.person.id" :name="entry.person.name"
      ><Art set="people" :index="entry.person.avatar" :label="entry.person.name"
    /></PersonLink>
    <div class="reply-main">
      <div class="who">
        <router-link v-if="memberPath(entry.person.id)" :to="memberPath(entry.person.id)"
          ><strong>{{ entry.person.name }}</strong></router-link
        ><strong v-else>{{ entry.person.name }}</strong
        ><Badge :badge="entry.person.badge" /><span class="author-flag" v-if="entry.person.id === author">{{
          t('comment.author')
        }}</span
        ><span v-if="entry.server?.pending" class="author-flag">{{ t('common.inReview') }}</span
        ><time :datetime="new Date(entry.created).toISOString()">{{ date }}</time>
        <ReportActions v-if="entry.server" :pending="entry.server.pending" :kind="commentType(entry.server.kind,entry.server.child)" :target="entry.server.id" :author="entry.person.id"/>
      </div>
      <p ref="body" :class="{ limited: !expanded }">
        <PersonLink v-if="entry.replyToId" :id="entry.replyToId">@{{ entry.replyTo }}</PersonLink
        ><span v-else-if="entry.replyTo">@{{ entry.replyTo }}</span
        >{{ entry.replyTo ? ' ' : '' }}{{ entry.body }}
      </p>
      <button
        v-if="long"
        type="button"
        class="more-body"
        :aria-expanded="expanded"
        @click="expanded = !expanded"
      >
        {{ expanded ? t('comment.showLess') : t('comment.showMore') }}
      </button>
      <div class="reply-actions">
        <template
          v-if="
            !entry.server ||
            (!entry.server.pending &&
              entry.server.kind !== 'course' &&
              (!signed || can('community.interact')))
          "
        >
          <button
            :disabled="entry.server?.sending"
            class="upvote"
            :aria-pressed="vote === 1"
            :title="t('comment.like')"
            :aria-label="t('comment.likeComment')"
            @click="react(1)"
          >
            <Icon :name="vote === 1 ? 'thumbs-up-fill' : 'thumbs-up'" /><span v-if="likes">{{ likes }}</span>
          </button>
          <button
            class="downvote"
            :disabled="entry.server?.sending"
            :aria-pressed="vote === -1"
            :title="t('comment.dislike')"
            :aria-label="t('comment.dislikeComment')"
            @click="react(-1)"
          >
            <Icon :name="vote === -1 ? 'thumbs-down-fill' : 'thumbs-down'" />
          </button>
        </template>
        <button
          v-if="!entry.server || (!entry.server.pending && (!signed || can('comment.create')))"
          class="respond"
          @click="emit('reply')"
        >
          {{ t('common.reply') }}
        </button>
      </div>
      <slot />
    </div>
  </section>
</template>
<style scoped>
.reply {
  display: flex;
  gap: 13px;
  align-items: flex-start;
  --face: 38px;
  outline: none;
  scroll-margin-block: 95px 68px;
  position: relative;
}
.reply.highlighted::before {
  content: '';
  position: absolute;
  inset: -9px -8px;
  z-index: -1;
  border-radius: 10px;
  animation: highlight-row 3.5s ease-out;
}
.reply.highlighted {
  isolation: isolate;
}
@keyframes highlight-row {
  0%,
  30% {
    background-color: #edf3f8;
  }
  100% {
    background-color: transparent;
  }
}
.reply-main {
  min-width: 0;
  flex: 1;
}
.who {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  font-size: 14px;
  line-height: 1.5;
}
.who a:hover {
  text-decoration: underline;
}
.who strong {
  overflow-wrap: anywhere;
  font-weight: 630;
}
.who time {
  color: var(--muted);
  font-size: 12px;
  margin-left: 3px;
}
.author-flag {
  background: var(--wash);
  color: var(--link);
  font-size: 11px;
  border-radius: 4px;
  padding: 1px 5px;
}
.reply-main p {
  white-space: pre-wrap;
  font-size: 15px;
  line-height: 1.7;
  color: #242c36;
  margin: 5px 0 1px;
  overflow-wrap: anywhere;
}
.reply-main p.limited {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
  overflow: hidden;
}
.reply-main p span {
  color: var(--link);
}
.more-body {
  font-size: 13px;
  font-weight: 600;
  color: var(--muted);
  margin: 3px 0;
}
.more-body:hover {
  text-decoration: underline;
}
.reply-actions {
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 3px 0 0 -7px;
}
.reply-actions button {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 33px;
  min-width: 33px;
  font-size: 13px;
  font-weight: 530;
  padding: 0 7px;
  gap: 6px;
  border-radius: 18px;
}
.reply-actions .icon {
  font-size: 17px;
}
.reply-actions .respond {
  margin-left: 6px;
  padding-inline: 12px;
}
.reply-actions button:hover {
  background: var(--wash);
}
.reply-actions [aria-pressed='true'] {
  color: #244f74;
}
.reply-actions button:active .icon {
  scale: 0.82;
}
.children .reply,
.discussion .reply {
  --face: 29px;
  gap: 10px;
}
.children .reply-main p,
.discussion .reply-main p {
  font-size: 14px;
}
@media (max-width: 540px) {
  .reply {
    --face: 32px;
    gap: 10px;
  }
  .reply-main p {
    font-size: 14px;
  }
  .reply-actions button {
    min-height: 38px;
    min-width: 38px;
  }
  .who strong {
    font-size: 13px;
  }
  .who time {
    font-size: 11px;
  }
}
</style>

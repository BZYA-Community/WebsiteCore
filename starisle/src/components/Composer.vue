<script setup lang="ts">
import { computed, reactive, watch, ref, onBeforeUnmount } from 'vue'
import { connected } from '../service/env'
import { me, can, canCreateWork, api, problem } from '../service/client'
import { withWriteCaptcha } from '../service/write-captcha'
import { publicWorks } from '../service/profile'
import { feedItem } from '../service/publications'
import { t, account, notify } from '../state'
import { stream, topics as localTopics, hashtag, isMine, type FeedItem } from '../data/feed'
import { viewer as localViewer } from '../data/people'
import Badge from './Badge.vue'
import Dialog from './Dialog.vue'
const props = defineProps<{ topic?: string; inTopics?: boolean; suggestions?: string[] }>()
const viewer = connected ? me : localViewer
const topics = computed(() => props.suggestions || (connected ? [] : localTopics.value))
const sending = ref(false)
const available = ref<FeedItem[]>([])
const aborter = new AbortController()
onBeforeUnmount(() => aborter.abort())
if (connected && can('post.view')) {
  publicWorks(me.value.id, aborter.signal)
    .then((items) => {
      available.value = items.filter((i) => i.kind !== 'post').map(feedItem)
    })
    .catch((e) => {
      if (!aborter.signal.aborted) notify(problem(e))
    })
}
const emit = defineEmits<{ close: []; published: [topic: string] }>()
const draft = reactive({ ...{ body: '', topic: '', attachment: '' }, ...account.value.postDraft })
if (props.topic && !draft.topic) draft.topic = props.topic
const topic = ref(!!draft.topic || props.inTopics)
const attach = ref(!!draft.attachment)
const linked = computed(() =>
  connected
    ? available.value
    : stream.value.filter((x) => isMine(x) && (x.kind === 'story' || x.kind === 'work')),
)
const chosen = computed(() => linked.value.find((x) => x.key === draft.attachment))
const canSend = computed(
  () =>
    !sending.value &&
    (!connected || can('post.create')) &&
    (!draft.attachment || !!chosen.value) &&
    !!draft.body.trim() &&
    (!topic.value || !!hashtag(draft.topic)),
)
function toggleTopic() {
  topic.value = !topic.value
  if (!topic.value) draft.topic = ''
}
function toggleAttachment() {
  attach.value = !attach.value
  if (!attach.value) draft.attachment = ''
}
watch(draft, () => {
  account.value.postDraft =
    draft.body.trim() || draft.topic.trim() || draft.attachment
      ? { ...draft, updated: Date.now() }
      : undefined
})
async function publish() {
  if (!canSend.value) return
  const tag = hashtag(draft.topic)
  if (connected) {
    sending.value = true
    try {
      const contents = [{ type: 2, sort: 1, content: draft.body.trim() }]
      if (chosen.value?.url) {
        const link = new URL(location.href)
        link.search = ''
        link.hash = chosen.value.url
        contents.push({ type: 6, sort: 2, content: link.href })
      }
      const post = await withWriteCaptcha('post', (proof) =>
        api<{ audit_status: number }>('post', {
          contents,
          tags: tag ? [tag] : [],
          users: [],
          visibility: 0,
          captcha_verify_param: proof,
        }),
      )
      delete account.value.postDraft
      notify(
        post.audit_status === 1
          ? t('动态已发布', 'Posted')
          : t('动态已提交审核', 'Post submitted for review'),
      )
      emit('published', tag)
    } catch (e) {
      notify(problem(e))
    } finally {
      sending.value = false
    }
    return
  }
  const id = crypto.randomUUID()
  account.value.posts.unshift({
    id,
    body: draft.body.trim(),
    created: Date.now(),
    topic: tag,
    attachment: chosen.value?.key,
  })
  delete account.value.postDraft
  notify(t('已发布到本机社区动态', 'Shared in the local feed'))
  emit('published', tag)
}
</script>
<template>
  <Dialog :title="topic ? t('聊话题', 'Start a topic') : t('发动态', 'Create a post')" @close="emit('close')">
    <form class="composer" @submit.prevent="publish">
      <div class="byline">
        <PersonLink :id="viewer.id"
          ><Art set="people" :index="viewer.avatar" :label="viewer.name" />{{ viewer.name }}
          <Badge :badge="viewer.badge"
        /></PersonLink>
      </div>
      <textarea
        :aria-label="t('动态内容', 'Post text')"
        v-model="draft.body"
        :disabled="sending"
        :placeholder="
          t('分享今天的发现，或问大家一个问题…', 'What are you working on? Ask a question or share an idea.')
        "
        autofocus
        required
        maxlength="2000"
        rows="5"
      ></textarea>
      <div class="compose-options">
        <button class="compose-option" type="button" :aria-pressed="topic" @click="toggleTopic">
          <Icon name="hash" />{{ t('话题', 'Topic') }}
        </button>
        <button
          v-if="linked.length || draft.attachment"
          type="button"
          class="compose-option"
          :aria-pressed="attach"
          @click="toggleAttachment"
        >
          <Icon name="paperclip" />{{ t('关联作品', 'Attach work') }}
        </button>
        <span class="counter">{{ draft.body.length }} / 2000</span>
      </div>
      <div v-if="topic" class="topic-select">
        <label class="field"
          >{{ t('话题名称', 'Topic name')
          }}<input
            required
            maxlength="28"
            v-model="draft.topic"
            :placeholder="t('输入新话题或从下方选择', 'Type a topic or pick one below')"
        /></label>
        <div class="actions">
          <button
            type="button"
            v-for="x in topics.slice(0, 6)"
            :key="x"
            :aria-pressed="draft.topic === x"
            @click="draft.topic = x"
          >
            # {{ x }}
          </button>
        </div>
      </div>
      <label class="field" v-if="attach"
        >{{ t('选择项目或文章', 'Choose a project or story') }}
        <select v-model="draft.attachment">
          <option value="">{{ t('不关联', 'None') }}</option>
          <option v-for="item in linked" :key="item.key" :value="item.key">
            {{ item.label }} · {{ item.title.slice(0, 48) }}
          </option>
        </select>
      </label>
      <div v-if="chosen?.images.length" class="attach-media">
        <Art v-for="photo in chosen.images.slice(0, 4)" :key="photo" :index="photo" set="community" />
        <small>{{ t('沿用作品配图', 'Images from this work') }}</small>
      </div>
      <div class="publish-foot spread">
        <small class="muted">{{
          connected
            ? t('提交后可在「我的动态」查看', 'Track this in My activity')
            : t('仅在本机预览中可见', 'Only in this local preview')
        }}</small
        ><button class="btn primary" :disabled="!canSend">
          {{ t('发布', 'Publish') }}<Icon name="paper-plane-tilt" />
        </button>
      </div>
    </form>
    <div class="more-publish">
      <router-link v-if="!connected || canCreateWork" to="/projects/new"
        ><Icon name="cube" />{{ t('发布项目或论文', 'Share a project or paper') }}</router-link
      >
      <router-link v-if="!connected || can('column.publish')" to="/write"
        ><Icon name="note-pencil" />{{ t('写文章', 'Write a story') }}</router-link
      >
    </div>
  </Dialog>
</template>
<style>
.composer {
  min-width: 0;
  overflow-wrap: anywhere;
}
.composer .byline {
  --face: 30px;
  color: var(--ink);
  font-size: 14px;
}
.composer textarea {
  margin-top: 14px;
  width: 100%;
  line-height: 1.65;
  font-size: 15px;
  background: #fafbfc;
  border: 1px solid var(--edge);
  border-radius: 12px;
}
.compose-options {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 4px;
}
.compose-option {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  font-size: 13px;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--wash);
}
.compose-option:hover,
.compose-option[aria-pressed='true'] {
  background: var(--accent);
  color: var(--action);
}
.counter {
  font-size: 12px;
  color: var(--muted);
  margin-left: auto;
}
.composer .field {
  grid-template-columns: minmax(0, 1fr);
}
.topic-select .actions {
  gap: 7px 16px;
}
.topic-select button {
  font-size: 13px;
  color: var(--link);
}
.topic-select button[aria-pressed='true'] {
  text-decoration: underline;
  text-underline-offset: 4px;
}
.attach-media {
  display: flex;
  gap: 7px;
  align-items: center;
  flex-wrap: wrap;
  color: var(--muted);
}
.attach-media .art {
  width: 54px;
  height: 36px;
  border: 1px solid var(--edge);
  border-radius: 6px;
}
.attach-media small {
  font-size: 12px;
}
.publish-foot {
  margin: 22px 0 18px;
}
.publish-foot small {
  font-size: 12px;
}
.more-publish {
  display: flex;
  gap: 10px 22px;
  border-top: 1px solid var(--edge);
  padding-top: 20px;
  flex-wrap: wrap;
}
.more-publish a {
  font-size: 14px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--link);
}
.more-publish a:hover {
  color: var(--ink);
}
</style>

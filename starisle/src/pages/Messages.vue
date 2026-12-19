<script setup lang="ts">
import { unreadMessages } from '../service/updates'
import { computed, nextTick, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { en, t, notify, type DirectMessage } from '../state'
import { connected } from '../service/env'
import { problem } from '../service/client'
import type { Person } from '../data/catalog'
import {
  self,
  selfStaff,
  team,
  canOpenChat,
  chatPath,
  chatContacts,
  chatHistory,
  sendChat,
  findPeople,
  refreshTeam,
  creditName,
  changeTeam,
  type Invitation,
  type ChatEntry,
} from '../data/collaboration'
import Badge from '../components/Badge.vue'
const route = useRoute(),
  router = useRouter()
const peerId = Number(route.params.id) || 0
const peer = ref<Person>()
const contacts = ref<ChatEntry[]>([]),
  people = ref<Person[]>([]),
  body = ref(''),
  query = ref('')
const messages = ref<DirectMessage[]>([]),
  log = ref<HTMLElement>(),
  busy = ref(false),
  issue = ref(''),
  loading = ref(true)
const canSend = ref(false),
  tip = ref(''),
  canLoad = ref(false),
  olderPage = ref(1)
const currentTab = computed(() => String(route.query.tab || ''))
const incoming = computed(() => team.value.invitations.filter((i) => i.incoming))
const unread = computed(() => contacts.value.reduce((sum, v) => sum + v.unread, 0))
const shown = computed(() =>
  contacts.value.filter((v) => v.person.name.toLowerCase().includes(query.value.trim().toLowerCase())),
)
const suggestions = computed(() => people.value.filter((p) => !shown.value.some((x) => x.person.id === p.id)))
const remaining = computed(() => 500 - Array.from(body.value).length)
let alive = true,
  searching = 0,
  readSeq = 0,
  timer = 0
function date(stamp: number) {
  const d = new Date(stamp * 1000)
  const recent = d.toDateString() === new Date().toDateString()
  return new Intl.DateTimeFormat(
    en.value ? 'en-GB' : 'zh-CN',
    recent
      ? { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }
      : { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' },
  ).format(d)
}
function pick(id: number) {
  router.push(chatPath(id))
}
function go(tab = '') {
  router.push({ path: '/messages', query: tab ? { tab } : {} })
}
async function directory() {
  if (!canOpenChat.value) return
  const seq = ++searching
  try {
    const rows = await findPeople('contact', query.value)
    if (seq === searching) people.value = rows
  } catch (e) {
    if (seq === searching) issue.value = problem(e)
  }
}
watch(query, () => {
  if (!query.value.trim()) void directory()
})
async function updateHistory(mode: 'open' | 'more' | 'check' | 'sent') {
  const n = ++readSeq
  const page = mode === 'more' ? olderPage.value + 1 : 1
  const data = await chatHistory(peerId, page)
  if (!alive || n !== readSeq) return
  const oldHeight = log.value?.scrollHeight || 0
  const atEnd = !log.value || log.value.scrollHeight - log.value.scrollTop - log.value.clientHeight < 60
  peer.value = data.peer
  canSend.value = data.can_send
  tip.value = data.can_send_tip
  const merge = mode === 'open' ? data.messages : [...messages.value, ...data.messages]
  const next = [...new Map(merge.map((m) => [m.id, m])).values()].sort((a, b) => a.id - b.id)
  const newest = next.at(-1)?.id !== messages.value.at(-1)?.id
  messages.value = next
  if (mode === 'more') olderPage.value = page
  canLoad.value = next.length < data.total_rows && data.messages.length > 0
  await nextTick()
  if (!log.value) return
  if (mode === 'more') log.value.scrollTop += log.value.scrollHeight - oldHeight
  else if (mode === 'open' || mode === 'sent' || (atEnd && newest))
    log.value.scrollTop = log.value.scrollHeight
}
async function reload(mode: 'open' | 'check' = 'open') {
  if (busy.value) return
  if (mode === 'open') issue.value = ''
  try {
    if (peerId && canOpenChat.value) await updateHistory(mode)
    const jobs: Promise<unknown>[] = [refreshTeam()]
    if (canOpenChat.value) jobs.push(chatContacts().then((r) => (contacts.value = r)))
    if (mode === 'open') jobs.push(directory())
    await Promise.all(jobs)
    if (mode === 'open' && peerId && log.value) {
      await nextTick()
      log.value.scrollTop = log.value.scrollHeight
    }
  } catch (e) {
    issue.value =
      mode === 'open' && peerId
        ? t(
            '当前无法打开这段私聊。请检查对方身份和你的权限。',
            'This conversation is unavailable. Check permissions.',
          )
        : problem(e)
    canSend.value = false
  } finally {
    loading.value = false
  }
}
async function older() {
  busy.value = true
  try {
    await updateHistory('more')
  } catch (e) {
    issue.value = problem(e)
  } finally {
    busy.value = false
  }
}
async function publish() {
  const value = body.value.trim()
  if (!value || !canSend.value || busy.value || remaining.value < 0) return
  busy.value = true
  issue.value = ''
  try {
    await sendChat(peerId, value)
    body.value = ''
    await updateHistory('sent')
    contacts.value = await chatContacts()
  } catch (e) {
    issue.value = problem(e)
    try {
      await updateHistory('check')
    } catch {
      canSend.value = false
    }
  } finally {
    busy.value = false
  }
}
async function decide(inv: Invitation, approve: boolean) {
  busy.value = true
  try {
    await changeTeam(inv.project_id, approve ? 'accept' : 'decline', inv.id)
    notify(approve ? t('已接受，署名已更新', 'Credit accepted') : t('已拒绝邀请', 'Invitation declined'))
  } catch (e) {
    issue.value = problem(e)
  } finally {
    busy.value = false
  }
}
watch(unreadMessages, (n) => {
  if (n !== unread.value && !busy.value && !loading.value && !document.hidden) void reload('check')
})
function poll() {
  if (!document.hidden && document.hasFocus() && !issue.value && !loading.value && !busy.value)
    void reload('check')
}
onMounted(() => {
  void reload()
  if (connected) {
    timer = window.setInterval(poll, 12000)
    document.addEventListener('visibilitychange', poll)
  }
})
onBeforeUnmount(() => {
  alive = false
  window.clearInterval(timer)
  document.removeEventListener('visibilitychange', poll)
})
</script>
<template>
  <section
    class="content mail-page"
    :class="{ 'has-peer': peerId, 'show-invites': currentTab === 'invites' }"
  >
    <header class="page-head">
      <h1>{{ t('私聊', 'Messages') }}</h1>
      <div class="row">
        <button
          class="text-link inbox-invite"
          @click="go('invites')"
          :aria-pressed="currentTab === 'invites'"
        >
          <Icon name="bell" />{{ t('署名邀请', 'Invitations')
          }}<b v-if="incoming.length">{{ incoming.length }}</b>
        </button>
        <button
          class="icon-btn mail-refresh"
          :aria-label="t('刷新', 'Refresh')"
          :disabled="busy || loading"
          @click="reload()"
        >
          <Icon name="arrows-clockwise" />
        </button>
      </div>
    </header>
    <div class="mail-shell">
      <aside class="mail-aside">
        <form v-if="canOpenChat" class="mail-search" @submit.prevent="directory">
          <input
            type="search"
            v-model="query"
            maxlength="64"
            :placeholder="
              selfStaff ? t('输入完整用户名', 'Exact username') : t('搜索老师或管理员', 'Find staff')
            "
            :aria-label="t('查找联系人', 'Search contacts')"
          />
          <button class="icon-btn">
            <Icon name="magnifying-glass" /><span class="sr-only">{{ t('查找', 'Search') }}</span>
          </button>
        </form>
        <div class="mail-list">
          <div v-if="loading" class="mail-loading"><i v-for="n in 3" :key="n" /></div>
          <template v-else>
            <h2 v-if="shown.length">
              {{ t('最近会话', 'Recent') }} <span v-if="unread">{{ unread }}</span>
            </h2>
            <div
              class="correspondent"
              v-for="c in shown"
              :key="c.person.id"
              :class="{ active: c.person.id === peerId }"
            >
              <PersonLink :id="c.person.id" :name="c.person.name"
                ><Art set="people" :index="c.person.avatar" :label="c.person.name"
              /></PersonLink>
              <div class="mail-info">
                <PersonLink :id="c.person.id"
                  ><strong class="truncate">{{ c.person.name }}</strong
                  ><Badge :badge="c.person.badge"
                /></PersonLink>
                <button
                  class="open-chat"
                  :aria-label="t('打开与', 'Message ') + c.person.name + t('的私聊', '')"
                  @click="pick(c.person.id)"
                >
                  <span class="truncate">{{ c.last_content }}</span>
                </button>
              </div>
              <div class="mail-meta">
                <time>{{ date(c.last_time) }}</time
                ><b v-if="c.unread">{{ c.unread }}</b>
              </div>
            </div>
            <h2 v-if="suggestions.length">
              {{ query ? t('联系人', 'Contacts') : t('老师与管理员', 'Teachers & admins') }}
            </h2>
            <div
              class="correspondent"
              v-for="p in suggestions"
              :key="p.id"
              :class="{ active: p.id === peerId }"
            >
              <PersonLink :id="p.id" :name="p.name"
                ><Art set="people" :index="p.avatar" :label="p.name"
              /></PersonLink>
              <PersonLink :id="p.id"
                ><strong class="truncate">{{ p.name }}</strong
                ><Badge :badge="p.badge"
              /></PersonLink>
              <button
                class="open-chat text-link"
                :aria-label="t('私聊', 'Message') + ' ' + p.name"
                @click="pick(p.id)"
              >
                <Icon name="chat-circle-text" />
              </button>
            </div>
            <p class="mail-small" v-if="!suggestions.length && !shown.length">
              {{
                !canOpenChat
                  ? t('此账号暂无私聊权限。', 'Messaging is unavailable.')
                  : t('未找到可以联系的人。', 'No eligible contacts found.')
              }}
            </p>
            <p class="mail-small" v-if="!selfStaff">
              {{ t('同学之间不能私聊。', 'Students can only message teachers and admins.') }}
            </p>
            <p class="mail-small" v-if="!connected">
              {{ t('本机预览，消息只保存在此浏览器。', 'Messages stay in this preview.') }}
            </p>
            <p v-if="issue && !peerId && currentTab !== 'invites'" role="alert">{{ issue }}</p>
          </template>
        </div>
      </aside>
      <section v-if="currentTab === 'invites'" class="invite-inbox">
        <div class="spread">
          <h2>{{ t('署名邀请', 'Credit invitations') }}</h2>
          <button class="text-link" @click="go()">
            <Icon name="arrow-left" />{{ t('返回私聊', 'Back') }}
          </button>
        </div>
        <p v-if="issue" role="alert">{{ issue }}</p>
        <div v-if="!loading && !incoming.length" class="mail-blank">
          <Icon name="bell" /><strong>{{ t('暂无待确认的署名', 'No pending invitations') }}</strong>
        </div>
        <div class="credit-invite" v-for="r in incoming" :key="String(r.project_id) + ':' + r.id">
          <PersonLink :id="r.person.id"
            ><Art set="people" :index="r.person.avatar" :label="r.person.name" />{{
              r.person.name
            }}</PersonLink
          >
          <p>
            {{ t('邀请你署名为', 'Invites you to be') }} <strong>{{ creditName(r.role) }}</strong>
          </p>
          <router-link class="invited-title" :to="'/projects/' + r.project_id"
            >{{ r.title }} <Icon name="arrow-up-right"
          /></router-link>
          <small>{{
            t(
              '接受后，名字和角色会公开显示在作品页。',
              'Accepting makes your name and role public on the work.',
            )
          }}</small>
          <div class="actions">
            <button class="btn primary accept" :disabled="busy" @click="decide(r, true)">
              {{ t('接受邀请', 'Accept') }}
            </button>
            <button class="btn border" :disabled="busy" @click="decide(r, false)">
              {{ t('拒绝', 'Decline') }}
            </button>
          </div>
        </div>
      </section>
      <div class="mail-blank initial" v-else-if="!peerId">
        <Icon name="chats-circle" />
        <h2>{{ t('选择一位联系人', 'Choose a contact') }}</h2>
        <p>
          {{
            t(
              '可以向老师请教项目问题，也可以联系管理员。',
              'Ask a teacher about a project or contact an administrator.',
            )
          }}
        </p>
        <button v-if="incoming.length" @click="go('invites')" class="text-link">
          {{ t('查看署名邀请', 'Review invitations') }} · {{ incoming.length }} <Icon name="arrow-right" />
        </button>
      </div>
      <div v-else class="mail-room">
        <header>
          <button class="icon-btn mail-back" @click="go()" :aria-label="t('返回列表', 'Back')">
            <Icon name="arrow-left" />
          </button>
          <PersonLink v-if="peer" :id="peer.id"
            ><Art set="people" :index="peer.avatar" :label="peer.name" /><strong>{{ peer.name }}</strong
            ><Badge :badge="peer.badge" expanded
          /></PersonLink>
        </header>
        <div class="message-log" ref="log" role="log" aria-live="polite">
          <button class="text-link" v-if="canLoad" @click="older" :disabled="busy">
            {{ t('更早的消息', 'Earlier messages') }}
          </button>
          <div v-if="!messages.length && !loading && peer" class="mail-blank">
            <h2>{{ t('和', 'Chat with ') }}{{ peer.name }}{{ t('打个招呼', '') }}</h2>
            <p v-if="!selfStaff">
              {{
                t(
                  '首次只能发一条消息，等对方回复后可以继续。',
                  'Wait for a reply before sending another message.',
                )
              }}
            </p>
          </div>
          <div v-for="m of messages" :key="m.id" class="bubble" :class="{ mine: m.sender_id === self.id }">
            <p>{{ m.content }}</p>
            <time
              >{{ date(m.timestamp) }}
              <span v-if="m.sender_id === self.id && m.seen"> · {{ t('已读', 'Read') }}</span></time
            >
          </div>
        </div>
        <div class="mail-compose">
          <p v-if="issue" role="alert">{{ issue }}</p>
          <p v-if="!canSend && !loading && peer" class="waiting">
            {{ tip || t('暂时不能发送', 'Cannot send at this time.') }}
          </p>
          <form v-if="canSend" @submit.prevent="publish">
            <textarea
              v-model="body"
              rows="3"
              maxlength="500"
              :disabled="busy"
              @keydown.enter.exact="
                (e: KeyboardEvent) => {
                  if (!e.isComposing) {
                    e.preventDefault()
                    publish()
                  }
                }
              "
              :placeholder="t('写一条消息…', 'Write a message…')"
              :aria-label="t('私聊内容', 'Message')"
            ></textarea>
            <div class="spread">
              <small>{{
                t(
                  '保护个人隐私，请勿发送住址、密码或联系方式。',
                  'Keep personal details, passwords and addresses private.',
                )
              }}</small>
              <div class="row">
                <small v-if="body.length">{{ remaining }}</small
                ><button class="btn primary send" :disabled="!body.trim() || busy || remaining < 0">
                  <Icon name="paper-plane-right" />{{ t('发送', 'Send') }}
                </button>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
  </section>
</template>
<style scoped>
.mail-page {
  max-width: 1340px;
  padding-bottom: 24px;
}
.mail-page .page-head {
  margin-bottom: 18px;
}
.mail-page .page-head .row {
  gap: 16px;
}
.inbox-invite b,
.mail-meta b {
  display: grid;
  place-items: center;
  min-width: 19px;
  height: 19px;
  padding: 1px 5px;
  font-size: 11px;
  border-radius: 14px;
  color: #fff;
  background: #345679;
}
.mail-shell {
  display: grid;
  grid-template-columns: clamp(258px, 27vw, 334px) minmax(0, 1fr);
  border: 1px solid var(--edge);
  border-radius: 16px;
  overflow: hidden;
  height: calc(100dvh - 121px);
  min-height: 440px;
  grid-template-rows: minmax(0, 1fr);
}
.mail-aside,
.mail-room {
  min-height: 0;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  min-width: 0;
}
.mail-aside {
  border-right: 1px solid var(--edge);
  padding: 16px 10px 0;
}
.mail-list,
.message-log,
.invite-inbox {
  overflow: auto;
  overscroll-behavior: contain;
}
.mail-search {
  display: flex;
  align-items: center;
  border-radius: 99px;
  background: #f4f6f8;
  color: var(--muted);
  margin: 0 7px 10px;
}
.mail-search input {
  width: 100%;
  padding: 10px 0 10px 15px;
  font: inherit;
  font-size: 14px;
  color: inherit;
  border: none;
  background: none;
}
.mail-search button {
  flex: none;
  margin-right: 4px;
}
.mail-list h2,
.mail-small {
  font-size: 13px;
  color: var(--muted);
  font-weight: 450;
  margin: 14px 12px 8px;
  line-height: 1.65;
}
.mail-small {
  font-size: 12px;
}
.correspondent {
  display: grid;
  grid-template-columns: 40px minmax(0, 1fr) auto;
  align-items: center;
  gap: 11px;
  padding: 12px;
  border-radius: 12px;
  position: relative;
  font-size: 14px;
}
.correspondent:hover {
  background: #f5f7f9;
}
.correspondent.active {
  background: #edf2f7;
}
.correspondent:focus-within {
  box-shadow: inset 0 0 0 1px #c8d6e4;
}
.correspondent :deep(.people) {
  width: 40px;
  height: 40px;
}
.correspondent :deep(a.person-link) {
  width: fit-content;
}
.correspondent button {
  background: none;
  border: 0;
  padding: 0;
  text-align: left;
  color: var(--muted);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}
.correspondent button:after {
  position: absolute;
  inset: 0;
  content: '';
  border-radius: 12px;
}
.correspondent .text-link {
  position: static;
  color: #486684;
  font-size: 19px;
}
.mail-info .open-chat {
  display: block;
  min-width: 0;
  position: static;
}
.mail-info .open-chat .truncate {
  display: block;
  width: 100%;
}
.mail-info {
  min-width: 0;
  display: grid;
  gap: 5px;
}
.mail-meta {
  display: grid;
  gap: 5px;
  text-align: right;
  justify-items: end;
  max-width: 56px;
}
time,
.mail-compose small,
.credit-invite small {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.65;
}
.mail-blank {
  align-self: center;
  text-align: center;
  justify-self: center;
  display: grid;
  justify-items: center;
  gap: 13px;
  max-width: 350px;
  padding: 20px;
}
.mail-blank > .icon {
  font-size: 46px;
  color: #728ba4;
}
.mail-blank h2,
.invite-inbox h2 {
  font-size: 19px;
}
.mail-blank p {
  color: var(--muted);
  font-size: 14px;
  line-height: 1.75;
}
.mail-room {
  grid-template-rows: auto minmax(0, 1fr) auto;
}
.mail-room header {
  border-bottom: 1px solid var(--edge);
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 66px;
  padding: 0 22px;
}
.mail-room header :deep(.people),
.credit-invite :deep(.people) {
  width: 33px;
  height: 33px;
}
.message-log {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 22px;
  align-items: flex-start;
}
.message-log .mail-blank {
  margin: auto;
}
.message-log > .text-link {
  align-self: center;
}
.bubble {
  max-width: min(82%, 540px);
}
.bubble p {
  font-size: 15px;
  padding: 11px 15px;
  border-radius: 3px 15px 15px;
  background: #f2f5f8;
  line-height: 1.65;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.bubble time {
  display: block;
  margin-top: 4px;
}
.bubble.mine {
  align-self: flex-end;
}
.bubble.mine p {
  background: #314f6e;
  color: white;
  border-radius: 15px 3px 15px 15px;
}
.bubble.mine time {
  text-align: right;
}
.mail-compose {
  border-top: 1px solid var(--edge);
  padding: 17px 22px;
}
.mail-compose textarea {
  padding: 0;
  background: none;
  display: block;
  width: 100%;
  font: inherit;
  color: inherit;
  border: 0;
  resize: none;
  line-height: 1.65;
  margin-bottom: 10px;
  outline-offset: 5px;
}
.mail-compose .spread {
  gap: 20px;
}
.mail-compose .row {
  flex: none;
  gap: 10px;
}
.mail-compose .send {
  height: 37px;
  font-size: 13px;
}
.waiting {
  font-size: 14px;
  text-align: center;
  color: var(--muted);
}
.invite-inbox {
  padding: 24px;
}
.invite-inbox .mail-blank {
  margin: 60px auto;
}
.credit-invite {
  border-top: 1px solid var(--edge);
  margin-top: 22px;
  padding-top: 24px;
  display: grid;
  gap: 12px;
  font-size: 14px;
}
.invited-title {
  font-weight: 620;
  font-size: 17px;
  overflow-wrap: anywhere;
  color: var(--link);
}
[role='alert'] {
  color: #994432;
  font-size: 14px;
}
.mail-loading i {
  display: block;
  border-radius: 8px;
  background: #f4f5f7;
  height: 46px;
  margin: 12px 7px;
}
@media (min-width: 861px) {
  .mail-back {
    display: none;
  }
}
@media (max-width: 860px) {
  .mail-page {
    padding-bottom: 12px;
  }
  .mail-page .page-head {
    gap: 8px;
    margin-bottom: 13px;
  }
  .mail-page .page-head .row {
    gap: 6px;
  }
  .mail-shell {
    height: calc(100dvh - 158px);
    display: flex;
    flex-direction: column;
    min-height: 365px;
    border-radius: 13px;
  }
  .mail-shell > * {
    flex: 1;
  }
  .initial,
  .has-peer .mail-aside,
  .show-invites .mail-aside {
    display: none;
  }
  .mail-aside {
    border-right: 0;
  }
  .message-log,
  .mail-room header,
  .mail-compose,
  .invite-inbox {
    padding: 14px;
  }
  .mail-compose textarea {
    height: 52px;
  }
  .mail-compose small {
    font-size: 11px;
  }
  .mail-compose .spread {
    flex-wrap: nowrap;
    gap: 9px;
  }
  .invite-inbox .spread {
    flex-wrap: wrap;
    gap: 8px;
  }
}
</style>

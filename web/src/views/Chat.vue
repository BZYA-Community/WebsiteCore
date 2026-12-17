<template>
    <div class="chat" :class="{ 'is-open': !!activeRoomId }">
        <aside class="chat-side" :inert="mobile && !!activeRoomId">
            <header class="chat-head">
                <h1 class="lift"><span>{{ t('message.chat.title') }}<sup v-if="mobile && waitingCount" class="num">{{ capped(waitingCount) }}<span class="sr-only">{{ t('message.chat.waiting') }}</span></sup></span></h1>
                <SSearch v-if="roomsLoaded && rooms.length > 1" v-model:value="query" :placeholder="t('message.chat.searchRoom')" />
            </header>

            <div class="chat-list">
                <div v-if="!roomsLoaded && !roomsError" aria-busy="true">
                    <div v-for="i in 6" :key="i" class="chat-room"><span class="chat-room-main"><SSkeleton :width="`${[38, 52, 30, 46, 34, 42][i - 1]}%`" :height="30" /><SSkeleton width="76%" /></span></div>
                </div>
                <SEmpty v-else-if="!roomsLoaded" class="chat-note" compact :title="t('message.chat.roomsFailed')" :description="t('message.chat.failedHint')">
                    <template #action><SButton variant="prominent" :loading="loadingRooms" @click="load"><i-ph-arrow-clockwise-bold />{{ t('common.retry') }}</SButton></template>
                </SEmpty>
                <template v-else>
                    <TransitionGroup tag="ul" name="list" class="chat-rooms">
                        <li v-for="(room, i) in shown" :key="room.roomId" :style="{ '--i': Math.min(i, 8) }">
                            <router-link
                                class="chat-room"
                                :class="{ 'is-on': room.roomId === activeRoomId, 'is-unread': unreadOf(room) }"
                                :to="{ name: 'messages', query: { to: room.roomId } }"
                                :replace="!mobile"
                                :aria-current="room.roomId === activeRoomId ? 'true' : undefined"
                            >
                                <span class="chat-room-main">
                                    <span class="chat-room-name"><b class="truncate">{{ room.roomName }}</b><Transition name="pop"><sup v-if="unreadOf(room)" class="num"><span aria-hidden="true">{{ capped(unreadOf(room)) }}</span><span class="sr-only">{{ t('message.chat.unread', { n: unreadOf(room) }) }}</span></sup></Transition></span>
                                    <span class="chat-room-last truncate">{{ draftOf(room) ? t('message.chat.draft', { text: draftOf(room) }) : room.lastMessage?.content || (room.roomId === SYSTEM_ROOM_ID ? t('message.chat.noticesEmpty') : t('message.chat.noPreview')) }}</span>
                                </span>
                                <span class="chat-room-end">
                                    <i-ph-bell v-if="room.roomId === SYSTEM_ROOM_ID" aria-hidden="true" /><SAvatar v-else :src="room.avatar" :name="room.roomName" :size="36" />
                                    <time v-if="room.lastMessage && room.index" class="num" :datetime="isoTime(room.index)">{{ listTime(room.index) }}</time>
                                </span>
                            </router-link>
                        </li>
                    </TransitionGroup>
                    <SEmpty v-if="word && !shown.length" class="chat-note" compact :title="t('message.chat.noMatch', { q: query.trim() })" :description="t('message.chat.noMatchHint')">
                        <template #action><SButton variant="gray" @click="query = ''">{{ t('message.chat.clearSearch') }}</SButton></template>
                    </SEmpty>
                    <SEmpty v-else-if="rooms.length < 2" class="chat-note" compact :title="t('message.chat.roomsEmpty')" :description="t('message.chat.roomsEmptyHint')">
                        <template v-if="canWhisperUser()" #action><SButton variant="prominent" @click="storeMain.triggerSearch(true)"><i-ph-magnifying-glass-bold />{{ t('message.chat.findPeople') }}</SButton></template>
                    </SEmpty>
                </template>
            </div>
        </aside>

        <div class="chat-stage">
            <Transition :name="mobile ? 'chat-push' : 'chat-swap'">
                <chat-thread v-if="activeRoomId" :key="activeRoomId" v-model:draft="drafts[activeRoomId]" :room-id="activeRoomId" :chat="chat" :mobile="mobile" @back="back" />
                <section v-else-if="!mobile" class="chat-none">
                    <p>{{ rooms.length > 1 ? t('message.chat.roomEmpty') : '' }}</p>
                    <template v-if="roomsLoaded">
                        <h2 v-if="waitingCount" :key="waitingCount" class="chat-count"><span class="lift num"><span>{{ capped(waitingCount) }}</span></span><small>{{ t('message.chat.waiting') }}</small></h2>
                        <h2 v-else class="lift"><span>{{ t('message.chat.allRead') }}</span></h2>
                    </template>
                </section>
            </Transition>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { SYSTEM_ROOM_ID, useChatRooms, type ChatRoom } from '@/composables/useChatRooms';
import { canWhisperUser } from '@/composables/useUserAction';
import { isoTime, listTime } from '@/components/chat/time';
import ChatThread from '@/components/chat/chat-thread.vue';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const { desktopModelShow } = storeToRefs(storeMain);
const mobile = computed(() => !desktopModelShow.value);

const chat = useChatRooms();
const { myId, rooms, roomsLoaded, roomsError, loadingRooms, activeRoomId, thread, loadContacts, openRoom, closeRoom } = chat;

// ---- List ----
const query = ref('');
const word = computed(() => query.value.trim().toLowerCase());
const shown = computed(() => {
    // 系统通知固定首位, 其余按最近一条消息排序
    const list = [...rooms.value].sort((a, b) =>
        Number(b.roomId === SYSTEM_ROOM_ID) - Number(a.roomId === SYSTEM_ROOM_ID) || (b.index || 0) - (a.index || 0));
    return word.value
        ? list.filter((room) => `${room.roomName}\n${room.username}\n${room.lastMessage?.content || ''}`.toLowerCase().includes(word.value))
        : list;
});
// 正在看的会话马上会被标为已读, 不闪一下角标
const unreadOf = (room: ChatRoom) => (room.roomId === activeRoomId.value ? 0 : room.unreadCount || 0);
// What is waiting, counted for the opening screen
const waiting = computed(() => rooms.value.filter((room) => unreadOf(room)));
const waitingCount = computed(() => waiting.value.reduce((sum, room) => sum + unreadOf(room), 0));
const capped = (n: number) => (n > 99 ? '99+' : String(n));

// ---- Drafts survive switching rooms and leaving the page ----
const drafts = reactive<Record<string, string>>({});
const draftOf = (room: ChatRoom) => (room.roomId === activeRoomId.value ? '' : (drafts[room.roomId] || '').trim());
const draftKey = (id: string) => `STARISLE_CHAT_DRAFTS_${id}`;
function readDrafts() {
    for (const key of Object.keys(drafts)) delete drafts[key];
    try { Object.assign(drafts, JSON.parse(sessionStorage.getItem(draftKey(myId.value)) || '{}')); } catch { /* 草稿损坏时从空白开始 */ }
}
function saveDrafts(id = myId.value) {
    const kept = Object.fromEntries(Object.entries(drafts).filter(([, value]) => value?.trim()));
    try { sessionStorage.setItem(draftKey(id), JSON.stringify(kept)); } catch { /* 存储不可用时只保留在内存 */ }
}

// ---- The URL says which conversation is open, so back, refresh and links all work ----
// ?to=<user_id> 进入: 直接打开与某人的会话(无私信入口传 nickname/avatar 种子信息); to=0 为系统通知
const openFromRoute = () => {
    if (route.name !== 'messages' || !roomsLoaded.value) return;
    const to = Number(route.query.to);
    if (route.query.to === SYSTEM_ROOM_ID) void openRoom(SYSTEM_ROOM_ID);
    else if (Number.isSafeInteger(to) && to > 0) {
        void openRoom(String(to), {
            username: (route.query.u as string) || '',
            nickname: (route.query.n as string) || '',
            avatar: (route.query.a as string) || '',
        });
    } else if (activeRoomId.value) closeRoom();
};
function back() {
    const previous = String(window.history.state?.back || '');
    if (/^\/messages\/?$/.test(previous)) router.back();
    else void router.replace({ name: 'messages' });
}

const load = async () => {
    loadingRooms.value = true;
    await loadContacts();
    loadingRooms.value = false;
    openFromRoute();
};

watch(() => route.query.to, openFromRoute);
watch(roomsLoaded, openFromRoute);
watch(myId, (id, last) => {
    saveDrafts(last);
    readDrafts();
    if (id !== '0') void load();
});
// 手机上对话是独立的一页: 收起底部标签栏, 锁住身后的列表
watch([mobile, activeRoomId], ([small, room]) => {
    document.documentElement.classList.toggle('chat-open', small && !!room);
}, { immediate: true });

onMounted(() => {
    readDrafts();
    void load();
});
onBeforeUnmount(() => {
    // 没发出去的内容放回草稿, 不随页面丢失
    for (const item of thread.value) {
        if (item.state === 'failed') drafts[activeRoomId.value] = [drafts[activeRoomId.value], item.content].filter(Boolean).join('\n');
    }
    saveDrafts();
    document.documentElement.classList.remove('chat-open');
});
</script>

<style>
.chat { display: grid; grid-template: minmax(0, 1fr) / clamp(300px, 31vw, 500px) minmax(0, 1fr); width: 100%; height: var(--view-h-full); }
.chat-side { display: grid; grid-template-rows: auto minmax(0, 1fr); min-width: 0; min-height: 0; border-right: 1px solid var(--line); } .chat-head { display: grid; gap: 10px; padding: clamp(12px, 2.4vh, 28px) 28px 18px var(--gutter); } .chat-head h1 { font: var(--text-title-1); }
.chat-head .s-input input { height: auto; }
.chat-list { min-height: 0; overflow: hidden auto; overscroll-behavior: contain; scrollbar-width: none; } .chat-list::-webkit-scrollbar { display: none; } .chat-rooms { position: relative; } .chat-rooms > li { width: 100%; } .chat-note { padding: 36px 28px 36px var(--gutter) !important; }
/* A directory of names. The water stands full in the one being read. */
.chat-room { position: relative; display: flex; align-items: stretch; gap: 16px; padding: 17px 28px 18px var(--gutter); color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 460ms var(--ease-out); } .chat-room::before { content: ''; position: absolute; top: 0; right: 28px; left: var(--gutter); height: 1px; background: var(--line); transition: opacity 200ms ease; } .chat-head:has(.s-search) + .chat-list li:first-child > .chat-room::before { opacity: 0; } a.chat-room.is-on { background-size: 100% 100%; } .chat-room.is-on::before, li:has(> .is-on) + li > .chat-room::before { opacity: 0; } a.chat-room:focus-visible { outline-offset: -4px; }
@media (hover: hover) { a.chat-room:not(.is-on):hover { background-size: 100% 12%; } } .chat-room-main { flex: 1; display: grid; gap: 3px; min-width: 0; align-content: center; } div.chat-room .chat-room-main { gap: 12px; padding: 6px 0; }
.chat-room-name { display: flex; gap: 7px; min-width: 0; overflow: hidden; font: 700 clamp(1.5rem, 1.05rem + 1vw, 2.125rem) / 1.25 var(--font-display); letter-spacing: -0.03em; } .chat-room-name b { min-width: 0; font-weight: inherit; animation: s-lift 800ms var(--ease-out) calc(var(--i, 0) * 50ms) both; } .chat-room-name sup { flex: none; padding-top: 0.1em; font: 700 1rem / 1.3 var(--font); letter-spacing: 0; }
.chat-room-last { color: var(--label-3); font: var(--text-callout); } .is-unread .chat-room-last, .is-on .chat-room-last { color: var(--label); } .chat-room-end { display: flex; flex: none; flex-direction: column; align-items: flex-end; justify-content: space-between; gap: 4px; } .chat-room-end > svg { width: 36px; height: 36px; padding: 5px 0 5px 10px; } .chat-room-end time { font: var(--text-footnote); color: var(--label-3); line-height: 1.7; } .is-on .chat-room-end time { color: var(--label); }
.chat-stage { position: relative; display: grid; min-width: 0; min-height: 0; } .chat-stage > * { grid-area: 1 / 1; min-width: 0; }
.chat-none { display: flex; flex-direction: column; justify-content: space-between; gap: 24px; padding: clamp(16px, 3vh, 34px) var(--gutter) clamp(20px, 4vh, 44px); overflow: hidden; background: var(--accent); } .chat-none > p { font: 650 1.5rem / 1.3 var(--font-display); letter-spacing: -0.02em; } .chat-none h2 { margin-left: -0.04em; font: 800 min(14.6vw, 34vh) / 1.04 var(--font-display); letter-spacing: -0.055em; }
.chat-none .chat-count { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 0.06em; font-size: min(38vw, 74vh); line-height: 0.82; letter-spacing: -0.02em; } .chat-count > .lift { display: block; padding: 0.02em 0.03em 0.02em 0; } .chat-count small { font: 700 clamp(1.5rem, 2.6vw, 2.75rem) / 1.2 var(--font-display); letter-spacing: -0.03em; }
/* Opening a conversation drains the plane upwards; switching just lets the new one write itself. */
.chat-swap-leave-active { display: none; } .chat-none.chat-swap-leave-active { display: flex; z-index: 3; transition: clip-path 620ms var(--tide); } .chat-none.chat-swap-leave-from { clip-path: inset(0); } .chat-none.chat-swap-leave-to { clip-path: inset(0 0 100% 0); } .chat-none.chat-swap-enter-active { transition: clip-path 620ms var(--tide); } .chat-none.chat-swap-enter-from { clip-path: inset(100% 0 0 0); } .chat-none.chat-swap-enter-to { clip-path: inset(0); }
.chat-push-enter-active { transition: transform 520ms var(--ease-out); } .chat-push-leave-active { transition: transform 360ms var(--ease-out); } .chat-push-enter-from, .chat-push-leave-to { transform: translateX(100%); }
.tabs { transition: transform 460ms var(--ease-out); }
@media (max-width: 821px) {
  .chat { display: block; height: auto; min-height: calc(100dvh - var(--credit-h)); padding: 0 0 32px; overflow-x: clip; } .chat-side { display: block; border: 0; transition: transform 520ms var(--ease-out); } .chat.is-open .chat-side { transform: translateX(-24%); }
  .chat-head { gap: 8px; padding: calc(40px + var(--safe-t)) var(--gutter) 20px; background: var(--accent); } .chat-head h1 { font: 800 clamp(5rem, 27vw, 8rem) / 1.04 var(--font-display); letter-spacing: -0.05em; } .chat-head sup { margin-left: 0.2em; font-size: 0.24em; font-weight: 700; letter-spacing: 0; vertical-align: 2.3em; line-height: 0; } .chat-list { overflow: visible; } .chat-room, .chat-note { padding-right: var(--gutter) !important; } .chat-room::before { right: var(--gutter); } li:first-child > .chat-room::before { opacity: 0; } .chat-room-name { font-size: 1.75rem; } a.chat-room:active { background-size: 100% 100%; }
  .chat-open { overflow: hidden; } .chat-open .tabs { visibility: hidden; transform: translateY(140%); transition: transform 320ms var(--ease-out), visibility 0s 320ms; }
}
</style>

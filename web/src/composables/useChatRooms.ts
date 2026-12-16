import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { Api } from '@/utils/request';
import { useStoreUser } from '@/store/user';
import { useStoreMessageStream } from '@/store/messageStream';
import { textInputError } from '@/utils/text-input';
import i18n from '@/locales';
import {
  toSystemNotification,
  type SystemNotification,
} from '@/utils/systemNotification';

/** 私信会话数据流管理: 会话列表、历史分页、发送队列与实时刷新。 */

export interface ChatRoom {
  roomId: string;
  roomName: string;
  avatar: string;
  /** 对端用户名, 系统会话与尚未加载的临时会话为空 */
  username: string;
  unreadCount?: number;
  index?: number;
  lastMessage?: {
    content: string;
    senderId: string;
  };
}

export interface ChatMessage {
  _id: string;
  senderId: string;
  content: string;
  username?: string;
  /** Unix 秒 */
  time: number;
  seen?: boolean;
  notification?: SystemNotification;
}

interface OutboxItem {
  key: string;
  roomId: string;
  content: string;
  time: number;
  /** 入队时会话里最新的消息 id, 用于识别先于响应到达的同一条消息 */
  afterId: number;
  state: 'queued' | 'failed';
}

/** 界面渲染用: key 在「发送中 → 已送达」之间保持不变, 气泡不会重新入场。 */
export interface ThreadMessage extends ChatMessage {
  key: string;
  state: 'sent' | 'queued' | 'failed';
}

export const SYSTEM_ROOM_ID = '0';
/** 与服务端 _maxWhisperContentLen 一致 */
export const MAX_MESSAGE_LENGTH = 500;
const PAGE_SIZE = 20;

export function useChatRooms() {
  const { t } = i18n.global;
  const storeUser = useStoreUser();
  const stream = useStoreMessageStream();

  const myId = computed(() => String(storeUser.userInfo.id || 0));
  const myName = computed(() => storeUser.userInfo.nickname || '');

  const rooms = ref<ChatRoom[]>([]);
  const messages = ref<ChatMessage[]>([]);
  const roomsLoaded = ref(false);
  const messagesLoaded = ref(false);
  const loadingRooms = ref(false);
  const activeRoomId = ref('');
  const canSend = ref(false);
  const canSendTip = ref('');
  const sending = ref(false);
  const roomsError = ref(false);
  // 当前会话首屏是否已到达 / 是否有历史请求在途 / 最近一次历史请求是否失败
  const roomReady = ref(false);
  const loadingHistory = ref(false);
  const historyError = ref(false);
  const outbox = ref<OutboxItem[]>([]);
  // 已送达消息 id -> 发送时的本地 key
  const localKeys = new Map<string, string>();
  let outboxSeq = 0;
  let draining: Promise<void> = Promise.resolve();

  // 会话对端信息缓存(roomId -> contact), 临时会话(?to=直接进入)也放这里
  const peerMap = new Map<string, Item.ChatContactItem>();
  // 每会话分页状态
  const pageState = new Map<string, { page: number; total: number }>();
  // 是否为待落库的临时会话(还没发过消息)
  const tempRooms = new Set<string>();

  let alive = true;
  let contactsRevision = 0;
  let roomRevision = 0;
  let historyPending = false;
  let refreshPending = false;
  let refreshDirty = false;
  let sendRevision = 0;
  const uniqueMessages = (items: ChatMessage[]) =>
    [...new Map(items.map(item => [item._id, item])).values()]
      .sort((a, b) => Number(a._id) - Number(b._id));

  const toRoom = (c: Item.ChatContactItem): ChatRoom => ({
    roomId: String(c.user_id),
    roomName: c.nickname,
    avatar: c.avatar,
    username: c.username,
    unreadCount: c.unread > 0 ? c.unread : undefined,
    index: c.last_time,
    lastMessage: c.last_content
      ? {
          content: (c.last_from_me ? t('message.chat.mePrefix') : '') + c.last_content,
          senderId: c.last_from_me ? myId.value : String(c.user_id),
        }
      : undefined,
  });

  const toMessage = (m: Item.ChatHistoryItem, isSystem: boolean): ChatMessage => ({
    _id: String(m.id),
    senderId: isSystem ? SYSTEM_ROOM_ID : String(m.sender_id),
    username: isSystem ? m.sender_name || t('message.chat.systemUser') : undefined,
    content: m.content,
    notification: isSystem ? toSystemNotification(m) : undefined,
    time: m.timestamp,
    seen: m.seen,
  });

  /** 拉取会话列表并映射为 rooms(系统联系人固定首位) */
  const loadContacts = async () => {
    const revision = ++contactsRevision;
    const userID = myId.value;
    try {
      const res = await Api.v1.user.get.chat.contacts({});
      if (!alive || revision !== contactsRevision || myId.value !== userID) return;
      const systemRoomLabel = t('message.chat.systemRoom');
      const list: ChatRoom[] = [
        {
          roomId: SYSTEM_ROOM_ID,
          roomName: systemRoomLabel,
          avatar: res.system.avatar || '/logo.png',
          username: '',
          unreadCount: res.system.unread > 0 ? res.system.unread : undefined,
          index: res.system.last_time || Number.MAX_SAFE_INTEGER / 1000,
          lastMessage: res.system.last_content
            ? {
                content: res.system.last_content,
                senderId: SYSTEM_ROOM_ID,
              }
            : undefined,
        },
      ];
      for (const c of res.contacts || []) {
        peerMap.set(String(c.user_id), c);
        list.push(toRoom(c));
      }
      // 保留还未落库的临时会话(对方尚未回复、列表里还没有)
      for (const id of tempRooms) {
        if (!list.find((r) => r.roomId === id)) {
          const peer = peerMap.get(id);
          if (peer) list.push(toRoom(peer));
        }
      }
      rooms.value = list;
      roomsLoaded.value = true;
      roomsError.value = false;
    } catch (err) {
      console.log('load chat contacts error:', err);
      if (alive && revision === contactsRevision && myId.value === userID) roomsError.value = true;
    }
  };

  /**
   * 拉取会话历史
   * @param mergeNew true 时合并 WebSocket 事件触发的新快照并更新已读态
   */
  const loadHistory = async (roomId: string, page: number, mergeNew = false) => {
    const isSystem = roomId === SYSTEM_ROOM_ID;
    const revision = roomRevision;
    const userID = myId.value;
    const res = await Api.v1.user.get.chat.history({
      user_id: Number(roomId),
      page,
      page_size: PAGE_SIZE,
    });
    if (!alive || revision !== roomRevision || myId.value !== userID || activeRoomId.value !== roomId) return;
    const previousPage = pageState.get(roomId)?.page || 1;
    pageState.set(roomId, { page: mergeNew ? previousPage : page, total: res.total_rows });

    if (!isSystem && res.peer) {
      peerMap.set(roomId, res.peer);
      // 回填临时会话的标题/头像
      const idx = rooms.value.findIndex((r) => r.roomId === roomId);
      if (idx >= 0) {
        const r = rooms.value[idx];
        rooms.value[idx] = {
          ...r,
          roomName: res.peer.nickname,
          avatar: res.peer.avatar,
          username: res.peer.username,
        };
        rooms.value = [...rooms.value];
      }
    }
    canSend.value = res.can_send;
    canSendTip.value = res.can_send_tip || '';

    const items = res.messages.map((m) => toMessage(m, isSystem));
    if (page <= 1) {
      if (mergeNew) {
        // If there is no overlap, the socket was away during a large
        // burst. Reset the window rather than splice a gap into history.
        const fresh = new Map(items.map((item) => [item._id, item]));
        if (items.length && messages.value.some((item) => fresh.has(item._id))) {
          messages.value = uniqueMessages([...messages.value, ...items]);
        } else {
          messages.value = items;
          pageState.set(roomId, { page: 1, total: res.total_rows });
        }
      } else {
        messages.value = items;
      }
      // 打开即读(服务端已标记), 本地角标清零
      const idx = rooms.value.findIndex((r) => r.roomId === roomId);
      if (idx >= 0 && rooms.value[idx].unreadCount) {
        rooms.value[idx] = { ...rooms.value[idx], unreadCount: undefined };
        rooms.value = [...rooms.value];
      }
    } else {
      // 向上翻页: 前置拼接更早的消息
      messages.value = uniqueMessages([...items, ...messages.value]);
    }
    const st = pageState.get(roomId)!;
    messagesLoaded.value = st.page * PAGE_SIZE >= st.total;
    roomReady.value = true;
    historyError.value = false;
  };

  /** fetch-messages: 打开会话(reset)或滚动到顶加载更多 */
  const onFetchMessages = async (detail: { room: ChatRoom; options?: { reset?: boolean } }) => {
    const roomId = detail.room.roomId;
    const reset = detail.options?.reset;
    if (!reset && historyPending) return;
    if (reset || activeRoomId.value !== roomId) {
      roomRevision++;
      activeRoomId.value = roomId;
      messages.value = [];
      messagesLoaded.value = false;
      canSend.value = false;
      canSendTip.value = '';
      pageState.delete(roomId);
      roomReady.value = false;
    }
    const revision = roomRevision;
    const st = pageState.get(roomId);
    if (!reset && st && st.page * PAGE_SIZE >= st.total) {
      messagesLoaded.value = true;
      return;
    }
    historyPending = true;
    loadingHistory.value = true;
    historyError.value = false;
    try {
      await loadHistory(roomId, reset || !st ? 1 : st.page + 1);
    } catch (err) {
      console.log('load chat history error:', err);
      if (alive && revision === roomRevision) historyError.value = true;
    } finally {
      if (revision === roomRevision) {
        historyPending = false;
        loadingHistory.value = false;
        void flushStream();
      }
    }
  };

  /** 校验并放入发送队列, 立即出现在对话里; 返回 false 表示内容被拒绝(输入框应保留原文) */
  const queueMessage = (roomId: string, text: string): boolean => {
    const content = (text || '').trim();
    if (!roomId || roomId === SYSTEM_ROOM_ID) return false;
    const error = textInputError(content);
    if (error) {
      window.$message.warning(t(error));
      return false;
    }
    if ([...content].length > MAX_MESSAGE_LENGTH) {
      window.$message.warning(t('message.chat.tooLong', { max: MAX_MESSAGE_LENGTH }));
      return false;
    }
    const last = activeRoomId.value === roomId ? messages.value[messages.value.length - 1] : undefined;
    outbox.value.push({
      key: `local-${++outboxSeq}`,
      roomId,
      content,
      time: Math.floor(Date.now() / 1000),
      afterId: Number(last?._id || 0),
      state: 'queued',
    });
    void drainOutbox();
    return true;
  };

  /** 发送私信: 按入队顺序逐条提交, 连续发送不会丢失也不会乱序 */
  const onSendMessage = async (detail: { roomId: string; content: string }) => {
    if (queueMessage(detail.roomId, detail.content)) await draining;
  };

  const retryMessage = (key: string) => {
    const item = outbox.value.find((entry) => entry.key === key);
    if (!item || item.state !== 'failed') return;
    item.state = 'queued';
    item.time = Math.floor(Date.now() / 1000);
    void drainOutbox();
  };

  /** 移除一条发送失败的消息, 返回其内容以便放回输入框 */
  const discardMessage = (key: string): string => {
    const item = outbox.value.find((entry) => entry.key === key && entry.state === 'failed');
    if (!item) return '';
    outbox.value = outbox.value.filter((entry) => entry.key !== key);
    return item.content;
  };

  function drainOutbox() {
    if (!sending.value) draining = runOutbox();
    return draining;
  }

  async function runOutbox() {
    sending.value = true;
    const revision = ++sendRevision;
    const userID = myId.value;
    // 离开页面后仍把已点发送的消息发完, 但换了账号必须停下。
    const current = () => myId.value === userID && revision === sendRevision;
    try {
      let item: OutboxItem | undefined;
      while (current() && (item = outbox.value.find((entry) => entry.state === 'queued'))) {
        await deliver(item, current);
      }
    } finally {
      if (revision === sendRevision) sending.value = false;
    }
  }

  async function deliver(item: OutboxItem, current: () => boolean) {
    const { roomId, content } = item;
    try {
      const res = await Api.v1.user.post.chat.send({
        user_id: Number(roomId),
        content,
      });
      if (!current()) return;
      const id = String(res.message_id);
      localKeys.set(id, item.key);
      outbox.value = outbox.value.filter((entry) => entry.key !== item.key);
      // Socket notifications can arrive before the response to the send.
      if (activeRoomId.value === roomId && !messages.value.some((m) => m._id === id)) {
        messages.value = uniqueMessages([
          ...messages.value,
          { _id: id, senderId: myId.value, content, time: item.time, seen: false },
        ]);
      }
      // 首条消息后临时会话转为正式: 刷新列表
      if (tempRooms.has(roomId)) {
        tempRooms.delete(roomId);
      }
      if (alive) loadContacts();
    } catch (err) {
      // 错误提示由 axios 拦截器统一 toast(含后端权限文案)
      console.log('send chat message error:', err);
      if (!current()) return;
      // 同一会话里排在后面的也停下, 由用户决定是否重发, 避免顺序错乱。
      for (const entry of outbox.value) if (entry.roomId === roomId) entry.state = 'failed';
      // 拒绝可能来自权限变化, 重新取一次可发送状态。
      refreshDirty = true;
      void flushStream();
    }
  }

  /** 当前会话的消息 + 尚未送达的消息 */
  const thread = computed<ThreadMessage[]>(() => {
    const claimed = new Map<string, string>();
    const waiting = outbox.value.filter((item) => {
      if (item.roomId !== activeRoomId.value) return false;
      const match = messages.value.find((m) => m.senderId === myId.value && m.content === item.content
        && Number(m._id) > item.afterId && !claimed.has(m._id) && !localKeys.has(m._id));
      if (match) claimed.set(match._id, item.key);
      return !match;
    });
    return [
      ...messages.value.map((m) => ({
        ...m, key: claimed.get(m._id) || localKeys.get(m._id) || m._id, state: 'sent' as const,
      })),
      ...waiting.map((item) => ({
        _id: item.key, key: item.key, senderId: myId.value, content: item.content, time: item.time, seen: false, state: item.state,
      })),
    ];
  });

  /** 打开与指定用户的会话(入口跳转用); 无历史会话时先造临时 room */
  const openPeerRoom = async (userId: number, seed?: Partial<Item.ChatContactItem>) => {
    if (!userId || userId <= 0) return;
    const roomId = String(userId);
    if (!rooms.value.find((r) => r.roomId === roomId)) {
      const peer: Item.ChatContactItem = {
        user_id: userId,
        username: seed?.username || '',
        nickname: seed?.nickname || t('message.chat.loadingNickname'),
        avatar: seed?.avatar || '',
        identity_groups: seed?.identity_groups || [],
        identity: seed?.identity || '',
        last_content: '',
        last_time: Math.floor(Date.now() / 1000),
        last_from_me: false,
        unread: 0,
      };
      peerMap.set(roomId, peer);
      tempRooms.add(roomId);
      rooms.value = [...rooms.value, toRoom(peer)];
    }
    activeRoomId.value = roomId;
  };

  /** 打开会话并加载首屏; 已打开时不重复加载 */
  const openRoom = async (roomId: string, seed?: Partial<Item.ChatContactItem>) => {
    if (activeRoomId.value === roomId) return;
    if (roomId !== SYSTEM_ROOM_ID) await openPeerRoom(Number(roomId), seed);
    const room = rooms.value.find((r) => r.roomId === roomId);
    if (room) await onFetchMessages({ room, options: { reset: true } });
  };

  const reloadRoom = async () => {
    const room = rooms.value.find((r) => r.roomId === activeRoomId.value);
    if (room) await onFetchMessages({ room, options: { reset: !roomReady.value } });
  };

  /** 回到列表: 之后的新消息不再被自动标为已读 */
  const closeRoom = () => {
    roomRevision++;
    historyPending = false;
    activeRoomId.value = '';
    messages.value = [];
    messagesLoaded.value = false;
    canSend.value = false;
    canSendTip.value = '';
    roomReady.value = false;
    loadingHistory.value = false;
    historyError.value = false;
  };

  // Fetch authorized snapshots on invalidation instead of sending message
  // bodies on the socket. Coalesce queued events and protect newer room state.
  async function flushStream() {
    if (!alive || refreshPending || !refreshDirty || historyPending || document.hidden) return;
    refreshDirty = false;
    refreshPending = true;
    try {
      await loadContacts();
      const room = activeRoomId.value;
      const revision = roomRevision;
      if (alive && room && !historyPending) {
        historyPending = true;
        try {
          await loadHistory(room, 1, true);
        } finally {
          if (revision === roomRevision) historyPending = false;
        }
      } else if (alive && room) {
        refreshDirty = true;
      }
    } catch (err) {
      console.log('refresh active chat after socket event:', err);
    } finally {
      refreshPending = false;
      if (refreshDirty && !historyPending) void flushStream();
    }
  }

  watch(() => stream.revision, () => {
    refreshDirty = true;
    void flushStream();
  });
  watch(myId, () => {
    roomRevision++;
    sendRevision++;
    historyPending = false;
    refreshDirty = false;
    rooms.value = [];
    messages.value = [];
    activeRoomId.value = '';
    canSend.value = false;
    canSendTip.value = '';
    roomsLoaded.value = false;
    messagesLoaded.value = false;
    sending.value = false;
    roomsError.value = false;
    roomReady.value = false;
    loadingHistory.value = false;
    historyError.value = false;
    outbox.value = [];
    localKeys.clear();
    peerMap.clear();
    pageState.clear();
    tempRooms.clear();
  }, { flush: 'sync' });
  const handleVisibility = () => { void flushStream(); };
  document.addEventListener('visibilitychange', handleVisibility);
  onBeforeUnmount(() => {
    alive = false;
    document.removeEventListener('visibilitychange', handleVisibility);
  });

  return {
    myId,
    myName,
    rooms,
    messages,
    roomsLoaded,
    messagesLoaded,
    loadingRooms,
    activeRoomId,
    canSend,
    canSendTip,
    loadContacts,
    onFetchMessages,
    onSendMessage,
    openPeerRoom,
    roomsError,
    roomReady,
    loadingHistory,
    historyError,
    thread,
    queueMessage,
    retryMessage,
    discardMessage,
    openRoom,
    reloadRoom,
    closeRoom,
  };
}

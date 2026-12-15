import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { Api } from '@/utils/request';
import { useStoreUser } from '@/store/user';
import { useStoreMessageStream } from '@/store/messageStream';
import { formatRelativeTime } from '@/utils/formatTime';
import { textInputError } from '@/utils/text-input';
import i18n from '@/locales';
import moment from 'moment';
import {
  toSystemNotification,
  type SystemNotification,
} from '@/utils/systemNotification';

/**
 * 私信会话数据流管理(B站式: 左会话列表 + 右聊天窗)
 * 数据适配 vue-advanced-chat Web Component:
 * 注意其对象型 props 必须 JSON.stringify 后传入, 事件为 CustomEvent(detail[0] 为负载)
 */

export interface VACRoomUser {
  _id: string;
  username: string;
  avatar?: string;
}

export interface VACRoom {
  roomId: string;
  roomName: string;
  avatar: string;
  users: VACRoomUser[];
  unreadCount?: number;
  index?: number;
  lastMessage?: {
    content: string;
    senderId: string;
    timestamp: string;
  };
}

export interface VACMessage {
  _id: string;
  senderId: string;
  content: string;
  username?: string;
  avatar?: string;
  date?: string;
  timestamp?: string;
  seen?: boolean;
  system?: boolean;
  disableActions?: boolean;
  disableReactions?: boolean;
  notification?: SystemNotification;
}

const SYSTEM_ROOM_ID = '0';
const PAGE_SIZE = 20;

export function useChatRooms() {
  const { t } = i18n.global;
  const storeUser = useStoreUser();
  const stream = useStoreMessageStream();

  const dayLabel = (ts: number) => moment.unix(ts).format(t('message.chat.dateFormat'));
  const timeLabel = (ts: number) => moment.unix(ts).format('HH:mm');

  const myId = computed(() => String(storeUser.userInfo.id || 0));
  const myName = computed(() => storeUser.userInfo.nickname || '');

  const rooms = ref<VACRoom[]>([]);
  const messages = ref<VACMessage[]>([]);
  const roomsLoaded = ref(false);
  const messagesLoaded = ref(false);
  const loadingRooms = ref(false);
  const activeRoomId = ref('');
  const canSend = ref(false);
  const canSendTip = ref('');
  const sending = ref(false);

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
  const uniqueMessages = (items: VACMessage[]) =>
    [...new Map(items.map(item => [item._id, item])).values()]
      .sort((a, b) => Number(a._id) - Number(b._id));

  const toRoom = (c: Item.ChatContactItem): VACRoom => ({
    roomId: String(c.user_id),
    roomName: c.nickname,
    avatar: c.avatar,
    users: [{ _id: String(c.user_id), username: c.nickname, avatar: c.avatar }],
    unreadCount: c.unread > 0 ? c.unread : undefined,
    index: c.last_time,
    lastMessage: c.last_content
      ? {
          content: (c.last_from_me ? t('message.chat.mePrefix') : '') + c.last_content,
          senderId: c.last_from_me ? myId.value : String(c.user_id),
          timestamp: formatRelativeTime(c.last_time),
        }
      : undefined,
  });

  const toMessage = (m: Item.ChatHistoryItem, isSystem: boolean): VACMessage => ({
    _id: String(m.id),
    senderId: isSystem ? SYSTEM_ROOM_ID : String(m.sender_id),
    username: isSystem ? m.sender_name || t('message.chat.systemUser') : undefined,
    content: m.content,
    notification: isSystem ? toSystemNotification(m) : undefined,
    date: dayLabel(m.timestamp),
    timestamp: timeLabel(m.timestamp),
    seen: m.seen,
    disableActions: true,
    disableReactions: true,
  });

  /** 拉取会话列表并映射为 rooms(系统联系人固定首位) */
  const loadContacts = async () => {
    const revision = ++contactsRevision;
    const userID = myId.value;
    try {
      const res = await Api.v1.user.get.chat.contacts({});
      if (!alive || revision !== contactsRevision || myId.value !== userID) return;
      const systemRoomLabel = t('message.chat.systemRoom');
      const list: VACRoom[] = [
        {
          roomId: SYSTEM_ROOM_ID,
          roomName: systemRoomLabel,
          avatar: res.system.avatar || '/logo.png',
          users: [{ _id: SYSTEM_ROOM_ID, username: systemRoomLabel }],
          unreadCount: res.system.unread > 0 ? res.system.unread : undefined,
          index: res.system.last_time || Number.MAX_SAFE_INTEGER / 1000,
          lastMessage: res.system.last_content
            ? {
                content: res.system.last_content,
                senderId: SYSTEM_ROOM_ID,
                timestamp: formatRelativeTime(res.system.last_time),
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
    } catch (err) {
      console.log('load chat contacts error:', err);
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
          users: [
            { _id: roomId, username: res.peer.nickname, avatar: res.peer.avatar },
          ],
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
  };

  /** fetch-messages: 打开会话(reset)或滚动到顶加载更多 */
  const onFetchMessages = async (detail: { room: VACRoom; options?: { reset?: boolean } }) => {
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
    }
    const revision = roomRevision;
    const st = pageState.get(roomId);
    if (!reset && st && st.page * PAGE_SIZE >= st.total) {
      messagesLoaded.value = true;
      return;
    }
    historyPending = true;
    try {
      await loadHistory(roomId, reset || !st ? 1 : st.page + 1);
    } catch (err) {
      console.log('load chat history error:', err);
    } finally {
      if (revision === roomRevision) {
        historyPending = false;
        void flushStream();
      }
    }
  };

  /** 发送私信 */
  const onSendMessage = async (detail: { roomId: string; content: string }) => {
    const roomId = detail.roomId;
    const content = (detail.content || '').trim();
    if (sending.value || roomId === SYSTEM_ROOM_ID) return;
    const error = textInputError(content);
    if (error) {
      window.$message.warning(t(error));
      return;
    }
    sending.value = true;
    const revision = ++sendRevision;
    const userID = myId.value;
    try {
      const res = await Api.v1.user.post.chat.send({
        user_id: Number(roomId),
        content,
      });
      if (!alive || myId.value !== userID || revision !== sendRevision) return;
      // Socket notifications can arrive before the response to the send.
      if (activeRoomId.value === roomId && !messages.value.some((m) => m._id === String(res.message_id))) {
        messages.value = uniqueMessages([
          ...messages.value,
          {
            _id: String(res.message_id),
            senderId: myId.value,
            content,
            date: dayLabel(Date.now() / 1000),
            timestamp: timeLabel(Date.now() / 1000),
            seen: false,
            disableActions: true,
            disableReactions: true,
          },
        ]);
      }
      // 首条消息后临时会话转为正式: 刷新列表
      if (tempRooms.has(roomId)) {
        tempRooms.delete(roomId);
      }
      loadContacts();
    } catch (err) {
      // 错误提示由 axios 拦截器统一 toast(含后端权限文案)
      console.log('send chat message error:', err);
    } finally {
      if (revision === sendRevision) sending.value = false;
    }
  };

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
    // 组件 room-id 变化会触发 fetch-messages(reset) 加载历史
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
  };
}

import { defineStore } from 'pinia';
import { onScopeDispose, ref, watch } from 'vue';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';

export const useStoreMessageStream = defineStore('messageStream', () => {
  const user = useStoreUser();
  const main = useStoreMain();
  const revision = ref(0);
  let disposeCurrent = () => {};
  let activeSession = '';

  const reconnectSession = () => {
    const token = localStorage.getItem(TOKEN_KEY);
    const userID = user.userInfo.id;
    const session = token && userID > 0 && user.hasPermission('profile.edit')
      ? `${userID}:${token}`
      : '';
    if (session === activeSession) return;
    disposeCurrent();
    activeSession = session;
    main.updateUnreadMsgCount(0);
    if (!session || !token) return;

    let active = true;
    let socket: WebSocket | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let delay = 1000;
    const schedule = () => {
      if (!active || timer !== undefined) return;
      const wait = delay + Math.floor(Math.random() * delay / 4);
      delay = Math.min(delay * 2, 30000);
      timer = setTimeout(() => {
        timer = undefined;
        connect();
      }, wait);
    };

    const connect = () => {
      if (!active || localStorage.getItem(TOKEN_KEY) !== token) return;
      try {
        const base = (import.meta.env.VITE_HOST || '').replace(/\/+$/, '');
        const url = new URL(`${base}/v1/user/messages/stream`, window.location.origin);
        if (!['http:', 'https:'].includes(url.protocol)) return;
        url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
        const current = new WebSocket(url);
        socket = current;
        const currentSession = () => active && socket === current && localStorage.getItem(TOKEN_KEY) === token;
        current.onopen = () => {
          if (currentSession()) current.send(JSON.stringify({ token }));
        };
        current.onmessage = ({ data }) => {
          if (!currentSession() || typeof data !== 'string') return;
          try {
            const payload = JSON.parse(data);
            if (!Number.isSafeInteger(payload?.count) || payload.count < 0) return;
            delay = 1000;
            const whispers = payload.whisper_count;
            const whisperCount = Number.isSafeInteger(whispers) && whispers >= 0 && whispers <= payload.count
              ? whispers
              : 0;
            main.updateUnreadMsgCount(payload.count, whisperCount);
            revision.value++;
          } catch {
            // Ignore malformed events, never parse them as other application data.
          }
        };
        current.onclose = ({ code }) => {
          if (!currentSession()) return;
          socket = undefined;
          if (code === 1008) {
            main.updateUnreadMsgCount(0);
            return; // Account no longer authorized with this session.
          }
          schedule();
        };
      } catch {
        schedule();
      }
    };

    disposeCurrent = () => {
      active = false;
      if (timer !== undefined) clearTimeout(timer);
      if (socket) {
        socket.onopen = null;
        socket.onmessage = null;
        socket.onclose = null;
        socket.close();
      }
    };
    connect();
  };

  watch(() => [user.userInfo, user.hasPermission('profile.edit')], reconnectSession,
    { immediate: true, flush: 'sync' });

  const syncToken = (event: StorageEvent) => {
    if (event.key !== TOKEN_KEY && event.key !== null) return;
    const token = localStorage.getItem(TOKEN_KEY);
    if (token === event.oldValue) return;
    disposeCurrent();
    activeSession = '';
    main.updateUnreadMsgCount(0);
    if (!token) user.userLogout();
    else void user.loadSession(true).then(reconnectSession).catch(() => {});
  };
  window.addEventListener('storage', syncToken);
  onScopeDispose(() => {
    window.removeEventListener('storage', syncToken);
    disposeCurrent();
    main.updateUnreadMsgCount(0);
  });

  return { revision };
});

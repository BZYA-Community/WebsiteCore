import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import * as vue from 'vue';
import ts from 'typescript';

const source = fs.readFileSync(new URL('../src/store/messageStream.ts', import.meta.url), 'utf8')
  .replace(/^import [\s\S]*?;\r?$/gm, '')
  .replace('export const useStoreMessageStream', 'const useStoreMessageStream')
  .replace('import.meta.env.VITE_HOST', "''");
const code = ts.transpileModule(source + '\nmodule.exports = useStoreMessageStream;',
  { compilerOptions: { target: ts.ScriptTarget.ES2022 } }).outputText;
const userInfo = vue.ref({ id: 0 });
const allowed = vue.ref(true);
const unreadCount = vue.ref(0);
const unreadWhisperCount = vue.ref(0);
const sockets = [];
const timers = new Map();
const storage = new Map();
const events = new Map();
let nextTimer = 0;
class FakeSocket {
  constructor(url) {
    this.url = url.href;
    sockets.push(this);
  }
  send(data) { this.auth = data; }
  close() { this.closed = true; }
}
const context = {
  ...vue, console, module: { exports: {} }, URL,
  WebSocket: FakeSocket,
  localStorage: { getItem: (key) => storage.get(key) },
  window: {
    location: { origin: 'https://example.test' },
    addEventListener: (name, handler) => events.set(name, handler),
    removeEventListener: (name) => events.delete(name),
  },
  defineStore: (_name, setup) => setup,
  useStoreMain: () => ({
    updateUnreadMsgCount(count, whispers = 0) {
      unreadCount.value = count;
      unreadWhisperCount.value = whispers;
    },
  }),
  useStoreUser: () => ({
    get userInfo() { return userInfo.value; },
    hasPermission: () => allowed.value,
    userLogout: () => { userInfo.value = { id: 0 }; },
    loadSession: async () => { userInfo.value = { id: 3 }; },
  }),
  TOKEN_KEY: 'PAOPAO_TOKEN',
  setTimeout: (callback, delay) => { const id = ++nextTimer; timers.set(id, { callback, delay }); return id; },
  clearTimeout: (id) => timers.delete(id),
};
const scope = vue.effectScope();
const stream = scope.run(() => {
  vm.runInNewContext(code, context);
  return context.module.exports();
});
const receive = (s, count, whisperCount) => s.onmessage({ data: JSON.stringify({ count, whisper_count: whisperCount }) });
const login = (id, token) => {
  storage.set(context.TOKEN_KEY, token);
  userInfo.value = { id };
};
const tickReconnect = () => {
  const timer = [...timers.entries()][0];
  timers.delete(timer[0]);
  timer[1].callback();
};
try {
  assert.equal(sockets.length, 0, 'guests must not open sockets');
  login(1, 'first');
  const first = sockets[0];
  assert.equal(first.url, 'wss://example.test/v1/user/messages/stream');
  assert.equal(first.auth, undefined, 'token is not in the outbound URL');
  first.onopen();
  assert.equal(first.auth, '{"token":"first"}');
  receive(first, 2, 1);
  assert.equal(stream.revision.value, 1);
  assert.equal(unreadCount.value, 2);
  assert.equal(unreadWhisperCount.value, 1);
  receive(first, 'bogus');
  assert.equal(unreadCount.value, 2);
  assert.equal(unreadWhisperCount.value, 1);
  assert.equal(timers.size, 0, 'healthy sockets must not schedule updates');
  receive(first, 0);
  assert.equal(unreadCount.value, 0);
  first.onclose({ code: 1013 });
  assert.equal(timers.size, 1, 'a transient disconnect schedules one reconnect');
  tickReconnect();
  const retry = sockets[1];
  receive(retry, 5, 3);
  assert.equal(unreadCount.value, 5, 'initial count after reconnect');
  assert.equal(unreadWhisperCount.value, 3);
  const late = retry.onmessage;
  login(2, 'other');
  assert.equal(retry.closed, true);
  late({ data: '{"count":8,"whisper_count":4}' });
  assert.equal(unreadCount.value, 0, 'old socket cannot update another account');
  assert.equal(unreadWhisperCount.value, 0);
  const other = sockets[2];
  receive(other, 4, 1);
  allowed.value = false;
  assert.equal(other.closed, true);
  assert.equal(unreadCount.value, 0);
  assert.equal(unreadWhisperCount.value, 0);
  allowed.value = true;
  const denied = sockets[3];
  denied.onclose({ code: 1008 });
  assert.equal(timers.size, 0, 'invalid sessions do not loop');
  storage.set(context.TOKEN_KEY, 'third');
  events.get('storage')({ key: context.TOKEN_KEY, oldValue: 'other' });
  await Promise.resolve();
  const third = sockets[4];
  third.onopen();
  assert.equal(third.auth, '{"token":"third"}');
  receive(third, 9);
  assert.equal(unreadCount.value, 9);
  assert.equal(unreadWhisperCount.value, 0, 'legacy total count does not appear as whispers');
  storage.delete(context.TOKEN_KEY);
  events.get('storage')({ key: context.TOKEN_KEY, oldValue: 'third' });
  assert.equal(third.closed, true);
  assert.equal(unreadCount.value, 0);
  scope.stop();
  assert.equal(timers.size, 0);
  assert.equal(events.size, 0);
  console.log('Sidebar WebSocket checks passed: initial/reconnect/unread/zero, logout/account changes, permissions, cleanup, no HTTP polling.');
} finally {
  scope.stop();
}

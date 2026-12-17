import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import * as vue from 'vue';
import ts from 'typescript';
import moment from 'moment';
import { toSystemNotification } from '../src/utils/systemNotification.ts';
import { textInputError } from '../src/utils/text-input.ts';

const follow = {
  id: 1,
  sender_id: 12,
  sender_name: '小明',
  sender_username: 'follower',
  brief: '关注了你',
  content: '快去看看 TA 的主页吧',
  type: 99,
  timestamp: 1791331200,
  seen: true,
};
const audit = {
  ...follow,
  id: 2,
  sender_id: 0,
  sender_name: '',
  sender_username: '',
  brief: '动态审核通过',
  content: '审核结果',
  post_id: 42,
};

assert.equal(toSystemNotification(follow).senderName, '小明');
assert.equal(toSystemNotification(follow).profilePath, '#/u?s=follower');
assert.equal(toSystemNotification(follow).postPath, undefined);
assert.equal(
  toSystemNotification(audit).postPath,
  '#/post?id=42',
  'type 99 audit links to its post',
);
const columnAudit = { ...audit, column_id: 9, comment_id: 7, column_returned: true };
assert.equal(toSystemNotification(columnAudit).columnPath, '#/columns?view=returned&id=9&comment_id=7');
assert.equal(
  toSystemNotification(audit).profilePath,
  undefined,
  'system sender has no profile',
);
for (const type of [1, 2, 3]) {
  assert.equal(
    toSystemNotification({ ...follow, type, post_id: 7 }).postPath,
    '#/post?id=7',
  );
}
assert.equal(
  toSystemNotification({ ...follow, sender_name: '' }).senderName,
  'follower',
);
assert.equal(
  toSystemNotification({ ...follow, sender_username: '' }).profilePath,
  undefined,
);
assert.equal(
  toSystemNotification({ ...audit, post_id: 0 }).postPath,
  undefined,
);
const unsafe = toSystemNotification({
  ...follow,
  sender_username: 'x&next=javascript:alert(1)',
  content: '<img src=x onerror=alert(1)>',
  sender_name: '<script>alert(1)</script>',
});
assert.equal(unsafe.profilePath, '#/u?s=x%26next%3Djavascript%3Aalert(1)');
assert.equal(
  unsafe.content,
  '<img src=x onerror=alert(1)>',
  'content remains plain text',
);

const source = fs
  .readFileSync(
    process.env.CHAT_SOURCE_PATH ||
      new URL('../src/composables/useChatRooms.ts', import.meta.url),
    'utf8',
  )
  .replace(/^import [\s\S]*?;\r?$/gm, '')
  .replace(/export /g, '');
const code = ts.transpileModule(`${source}\nmodule.exports = useChatRooms;`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022 },
}).outputText;
const translate = (key, params) =>
  params?.url ? `${key}: ${params.url}` : key;
const stream = vue.reactive({ revision: 0 });
const browserEvents = new Map();
const document = {
  hidden: false,
  addEventListener: (name, handle) => browserEvents.set(name, handle),
  removeEventListener: (name) => browserEvents.delete(name),
};
const privateMessage = { ...follow, type: 4, content: 'private text' };
let whisperResponses = [privateMessage];
const requests = [];
const outgoing = [];
const warnings = [];
const tick = () => new Promise((resolve) => setImmediate(resolve));
const context = {
  ...vue,
  moment,
  console,
  module: { exports: {} },
  toSystemNotification,
  textInputError,
  window: { $message: { warning: (warning) => warnings.push(warning) } },
  location: { origin: 'https://example.test', pathname: '/' },
  i18n: { global: { t: translate } },
  useStoreUser: () => ({ userInfo: { id: 34 } }),
  useStoreMessageStream: () => stream,
  document,
  Api: {
    v1: {
      user: {
        post: {
          chat: {
            send: async (payload) => {
              outgoing.push(payload);
              return { message_id: 3 };
            },
          },
        },
        get: {
          chat: {
            contacts: async () => {
              requests.push('contacts');
              return { system: {}, contacts: [] };
            },
            history: async ({ user_id }) => {
              requests.push('history:' + user_id);
              return {
                messages: user_id === 0 ? [follow, audit] : whisperResponses,
                total_rows: user_id === 0 ? 2 : whisperResponses.length,
                can_send: user_id !== 0,
              };
            },
          },
        },
      },
    },
  },
};
const renderer = vue.createRenderer({
  createElement: () => ({}),
  createText: () => ({}),
  createComment: () => ({}),
  insert() {},
  remove() {},
  setText() {},
  setElementText() {},
  patchProp() {},
  parentNode: () => null,
  nextSibling: () => null,
});
let chat;
const app = renderer.createApp({
  setup() {
    vm.runInNewContext(code, context);
    chat = context.module.exports();
    return () => vue.h('div');
  },
});
app.mount({});
try {
  await chat.onFetchMessages({
    room: { roomId: '0' },
    options: { reset: true },
  });
  assert.equal(
    chat.messages.value[0].notification?.profilePath,
    '#/u?s=follower',
    'old follow notices have a real profile action',
  );
  assert.equal(chat.messages.value[1].notification?.postPath, '#/post?id=42');
  assert.equal(
    chat.messages.value[0].senderId,
    '0',
    'notifications are not outgoing chat bubbles',
  );
  assert.equal(
    chat.messages.value[0].content,
    follow.content,
    'do not append raw URLs',
  );
  assert.equal(chat.canSend.value, false);
  await chat.onFetchMessages({
    room: { roomId: '12' },
    options: { reset: true },
  });
  assert.equal(
    chat.messages.value[0].notification,
    undefined,
    'private messages keep their normal rendering',
  );
  assert.equal(chat.messages.value[0].content, 'private text');
  assert.equal(chat.canSend.value, true);

  const previousRequests = requests.length;
  await tick();
  assert.equal(requests.length, previousRequests, 'chat stays idle without socket events');
  whisperResponses = [
    { ...privateMessage, seen: true },
    { ...privateMessage, id: 2, content: 'through push' },
  ];
  document.hidden = true;
  stream.revision++;
  await tick();
  assert.equal(requests.length, previousRequests, 'a hidden room does not auto-read on push');
  document.hidden = false;
  browserEvents.get('visibilitychange')();
  await tick();
  assert.equal(requests.slice(previousRequests).join(','), 'contacts,history:12');
  assert.equal(chat.messages.value.map((message) => message.content).join(','), 'private text,through push');
  assert.equal(chat.messages.value[0].seen, true, 'read receipt is reconciled in place');
  stream.revision++;
  await tick();
  assert.equal(chat.messages.value.length, 2, 'subsequent pushes or reconnects do not duplicate history');
  const invisible = [' \t\u00A0\u3000', '\u200B\u200C\u200D\u2060\uFEFF', '\u0301\uFE0F', '\u115F\u1160\u2800\u3164\uFFA0'];
  for (const content of invisible) await chat.onSendMessage({ roomId: '12', content });
  for (const control of ['\u061C', '\u200E', '\u200F', '\u202E', '\u2066', '\u2069', '\u206F']) {
    assert.equal(textInputError(control), 'errors.codes.E30029', 'direction errors take priority over blank content');
    await chat.onSendMessage({ roomId: '12', content: `visible${control}text` });
  }
  assert.deepEqual(warnings, [
    ...invisible.map(() => 'errors.codes.E30016'),
    ...Array(7).fill('errors.codes.E30029'),
  ]);
  assert.equal(outgoing.length, 0, 'rejected messages never call the send API');
  const normalText = 'سَلام שלום 👩\u200D💻';
  await chat.onSendMessage({ roomId: '12', content: normalText });
  assert.equal(outgoing.length, 1);
  assert.equal(outgoing[0].content, normalText, 'natural RTL text and emoji joiners must be preserved');
  // Outbox: quick sends stay in order, a failure keeps the text, and a retry keeps the bubble's key.
  const send = context.Api.v1.user.post.chat.send;
  let nextId = 10;
  let online = false;
  context.Api.v1.user.post.chat.send = async (payload) => {
    if (!online) throw new Error('offline');
    outgoing.push(payload);
    return { message_id: nextId++ };
  };
  const log = console.log;
  context.console = { ...console, log() {} };
  const before = outgoing.length;
  assert.equal(chat.queueMessage('12', 'one'), true);
  assert.equal(chat.queueMessage('12', 'two'), true);
  assert.equal(chat.queueMessage('12', 'x'.repeat(501)), false, 'over-long text stays in the composer');
  await tick();
  const failed = chat.thread.value.filter((item) => item.state === 'failed');
  assert.equal(failed.map((item) => item.content).join(), 'one,two', 'failed messages stay in the thread');
  online = true;
  for (const item of failed) chat.retryMessage(item.key);
  await tick();
  assert.deepEqual(outgoing.slice(before).map((item) => item.content), ['one', 'two'], 'the queue preserves order');
  assert.equal(chat.thread.value.slice(-2).map((item) => `${item.key}:${item.state}`).join(), failed.map((item) => `${item.key}:sent`).join());
  context.console = { ...console, log };
  context.Api.v1.user.post.chat.send = send;
  chat.closeRoom();
  const idle = requests.filter((request) => request.startsWith('history')).length;
  stream.revision++;
  await tick();
  assert.equal(requests.filter((request) => request.startsWith('history')).length, idle, 'back on the list, pushes must not mark a room read');
  console.log(
    'Chat checks passed: notification links, private-message isolation, push-driven history and read receipts, Unicode-empty/directional input rejection.',
  );
} finally {
  app.unmount();
}

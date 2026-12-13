import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { runInNewContext } from 'node:vm';
import ts from 'typescript';

const source = readFileSync(new URL('../src/utils/write-captcha.ts', import.meta.url), 'utf8');
const code = ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;

function fixture(enabled = true, encrypted = false) {
  const bootstrapCalls = [];
  let now = 0;
  let seq = 0;
  let token = 'alice-test';
  let options;
  let destroyed = 0;
  const timers = new Map();
  const elements = [];

  class Element {
    isConnected = true;
    append() {}
    remove() { this.isConnected = false; }
    click() { this.onclick?.(); }
    focus() {}
  }
  const document = {
    activeElement: null,
    body: { append() {} },
    head: { append: () => assert.fail('fixture must not contact a network') },
    createElement() {
      const element = new Element();
      elements.push(element);
      return element;
    },
    addEventListener() {},
    removeEventListener() {},
  };
  const activations = [];
  const optionsSeen = [];
  const failures = [];
  const window = {
    location: { href: 'https://fixture.invalid/#/post?id=1' },
    innerWidth: 800,
    $message: { error: (msg) => failures.push(msg), warning: (msg) => failures.push(msg) },
    setTimeout(fn, delay) {
      const id = ++seq;
      timers.set(id, { fn, due: now + delay });
      return id;
    },
    clearTimeout(id) { timers.delete(id); },
    addEventListener() {},
    removeEventListener() {},
    initAliyunCaptcha(opts) {
      options = opts;
      optionsSeen.push(opts);
      const trigger = elements.find((node) => '#' + node.id === opts.button && node.isConnected);
      trigger.onclick = () => activations.push(now);
      opts.getInstance({ destroyCaptcha() { destroyed++; } });
    },
  };
  const exports = {};
  runInNewContext(code, {
    exports, window, document, HTMLElement: Element,
    localStorage: { getItem: () => token },
    require(path) {
      if (path === '@/store/profile') return {
        useStoreProfile: () => ({ profile: { writeCaptcha: enabled ? {
          region: 'cn', prefix: 'test', ...(encrypted ? { encrypted: true } : { post_scene_id: 'post_test', comment_scene_id: 'comment_test', sms_scene_id: 'sms_test' }),
        } : undefined } }),
      };
      if (path === '@/utils/request') return { request: async (request) => {
        bootstrapCalls.push(request.url);
        const action = request.url.split('/').at(-1);
        return { scene_id: (action === 'recovery' ? 'sms' : action) + '_test', encrypted_scene_id: 'cipher-' + action };
      } };
      if (path === '@/store/user') return { TOKEN_KEY: 'token' };
      if (path === '@/locales') return { default: { global: { locale: { value: 'en' }, t: (key) => key } } };
      if (path === './write-captcha.css') return {};
      throw new Error('unexpected dependency: ' + path);
    },
  });
  return {
    submit: exports.withWriteCaptcha,
    bootstrapCalls,
    options: () => options,
    activations,
    optionsSeen,
    failures,
    destroyed: () => destroyed,
    setToken(value) { token = value; },
    cancel() { elements.find((node) => node.className === 'write-captcha-cancel' && node.isConnected).click(); },
    tick(ms) {
      const end = now + ms;
      for (;;) {
        const item = [...timers.entries()].sort((a, b) => a[1].due - b[1].due)[0];
        if (!item || item[1].due > end) break;
        now = item[1].due;
        timers.delete(item[0]);
        item[1].fn();
      }
      now = end;
    },
  };
}

test('disabled CAPTCHA does not initialize widget and submits without proof', async () => {
  const f = fixture(false);
  assert.equal(await f.submit('post', async (proof) => {
    assert.equal(proof, undefined);
    return 'created';
  }), 'created');
  assert.deepEqual(f.optionsSeen, []);
});

test('V2 popup waits for initialization, allows user retry, then submits once', async () => {
  const f = fixture();
  const activity = [];
  const result = f.submit('comment', async (proof) => {
    activity.push(proof);
    if (proof === 'rejected') throw { code: 23101 };
    return 'created';
  });
  await new Promise(setImmediate);
  assert.equal(f.options().SceneId, 'comment_test');
  assert.equal(f.options().mode, 'popup');
  f.tick(2099);
  assert.deepEqual(f.activations, []);
  assert.equal((await f.options().captchaVerifyCallback('early fallback')).captchaResult, false);
  assert.deepEqual(activity, []);
  f.tick(1);
  assert.deepEqual(f.activations, [2100]);
  assert.equal((await f.options().captchaVerifyCallback('rejected')).captchaResult, false);
  assert.equal((await f.options().captchaVerifyCallback('verified')).bizResult, true);
  assert.equal((await f.options().captchaVerifyCallback('late duplicate')).bizResult, false);
  f.tick(0);
  assert.equal(await result, 'created');
  assert.deepEqual(activity, ['rejected', 'verified']);
  assert.equal(f.destroyed(), 1);
});

test('cancel or account switch before activation never submits a draft', async () => {
  const f = fixture();
  const submit = () => assert.fail('cannot submit cancelled draft');
  const cancelled = assert.rejects(f.submit('post', submit), /cancelled/);
  await new Promise(setImmediate);
  assert.equal(f.options().SceneId, 'post_test');
  f.tick(1000);
  f.cancel();
  f.tick(1200);
  await cancelled;
  assert.deepEqual(f.activations, []);

  const switched = assert.rejects(f.submit('post', submit), /cancelled/);
  await new Promise(setImmediate);
  f.setToken('bob-test');
  f.tick(2100);
  await switched;
  assert.deepEqual(f.activations, []);
});

test('SDK error closes verification without making the write request', async () => {
  const f = fixture();
  const failed = assert.rejects(f.submit('post', () => assert.fail('cannot submit before provider pass')), /unavailable/);
  await new Promise(setImmediate);
  f.options().onError();
  f.tick(2100);
  await failed;
  assert.deepEqual(f.activations, []);
  assert.deepEqual(f.failures, ['errors.captchaUnavailable']);
});

test('V3 acquires fresh encrypted scene and only submits the opaque success proof', async () => {
  const f = fixture(true, true);
  const submitted = [];
  const pending = f.submit('comment', async (proof) => {
    submitted.push(proof);
    return 'created';
  });
  await new Promise(setImmediate);
  assert.deepEqual(f.bootstrapCalls, ['/v1/write-captcha/comment']);
  const widget = f.options();
  assert.equal(widget.SceneId, 'comment_test');
  assert.equal(widget.EncryptedSceneId, 'cipher-comment');
  assert.equal(widget.captchaVerifyCallback, undefined);
  widget.success('premature');
  assert.deepEqual(submitted, []);
  f.tick(2100);
  widget.success('opaque');
  widget.success('duplicate');
  await new Promise(setImmediate);
  f.tick(0);
  assert.equal(await pending, 'created');
  assert.deepEqual(submitted, ['opaque']);
});

test('V3 vendor rejection preserves draft and does not send the write', async () => {
  const f = fixture(true, true);
  const pending = assert.rejects(f.submit('post', () => assert.fail('no write after rejection')), /rejected/);
  await new Promise(setImmediate);
  f.tick(2100);
  f.options().fail();
  f.tick(0);
  await pending;
  assert.equal(f.destroyed(), 1);
  assert.deepEqual(f.bootstrapCalls, ['/v1/write-captcha/post']);
});

for (const action of ['sms', 'recovery']) {
  test(`${action} V3 bootstraps its configured scene and waits for proof`, async () => {
    const f = fixture(true, true);
    let proof;
    const pending = f.submit(action, async (value) => { proof = value; });
    await new Promise(setImmediate);
    assert.deepEqual(f.bootstrapCalls, [`/v1/write-captcha/${action}`]);
    assert.equal(f.options().SceneId, 'sms_test');
    f.tick(2100);
    assert.equal(proof, undefined);
    f.options().success('sms-token');
    await new Promise(setImmediate);
    f.tick(0);
    await pending;
    assert.equal(proof, 'sms-token');
  });
}

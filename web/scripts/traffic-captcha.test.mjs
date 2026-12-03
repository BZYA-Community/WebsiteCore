import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { runInNewContext } from 'node:vm';
import ts from 'typescript';

const file = readFileSync(new URL('../src/utils/request.ts', import.meta.url), 'utf8');
const script = ts.transpileModule(file.replace('import.meta.env.VITE_HOST', "''"), {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
const clearanceHeader = 'X-WebsiteCore-Traffic-Clearance';

function fixture() {
  let prepare;
  let failure;
  let success;
  let checks = 0;
  let resolveVerification;
  let rejectVerification;
  const calls = [];
  const toasts = [];
  const window = { location: { href: 'https://forum.test/#/' }, $message: { info: (msg) => toasts.push(msg) } };
  const traffic = () => ({ config: null, response: { status: 429, data: { code: 23103 } } });
  const service = async (config) => {
    const headers = new Map(config.headers || []);
    const outgoing = prepare({ ...config, headers });
    calls.push({ ...outgoing, headers: new Map(headers) });
    if (!outgoing.headers.has(clearanceHeader) || outgoing.url === '/v1/still-blocked') {
      return failure({ ...traffic(), config: outgoing });
    }
    return success({ data: { code: 0, data: { ok: true } } });
  };
  service.interceptors = {
    request: { use: (fn) => { prepare = fn; } },
    response: { use: (ok, err) => { success = ok; failure = err; } },
  };
  const verifyTrafficCaptcha = () => {
    checks++;
    return new Promise((resolve, reject) => {
      resolveVerification = resolve;
      rejectVerification = reject;
    });
  };
  const exports = {};
  runInNewContext(script, {
    exports, window, localStorage: { getItem: () => null },
    require(path) {
      if (path === 'axios') return { default: { create: () => service } };
      if (path === '@/store/user') return { TOKEN_KEY: 'token' };
      if (path === '@/store/main') return {};
      if (path === '@/locales/errorCodes') return { translateErrMsg: (number) => 'E' + number };
      if (path === '@/utils/write-captcha') return { verifyTrafficCaptcha };
      throw new Error(path);
    },
  });
  return {
    request: exports.request, calls, checks: () => checks, toasts, window,
    pass: () => resolveVerification({ clearance: 'receipt', expires_in: 60 }),
    cancel: () => rejectVerification(new Error('cancelled')),
  };
}

const waitUntilDeferred = () => new Promise(setImmediate);

test('simultaneous blocked reads share a popup and retry once with clearance', async () => {
  const f = fixture();
  const a = f.request({ method: 'get', url: '/v1/a' });
  const b = f.request({ method: 'get', url: 'v1/b' });
  await waitUntilDeferred();
  assert.equal(f.checks(), 1);
  f.pass();
  assert.equal((await a).ok, true);
  assert.equal((await b).ok, true);
  assert.deepEqual(f.calls.map((call) => call.headers.get(clearanceHeader)), [undefined, undefined, 'receipt', 'receipt']);
});

test('blocked mutation returns immediately, preserves its body and is not replayed', async () => {
  const f = fixture();
  const draft = { body: 'draft' };
  await assert.rejects(f.request({ method: 'post', url: '/v1/post', data: draft }), { code: 23103 });
  assert.equal(f.checks(), 1);
  f.pass();
  await waitUntilDeferred();
  assert.equal(f.calls.length, 1);
  assert.deepEqual(f.toasts, ['E23105']);
  assert.equal((await f.request({ method: 'post', url: '/v1/post', data: draft })).ok, true);
  assert.equal(f.calls[1].data, draft);
});

test('cancelled read and route changes do not retry', async () => {
  const f = fixture();
  const cancelled = assert.rejects(f.request({ method: 'get', url: '/v1/a' }), /cancelled/);
  await waitUntilDeferred();
  f.cancel();
  await cancelled;
  assert.equal(f.calls.length, 1);

  const changed = assert.rejects(f.request({ method: 'get', url: '/v1/a' }), { code: 23103 });
  await waitUntilDeferred();
  f.window.location.href += 'other';
  f.pass();
  await changed;
  assert.equal(f.calls.length, 2);
});

test('persistent 429 does not loop and clearance cannot leave the API', async () => {
  const f = fixture();
  const denial = assert.rejects(f.request({ method: 'get', url: '/v1/still-blocked' }), { code: 23103 });
  await waitUntilDeferred();
  f.pass();
  await denial;
  assert.equal(f.checks(), 1);
  assert.equal(f.calls.length, 2);
  await assert.rejects(f.request({ method: 'get', url: 'https://external.test/v1/leak' }), { code: 23103 });
  assert.equal(f.calls[2].headers.has(clearanceHeader), false);
});

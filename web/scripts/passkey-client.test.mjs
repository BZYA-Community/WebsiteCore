import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';

const source = readFileSync(new URL('../src/utils/account-security.ts', import.meta.url), 'utf8');
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
});
const ticket = { ticket: 'local-fixture', options: { challenge: 'AQ', rpId: 'example.test', userVerification: 'required' } };
const enrollment = { ...ticket, options: {
  ...ticket.options, rp: { id: 'example.test', name: 'Fixture' }, user: { id: 'Aw', name: 'fixture', displayName: 'Fixture' },
} };
const calls = [];
const provider = {};
const module = { exports: {} };
class NativeCredential {
  static parseRequestOptionsFromJSON(options) {
    return { ...options, challenge: Uint8Array.of(1).buffer };
  }
}
vm.runInNewContext(outputText, {
  module, exports: module.exports, DOMException, atob, btoa, PublicKeyCredential: NativeCredential,
  navigator: { credentials: provider },
  require: () => ({ request: async (call) => {
    calls.push(call);
    if (call.url === '/v1/user/security/passkey/start') return enrollment;
    return { token: 'fixture-session' };
  } }),
});
const { addPasskey, loginWithPasskey, PasskeyBrowserError } = module.exports;

const binary = Uint8Array.of(1).buffer;
const native = new NativeCredential();
Object.assign(native, { type: 'public-key', response: {}, toJSON: () => ({
  type: 'public-key', id: 'AQ', rawId: 'AQ', clientExtensionResults: {},
  response: { clientDataJSON: 'AQ', authenticatorData: 'AQ', signature: 'AQ', userHandle: 'Aw' },
}) });
provider.get = async ({ publicKey }) => {
  assert.equal(publicKey.challenge.byteLength, 1);
  assert.equal(publicKey.userVerification, 'required');
  return native;
};
assert.equal((await loginWithPasskey(ticket)).token, 'fixture-session');
assert.equal(calls.at(-1).data.credential.response.userHandle, 'Aw');

const wrapper = { type: 'public-key', id: 'AQ==', rawId: binary, response: {
  clientDataJSON: binary, authenticatorData: binary, signature: binary, userHandle: Uint8Array.of(3).buffer,
} };
assert.equal(wrapper instanceof NativeCredential, false);
provider.get = async () => wrapper;
await loginWithPasskey(ticket);
assert.equal(calls.at(-1).data.credential.id, 'AQ');
assert.equal(calls.at(-1).data.credential.rawId, 'AQ');
assert.equal(calls.at(-1).data.credential.response.userHandle, 'Aw');

const callCount = calls.length;
provider.get = async () => ({ ...wrapper, id: 'Ag' });
await assert.rejects(loginWithPasskey(ticket), error => error instanceof PasskeyBrowserError && error.stage === 'response');
provider.get = async () => ({ ...wrapper, response: { ...wrapper.response, userHandle: null } });
await assert.rejects(loginWithPasskey(ticket), error => error instanceof PasskeyBrowserError && error.stage === 'response');
provider.get = async () => { throw { name: 'NotAllowedError', message: 'provider details are private' }; };
await assert.rejects(loginWithPasskey(ticket), error => error instanceof PasskeyBrowserError &&
  error.stage === 'device' && error.name === 'NotAllowedError' && !error.message.includes('provider details'));
assert.equal(calls.length, callCount, 'incomplete credentials must not reach the finish endpoint');

provider.create = async ({ publicKey }) => {
  assert.equal(publicKey.user.id.byteLength, 1);
  return { ...wrapper, response: { clientDataJSON: binary, attestationObject: binary } };
};
await addPasskey('Fixture', { password: 'fixture', code: '' });
assert.equal(calls.at(-1).url, '/v1/user/security/passkey/finish');
assert.equal(calls.at(-1).data.credential.response.attestationObject, 'AQ');
console.log('Passkey native, provider, and error fixtures passed.');

import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import { createRequire } from 'node:module';
import { parse } from '@vue/compiler-sfc';
import ts from 'typescript';
import * as vue from 'vue';

const require = createRequire(import.meta.url);
const Schema = require('async-validator').default;
const source = fs.readFileSync(new URL('../src/components/auth.vue', import.meta.url), 'utf8');
const script = parse(source).descriptor.scriptSetup.content.replace(/^import .*;\r?$/gm, '');
const code = ts.transpileModule(`${script}\nmodule.exports = { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, loading };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
const submitted = [];
const loginRequests = [];
const actions = [];
const navigations = [];
const messages = [];
const profile = vue.ref({ accountVerifyMode: 'phone', allowPhoneBind: true, contactVerificationAvailable: true });
let contactVerified = false;
let cancelCaptcha = false;
let issueRegistrationToken = true;
let requireTwoFactor = false;
let rejectTwoFactor = false;
let sessionRequests = 0;
let token = null;
const store = {
  authModelTab: vue.ref('signup'),
  authModalShow: vue.ref(true),
  triggerAuthKey(value) { this.authModelTab.value = value; },
  triggerAuth() {},
  updateUserinfo() {},
  doRefresh() {},
  userLogout() { token = null; },
};
const module = { exports: {} };
vm.runInNewContext(code, {
  ...vue, module, useI18n: () => ({ t: (key) => key }),
  useStoreMain: () => store, useStoreUser: () => store,
  useStoreProfile: () => ({ profile }),
  useRouter: () => ({ push: ({name, query}) => { navigations.push([name, query?.onboarding]); return Promise.resolve(); } }),
  storeToRefs: (value) => value,
  supportsPasskeys: () => false,
  finishTwoFactor: async (ticket, code) => {
    assert.equal(ticket, 'fixture-stage-token');
    assert.equal(code, '123456');
    if (rejectTwoFactor) throw new Error('invalid code');
    return { token: 'synthetic-verified-token' };
  },
  withWriteCaptcha: async (action, submit) => {
    actions.push(action);
    if (cancelCaptcha) throw new Error('CAPTCHA cancelled');
    return submit('fixture-proof-' + action);
  },
  Api: { v1: { auth: { post: {
    register: async (value) => {
      submitted.push({ ...value });
      return issueRegistrationToken ? { token: 'synthetic-register-token' } : {};
    },
    login: async (value) => {
      loginRequests.push({ ...value });
      return requireTwoFactor ? { two_factor_ticket: 'fixture-stage-token' } : { token: 'synthetic-login-token' };
    },
  } } } },
  TOKEN_KEY: 'test', localStorage: { setItem(_key, value) { token = value; }, getItem: () => token },
  userInfo: async (requestToken) => {
    sessionRequests++;
    assert.equal(requestToken, token);
    return { id: 1, contact_verified: contactVerified };
  },
  window: { $message: { success: (message) => messages.push(message) } },
});
const { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, loading } = module.exports;
// Naive UI submits all rules through async-validator, independently of input triggers.
registerRef.value = {
  validate() { return new Schema(registerRule.value).validate(registerForm); },
};
loginRef.value = { validate: async () => {} };
const event = { preventDefault() {}, stopPropagation() {} };
const registration = { username: 'normaluser', password: 'LocalTest42', repassword: 'LocalTest42' };

for (const confirmation of ['', 'L', 'LocalTest4', 'Different42']) {
  Object.assign(registerForm, { ...registration, repassword: confirmation });
  await handleRegister(event);
}
Object.assign(registerForm, registration);
// Editing the original password must also be checked at submit before another confirmation input event.
registerForm.password = 'UpdatedTest42';
await handleRegister(event);
assert.equal(submitted.length, 0);
assert.equal(actions.length, 0, 'invalid forms should not open a challenge');
registerForm.repassword = 'UpdatedTest42';
cancelCaptcha = true;
await handleRegister(event);
assert.equal(submitted.length, 0, 'cancelled verification must not register');
assert.equal(registerForm.password, 'UpdatedTest42', 'cancel must retain the registration draft');
assert.equal(loading.value, false);

cancelCaptcha = false;
await Promise.all([handleRegister(event), handleRegister(event)]);
assert.equal(submitted.length, 1, 'parallel clicks cannot submit twice');
assert.equal(submitted[0].password, 'UpdatedTest42');
assert.equal(submitted[0].captcha_verify_param, 'fixture-proof-register');
assert.equal(registerForm.repassword, '', 'successful registration clears the form');
assert.deepEqual(navigations, [['setting', 'contact']], 'unverified registration must lead to contact onboarding');
assert.equal(loginRequests.length, 0, 'registration receives a session without a second CAPTCHA');
assert.equal(sessionRequests, 1);

for (const mode of [
  { contactVerificationAvailable: false, contactVerified: false, allowPhoneBind: true, accountVerifyMode: 'phone' },
  { contactVerificationAvailable: true, contactVerified: true, allowPhoneBind: true, accountVerifyMode: 'phone' },
  { contactVerificationAvailable: true, contactVerified: false, allowPhoneBind: false, accountVerifyMode: 'phone' },
]) {
  Object.assign(profile.value, mode);
  contactVerified = mode.contactVerified;
  Object.assign(registerForm, registration);
  await handleRegister(event);
  assert.equal(navigations.length, 1, 'unavailable phone binding or an already verified account must not redirect');
}
Object.assign(profile.value, { accountVerifyMode: 'email', allowPhoneBind: false, contactVerificationAvailable: true });
Object.assign(registerForm, registration);
contactVerified = false;
await handleRegister(event);
assert.deepEqual(navigations.at(-1), ['setting', 'contact'], 'email-only setups retain their existing onboarding');

issueRegistrationToken = false;
Object.assign(registerForm, registration);
await handleRegister(event);
assert.equal(messages.at(-1), 'auth.msg.registerSignIn');
assert.equal(store.authModelTab.value, 'signin');
assert.equal(loginForm.username, registration.username);
assert.equal(loginForm.password, '', 'the password is not transferred to a different form');
assert.equal(loginRequests.length, 0);

Object.assign(loginForm, { username: registration.username, password: registration.password });
cancelCaptcha = true;
await handleLogin(event);
assert.equal(loginRequests.length, 0, 'cancelled verification must not log in');
assert.equal(loginForm.password, registration.password);
cancelCaptcha = false;
await handleLogin(event);
assert.equal(loginRequests.length, 1);
assert.equal(loginRequests[0].captcha_verify_param, 'fixture-proof-login');
assert.equal(actions.at(-1), 'login');
assert.equal(loginForm.password, '');
assert.equal(token, 'synthetic-login-token');

assert.match(source, /auth.msg.phoneVerificationNext/);
assert.match(source, /auth.msg.verificationNext/);
assert.match(source, /identity.guestVerifyUnavailable/);
console.log('Login and registration CAPTCHA, recovery, and contact onboarding passed.');

requireTwoFactor = true;
token = null;
Object.assign(loginForm, { username: registration.username, password: registration.password });
await handleLogin(event);
assert.equal(twoFactorTicket.value, 'fixture-stage-token');
assert.equal(token, null, 'the first factor does not write a session token');
twoFactorCode.value = '123456';
rejectTwoFactor = true;
await handleTwoFactor();
assert.equal(token, null);
assert.equal(twoFactorTicket.value, '', 'failed step-up consumes the ticket');
rejectTwoFactor = false;
Object.assign(loginForm, { username: registration.username, password: registration.password });
await handleLogin(event);
twoFactorCode.value = '123456';
await handleTwoFactor();
assert.equal(twoFactorTicket.value, '');
assert.equal(token, 'synthetic-verified-token');

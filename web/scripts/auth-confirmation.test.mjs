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
const code = ts.transpileModule(`${script}\nmodule.exports = { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, handleGitHubAuth, loading };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
const submitted = [];
const loginRequests = [];
const actions = [];
const navigations = [];
const messages = [];
const githubStarts = [];
const githubNavigations = [];
const githubAuthorize = 'https://github.com/login/oauth/authorize?state=fixture';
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
  doRefresh() {},
  async establishSession(requestToken) {
    sessionRequests++;
    token = requestToken;
    return { id: 1, contact_verified: contactVerified };
  },
};
const module = { exports: {} };
vm.runInNewContext(code, {
  ...vue, module, useI18n: () => ({ t: (key) => key }),
  useStoreMain: () => store, useStoreUser: () => store,
  useStoreProfile: () => ({ profile }),
  useRouter: () => ({ push: ({name, query}) => { navigations.push([name, query?.onboarding]); return Promise.resolve(); } }),
  storeToRefs: (value) => value,
  supportsPasskeys: () => false,
  startGitHubAuth: async (intent, proof) => {
    githubStarts.push([intent, proof]);
    return { url: githubAuthorize };
  },
  openGitHubAuthorization(url) { githubNavigations.push(url); return true; },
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
  window: { $message: { success: (message) => messages.push(message) } },
});
const { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, handleGitHubAuth, loading } = module.exports;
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

await handleGitHubAuth();
assert.deepEqual(githubStarts, [], 'OAuth hidden or disabled must not start a flow');
Object.assign(profile.value, { githubOAuthAvailable: true, allowUserRegister: true });
store.triggerAuthKey('signup');
cancelCaptcha = true;
await handleGitHubAuth();
assert.deepEqual(githubStarts, [], 'declining signup CAPTCHA must not start GitHub authorization');
assert.equal(loading.value, false);
cancelCaptcha = false;
await Promise.all([handleGitHubAuth(), handleGitHubAuth()]);
assert.deepEqual(githubStarts, [['signup', 'fixture-proof-register']]);
assert.deepEqual(githubNavigations, [githubAuthorize]);
assert.equal(loading.value, false, 'returning with browser Back must not leave OAuth actions busy');
profile.value.allowUserRegister = false;
await handleGitHubAuth();
assert.deepEqual(githubStarts.at(-1), ['signin', 'fixture-proof-login'], 'disabled registration must not select signup proof');

const oauthSource = fs.readFileSync(new URL('../src/api/github-oauth.ts', import.meta.url), 'utf8');
const oauthCode = ts.transpileModule(oauthSource.replace(/^import .*;\r?$/gm, ''), {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
const oauthModule = { exports: {} };
const redirects = [];
vm.runInNewContext(oauthCode, { URL, exports: oauthModule.exports, window: { location: { assign: (url) => redirects.push(url) } } });
for (const target of ['/login/oauth/authorize', 'https://github.com.evil.test/login/oauth/authorize', 'https://user@github.com/login/oauth/authorize', 'https://github.com/login/oauth/authorize#token']) {
  assert.equal(oauthModule.exports.openGitHubAuthorization(target), false);
}
assert.equal(oauthModule.exports.openGitHubAuthorization(githubAuthorize), true);
assert.deepEqual(redirects, [githubAuthorize]);

const callbackSource = fs.readFileSync(new URL('../src/views/GitHubAuth.vue', import.meta.url), 'utf8');
const callbackScript = parse(callbackSource).descriptor.scriptSetup.content.replace(/^import .*;\r?$/gm, '');
const callbackCode = ts.transpileModule(`${callbackScript}\nmodule.exports = { twoFactorTicket, code, verify, failure };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
function prepareCallback(response, verifyTwoFactor = async (ticket, code) => {
  assert.equal(ticket, 'oauth-stage-ticket');
  assert.equal(code, '654321');
  return { token: 'oauth-totp-jwt' };
}) {
  const callback = { exports: {} };
  const sessions = [];
  const routes = [];
  let mount;
  vm.runInNewContext(callbackCode, {
    ...vue, module: callback,
    onMounted: (fn) => { mount = fn; },
    useI18n: () => ({ t: (key) => key }),
    useStoreMain: () => store,
    useStoreProfile: () => ({ profile: profile.value, loadSiteProfile: async () => {} }),
    useMessage: () => ({ success() {} }),
    useStoreUser: () => ({ establishSession: async (jwt) => { sessions.push(jwt); return { contact_verified: false }; } }),
    useRouter: () => ({ replace: async ({ name, query }) => routes.push([name, query?.onboarding]) }),
    finishGitHubAuth: response,
    translateErrMsg: (code, fallback) => code || fallback,
    finishTwoFactor: verifyTwoFactor,
  });
  return { ...callback.exports, mount, sessions, routes };
}
const signupCallback = prepareCallback(async () => ({ mode: 'signup', token: 'oauth-signup-jwt' }));
await signupCallback.mount();
assert.deepEqual(signupCallback.sessions, ['oauth-signup-jwt']);
assert.deepEqual(signupCallback.routes, [['setting', 'contact']]);
const bindCallback = prepareCallback(async () => ({ mode: 'bind' }));
await bindCallback.mount();
assert.deepEqual(bindCallback.sessions, []);
assert.deepEqual(bindCallback.routes, [['setting', undefined]]);
const totpCallback = prepareCallback(async () => ({ mode: 'signin', two_factor_ticket: 'oauth-stage-ticket' }));
await totpCallback.mount();
assert.equal(totpCallback.twoFactorTicket.value, 'oauth-stage-ticket');
assert.deepEqual(totpCallback.sessions, [], 'GitHub first factor must not establish a local session');
totpCallback.code.value = '654321';
await totpCallback.verify();
assert.deepEqual(totpCallback.sessions, ['oauth-totp-jwt']);
assert.deepEqual(totpCallback.routes, [['home', undefined]]);
assert.equal(totpCallback.twoFactorTicket.value, '');
let trafficAttempts = 0;
const trafficCallback = prepareCallback(async () => ({ mode: 'signin', two_factor_ticket: 'traffic-stage-ticket' }), async (ticket, code) => {
  assert.equal(ticket, 'traffic-stage-ticket');
  assert.equal(code, '654321');
  if (++trafficAttempts === 1) throw { code: 23103 };
  return { token: 'oauth-totp-jwt' };
});
await trafficCallback.mount();
trafficCallback.code.value = '654321';
await trafficCallback.verify();
assert.equal(trafficCallback.twoFactorTicket.value, 'traffic-stage-ticket', 'traffic challenge did not consume the TOTP ticket');
assert.deepEqual(trafficCallback.sessions, []);
await trafficCallback.verify();
assert.deepEqual(trafficCallback.sessions, ['oauth-totp-jwt']);
const expiredCallback = prepareCallback(async () => { throw { code: 23301 }; });
await expiredCallback.mount();
assert.equal(expiredCallback.failure.value, 23301);
assert.deepEqual(expiredCallback.sessions, []);
console.log('GitHub OAuth UI checks passed for CAPTCHA, redirect allow-list, signup, binding, two-factor and expired callbacks.');

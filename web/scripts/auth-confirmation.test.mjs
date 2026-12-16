import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import { parse } from '@vue/compiler-sfc';
import ts from 'typescript';
import * as vue from 'vue';

// The form's own validator, run against the rules the dialog passes to it.
const formSource = parse(fs.readFileSync(new URL('../src/ui/SForm.vue', import.meta.url), 'utf8'))
  .descriptor.scriptSetup.content.replace(/^import .*;\r?$/gm, '');
const formCode = ts.transpileModule(formSource, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
function mountForm(model, rules) {
  let form;
  vm.runInNewContext(formCode, {
    ...vue, provide() {}, formKey: Symbol('form'), withDefaults: (value) => value,
    defineProps: () => ({ get model() { return model; }, get rules() { return rules(); } }),
    defineExpose: (api) => { form = api; },
  });
  return form;
}
const source = fs.readFileSync(new URL('../src/components/auth.vue', import.meta.url), 'utf8');
const script = parse(source).descriptor.scriptSetup.content.replace(/^import .*;\r?$/gm, '');
const code = ts.transpileModule(`${script}\nmodule.exports = { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, handleOAuth, loading };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
const submitted = [];
const loginRequests = [];
const actions = [];
const navigations = [];
const homeRefreshes = [];
const messages = [];
const githubStarts = [];
const githubNavigations = [];
const codebergStarts = [];
const codebergNavigations = [];
const githubAuthorize = 'https://github.com/login/oauth/authorize?state=fixture';
const codebergAuthorize = 'https://codeberg.org/login/oauth/authorize?state=fixture';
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
  useRouter: () => ({
    currentRoute: vue.ref({ name: 'home', hash: '', query: {} }),
    push: ({name, query}) => { navigations.push([name, query?.onboarding]); return Promise.resolve(); },
    replace: (target) => { homeRefreshes.push(target); return Promise.resolve(); },
  }),
  storeToRefs: (value) => value,
  supportsPasskeys: () => false,
  startGitHubAuth: async (intent, proof) => {
    githubStarts.push([intent, proof]);
    return { url: githubAuthorize };
  },
  openGitHubAuthorization(url) { githubNavigations.push(url); return true; },
  startCodebergAuth: async (intent, proof) => {
    codebergStarts.push([intent, proof]);
    return { url: codebergAuthorize };
  },
  openCodebergAuthorization(url) { codebergNavigations.push(url); return true; },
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
const { registerForm, registerRule, registerRef, handleRegister, loginForm, loginRef, handleLogin, handleTwoFactor, twoFactorTicket, twoFactorCode, handleOAuth, loading } = module.exports;
// Submitting checks every rule, independently of which inputs were touched.
registerRef.value = mountForm(registerForm, () => registerRule.value);
loginRef.value = { validate: async () => {} };
const event = { preventDefault() {}, stopPropagation() {} };
const registration = { username: 'normaluser', password: 'LocalTest42', repassword: 'LocalTest42' };

for (const invalid of [{ username: 'ab' }, { username: 'has space' }, { password: 'short', repassword: 'short' }]) {
  Object.assign(registerForm, registration, invalid);
  await handleRegister(event);
  assert.equal(actions.length, 0, 'values the server would refuse are caught before a challenge');
}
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
assert.equal(homeRefreshes.at(-1).name, 'home');
assert.equal(homeRefreshes.at(-1).force, true);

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

await handleOAuth('github');
assert.deepEqual(githubStarts, [], 'OAuth hidden or disabled must not start a flow');
await handleOAuth('codeberg');
assert.deepEqual(codebergStarts, [], 'Codeberg hidden or disabled must not start a flow');
Object.assign(profile.value, { githubOAuthAvailable: true, allowUserRegister: true });
store.triggerAuthKey('signup');
cancelCaptcha = true;
await handleOAuth('github');
assert.deepEqual(githubStarts, [], 'declining signup CAPTCHA must not start GitHub authorization');
assert.equal(loading.value, false);
cancelCaptcha = false;
await Promise.all([handleOAuth('github'), handleOAuth('github')]);
assert.deepEqual(githubStarts, [['signup', 'fixture-proof-register']]);
assert.deepEqual(githubNavigations, [githubAuthorize]);
assert.equal(loading.value, false, 'returning with browser Back must not leave OAuth actions busy');
profile.value.allowUserRegister = false;
await handleOAuth('github');
assert.deepEqual(githubStarts.at(-1), ['signin', 'fixture-proof-login'], 'disabled registration must not select signup proof');

Object.assign(profile.value, { codebergOAuthAvailable: true, allowUserRegister: true });
await Promise.all([handleOAuth('codeberg'), handleOAuth('github')]);
assert.deepEqual(codebergStarts, [['signup', 'fixture-proof-register']]);
assert.deepEqual(codebergNavigations, [codebergAuthorize]);
assert.equal(githubNavigations.length, 2, 'Codeberg in progress prevents a concurrent GitHub flow');
profile.value.allowUserRegister = false;
await handleOAuth('codeberg');
assert.deepEqual(codebergStarts.at(-1), ['signin', 'fixture-proof-login']);

Object.assign(profile.value, { allowUserRegister: true, phoneVerificationAvailable: false });
store.triggerAuthKey('signup');
const oauthAttempts = [githubStarts.length, codebergStarts.length, actions.length];
await handleOAuth('github');
await handleOAuth('codeberg');
assert.deepEqual([githubStarts.length, codebergStarts.length, actions.length], oauthAttempts,
  'SMS outage prevents new OAuth signup before CAPTCHA');
store.triggerAuthKey('signin');
await handleOAuth('github');
await handleOAuth('codeberg');
assert.deepEqual(githubStarts.at(-1), ['signin', 'fixture-proof-login']);
assert.deepEqual(codebergStarts.at(-1), ['signin', 'fixture-proof-login']);
assert.deepEqual([githubStarts.length, codebergStarts.length], oauthAttempts.slice(0, 2).map(count => count + 1));

const redirects = [];
function loadRedirectRules(filename, dependencies = {}) {
  const authSource = fs.readFileSync(new URL(`../src/api/${filename}.ts`, import.meta.url), 'utf8');
  const authCode = ts.transpileModule(authSource.replace(/^import .*;\r?$/gm, ''), {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
  }).outputText;
  const auth = { exports: {} };
  vm.runInNewContext(authCode, {
    URL, exports: auth.exports, window: { location: { assign: (url) => redirects.push(url) } }, ...dependencies,
  });
  return auth.exports;
}
const sharedRedirect = loadRedirectRules('oauth');
const { openGitHubAuthorization } = loadRedirectRules('github-oauth', sharedRedirect);
const { openCodebergAuthorization } = loadRedirectRules('codeberg-oauth', sharedRedirect);
for (const [open, authorize, other] of [
  [openGitHubAuthorization, githubAuthorize, codebergAuthorize],
  [openCodebergAuthorization, codebergAuthorize, githubAuthorize],
]) {
  const host = new URL(authorize).host;
  for (const target of [
    '/login/oauth/authorize', other, `https://${host}.evil.test/login/oauth/authorize`,
    `https://user@${host}/login/oauth/authorize`, `https://${host}/login/oauth/authorize#token`,
  ]) {
    assert.equal(open(target), false);
  }
  assert.equal(open(authorize), true);
}
assert.deepEqual(redirects, [githubAuthorize, codebergAuthorize]);

const callbackSource = fs.readFileSync(new URL('../src/views/OAuthAuth.vue', import.meta.url), 'utf8');
const callbackScript = parse(callbackSource).descriptor.scriptSetup.content.replace(/^import .*;\r?$/gm, '');
const callbackCode = ts.transpileModule(`${callbackScript}\nmodule.exports = { twoFactorTicket, code, verify, failure };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;
function prepareCallback(response, verifyTwoFactor = async (ticket, code) => {
  assert.equal(ticket, 'oauth-stage-ticket');
  assert.equal(code, '654321');
  return { token: 'oauth-totp-jwt' };
}, provider = 'github', session = { contact_verified: false }) {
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
    useStoreUser: () => ({ establishSession: async (jwt) => { sessions.push(jwt); return session; } }),
    useRouter: () => ({ replace: async ({ name, query }) => routes.push([name, query?.onboarding]) }),
    useRoute: () => ({ name: provider + '-auth' }),
    finishGitHubAuth: provider === 'github' ? response : undefined,
    finishCodebergAuth: provider === 'codeberg' ? response : undefined,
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
const codebergSignup = prepareCallback(async () => ({ mode: 'signup', token: 'codeberg-signup-jwt' }), undefined, 'codeberg');
await codebergSignup.mount();
assert.deepEqual(codebergSignup.sessions, ['codeberg-signup-jwt']);
assert.deepEqual(codebergSignup.routes, [['setting', 'contact']]);
const codebergBind = prepareCallback(async () => ({ mode: 'bind' }), undefined, 'codeberg');
await codebergBind.mount();
assert.deepEqual(codebergBind.sessions, []);
assert.deepEqual(codebergBind.routes, [['setting', undefined]]);
const codebergTOTP = prepareCallback(async () => ({ mode: 'signin', two_factor_ticket: 'oauth-stage-ticket' }), undefined, 'codeberg');
await codebergTOTP.mount();
assert.equal(codebergTOTP.twoFactorTicket.value, 'oauth-stage-ticket');
codebergTOTP.code.value = '654321';
await codebergTOTP.verify();
assert.deepEqual(codebergTOTP.sessions, ['oauth-totp-jwt']);
assert.deepEqual(codebergTOTP.routes, [['home', undefined]]);
for (const provider of ['github', 'codeberg']) {
  for (const mode of ['signup', 'signin']) {
    for (const phoneVerified of [false, true]) {
      const result = prepareCallback(async () => ({ mode, token: 'synthetic-identity-jwt' }), undefined, provider,
        { contact_verified: true, oauth_phone_required: true, phone_verified: phoneVerified });
      await result.mount();
      assert.deepEqual(result.routes, [phoneVerified ? ['home', undefined] : ['setting', 'phone']],
        'OAuth-origin accounts must bind a phone even when the site contact mode is email');
    }
  }
}
console.log('GitHub and Codeberg OAuth UI checks passed for CAPTCHA, redirect allow-lists, signup, binding and two-factor callbacks.');

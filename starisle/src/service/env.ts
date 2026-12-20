// Statically replaced by tools/build.mjs. A service build never turns into
// demo mode on an API failure or a crafted URL parameter.
declare const __STARISLE_SERVICE__: boolean;
export const connected = __STARISLE_SERVICE__;
export const storagePrefix = 'starisle.';
export function stored(key: string) {
  if (!connected) return '';
  try {
    return sessionStorage.getItem(key) || '';
  } catch {
    return '';
  }
}
export const githubDraftKey = storagePrefix + 'github.draft';
export const githubIntentKey = storagePrefix + 'github.intent';
export const browserKey = storagePrefix + 'browser.v1';
export const signedOut = 'signed-out';
export const legacyTokenKey = storagePrefix + 'session.v1';
export const legacyAccountKey = storagePrefix + 'uid.v1';

// Only a non-secret tag is shared between tabs. The actual credential is an
// HttpOnly cookie. Drafts still live under the immutable account of this page.
export function browserTag() {
  if (!connected) return '';
  try {
    const tag = localStorage.getItem(browserKey);
    if (!tag) return '';
    return /^[1-9]\d*\.[a-zA-Z0-9]+$/.test(tag) ? tag : signedOut;
  } catch {
    return '';
  }
}
export const initialTag = browserTag();
export const workspaceId =
  Number(initialTag ? initialTag.split('.')[0] : stored(legacyAccountKey)) || 0;
// Only WebsiteCore's numeric GitHub avatar references are valid here.
export function avatarSource(value: unknown) {
  if (
    connected &&
    typeof value === 'string' &&
    /^https:\/\/avatars\.githubusercontent\.com\/u\/[1-9]\d{0,18}$/.test(value)
  )
    return value;
  return sameOriginMedia(value);
}

export function sameOriginMedia(value: unknown) {
  if (
    !connected ||
    typeof value !== 'string' ||
    !value ||
    !/^https?:$/.test(location.protocol)
  )
    return '';
  try {
    const u = new URL(value, location.origin);
    if (
      u.origin !== location.origin ||
      u.username ||
      u.password ||
      (u.pathname.startsWith('/v1/') &&
        !/^\/v1\/media\/object\/[\w-]+\.[\w-]+$/.test(u.pathname))
    )
      return '';
    return u.href;
  } catch {
    return '';
  }
}

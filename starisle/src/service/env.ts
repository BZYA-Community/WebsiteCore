// Statically replaced by tools/build.mjs. A service build never turns into
// demo mode on an API failure or a crafted URL parameter.
declare const __STARISLE_SERVICE__: boolean;
export const connected = __STARISLE_SERVICE__;
export const storagePrefix = 'starisle.';
export const tokenKey = storagePrefix + 'session.v1';
export const accountKey = storagePrefix + 'uid.v1';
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
export const workspaceId = Number(stored(accountKey)) || 0;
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

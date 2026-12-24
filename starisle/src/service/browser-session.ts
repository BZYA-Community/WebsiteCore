import {
  browserKey,
  browserTag,
  initialTag,
  signedOut,
  legacyAccountKey,
  legacyTokenKey,
  githubDraftKey,
  githubIntentKey,
  stored,
  workspaceId,
} from './env';

// The tag is public. Authorization also requires the matching HttpOnly cookie.
// Bind requests to this document, even before another tab's storage event fires.
let activeTag = initialTag;
export const currentTag = () => activeTag;
export function authorization() {
  return activeTag && activeTag !== signedOut ? 'Session ' + activeTag : '';
}

function discard(...keys: string[]) {
  for (const key of keys) {
    if (stored(key)) sessionStorage.removeItem(key);
  }
}

export function legacyToken() {
  if (!activeTag && workspaceId) return stored(legacyTokenKey);
  discard(legacyTokenKey, legacyAccountKey);
  return '';
}

export function publishTag(tag: string) {
  localStorage.setItem(browserKey, tag);
  activeTag = tag;
  discard(legacyTokenKey, legacyAccountKey);
}

export function synchronize() {
  if (browserTag() === activeTag) return false;
  discard(legacyTokenKey, legacyAccountKey, githubDraftKey, githubIntentKey);
  // Re-open the workspace under the new account before showing any drafts.
  location.reload();
  return true;
}

export function watchBrowserSession() {
  window.addEventListener('storage', (event) => {
    if (event.key === browserKey || event.key === null) synchronize();
  });
  window.addEventListener('pageshow', synchronize);
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) synchronize();
  });
}

export function endBrowserSession() {
  if (synchronize()) return;
  const header = authorization();
  discard(githubDraftKey, githubIntentKey);
  // Prevent an old pre-upgrade tab from restoring a signed-out session.
  try {
    publishTag(signedOut);
  } catch {
    // Site storage may have been disabled after the page loaded.
    discard(legacyTokenKey, legacyAccountKey);
    activeTag = '';
  }
  if (!header) return;
  void fetch('/v1/auth/session/logout', {
    method: 'POST',
    headers: { Authorization: header },
    credentials: 'same-origin',
    mode: 'same-origin',
    redirect: 'error',
    referrerPolicy: 'same-origin',
    keepalive: true,
  }).catch(() => undefined);
}

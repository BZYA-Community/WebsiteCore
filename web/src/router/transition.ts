import { nextTick } from 'vue';
import type { RouteLocationNormalized, Router } from 'vue-router';

const isDetail = (route: RouteLocationNormalized) => ['post', 'project'].includes(String(route.name)) || route.query.view === 'read';

/** Fetches a page's code as soon as a link to it is pointed at or touched, so the click itself has nothing to wait for. */
function installPrefetch(router: Router) {
  const seen = new Set<unknown>();
  const warm = (event: Event) => {
    const link = (event.target as Element | null)?.closest?.('a[href*="#/"]');
    const path = link?.getAttribute('href')?.split('#')[1];
    if (!path) return;
    for (const record of router.resolve(path).matched) {
      const load = record.components?.default;
      if (typeof load !== 'function' || seen.has(load)) continue;
      seen.add(load);
      void Promise.resolve((load as () => Promise<unknown>)()).catch(() => seen.delete(load));
    }
  };
  document.addEventListener('pointerover', warm, { passive: true });
  document.addEventListener('touchstart', warm, { passive: true });
}

/**
 * Runs route changes inside a View Transition, so a feed card can grow into its
 * detail page (both carry `view-transition-name: post-hero`). Browsers without
 * the API, and people who prefer reduced motion, get an immediate change.
 */
export function installPageTransitions(router: Router) {
  // Navigations can overlap, so every open transition keeps its own way out.
  const open = new Set<() => void>();
  installPrefetch(router);
  const settle = () => { for (const close of [...open]) close(); };

  router.beforeResolve((to, from) => {
    // Columns keep their reading page in the query string (?view=read), so that counts as a page too.
    const samePage = to.path === from.path && to.query.view === from.query.view;
    if (!document.startViewTransition || !from.name || samePage || document.hidden
      || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    settle();
    // Opening one thing and coming back keeps that thing on screen; going somewhere else is a tide.
    document.documentElement.dataset.vt = isDetail(to) !== isDetail(from) ? 'hero' : 'tide';
    return new Promise<void>((proceed) => {
      // The animation is decoration: a late snapshot must not hold up the route.
      window.setTimeout(proceed, 300);
      const transition = document.startViewTransition(() => new Promise<void>((done) => {
        const close = () => { open.delete(close); done(); };
        open.add(close);
        // A guard further down may cancel; never leave the page frozen.
        window.setTimeout(close, 600);
        proceed();
      }));
      for (const step of [transition.ready, transition.finished, transition.updateCallbackDone]) step.catch(() => {});
    });
  });

  router.afterEach(async () => {
    await nextTick();
    await nextTick();
    settle();
  });
}

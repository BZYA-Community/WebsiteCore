import type { Directive } from 'vue';

const pending = new WeakMap<Element, number>();
let observer: IntersectionObserver | undefined;
let batch = 0;
let batchTimer = 0;

function show(entries: IntersectionObserverEntry[]) {
  for (const entry of entries) {
    if (!entry.isIntersecting) continue;
    const el = entry.target as HTMLElement;
    observer?.unobserve(el);
    // Items that arrive together cascade; later ones start at zero again.
    el.style.setProperty('--i', String(pending.get(el) || batch++));
    window.clearTimeout(batchTimer);
    batchTimer = window.setTimeout(() => { batch = 0; }, 80);
    el.classList.replace('reveal-wait', 'reveal');
    // Drop the finished animation so it never leaves a containing block behind.
    el.addEventListener('animationend', (event) => {
      if (event.target === el) el.classList.remove('reveal');
    }, { once: true });
  }
}

/** v-reveal — rise into place the first time the element is seen. Optional value = stagger index. */
export const vReveal: Directive<HTMLElement, number | undefined> = {
  beforeMount(el, { value }) {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    pending.set(el, value || 0);
    el.classList.add('reveal-wait');
  },
  mounted(el) {
    if (!el.classList.contains('reveal-wait')) return;
    observer ??= new IntersectionObserver(show, { rootMargin: '0px 0px 120px 0px' });
    observer.observe(el);
  },
  beforeUnmount(el) { observer?.unobserve(el); },
  getSSRProps: () => ({}),
};

/** v-glow — exposes the pointer position as --gx/--gy so a surface can light up under it. */
const move = (event: PointerEvent) => {
  const el = event.currentTarget as HTMLElement;
  const box = el.getBoundingClientRect();
  el.style.setProperty('--gx', `${event.clientX - box.left}px`);
  el.style.setProperty('--gy', `${event.clientY - box.top}px`);
};
export const vGlow: Directive<HTMLElement> = {
  mounted(el) { el.addEventListener('pointermove', move, { passive: true }); },
  beforeUnmount(el) { el.removeEventListener('pointermove', move); },
  getSSRProps: () => ({}),
};

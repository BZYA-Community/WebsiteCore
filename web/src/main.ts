import { createApp } from 'vue';
import { createPinia } from 'pinia';
import router from './router';
import { installPageTransitions } from './router/transition';
import i18n, { localeReady } from '@/locales';
import App from './App.vue';
import { toast, vGlow, vReveal, type MessageApi } from '@/ui';

import '@fontsource-variable/inter/opsz.css';
import '@/design/tokens.css';
import '@/design/base.css';
import '@/design/surfaces.css';
import '@/design/motion.css';

// API helpers and stores report through this without importing UI code.
window.$message = toast;
installPageTransitions(router);

const app = createApp(App).use(i18n).use(createPinia());
// Text, the first page's code and its session all travel at once instead of one after another.
app.use(router).directive('reveal', vReveal).directive('glow', vGlow);
void localeReady.finally(() => app.mount('#app'));

// The splash leaves once there is a page under it, or after a while regardless.
const splash = document.getElementById('splash');
const leave = () => {
  if (!splash || splash.classList.contains('is-out')) return;
  splash.classList.add('is-out');
  window.setTimeout(() => splash.remove(), 700);
};
void Promise.allSettled([router.isReady(), localeReady]).then(() => requestAnimationFrame(() => requestAnimationFrame(leave)));
window.setTimeout(leave, 8000);

declare global {
  interface Window {
    $message: MessageApi;
  }
}

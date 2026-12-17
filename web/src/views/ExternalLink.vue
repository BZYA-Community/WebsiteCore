<!-- Leaving the site. The one thing that matters is where to, so the domain fills the window. -->
<template>
  <main class="leave" aria-labelledby="external-link-title">
    <div class="leave-plane">
      <header class="leave-top"><span class="leave-logo" aria-hidden="true"><brand-mark live /><brand-word /></span><h1 id="external-link-title">{{ t('externalLink.title') }}</h1></header>
      <div ref="stage" class="leave-stage">
        <p v-if="host" class="leave-host" :aria-label="targetHost"><span v-if="host.before" class="leave-aside">{{ host.before }}</span><span ref="words" class="leave-name lift" :style="{ fontSize: `${size}px`, '--i': 2 }"><span>{{ host.name }}</span></span><span v-if="host.port" class="leave-aside">{{ host.port }}</span></p>
        <p v-else class="leave-host"><span ref="words" class="leave-name lift" :style="{ fontSize: `${size}px`, '--i': 2 }"><span>{{ t('externalLink.unknown') }}</span></span></p>
      </div>
    </div>
    <div class="leave-paper">
      <p class="leave-warning"><span v-for="part in t('externalLink.warning').split(/(?<=，)/)" :key="part">{{ part }}</span></p>
      <div class="leave-target">
        <template v-if="targetParts"><span>{{ t('externalLink.destination') }}</span><code tabindex="0">{{ targetParts.before }}<strong>{{ targetParts.host }}</strong>{{ targetParts.after }}</code></template>
        <p v-else role="alert">{{ t('externalLink.invalidUrl') }}</p>
        <p v-if="insecure" class="leave-insecure"><i-ph-lock-simple-open-fill aria-hidden="true" />{{ t('externalLink.insecure') }}</p>
      </div>
      <div class="external-link-actions">
        <SButton v-if="targetUrl" variant="prominent" size="lg" @click="confirm">{{ t('externalLink.leave') }}<i-ph-arrow-up-right-bold aria-hidden="true" /></SButton>
        <SButton size="lg" :variant="targetUrl ? 'gray' : 'prominent'" @click="cancel">{{ t('externalLink.stay') }}</SButton>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { normalizeExternalUrl } from '@/utils/external-link';

const route = useRoute();
const router = useRouter();
const { t } = useI18n();

const rawTarget = computed(() => {
  const value = route.query.url;
  return Array.isArray(value) ? value[0] || '' : value || '';
});
const targetUrl = computed(() => normalizeExternalUrl(rawTarget.value));
const targetHost = computed(() => {
  try {
    return targetUrl.value ? new URL(targetUrl.value).host : '';
  } catch {
    return '';
  }
});

// Split around the real host so look-alike paths and prefixes stand back.
const targetParts = computed(() => {
  const url = targetUrl.value;
  const host = targetHost.value;
  if (!url || !host) return undefined;
  const at = url.indexOf(host, url.indexOf('//') + 2 + (new URL(url).username ? url.slice(url.indexOf('//') + 2).indexOf('@') + 1 : 0));
  return { before: url.slice(0, at), host, after: url.slice(at + host.length) };
});
const insecure = computed(() => targetUrl.value.startsWith('http:'));

/* ---------- whose site it is, on one line as large as it goes ---------- */
// Only the registered name is set large; subdomains and ports stay small, so
// github.com.evil.example cannot pass for github.com.
const host = computed(() => {
  const full = targetHost.value;
  if (!full) return undefined;
  const port = full.match(/:\d+$/)?.[0] ?? '';
  const name = port ? full.slice(0, -port.length) : full;
  if (/^[\d.]+$/.test(name) || name.startsWith('[')) return { before: '', name, port };
  const parts = name.split('.');
  // co.uk, com.cn: two-letter countries often sell names one level further down.
  const owned = parts.length > 2 && parts[parts.length - 1].length === 2 && parts[parts.length - 2].length <= 3 ? 3 : 2;
  const before = parts.slice(0, -owned).join('.');
  return { before: before && `${before}.`, name: parts.slice(-owned).join('.'), port };
});
const stage = ref<HTMLElement | null>(null);
const words = ref<HTMLElement | null>(null);
const size = ref(96);
const SMALLEST = 34; // Past this an endless name wraps instead of shrinking.
function fit() {
  const box = stage.value; const inner = words.value?.firstElementChild as HTMLElement | null;
  if (!box || !inner) return;
  inner.style.whiteSpace = 'nowrap';
  const em = inner.offsetWidth / Number.parseFloat(getComputedStyle(inner).fontSize);
  inner.style.whiteSpace = '';
  size.value = Math.floor(Math.max(SMALLEST, Math.min(176, box.clientWidth / em)));
}
let sized: ResizeObserver | undefined;
onMounted(() => { sized = new ResizeObserver(fit); if (stage.value) sized.observe(stage.value); void document.fonts?.ready.then(fit); });
onBeforeUnmount(() => sized?.disconnect());
watch(host, () => nextTick(fit));

function cancel() {
  if (window.history.length > 1) router.back();
  else void router.replace({ name: 'home' });
}

function confirm() {
  if (targetUrl.value) window.location.assign(targetUrl.value);
}
</script>

<style>
.leave { display: grid; grid-template-columns: minmax(0, 1fr); grid-template-rows: minmax(0, 1fr) auto; min-height: calc(100dvh - var(--credit-h)); background: var(--accent); }
.leave-plane { display: flex; flex-direction: column; min-height: 0; padding: calc(18px + var(--safe-t)) var(--gutter) clamp(20px, 2.6vw, 40px); } .leave-top { display: flex; align-items: center; justify-content: space-between; gap: 24px; min-height: 44px; } .leave-top h1 { font: 600 1rem / 1.4 var(--font); letter-spacing: 0; } .leave-logo { display: flex; flex: none; align-items: center; gap: 10px; } .leave-logo .mark { font-size: 38px; } .leave-logo .word { height: 25px; }
.leave-stage { flex: 1; display: flex; align-items: center; min-height: 200px; }
.leave-host { width: 100%; min-width: 0; } .leave-aside { display: block; font: var(--text-title-2); letter-spacing: -0.02em; overflow-wrap: anywhere; } .leave-name.lift { display: block; padding-bottom: 0.14em; margin-bottom: -0.04em; font-family: var(--font-display); font-weight: 800; line-height: 1.08; letter-spacing: -0.045em; overflow-wrap: anywhere; }
.leave-name > span { padding-right: 0.05em; }
.leave-paper { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.3fr) auto; align-items: end; gap: 24px clamp(28px, 5vw, 88px); padding: clamp(24px, 2.6vw, 40px) var(--gutter) calc(clamp(24px, 2.6vw, 40px) + var(--safe-b)); background: var(--surface); animation: s-unmask 820ms var(--tide) 160ms both; }
.leave-warning { align-self: start; max-width: 20em; font: var(--text-title-3); letter-spacing: -0.015em; } .leave-warning span:not(:only-child) { display: inline-block; }
.leave-target { align-self: start; min-width: 0; } .leave-target > span { display: block; margin-bottom: 4px; color: var(--label-3); font: 600 0.875rem / 1.4 var(--font); } .leave-target code { display: block; max-height: 7.2em; overflow: auto; color: var(--label-2); font: 400 0.9375rem / 1.6 var(--font-mono); white-space: pre-wrap; overflow-wrap: anywhere; } .leave-target strong { color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.4em no-repeat; }
.leave-insecure { display: flex; align-items: flex-start; gap: 8px; margin-top: 10px; color: var(--orange); font: 600 0.9375rem / 1.45 var(--font); } .leave-insecure svg { flex: none; margin-top: 0.2em; }
.external-link-actions { display: flex; flex-direction: column; gap: 10px; } .external-link-actions .s-btn { min-width: 190px; }
@media (max-width: 1000px) { .leave-paper { grid-template-columns: minmax(0, 1fr); } .external-link-actions { flex-direction: row; flex-wrap: wrap; } .external-link-actions .s-btn { flex: 1 1 140px; min-width: 0; } .leave-warning { max-width: none; font-size: clamp(1rem, 4.4vw, 1.1875rem); } }
</style>

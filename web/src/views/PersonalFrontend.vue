<template>
    <section class="personal-frontend">
        <header class="frontend-toolbar">
            <strong>{{ t('uiBundle.pageTitle') }}</strong>
            <nav :aria-label="t('uiBundle.nativeControls')">
                <router-link :to="{ name: 'setting', query: { onboarding: 'frontend' } }">
                    {{ t('uiBundle.manage') }}
                </router-link>
                <router-link :to="{ name: 'home', query: { native: '1' } }">
                    {{ t('uiBundle.nativeHome') }}
                </router-link>
            </nav>
        </header>
        <iframe
            v-if="entryURL"
            ref="frame"
            :key="entryURL"
            :src="entryURL"
            :title="t('uiBundle.frameTitle')"
            sandbox="allow-scripts"
            referrerpolicy="no-referrer"
        />
        <p v-else-if="bundleStore.loading" role="status">{{ t('uiBundle.loading') }}</p>
        <p v-else>{{ t('uiBundle.noBundle') }}</p>
    </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { RouterLink, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { uiBundleEntryURL } from '@/api/ui-bundle';
import { useStoreUIBundle } from '@/store/uiBundle';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { frontendID, frontendRecord, readPublicFrontend } from '@/utils/personal-frontend';

const nativeRoutes = new Map([
    ['home', 'home'], ['post', 'post'], ['projects', 'projects'], ['project', 'project'],
    ['courses', 'courses'], ['course', 'course'], ['columns', 'columns'], ['column', 'columns'],
    ['topic', 'topic'], ['compose-md', 'compose-md'], ['image-host', 'image-host'],
    ['messages', 'messages'], ['profile', 'profile'], ['collection', 'collection'],
    ['following', 'following'], ['setting', 'setting'],
]);
const detailPages = new Set(['post', 'project', 'course', 'column']);
const { t, locale } = useI18n();
const bundleStore = useStoreUIBundle();
const user = useStoreUser();
const main = useStoreMain();
const site = useStoreProfile();
const router = useRouter();
const frame = ref<HTMLIFrameElement>();
const entryURL = computed(() => user.userLogined && bundleStore.bundle
    ? uiBundleEntryURL(bundleStore.bundle.id) : '');
const sections = computed(() => ({
    posts: user.hasPermission('post.view'),
    projects: site.profile.projectsEnabled && user.hasPermission('post.view'),
    courses: site.profile.coursesEnabled && user.hasPermission('course.catalog'),
    columns: user.userLogined,
}));
const pending = new Set<AbortController>();
let windowStarted = 0;
let requestsThisWindow = 0;

function stopReads() {
    for (const controller of pending) controller.abort();
    pending.clear();
}

async function receive(event: MessageEvent) {
    const source = frame.value?.contentWindow;
    if (!source || event.source !== source || event.origin !== 'null' || !entryURL.value) return;
    const message = frontendRecord(event.data);
    const params = frontendRecord(message.params);
    if (message.type === 'websitecore:navigate' && typeof message.page === 'string') {
        const name = nativeRoutes.get(message.page);
        if (!name) return;
        const id = frontendID(params.id);
        if (detailPages.has(message.page) && !id) return;
        const query = name === 'home' ? { native: '1' }
            : id && (detailPages.has(message.page) || name === 'columns') ? { id } : {};
        void router.push({ name, query }).catch(() => {});
        return;
    }
    if (message.type !== 'websitecore:request' || typeof message.id !== 'string' ||
        message.id.length < 1 || message.id.length > 64 || typeof message.action !== 'string') return;

    const id = message.id;
    const entry = entryURL.value;
    const respond = (result: { data?: unknown; error?: string }) => {
        if (entryURL.value === entry && frame.value?.contentWindow === source) {
            source.postMessage({ type: 'websitecore:response', id, ...result }, '*');
        }
    };

    const now = Date.now();
    if (now - windowStarted >= 10000) {
        windowStarted = now;
        requestsThisWindow = 0;
    }
    if (pending.size >= 4 || requestsThisWindow >= 20) {
        respond({ error: 'busy' });
        return;
    }
    requestsThisWindow++;
    if (message.action === 'sections') {
        respond({ data: { ...sections.value, locale: locale.value, theme: main.theme } });
        return;
    }

    const controller = new AbortController();
    pending.add(controller);
    const timeout = window.setTimeout(() => controller.abort(), 8000);
    try {
        respond({ data: await readPublicFrontend(message.action, params, sections.value, controller.signal) });
    } catch (error) {
        const reason = error instanceof Error && ['unsupported', 'invalid'].includes(error.message)
            ? error.message : 'unavailable';
        respond({ error: reason });
    } finally {
        window.clearTimeout(timeout);
        pending.delete(controller);
    }
}

watch(entryURL, () => {
    stopReads();
    windowStarted = 0;
    requestsThisWindow = 0;
});
onMounted(() => {
    window.addEventListener('message', receive);
    void bundleStore.ensureLoaded().catch(() => {});
});
onUnmounted(() => {
    window.removeEventListener('message', receive);
    stopReads();
});
</script>

<style scoped>
.personal-frontend {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    min-height: 100dvh;
}
.frontend-toolbar {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 6px 20px;
    padding: 7px clamp(12px, 3vw, 30px);
    border-bottom: 1px solid color-mix(in srgb, currentColor 16%, transparent);
    font-size: 0.875rem;
}
.frontend-toolbar nav {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 18px;
}
.frontend-toolbar a {
    color: inherit;
    text-decoration: underline;
    text-underline-offset: 3px;
    padding: 6px 0;
}
iframe {
    display: block;
    flex: 1;
    width: 100%;
    min-height: 75vh;
    border: 0;
}
p { margin: 1rem clamp(12px, 3vw, 30px); }
</style>

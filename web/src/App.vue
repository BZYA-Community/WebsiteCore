<template>
    <a class="skip-link" href="#main" @click.prevent="focusMain">{{ t('shell.skip') }}</a>
    <div
        class="app"
        :class="{ 'is-mobile': !desktopModelShow, 'is-bare': route.meta.hideSidebar }"
    >
        <site-nav v-if="desktopModelShow && !route.meta.hideSidebar" />
        <main id="main" class="app-main" tabindex="-1">
            <router-view v-slot="{ Component }">
                <keep-alive>
                    <component :is="Component" v-if="$route.meta.keepAlive" />
                </keep-alive>
                <component :is="Component" v-if="!$route.meta.keepAlive" />
            </router-view>
            <site-credit v-if="route.name !== 'home'" />
        </main>
        <tab-bar v-if="!desktopModelShow && !route.meta.hideSidebar" />
    </div>
    <compose-sheet v-if="used.compose" />
    <search-palette v-if="used.search" />
    <auth v-if="authWanted" />
    <SViewerHost v-if="used.viewer" />
    <SDialogHost v-if="used.dialog" />
    <SToastHost />
</template>

<script setup lang="ts">
import { defineAsyncComponent, onMounted, onUnmounted, reactive, ref, watch, watchEffect } from 'vue';
import { dialogs } from '@/ui/feedback';
import { viewer } from '@/ui/viewer';
import { useStoreMain } from '@/store/main';
import { useAppearance } from '@/composables/useAppearance';
import { useStoreMessageStream } from '@/store/messageStream';
import { useStoreProfile } from '@/store/profile';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import SiteCredit from '@/components/site-credit.vue';
import { resolveExternalWarningHref } from '@/utils/external-link';

const storeMain = useStoreMain();
const appearance = useAppearance();
// The sign-in sheet is large and most visits never open it.
const Auth = defineAsyncComponent(() => import('@/components/auth.vue'));
// Overlays arrive with their first use, and then stay so they can animate out.
const ComposeSheet = defineAsyncComponent(() => import('@/components/compose-sheet.vue'));
const SearchPalette = defineAsyncComponent(() => import('@/components/search-palette.vue'));
const SViewerHost = defineAsyncComponent(() => import('@/ui/SViewerHost.vue'));
const SDialogHost = defineAsyncComponent(() => import('@/ui/SDialogHost.vue'));
const used = reactive({ compose: false, search: false, viewer: false, dialog: false });
watchEffect(() => {
    if (storeMain.composeShow) used.compose = true;
    if (storeMain.searchShow) used.search = true;
    if (viewer.images.length) used.viewer = true;
    if (dialogs.length) used.dialog = true;
});
const authWanted = ref(false);
watch(() => storeMain.authModalShow, (open) => { if (open) authWanted.value = true; }, { immediate: true });
// Start once per app, including mobile and routes with the sidebar hidden.
useStoreMessageStream();
const storeProfile = useStoreProfile();
const { desktopModelShow } = storeToRefs(storeMain);
const { locale, t } = useI18n();
const route = useRoute();
const router = useRouter();
watch([() => route.meta.titleKey, locale, () => storeMain.unreadWhisperCount], ([titleKey, , unreadWhispers]) => {
    const siteName = t('common.siteName');
    const pageName = typeof titleKey === 'string' ? t(titleKey) : '';
    const pageTitle = pageName ? `${pageName} | ${siteName}` : siteName;
    document.title = unreadWhispers ? `(${unreadWhispers}) ${pageTitle}` : pageTitle;
}, { immediate: true });
// On <html>, so sheets and menus rendered outside #app inherit the appearance too.
let applied: string[] = [];
watchEffect(() => {
    const root = document.documentElement.style;
    for (const name of applied) root.removeProperty(name);
    applied = Object.keys(appearance.value);
    for (const name of applied) root.setProperty(name, appearance.value[name]);
});
const protectedAnchors = new WeakMap<HTMLAnchorElement, { original: string; protected: string }>();
let externalLinkObserver: MutationObserver | undefined;

function restoreAnchor(anchor: HTMLAnchorElement, saved?: { original: string; protected: string }) {
    if (saved && anchor.href === saved.protected) anchor.href = saved.original;
    protectedAnchors.delete(anchor);
}

function protectAnchor(anchor: HTMLAnchorElement) {
    const saved = protectedAnchors.get(anchor);
    if (anchor.hasAttribute('download')) {
        restoreAnchor(anchor, saved);
        return;
    }
    const original = saved && anchor.href === saved.protected ? saved.original : anchor.href;
    const warningHref = resolveExternalWarningHref(
        router,
        original,
        window.location.origin,
        storeProfile.profile.trustedExternalDomains,
    );
    if (!warningHref) {
        restoreAnchor(anchor, saved);
        return;
    }
    const protectedHref = new URL(warningHref, window.location.href).href;
    protectedAnchors.set(anchor, { original, protected: protectedHref });
    if (anchor.href !== protectedHref) anchor.href = warningHref;
}

function protectAnchors(root: ParentNode) {
    if (root instanceof HTMLAnchorElement) protectAnchor(root);
    root.querySelectorAll<HTMLAnchorElement>('a[href]').forEach(protectAnchor);
}

function protectEventAnchor(event: Event) {
    const anchor = event.composedPath().find(
        (target): target is HTMLAnchorElement => target instanceof HTMLAnchorElement,
    );
    if (anchor) protectAnchor(anchor);
}

function updateLayout() {
    storeMain.triggerCollapsedLeft(window.innerWidth <= 821);
    storeMain.triggerCollapsedRight(window.innerWidth <= 1140);
}
function shortcut(event: KeyboardEvent) {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k' && !route.meta.hideSidebar) {
        event.preventDefault();
        storeMain.triggerSearch(!storeMain.searchShow);
    }
}
onMounted(() => {
    updateLayout();
    window.addEventListener('keydown', shortcut);
    window.addEventListener('resize', updateLayout);
    protectAnchors(document);
    externalLinkObserver = new MutationObserver((records) => {
        for (const record of records) {
            if (record.type === 'attributes') {
                if (record.target instanceof HTMLAnchorElement) protectAnchor(record.target);
                continue;
            }
            record.addedNodes.forEach((node) => {
                if (node instanceof Element) protectAnchors(node);
            });
        }
    });
    externalLinkObserver.observe(document.body, {
        subtree: true,
        childList: true,
        attributes: true,
        attributeFilter: ['href'],
    });
    for (const event of ['pointerdown', 'focusin', 'contextmenu', 'dragstart', 'click', 'auxclick']) {
        document.addEventListener(event, protectEventAnchor, true);
    }
});
onUnmounted(() => {
    window.removeEventListener('keydown', shortcut);
    window.removeEventListener('resize', updateLayout);
    externalLinkObserver?.disconnect();
    for (const event of ['pointerdown', 'focusin', 'contextmenu', 'dragstart', 'click', 'auxclick']) {
        document.removeEventListener(event, protectEventAnchor, true);
    }
});
watch(() => storeProfile.profile.trustedExternalDomains, () => protectAnchors(document), { deep: true });
function focusMain() { document.getElementById('main')?.focus(); }
</script>

<style>
.app { min-height: 100dvh; overflow-x: clip; background: var(--sea); } /* Full-bleed planes use 100vw, which includes the scrollbar. */
.app.is-bare { --credit-h: 65px; } .app-main { display: flex; flex-direction: column; min-width: 0; min-height: 100dvh; padding-top: var(--nav-h); outline: 0; view-transition-name: main; } .app.is-bare .app-main { padding-top: 0; }
.skip-link { position: fixed; z-index: 4000; top: 12px; left: 12px; padding: 12px 18px; color: #fff; background: var(--label); font: var(--text-headline); transform: translateY(-80px); } .skip-link:focus { transform: none; }
</style>

<template>
    <n-config-provider
        :theme="iTheme"
        :theme-overrides="themeOverrides"
        :locale="naiveLocale"
        :date-locale="naiveDateLocale"
    >
        <n-message-provider>
            <n-dialog-provider>
                <div
                    class="app-container"
                    :class="{ dark: theme === 'dark', mobile: !desktopModelShow, 'course-shell': isCourseRoute, sidebarless: route.meta.hideSidebar, 'appearance-paper': paperPalette, 'personal-frontend-shell': route.name === 'personal-frontend' }"
                    :style="[theme === 'dark' ? darkThemeVars : undefined, appearanceVars, isCourseRoute ? courseThemeVars : undefined]"
                >
                    <div has-sider class="main-wrap" position="static" >
                        <!-- 侧边栏 -->
                        <div v-if="desktopModelShow && !route.meta.hideSidebar">
                            <sidebar />
                        </div>

                        <div class="content-wrap">
                            <router-view
                                class="app-wrap"
                                v-slot="{ Component }"
                            >
                                <keep-alive>
                                    <component
                                        v-if="$route.meta.keepAlive"
                                        :is="Component"
                                    />
                                </keep-alive>
                                <component
                                    v-if="!$route.meta.keepAlive"
                                    :is="Component"
                                />
                            </router-view>
                        </div>

                        <!-- 右侧 -->
                        <rightbar v-if="route.name !== 'course' && !route.meta.hideSidebar" />
                    </div>
                    <!-- 登录/注册公共组件 -->
                    <auth />
                </div>
            </n-dialog-provider>
        </n-message-provider>
        <n-global-style />
    </n-config-provider>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from 'vue';
import { useStoreMain } from '@/store/main';
import { useStoreCustomUI } from '@/store/customUI';
import { useStoreMessageStream } from '@/store/messageStream';
import { useStoreProfile } from '@/store/profile';
import { darkTheme, lightTheme, zhCN, enUS, dateZhCN, dateEnUS, type GlobalThemeOverrides } from 'naive-ui';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { resolveExternalWarningHref } from '@/utils/external-link';

const storeMain = useStoreMain();
const customUI = useStoreCustomUI();
// Start once per app, including mobile and routes with the sidebar hidden.
useStoreMessageStream();
const storeProfile = useStoreProfile();
const { theme, desktopModelShow } = storeToRefs(storeMain);
const { locale, t } = useI18n();
const route = useRoute();
const router = useRouter();
watch([() => route.meta.titleKey, locale, () => storeMain.unreadWhisperCount], ([titleKey, , unreadWhispers]) => {
    const siteName = t('common.siteName');
    const pageName = typeof titleKey === 'string' ? t(titleKey) : '';
    const pageTitle = pageName ? `${pageName} | ${siteName}` : siteName;
    document.title = unreadWhispers ? `(${unreadWhispers}) ${pageTitle}` : pageTitle;
}, { immediate: true });
const isCourseRoute = computed(() => ['courses', 'course'].includes(String(route.name)));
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
onMounted(() => {
    updateLayout();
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
    window.removeEventListener('resize', updateLayout);
    externalLinkObserver?.disconnect();
    for (const event of ['pointerdown', 'focusin', 'contextmenu', 'dragstart', 'click', 'auxclick']) {
        document.removeEventListener(event, protectEventAnchor, true);
    }
});
watch(() => storeProfile.profile.trustedExternalDomains, () => protectAnchors(document), { deep: true });

const darkCanvas = '#171717';
const darkSurface = '#212121';
const darkHover = '#292929';
const darkRaised = '#303030';
const darkLine = '#3b3b3b';
const darkThemeVars = {
    '--dark-canvas': darkCanvas,
    '--dark-surface': darkSurface,
    '--dark-hover': darkHover,
    '--dark-raised': darkRaised,
    '--dark-line': darkLine,
};
const neutralDarkOverrides = {
    common: {
        bodyColor: darkCanvas,
        cardColor: darkSurface,
        modalColor: darkHover,
        popoverColor: darkRaised,
        tableColor: darkSurface,
        dividerColor: darkLine,
    },
} satisfies GlobalThemeOverrides;

const widths = { narrow: '720px', standard: '1000px', wide: '1200px' };
const radii = { sharp: '3px', soft: '8px', rounded: '14px' };
const paperPalettes = {
    light: {
        canvas: '#EFE6D7', surface: '#FFF9ED', raised: '#F9F1E4',
        hover: '#EDE0CD', line: '#D7C6AB', rule: '#A58654',
        ink: '#34291F', text: '#4A3B2E', muted: '#6C5945',
    },
    dark: {
        canvas: '#1A1917', surface: '#26231F', raised: '#2F2A24',
        hover: '#383129', line: '#504536', rule: '#9A784A',
        ink: '#F4EBDD', text: '#E8DCCA', muted: '#BFAD96',
    },
};
const paperPalette = computed(() => customUI.preference.config?.surfaceStyle === 'paper'
    ? paperPalettes[theme.value] : undefined);
const appearanceVars = computed(() => {
    const width = customUI.preference.config?.contentWidth;
    const palette = paperPalette.value;
    return {
        '--appearance-max-width': width ? widths[width] : undefined,
        ...(palette && {
            '--paper-canvas': palette.canvas,
            '--paper-surface': palette.surface,
            '--paper-line': palette.line,
            '--paper-rule': palette.rule,
            '--paper-ink': palette.ink,
        }),
        ...(palette && theme.value === 'dark' && {
            '--dark-canvas': palette.canvas,
            '--dark-surface': palette.surface,
            '--dark-hover': palette.hover,
            '--dark-raised': palette.raised,
            '--dark-line': palette.line,
        }),
    };
});

function blendAccent(value: string, channel: number, fraction: number) {
    const components = [1, 3, 5].map((offset) => {
        const original = Number.parseInt(value.slice(offset, offset + 2), 16);
        return Math.round(original * (1 - fraction) + channel * fraction).toString(16).padStart(2, '0');
    });
    return `#${components.join('')}`;
}

const themeOverrides = computed<GlobalThemeOverrides | undefined>(() => {
    const isDark = theme.value === 'dark';
    const chosen = customUI.preference.config;
    if (!chosen) return isDark ? neutralDarkOverrides : undefined;
    const common: NonNullable<GlobalThemeOverrides['common']> = isDark
        ? { ...neutralDarkOverrides.common }
        : {};
    const palette = paperPalette.value;
    if (palette) {
        Object.assign(common, {
            bodyColor: palette.canvas,
            cardColor: palette.surface,
            modalColor: palette.raised,
            popoverColor: palette.raised,
            tableColor: palette.surface,
            inputColor: palette.hover,
            hoverColor: palette.hover,
            borderColor: palette.line,
            dividerColor: palette.line,
            textColor1: palette.ink,
            textColor2: palette.text,
            textColor3: palette.muted,
            placeholderColor: palette.muted,
        });
    }
    const accent = isDark ? chosen.accentDark : chosen.accentLight;
    if (accent && /^#[\da-f]{6}$/i.test(accent)) {
        common.primaryColor = accent;
        common.primaryColorHover = blendAccent(accent, 255, 0.12);
        common.primaryColorPressed = blendAccent(accent, 0, 0.14);
        common.primaryColorSuppl = accent;
    }
    if (chosen.radius) common.borderRadius = radii[chosen.radius];
    if (chosen.density === 'compact') {
        Object.assign(common, { heightSmall: '26px', heightMedium: '30px', heightLarge: '36px', heightHuge: '42px' });
    }
    return { common };
});
const iTheme = computed(() => (theme.value === 'dark' ? darkTheme : null));
const courseThemeVars = computed(() => {
    const tokens = { ...(theme.value === 'dark' ? darkTheme.common! : lightTheme.common!), ...themeOverrides.value?.common };
    return {
        '--course-bg': tokens.bodyColor,
        '--course-surface': tokens.cardColor,
        '--course-text': tokens.textColor2,
        '--course-muted': tokens.textColor3,
        '--course-accent': tokens.primaryColor,
        '--course-line': tokens.dividerColor,
        '--course-hover': tokens.hoverColor,
        '--course-radius': tokens.borderRadius,
        '--course-tint': paperPalette.value?.raised
            ?? (theme.value === 'dark' ? darkRaised : 'color-mix(in srgb, var(--course-accent) 10%, transparent)'),
    };
});
// naive-ui 组件内置文案/日期本地化, 随 vue-i18n 语言切换联动
const naiveLocale = computed(() => (locale.value === 'en' ? enUS : zhCN));
const naiveDateLocale = computed(() => (locale.value === 'en' ? dateEnUS : dateZhCN));

</script>

<style lang="less">
.course-shell {
    a:focus-visible, button:focus-visible { outline: 2px solid var(--course-accent); outline-offset: 3px; }
}
.app-container.sidebarless {
    --content-main: min(var(--appearance-max-width, 1000px), 100%);
}
.app-container.personal-frontend-shell {
    --content-main: 100%;
}
.app-container.appearance-paper {
    --paper-heading: Georgia, 'Noto Serif CJK SC', 'Songti SC', SimSun, serif;

    background-color: var(--paper-canvas);

    .nav-title-card.n-card {
        background-color: var(--paper-surface);
        border-block-end: 1px solid var(--paper-rule);

        .navbar {
            color: var(--paper-ink);
            font-family: var(--paper-heading);
            font-size: 1.1rem;
            font-weight: 700;
        }

        .navbar::after {
            background: linear-gradient(to right, var(--paper-rule), transparent);
            content: '';
            flex: 1 1 22px;
            height: 1px;
            margin-inline-start: 18px;
        }
    }

    .settings-group h2 {
        color: var(--paper-ink);
        font-family: var(--paper-heading);
        font-size: 1rem;
    }

    .settings-card.n-card,
    .main-content-wrap.n-list {
        background-color: var(--paper-surface);
        border: 1px solid var(--paper-line);
        border-block-start-color: var(--paper-rule);
    }

    .settings-card.n-card { border-radius: var(--n-border-radius); }
    .main-content-wrap.n-list { margin: 14px clamp(8px, 2%, 16px) 18px; }
}
</style>

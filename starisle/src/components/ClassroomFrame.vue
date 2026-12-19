<script setup lang="ts">
import { watch, nextTick, onBeforeUnmount, ref } from 'vue';
import { useRoute } from 'vue-router';
import { en, language } from '../store';
import { t } from '../locales';
const route = useRoute();
const props = defineProps<{
  title: string;
  unitKey: string;
  loggedIn: boolean;
  avatar: string | number;
  name: string;
  overlay: boolean;
}>();
const emit = defineEmits<{ notes: []; discuss: [] }>();
const media = window.matchMedia('(max-width: 820px)');
const compact = ref(media.matches);
const open = ref(!compact.value);
const main = ref<HTMLElement>();
const sidebar = ref<HTMLElement>();
const menu = ref<HTMLButtonElement>();
function resize() {
  compact.value = media.matches;
  open.value = !compact.value;
}
media.addEventListener('change', resize);
onBeforeUnmount(() => media.removeEventListener('change', resize));

function closeMenu() {
  if (compact.value) open.value = false;
}
watch(
  () => props.unitKey,
  async () => {
    closeMenu();
    await nextTick();
    main.value?.scrollTo(0, 0);
    sidebar.value
      ?.querySelector('[aria-current="step"]')
      ?.scrollIntoView({ block: 'nearest' });
  },
  { immediate: true },
);
watch(open, async (value) => {
  if (!compact.value) return;
  await nextTick();
  if (value)
    sidebar.value?.querySelector<HTMLElement>('[aria-current="step"]')?.focus();
  else menu.value?.focus();
});
</script>
<template>
  <div class="classroom" :class="{ folded: !open }" @keydown.esc="compact && !overlay && (open = false)">
    <header class="learn-top spread" :inert="compact && open">
      <div class="row">
        <button
          ref="menu"
          class="icon-btn"
          :aria-expanded="open"
          :aria-label="t('courseWatch.courseOutline')"
          @click="open = !open"
        >
          <Icon name="sidebar-simple" />
        </button>
        <router-link class="text-link" to="/courses"
          ><Icon name="arrow-left" />{{ t('courseWatch.courses') }}</router-link
        >
        <span class="learn-divider" /><span class="truncate">{{ title }}</span>
      </div>
      <div class="row">
        <button class="action class-discuss" @click="emit('discuss')">
          <Icon name="chats-circle" />{{ t('courseWatch.discuss') }}
        </button>
        <button v-if="loggedIn" class="action class-notes" @click="emit('notes')">
          <Icon name="notebook" />{{ t('courseWatch.notes') }}
        </button>
        <button class="action" @click="language" :aria-label="t('common.switchToChinese')">
          <Icon name="translate" />{{ en ? '中文' : 'EN' }}
        </button>
        <router-link v-if="loggedIn" to="/profile" :aria-label="t('common.profile')"
          ><Art set="people" :index="avatar" :label="name"
        /></router-link>
        <router-link v-else class="tiny-btn" :to="{ path: '/login', query: { next: route.fullPath } }">{{
          t('common.signIn')
        }}</router-link>
      </div>
    </header>
    <div v-if="compact && open" class="scrim" @click="open = false" />
    <aside ref="sidebar" class="lessons" :inert="!open" :aria-label="t('courseWatch.courseOutline')">
      <div class="outline-head">
        <div class="spread">
          <span class="eyebrow">{{ t('courseWatch.courseOutline') }}</span>
          <button v-if="compact" class="icon-btn" @click="open = false" :aria-label="t('common.close')">
            <Icon name="x" />
          </button>
        </div>
        <h2>{{ title }}</h2>
        <slot name="afterTitle" />
      </div>
      <nav class="outline-list" :aria-label="t('courseWatch.lessons')">
        <slot name="outline" :close="closeMenu" />
      </nav>
      <div class="outline-foot"><slot name="progress" /></div>
    </aside>
    <main ref="main" class="lesson-main" :inert="compact && open">
      <article :key="unitKey" class="reader"><slot /></article>
    </main>
    <slot name="overlays" />
  </div>
</template>
<style>
.classroom {
  --outline: clamp(310px, 26vw, 388px);
  --learnbar: 66px;
  display: grid;
  height: 100dvh;
  grid-template-rows: var(--learnbar) minmax(0, 1fr);
  grid-template-columns: var(--outline) minmax(0, 1fr);
  transition: grid-template-columns 0.45s var(--ease-out);
}
.classroom.folded {
  grid-template-columns: 0 minmax(0, 1fr);
}
.learn-top {
  grid-column: 1 / -1;
  border-bottom: 1px solid var(--edge);
  padding: 0 27px 0 19px;
  flex-wrap: nowrap;
}
.learn-top > .row:first-child {
  gap: 15px;
  font-weight: 530;
  font-size: 14px;
}
.learn-top > .row:last-child {
  flex: none;
}
.learn-divider {
  height: 21px;
  border-left: 1px solid #d6dee8;
}
.lessons {
  width: var(--outline);
  display: flex;
  flex-direction: column;
  background: #fff;
  min-height: 0;
  border-right: 1px solid var(--edge);
  transition: transform 0.45s var(--ease-out);
  overflow-wrap: anywhere;
}
.folded .lessons {
  transform: translateX(-100%);
}
.outline-head {
  padding: 28px 26px 20px;
}
.outline-head h2 {
  font-size: 21px;
  line-height: 1.5;
  letter-spacing: -0.015em;
  margin-top: 9px;
}
.outline-head .eyebrow {
  color: #6c7786;
  font-weight: 550;
}
.outline-list {
  flex: 1;
  overflow: auto;
  padding: 0 12px 18px;
  scrollbar-width: thin;
}
.outline-list a {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  padding: 16px 13px;
  font-size: 16px;
  font-weight: 520;
  line-height: 1.5;
  border-radius: 10px;
  transition: background 0.3s;
}
.outline-list a + a {
  margin-top: 3px;
}
.outline-list a:hover {
  background: var(--wash);
}
.outline-list a[aria-current='step'] {
  background: #e7eef5;
  color: #213e5b;
  font-weight: 650;
}
.unit-icon {
  display: grid;
  place-items: center;
  width: 27px;
  height: 27px;
  flex: none;
  background: #edf0f4;
  color: #303b4e;
  border-radius: 50%;
  font-size: 13px;
}
.outline-list .finished .unit-icon {
  background: #dde6ed;
  color: #365475;
}
.outline-list [aria-current='step'] .unit-icon {
  background: #355579;
  color: white;
}
.outline-list small {
  display: block;
  font-size: 13px;
  color: #637188;
  margin-top: 4px;
  font-weight: 450;
}
.outline-list [aria-current='step'] small {
  color: #495e76;
}
.outline-foot {
  padding: 20px 26px max(24px, env(safe-area-inset-bottom));
  border-top: 1px solid var(--edge);
  font-size: 14px;
}
.outline-foot .progress {
  margin: 12px 0;
}
.outline-foot .muted {
  font-size: 13px;
}
.add-lab {
  width: 100%;
  border: 1px dashed #a8b4c1;
  border-radius: 9px;
  padding: 12px;
  margin: 12px 0;
  color: var(--link);
  font-weight: 580;
  font-size: 14px;
}
.lesson-main {
  background: #f5f6f8;
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-gutter: stable;
}
.reader {
  width: min(100%, 1000px);
  padding: clamp(38px, 4vw, 76px) clamp(36px, 5vw, 86px) 88px;
  margin: 0 auto;
  animation: rise 0.46s var(--ease-out);
  overflow-wrap: anywhere;
}
.lesson-kicker {
  color: #59687d;
  font-size: 14px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.lesson-kicker span {
  color: #3b597a;
  display: flex;
  align-items: center;
  gap: 7px;
}
.reader h1 {
  font-size: clamp(31px, 3.2vw, 52px);
  margin: 14px 0 27px;
  letter-spacing: -0.035em;
}
.reader h2 {
  font-size: 21px;
  color: var(--ink);
  margin: 28px 0 14px;
}
.lesson-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 38px;
  border-top: 1px solid #dbe3ec;
  padding-top: 26px;
}
.lesson-actions .btn {
  border-radius: 11px;
}
.lesson-actions .soft {
  background: #e5ebf1;
  color: #395777;
}
.scrim {
  position: fixed;
  inset: 0;
  z-index: 30;
  background: #101d3570;
  animation: appear 0.3s;
}
@media (max-width: 820px) {
  .classroom {
    --outline: min(86vw, 345px);
    --learnbar: 60px;
    display: flex;
    flex-direction: column;
  }
  .learn-top {
    height: 60px;
    flex-shrink: 0;
    padding: 0 12px;
    gap: 2px;
  }
  .learn-top > .row,
  .learn-top > .row:first-child {
    gap: 1px;
  }
  .learn-top .action {
    padding: 0 8px;
    font-size: 13px;
  }
  .learn-top span:not(.art),
  .learn-top .row:last-child > a {
    display: none;
  }
  .lessons {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 35;
  }
  .outline-head {
    padding: 14px 22px 16px;
  }
  .lesson-main {
    flex: 1;
    scrollbar-gutter: auto;
  }
  .reader {
    padding: 30px 21px 65px;
  }
  .reader h1 {
    font-size: 30px;
    margin: 12px 0 20px;
  }
  .lesson-actions .btn {
    font-size: 14px;
    padding: 0 15px;
    min-height: 46px;
  }
  .lesson-actions {
    gap: 8px;
  }
  .lesson-actions .row {
    gap: 5px;
  }
}
.class-comments .comment-thread {
  margin-top: 16px;
  padding-top: 10px;
}
dialog:has(.class-comments) {
  max-width: min(95vw, 720px);
}
.class-comments h3 {
  color: var(--muted);
  font-weight: 540;
  font-size: 15px;
}
.edit-course,
.outline-foot .earned-certificate {
  margin-top: 9px;
  font-size: 13px;
}
.course-terms {
  display: flex;
  gap: 8px 19px;
  flex-wrap: wrap;
  margin: 0 0 19px;
  font-size: 13px;
  color: var(--link);
}
.course-terms span,
.finish-hint {
  display: flex;
  gap: 6px;
  align-items: center;
}
.finish-hint {
  font-size: 14px;
  color: var(--muted);
  margin-top: 32px;
  flex-wrap: wrap;
}
.finish-hint + .lesson-actions {
  margin-top: 14px;
}
@media (max-width: 560px) {
  .learn-top > .row:first-child .text-link {
    font-size: 13px;
    gap: 5px;
  }
  .learn-top .action {
    font-size: 12px;
    padding-inline: 6px;
    gap: 4px;
  }
  .learn-top .icon-btn {
    min-width: 32px;
  }
  .learn-top {
    padding-inline: 8px;
  }
  .lesson-actions {
    flex-wrap: wrap;
  }
  .lesson-actions .row {
    margin-left: auto;
  }
}
@media (max-width: 380px) {
  .learn-top .action:last-of-type .icon {
    display: none;
  }
  .learn-top > .row:first-child .text-link .icon {
    display: none;
  }
}
</style>

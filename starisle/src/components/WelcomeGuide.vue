<script setup lang="ts">
import {
  computed,
  nextTick,
  ref,
  onMounted,
  onBeforeUnmount,
  watch,
} from 'vue';
import { useRouter } from 'vue-router';
import { account, name } from '../store';
import { t } from '../locales';

const router = useRouter();
const owner = account.value;
const steps = computed(() => [
  {
    target: '.feed-head .menu-tabs',
    icon: 'compass',
    title: t('user.welcomeToStarisleName', { name: name.value }),
    copy: t('user.discoverWhatOthersAreBuildingYouFind'),
  },
  {
    target:
      '.site-rail nav a:nth-of-type(n+2):nth-of-type(-n+5),.mobile .hamburger',
    icon: 'graduation-cap',
    title: t('user.startWithACourse'),
    copy: t('user.openCoursesMenuWatchLessonAndTry'),
  },
  {
    target: '.compose-button',
    icon: 'note-pencil',
    title: t('user.shareAFirstAttempt'),
    copy: t('user.usePostShareUpdateWriteStoryOr'),
  },
  {
    target: '.status-mobile,.status-person,.status-panel .study-streak',
    icon: 'trophy',
    title: t('user.seeYourProgress'),
    copy: t('user.checkDailyQuoteAnd1ActivityPoint'),
  },
]);
const step = computed(() =>
  Math.max(0, Math.min(steps.value.length - 1, owner.guideStep || 0)),
);
const last = computed(() => step.value === steps.value.length - 1);
const current = computed(() => steps.value[step.value]);
const guide = ref<HTMLDialogElement>();
const card = ref<HTMLElement>();
const heading = ref<HTMLElement>();
const hole = ref<Record<string, string>>({});
const position = ref<Record<string, string>>({});
const measured = ref(false);
const centered = ref(false);
function close() {
  const next = owner.guideNext;
  owner.guideStep = undefined;
  owner.guideNext = undefined;
  guide.value?.close();
  if (
    next &&
    /^\/(home|courses|projects|learn|columns|write|programs|profile|members|settings|resources|points|studio)([/?]|$)/.test(
      next,
    )
  )
    void router.replace(next);
  else document.getElementById('content')?.focus({ preventScroll: true });
}
function advance() {
  if (last.value) close();
  else owner.guideStep = step.value + 1;
}
function back() {
  if (step.value) owner.guideStep = step.value - 1;
}
function measure() {
  if (!card.value || !guide.value) return;
  const w = guide.value.clientWidth,
    h = guide.value.clientHeight;
  const width = card.value.offsetWidth,
    height = card.value.offsetHeight;
  const margin = 12,
    gap = 18;
  const rects = Array.from(
    document.querySelectorAll(current.value.target),
    (e) => e.getBoundingClientRect(),
  ).filter(
    (r) =>
      r.width &&
      r.height &&
      r.right > 0 &&
      r.left < w &&
      r.top < h &&
      r.bottom > 0,
  );
  const left = Math.max(6, Math.min(...rects.map((r) => r.left)) - 7);
  const right = Math.min(w - 6, Math.max(...rects.map((r) => r.right)) + 7);
  const top = Math.max(5, Math.min(...rects.map((r) => r.top)) - 6);
  const bottom = Math.min(h - 5, Math.max(...rects.map((r) => r.bottom)) + 6);
  const canLeft = left >= width + gap + margin,
    canRight = w - right >= width + gap + margin;
  const canAbove = top >= height + gap + margin,
    canBelow = h - bottom >= height + gap + margin;
  centered.value =
    !rects.length || !(canLeft || canRight || canAbove || canBelow);
  let x = (left + right - width) / 2,
    y = (top + bottom - height) / 2;
  if (centered.value) {
    x = (w - width) / 2;
    y = (h - height) / 2;
  } else if (
    (step.value === 1 || step.value === 3) &&
    w > 900 &&
    (canLeft || canRight)
  ) {
    x = canRight ? right + gap : left - width - gap;
  } else if (canBelow) y = bottom + gap;
  else if (canAbove) y = top - height - gap;
  else x = canRight ? right + gap : left - width - gap;
  const px = (v: number) => Math.round(v) + 'px';
  hole.value = centered.value
    ? {}
    : {
        left: px(left),
        top: px(top),
        width: px(right - left),
        height: px(bottom - top),
      };
  position.value = {
    left: px(Math.max(margin, Math.min(w - width - margin, x))),
    top: px(Math.max(margin, Math.min(h - height - margin, y))),
  };
  measured.value = true;
}
function focusTitle() {
  nextTick(() => {
    measure();
    heading.value?.focus({ preventScroll: true });
  });
}
const observer = new ResizeObserver(measure);
let settle = 0;
onMounted(() => {
  window.scrollTo({ top: 0, behavior: 'instant' });
  guide.value?.showModal();
  if (card.value) observer.observe(card.value);
  if (guide.value) observer.observe(guide.value);
  window.addEventListener('resize', measure);
  window.addEventListener('scroll', measure, true);
  settle = window.setTimeout(measure, 520);
  focusTitle();
});
watch(step, focusTitle);
onBeforeUnmount(() => {
  window.clearTimeout(settle);
  window.removeEventListener('resize', measure);
  window.removeEventListener('scroll', measure, true);
  observer.disconnect();
  guide.value?.close();
});
</script>
<template>
  <Teleport to="body">
    <dialog
      class="welcome-guide"
      :class="{ measured, centered }"
      ref="guide"
      aria-labelledby="step-title"
      aria-describedby="step-body"
      @cancel.prevent="close"
      @keydown.left.prevent="back"
      @keydown.right.prevent="advance"
    >
      <div v-show="!centered" class="guide-highlight" :style="hole" aria-hidden="true" />
      <div class="guide-card" :style="position" ref="card">
        <header class="spread">
          <div class="row">
            <span class="guide-icon"><Icon :name="current.icon" /></span>
            <span>{{ t('common.welcomeTour') }} · {{ step + 1 }} / {{ steps.length }}</span>
          </div>
          <button class="guide-skip" @click="close">{{ t('user.skip') }}</button>
        </header>
        <div :key="step" class="guide-copy">
          <h2 ref="heading" tabindex="-1" id="step-title">{{ current.title }}</h2>
          <p id="step-body">{{ current.copy }}</p>
        </div>
        <footer class="spread">
          <div class="step-meter" aria-hidden="true">
            <i v-for="n in steps.length" :key="n" :class="{ done: n <= step + 1 }" />
          </div>
          <div class="row">
            <button v-if="step" class="guide-previous" @click="back">{{ t('user.back') }}</button>
            <button class="guide-next btn primary" @click="advance">
              {{
                last
                  ? owner.guideNext
                    ? t('common.continue')
                    : t('user.explore')
                  : t('user.next')
              }}<Icon :name="last ? 'check' : 'arrow-right'" />
            </button>
          </div>
        </footer>
      </div>
    </dialog>
  </Teleport>
</template>
<style scoped>
dialog.welcome-guide {
  position: fixed;
  inset: 0;
  width: 100vw;
  height: 100dvh;
  max-width: none;
  max-height: none;
  border: none;
  border-radius: 0;
  margin: 0;
  padding: 0;
  overflow: hidden;
  animation: none;
  background: transparent;
  opacity: 0;
}
dialog.welcome-guide.measured {
  opacity: 1;
  transition: opacity 0.22s;
}
dialog.welcome-guide.centered {
  background: #08162987;
}
dialog.welcome-guide::backdrop {
  background: transparent;
  backdrop-filter: none;
  animation: none;
}
.guide-highlight {
  position: absolute;
  border-radius: 13px;
  box-shadow:
    0 0 0 2px #fff,
    0 0 0 4px #7790ab,
    0 0 0 200vmax #08162987;
  transition: all 0.38s var(--ease-out);
}
.guide-card {
  position: absolute;
  display: grid;
  gap: 17px;
  width: min(360px, calc(100% - 24px));
  max-height: calc(100% - 24px);
  padding: 21px 23px 22px;
  border-radius: 17px;
  overflow: auto;
  background: white;
  box-shadow: 0 16px 60px #091b3433;
  transition:
    top 0.36s var(--ease-out),
    left 0.36s var(--ease-out);
}
.guide-card header,
.guide-skip,
.guide-previous {
  font-size: 13px;
  font-weight: 560;
  color: var(--muted);
}
.guide-skip,
.guide-previous {
  padding: 8px 4px;
}
.guide-card header .row {
  color: var(--action);
}
.guide-icon {
  display: grid;
  place-items: center;
  width: 35px;
  height: 35px;
  border-radius: 10px;
  font-size: 20px;
  background: var(--accent);
}
.guide-copy {
  min-width: 0;
  overflow-wrap: anywhere;
  animation: rise 0.36s var(--ease-out);
}
.guide-copy h2 {
  font-size: 21px;
  line-height: 1.42;
  outline: none;
}
.guide-copy p {
  line-height: 1.8;
  color: #505c6c;
  font-size: 15px;
  margin-top: 9px;
}
.guide-card footer {
  margin-top: 5px;
  flex-wrap: nowrap;
}
.guide-next {
  font-size: 14px;
  padding: 0 17px;
  min-height: 40px;
}
.step-meter {
  display: flex;
  gap: 4px;
  min-width: 0;
}
.step-meter i {
  width: 13px;
  height: 4px;
  border-radius: 4px;
  background: var(--edge);
  transition: background 0.25s;
}
.step-meter i.done {
  background: var(--link);
}
@media (max-width: 375px) {
  .guide-card {
    padding: 17px;
  }
  .guide-next {
    padding: 0 13px;
  }
  .step-meter i {
    width: 9px;
  }
  .guide-copy p {
    font-size: 14px;
  }
}
@media (max-height: 510px) {
  .guide-card {
    width: min(465px, calc(100% - 24px));
    gap: 10px;
    padding: 12px 19px;
  }
  .guide-copy p {
    font-size: 14px;
    margin-top: 5px;
  }
  .guide-copy h2 {
    font-size: 19px;
  }
  .guide-card footer {
    margin-top: 0;
  }
}
</style>

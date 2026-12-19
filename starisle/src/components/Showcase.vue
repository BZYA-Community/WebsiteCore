<script setup lang="ts">
import { ref, onBeforeUnmount, onMounted, watch, nextTick } from 'vue'
import { t, en, words as w, prefersReducedMotion, reduced } from '../state'
import RollText from './RollText.vue'
import ExploreFigure from './ExploreFigure.vue'
const props = defineProps<{ paused: boolean }>()
// These are stable entry points. The landing page works before the first course or project is published.
const steps = [
  {
    label: w('课程', 'Courses'),
    icon: 'graduation-cap',
    path: '/courses',
    more: w('浏览课程', 'Browse courses'),
    title: w('学 AI，从动手开始', 'Learn AI by doing'),
    copy: w(
      '跟着视频试一试，把思路写进笔记。遇到不懂的地方，就在这一节课的讨论区里问。',
      'Try an idea as you watch. Keep notes and ask questions in the discussion for that very lesson.',
    ),
    related: w('看学习笔记', 'Read stories'),
    target: '/columns',
  },
  {
    label: w('项目', 'Projects'),
    icon: 'stack',
    path: '/projects',
    more: w('探索项目', 'Explore projects'),
    title: w('给作品一个主页', 'A home for your work'),
    copy: w(
      '把演示、论文和 GitHub 仓库放在一起。让同伴看懂你解决了什么，也能接着你的实验往下做。',
      'Bring a demo, paper and GitHub repository together. Show what you solved and give others a way to build on it.',
    ),
    related: w('读开发手记', 'Read stories'),
    target: '/columns',
  },
  {
    label: w('活动', 'Programs'),
    icon: 'calendar-dots',
    path: '/programs',
    more: w('查看活动', 'Browse programs'),
    title: w('和同伴一起上场', 'Find your team'),
    copy: w(
      '从一次共学到一场黑客松，选好时间加入日程。和新队友一起做出原型，再把过程分享给更多人。',
      'Add a study session or hackathon to your schedule. Meet teammates, build a prototype and share what you learned.',
    ),
    related: w('看活动回顾', 'Past programs'),
    target: '/programs?time=before',
  },
]
const stage = ref<HTMLElement>()
const shell = ref<HTMLElement>()
const active = ref(0)
const enabled = ref(false)
let frame = 0
let observer: ResizeObserver
const clamp = (x: number) => Math.min(1, Math.max(x, 0))
function geometry() {
  if (!stage.value || !shell.value) return
  const pin = parseFloat(getComputedStyle(shell.value).top) || 0
  const span = stage.value.offsetHeight - shell.value.offsetHeight
  const start = stage.value.getBoundingClientRect().top + window.scrollY - pin
  return { start, span }
}
let pinnedArea: ReturnType<typeof geometry>
function activate(i: number) {
  if (active.value === i) return
  if (shell.value?.querySelector('.showcase-copy')?.contains(document.activeElement))
    shell.value.querySelectorAll<HTMLButtonElement>('.scene-switch button')[i]?.focus({ preventScroll: true })
  active.value = i
}
function track() {
  frame = 0
  if (!enabled.value || !shell.value) return
  const area = pinnedArea || (pinnedArea = geometry())
  if (!area || area.span <= 0) return
  const scroll = clamp((window.scrollY - area.start) / area.span)
  const index = Math.min(steps.length - 1, Math.floor(scroll * steps.length))
  activate(index)
  const shift = (scroll * steps.length - index - 0.5).toFixed(3)
  const stars = shell.value.querySelector<SVGGElement>('.starfield')
  if (stars && stars.style.getPropertyValue('--travel') !== shift) stars.style.setProperty('--travel', shift)
}
function update() {
  if (!frame) frame = requestAnimationFrame(track)
}
async function measure() {
  const box = shell.value
  if (!box) return
  const height = box.offsetHeight
  // On a phone, keep vertical swipes for the page and let taps choose a scene.
  enabled.value =
    !props.paused && !prefersReducedMotion() && window.innerWidth >= 700 && height + 150 < window.innerHeight
  box.style.setProperty('--pin', Math.max(94, Math.round((window.innerHeight - height + 72) / 2)) + 'px')
  if (!enabled.value) box.querySelector<SVGGElement>('.starfield')?.style.removeProperty('--travel')
  await nextTick()
  pinnedArea = enabled.value ? geometry() : undefined
  update()
}
function select(i: number, focus = false) {
  const index = (i + steps.length) % steps.length
  if (focus)
    shell.value
      ?.querySelectorAll<HTMLButtonElement>('.scene-switch button')
      [index]?.focus({ preventScroll: true })
  const area = geometry()
  if (!enabled.value || !area || area.span <= 0) {
    activate(index)
    return
  }
  // A jump between the first and last tab should not flash the intermediate visual.
  const target = area.start + ((index + 0.45) * area.span) / steps.length
  // While pinned, no element changes position. Change the visible panel on
  // click immediately, even if the next scroll tick is several frames away.
  if (
    (window.scrollY >= area.start - 1 && window.scrollY <= area.start + area.span + 1) ||
    Math.abs(active.value - index) > 1
  ) {
    window.scrollTo({ top: target, behavior: 'instant' })
    activate(index)
  } else window.scrollTo({ top: target, behavior: 'smooth' })
}
watch(() => [props.paused, en.value], measure, { flush: 'post' })
onMounted(() => {
  observer = new ResizeObserver(measure)
  if (shell.value) observer.observe(shell.value)
  const hero = stage.value?.previousElementSibling
  if (hero) observer.observe(hero)
  reduced.addEventListener('change', measure)
  window.addEventListener('resize', measure)
  window.addEventListener('scroll', update, { passive: true })
  void measure()
})
onBeforeUnmount(() => {
  observer?.disconnect()
  reduced.removeEventListener('change', measure)
  window.removeEventListener('resize', measure)
  window.removeEventListener('scroll', update)
  cancelAnimationFrame(frame)
})
</script>
<template>
  <section
    id="explore"
    class="showcase"
    ref="stage"
    :class="{ guided: enabled }"
    :aria-label="t('探索星屿', 'Explore Starisle')"
  >
    <div ref="shell" class="showcase-shell">
      <div class="showcase-surface">
        <div class="scene-switch" role="group" :aria-label="t('切换展示', 'Choose a section')">
          <button
            v-for="(step, i) of steps"
            :key="step.path"
            :aria-pressed="active === i"
            aria-controls="showcase-description"
            @click="select(i)"
            @keydown.left.prevent="select(i - 1, true)"
            @keydown.right.prevent="select(i + 1, true)"
            @keydown.home.prevent="select(0, true)"
            @keydown.end.prevent="select(steps.length - 1, true)"
          >
            <Icon :name="step.icon" /><RollText :text="t(step.label)" />
          </button>
        </div>
        <div class="showcase-copy" id="showcase-description">
          <div
            v-for="(step, i) in steps"
            :key="step.path"
            class="feature-view"
            :class="{ current: i === active }"
            :aria-hidden="i !== active"
            :inert="i !== active"
          >
            <h2>{{ t(step.title) }}</h2>
            <p>{{ t(step.copy) }}</p>
            <div class="scene-links">
              <router-link class="feature-action" :to="step.path"
                ><RollText :text="t(step.more)" /> <Icon name="arrow-right"
              /></router-link>
              <router-link :to="step.target"
                ><RollText :text="t(step.related)" /> <Icon name="arrow-up-right"
              /></router-link>
            </div>
          </div>
        </div>
        <ExploreFigure :active="active" :paused="paused" />
      </div>
    </div>
  </section>
</template>
<style scoped>
.showcase {
  position: relative;
  z-index: 1;
  width: min(86%, 1150px);
  margin: clamp(53px, 9svh, 100px) auto 0;
}
.showcase.guided::after {
  content: '';
  display: block;
  height: clamp(575px, 91svh, 980px);
}
.showcase-shell {
  position: relative;
  top: 0;
}
.guided .showcase-shell {
  position: sticky;
  top: var(--pin, 95px);
}
@media (prefers-reduced-motion: reduce) {
  .showcase.guided::after {
    display: none;
  }
  .guided .showcase-shell {
    position: relative;
    top: 0;
  }
}
.showcase-surface {
  display: grid;
  grid-template-columns: minmax(0, 0.91fr) minmax(0, 1.09fr);
  column-gap: 3%;
  grid-template-rows: auto auto;
  align-content: center;
  position: relative;
  isolation: isolate;
  padding: 18px 0;
}
.scene-switch {
  display: flex;
  align-items: center;
  align-self: end;
  gap: clamp(22px, 3vw, 44px);
  width: fit-content;
  max-width: 100%;
  border-bottom: 1px solid #b6c9e33b;
}
.scene-switch button,
.scene-links,
.scene-links a {
  display: flex;
  align-items: center;
  gap: 9px;
}
.scene-switch button {
  color: #a7bad1;
  font-size: clamp(15px, 1.32vw, 18px);
  font-weight: 560;
  min-height: 51px;
  position: relative;
}
.scene-switch .icon {
  font-size: 19px;
}
.scene-switch button::after {
  content: '';
  position: absolute;
  bottom: -1px;
  left: 0;
  right: 0;
  height: 2px;
  background: #f2ca91;
  transform: scaleX(0);
  transition: transform 0.4s var(--ease-out);
}
.scene-switch button:is(:hover, [aria-pressed='true']) {
  color: #fff;
}
.scene-switch button[aria-pressed='true']::after {
  transform: scaleX(1);
}
.showcase-copy {
  display: grid;
  align-self: start;
  align-items: start;
  grid-template-columns: minmax(0, 1fr);
  margin-top: 35px;
}
.feature-view {
  grid-area: 1 / 1;
  opacity: 0;
  visibility: hidden;
  transform: translateY(-10px);
  transition:
    opacity 0.16s,
    transform 0.24s,
    visibility 0s 0.2s;
}
.feature-view.current {
  opacity: 1;
  visibility: visible;
  transform: none;
  transition:
    opacity 0.42s 0.12s,
    transform 0.58s var(--ease-out) 0.09s;
}
.feature-view h2 {
  font-size: clamp(34px, 3.8vw, 56px);
  line-height: 1.28;
  letter-spacing: -0.035em;
  font-weight: 670;
  text-wrap: balance;
}
.feature-view p {
  max-width: 28em;
  margin: 18px 0 25px;
  line-height: 1.95;
  color: #bfcee3;
  font-size: clamp(15px, 1.28vw, 18px);
}
.scene-links {
  gap: clamp(18px, 2.4vw, 32px);
  flex-wrap: wrap;
  font-size: 15px;
  font-weight: 590;
}
.scene-links a {
  color: #d7e5f5;
  min-height: 44px;
}
.scene-links .feature-action {
  color: #f5cd98;
}
.scene-links .icon {
  transition: translate 0.25s var(--ease-out);
}
.scene-links a:hover .icon {
  translate: 4px -2px;
}
.scene-links .feature-action:hover .icon {
  translate: 4px 0;
}
.showcase-surface :deep(.explore-figure) {
  grid-column: 2;
  grid-row: 1/3;
  align-self: center;
}
html[lang='en'] .feature-view h2 {
  letter-spacing: -0.046em;
}
:global(.landing.paused .showcase *) {
  transition: none !important;
}
@media (max-width: 960px) {
  .showcase {
    width: 90%;
  }
  .scene-switch {
    gap: 20px;
  }
  .scene-switch button {
    font-size: 14px;
  }
  .showcase-copy {
    margin-top: 25px;
  }
}
@media (max-width: 760px) {
  .showcase {
    width: min(89%, 530px);
    margin-top: 47px;
  }
  .showcase-surface {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0;
  }
  .scene-switch {
    position: relative;
    z-index: 1;
    align-self: center;
    justify-content: center;
    gap: clamp(19px, 6vw, 38px);
  }
  .scene-switch button {
    min-height: 44px;
    gap: 5px;
  }
  .scene-switch .icon {
    font-size: 16px;
  }
  .showcase-surface :deep(.explore-figure) {
    order: 1;
    width: min(100%, 48svh, 430px);
    margin: 12px auto 31px;
  }
  .showcase-copy {
    order: 2;
    align-self: stretch;
    text-align: center;
    margin-top: 7px;
  }
  .feature-view h2 {
    font-size: clamp(27px, 7.2vw, 36px);
  }
  .feature-view p {
    font-size: 14px;
    margin: 13px auto;
    line-height: 1.8;
  }
  .scene-links {
    justify-content: center;
    font-size: 14px;
  }
}
@media (max-width: 380px) {
  .scene-switch .icon {
    display: none;
  }
  .scene-links {
    gap: 13px;
  }
}
</style>

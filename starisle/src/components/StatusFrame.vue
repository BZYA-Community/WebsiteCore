<script setup lang="ts">
import { nextTick, ref, watch } from 'vue';
import { prefersReducedMotion } from '../store';
import { t } from '../locales';
const expanded = ref(false);
const showMore = ref(false);
const props = defineProps<{ full?: boolean }>();
const panel = ref<HTMLElement>();
// Animate the same three groups into the wider dashboard without stretching the text.
watch(
  () => props.full,
  async (full) => {
    const el = panel.value;
    if (!el || prefersReducedMotion() || typeof el.animate !== 'function')
      return;
    const groups = Array.from(
      el.querySelectorAll<HTMLElement>('.status-section'),
    );
    for (const node of [el, ...groups])
      node.getAnimations().forEach((a) => a.cancel());
    const before = el.getBoundingClientRect();
    await nextTick();
    if (props.full !== full || !el.isConnected) return;
    const after = el.getBoundingClientRect();
    if (!after.width) return;
    const slide =
      full && before.width ? Math.max(0, after.width - before.width) : 0;
    const ease = 'cubic-bezier(.18,.75,.22,1)';
    if (slide > 0) {
      el.animate(
        [
          { clipPath: 'inset(0 0 0 ' + slide + 'px round 15px)' },
          { clipPath: 'inset(0 round 15px)' },
        ],
        { duration: 460, easing: ease },
      );
    }
    groups.forEach((group, i) => {
      const offset = slide
        ? Math.max(0, before.left - group.getBoundingClientRect().left)
        : 0;
      group.animate(
        [
          {
            transform: 'translate(' + offset + 'px,' + (slide ? 0 : 9) + 'px)',
            opacity: full && i === 0 ? 1 : 0,
          },
          { transform: 'translate(0,0)', opacity: 1 },
        ],
        {
          duration: full ? 460 : 260,
          delay: full ? i * 42 : 0,
          easing: ease,
          fill: 'backwards',
        },
      );
    });
  },
);
</script>
<template>
  <aside
    class="status-rail"
    :class="{ expanded: expanded || full, wide: full, 'show-more': showMore }"
    :aria-label="t('home.myStatus')"
  >
    <div v-if="!full" class="status-mobile">
      <slot v-if="!expanded" name="mobile" />
      <button class="text-link" :aria-expanded="expanded" @click="expanded = !expanded">
        {{ t('home.myStatus') }}<Icon :name="expanded ? 'caret-up' : 'caret-down'" />
      </button>
    </div>
    <div class="status-panel" ref="panel">
      <div class="status-section status-overview">
        <slot name="overview" />
        <button
          v-if="full"
          class="text-link more-status"
          :aria-expanded="showMore"
          @click="showMore = !showMore"
        >
          {{ t('home.learningSchedule') }}<Icon :name="showMore ? 'caret-up' : 'caret-down'" />
        </button>
      </div>
      <div class="status-section status-learning">
        <slot name="study" />
      </div>
      <div class="status-section status-schedule">
        <slot name="schedule" />
      </div>
    </div>
  </aside>
</template>
<style>
.status-rail .my-status {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.55;
  overflow-wrap: anywhere;
  margin-top: 6px;
}
.status-rail {
  position: sticky;
  top: 96px;
  align-self: start;
  grid-column: 2;
  grid-row: 1;
  max-height: calc(100dvh - 110px);
  overflow-y: auto;
  scrollbar-width: thin;
}
.status-mobile {
  display: none;
}
.status-panel {
  padding: 4px 2px 6px clamp(17px, 1.8vw, 32px);
  border-left: 1px solid var(--edge);
}
.status-overview:has(.status-person:only-child) {
  margin-bottom: 18px;
}
.status-person > div {
  min-width: 0;
  overflow-wrap: anywhere;
}
.status-person {
  display: flex;
  align-items: center;
  gap: 10px;
  --face: 42px;
}
.status-person > div {
  display: grid;
  gap: 0;
  font-size: 15px;
}
.status-person > div a {
  display: inline-flex;
  gap: 4px;
  align-items: center;
}
.status-balance {
  margin-left: auto;
  text-align: right;
  display: grid;
  line-height: 1.38;
}
.status-balance strong {
  font-size: 20px;
  letter-spacing: -0.03em;
  font-weight: 650;
}
.status-balance span {
  font-size: 12px;
  color: var(--muted);
}
.status-person a:hover,
.resume:hover strong,
.quick-access a:hover {
  color: var(--link);
}
.status-panel .study-streak {
  padding: 14px 0 19px;
  margin: 0;
  border: 0;
}
.status-panel .study-streak .streak-caption {
  font-size: 14px;
}
.status-panel .streak-week {
  max-width: none;
  margin-top: 12px;
}
.status-panel .streak-week > span {
  width: 23px;
  height: 23px;
  font-size: 11px;
}
.my-trophy,
.side-caption,
.quick-access a {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 13px;
  color: var(--muted);
  font-weight: 510;
}
.my-trophy {
  color: #925924;
  padding-bottom: 18px;
}
.my-trophy .icon:last-child {
  margin-left: auto;
  font-size: 12px;
}
.status-panel .continue-wrap,
.my-agenda,
.status-panel .quick-access {
  border-top: 1px solid var(--edge);
  padding: 19px 0;
}
.status-panel .resume {
  display: grid;
  gap: 9px;
  margin-top: 11px;
}
.status-panel .resume strong {
  font-size: 15px;
  line-height: 1.6;
  font-weight: 590;
}
.status-panel .resume span {
  font-size: 13px;
  color: var(--link);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 9px;
}
.status-panel .resume span .icon {
  transition: translate 0.3s var(--ease-out);
}
.status-panel .resume:hover span .icon {
  translate: 2px 0;
}
.resume-progress {
  font-size: 14px;
  color: var(--muted);
}
.resume-progress .progress {
  height: 5px;
  flex: 1;
}
.status-panel .quick-access {
  display: flex;
  align-items: center;
  gap: 12px 20px;
  flex-wrap: wrap;
}
.status-panel .quick-access a {
  font-size: 14px;
}
@media (max-width: 1050px) {
  .status-panel .streak-week > span {
    width: 20px;
    height: 20px;
    font-size: 10px;
  }
  .status-panel .quick-access {
    gap: 10px;
  }
  .status-panel .quick-access a {
    font-size: 13px;
  }
}
@media (max-width: 900px) {
  .status-rail {
    position: static;
    grid-column: 1;
    max-height: none;
    overflow: visible;
  }
  .status-mobile {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 2px 0 12px;
  }
  .status-mobile .text-link {
    font-size: 13px;
  }
  .status-mobile > button {
    margin-left: auto;
  }
  .status-panel {
    display: none;
    border: none;
    padding: 0 0 4px;
    gap: 12px 26px;
  }
  .expanded .status-panel {
    display: grid;
  }
  .status-panel .study-streak {
    padding: 0 0 10px;
  }
  .status-panel .quick-access,
  .status-panel .continue-wrap,
  .my-agenda {
    padding: 13px 0;
  }
}
.status-section {
  min-width: 0;
}
.status-section:empty {
  display: none;
}
.status-rail.wide {
  position: static;
  max-height: none;
  overflow: visible;
  margin: 3px 0 20px;
}
.status-rail.wide .status-panel {
  display: grid;
  background: linear-gradient(108deg, #f5f8fb, #fafbfc 68%);
  padding: 24px clamp(20px, 2.25vw, 34px);
  grid-template-columns: 1fr 1fr 1fr;
  gap: 0;
  border: 1px solid var(--edge);
  border-radius: 16px;
}
.wide .status-section {
  padding-inline: clamp(18px, 2vw, 30px);
}
.wide .status-section:first-child {
  padding-left: 0;
}
.wide .status-section:last-child {
  padding-right: 0;
}
.wide .status-section + .status-section {
  border-left: 1px solid var(--edge);
}
.wide .status-panel .continue-wrap,
.wide .status-panel .my-agenda {
  border: none;
  padding: 2px 0 0;
}
.wide .status-panel .continue-wrap {
  padding-bottom: 18px;
}
.wide .status-panel .quick-access {
  padding: 16px 0 0;
}
.wide .to-drafts,
.wide .program-link {
  font-size: 13px;
}
.wide .program-link {
  margin-top: 15px;
}
.wide .status-panel .streak-week {
  max-width: 300px;
}
.wide .status-panel .study-streak {
  padding-bottom: 14px;
}
@media (max-width: 900px) {
  .wide .status-panel .study-streak,
  .status-panel .daily-inline {
    padding-top: 12px;
  }
  .status-rail.wide .status-panel {
    grid-template-columns: 1fr 1fr;
    row-gap: 18px;
  }
  .wide .status-section:nth-child(2) {
    padding-right: 0;
  }
  .wide .status-section.status-schedule {
    border-left: 0;
    border-top: 1px solid var(--edge);
    padding: 14px 0 0;
    grid-column: 1/-1;
  }
  .status-schedule .my-agenda {
    padding-bottom: 8px;
  }
  .status-panel .streak-week {
    max-width: 280px;
  }
}
@media (max-width: 600px) {
  .status-rail.wide {
    margin: 6px 0;
  }
  .status-rail.wide .status-panel {
    grid-template-columns: 1fr;
    padding: 18px;
    row-gap: 14px;
  }
  .wide .status-section {
    padding: 0;
  }
  .wide .status-section + .status-section {
    border-left: 0;
    border-top: 1px solid var(--edge);
    padding: 14px 0 0;
  }
  .wide .status-panel .continue-wrap {
    padding-bottom: 10px;
  }
  .wide .status-panel .quick-access {
    padding: 4px 0 0;
    border: 0;
  }
}
.more-status {
  display: none;
}
@media (max-width: 600px) {
  .wide .status-overview {
    display: flow-root;
  }
  .more-status {
    display: inline-flex;
    float: right;
    font-size: 13px;
  }
  .wide:not(.show-more) .status-learning,
  .wide:not(.show-more) .status-schedule {
    display: none;
  }
  .wide.show-more .status-learning,
  .wide.show-more .status-schedule {
    animation: rise 0.35s var(--ease-out);
  }
}
</style>

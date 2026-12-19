<script setup lang="ts">
import { t } from '../state'
import type { Story } from '../data/stories'
defineProps<{ article: Story }>()
</script>
<template>
  <div class="headline" :class="'head-' + article.id" aria-hidden="true">
    <span class="headline-label"
      ><Icon name="newspaper" /> STARISLE <b>/</b> {{ article.date.slice(0, 4) }}</span
    >
    <div v-if="article.id === 'readme'" class="code-poster">
      <div><span># </span>README<span>.md</span></div>
      <i /><i /><i />
    </div>
    <div v-else-if="article.id === 'robotics'" class="code-poster">
      <div>ROS <span>2</span></div>
      <small>{{ t('仿真 → 真机', 'SIM → REAL') }}</small>
    </div>
    <div v-else class="code-poster">
      <div>AI <span>↗</span></div>
      <small>{{ t('学习路线图', 'ROADMAP') }}</small>
    </div>
    <div class="headline-lines"><i v-for="n in 16" :key="n" :style="{ '--n': n }" /></div>
  </div>
</template>
<style>
.headline {
  position: relative;
  overflow: hidden;
  isolation: isolate;
  aspect-ratio: 1.97;
  background: #e7edf2;
  color: #304761;
  border-radius: 14px;
  container-type: inline-size;
  font-family: var(--font);
}
.headline-label {
  position: absolute;
  left: 7%;
  top: 13%;
  font-weight: 670;
  display: flex;
  gap: 8px;
  align-items: center;
  font-size: 3.15cqw;
  letter-spacing: 0.07em;
}
.headline-label b {
  opacity: 0.4;
}
.headline .code-poster {
  position: absolute;
  left: 7%;
  bottom: 12%;
  font-size: 11cqw;
  line-height: 1.15;
  font-weight: 740;
  letter-spacing: -0.05em;
}
.headline .code-poster small {
  font-size: 5cqw;
  display: block;
  letter-spacing: 0.04em;
  margin-top: 1cqw;
}
.headline .code-poster span {
  color: #496483;
}
.headline-lines {
  position: absolute;
  inset: 0;
  z-index: -1;
  transition: transform 0.85s var(--ease-out);
}
.headline-lines i {
  position: absolute;
  width: 70%;
  aspect-ratio: 1.25;
  border-radius: 50%;
  border: 1px solid currentColor;
  opacity: 0.32;
  left: calc(49% + var(--n) * 1.8%);
  bottom: calc(-50% + var(--n) * 3%);
  transform: rotate(calc(var(--n) * 5deg));
}
a:hover .headline-lines {
  transform: rotate(6deg) scale(1.09);
}
.head-readme {
  background: #23364a;
  color: white;
}
.head-readme .code-poster {
  font-size: 8cqw;
  font-family: var(--font-mono);
  bottom: 13%;
}
.head-readme .code-poster span {
  color: #f2d0a6;
}
.head-readme .code-poster i {
  display: block;
  width: 35%;
  height: 1.1cqw;
  margin: 1.65cqw 0;
  background: #6d95aa94;
}
.head-readme .code-poster i:nth-child(3) {
  width: 49%;
}
.head-readme .code-poster i:nth-child(4) {
  width: 24%;
}
.head-readme .headline-lines {
  color: #a5e4fd;
  left: 30%;
}
.head-robotics {
  background: #e8ebef;
  color: #2c405b;
}
.head-robotics .headline-lines i {
  border-radius: 12%;
}
.head-robotics .code-poster span {
  color: #496585;
}
</style>

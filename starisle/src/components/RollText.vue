<script setup lang="ts">
defineProps<{ text: string }>();
</script>
<template>
  <span class="roll"
    ><span class="roll-track"
      ><span class="roll-face">{{ text }}</span
      ><i aria-hidden="true" :data-text="text" /></span
  ></span>
</template>
<style>
.roll {
  display: inline-block;
  vertical-align: middle;
  overflow: clip;
  line-height: 1.55;
  text-align: inherit;
  white-space: nowrap;
}
.roll-track,
.roll-face,
.roll-track i {
  display: block;
}
.roll-track {
  position: relative;
  transform-style: preserve-3d;
}
.roll-face {
  transform-origin: 50% 100%;
}
.roll-track i {
  position: absolute;
  inset: 100% 0 auto;
  font-style: normal;
  transform-origin: 50% 0;
  transform: perspective(180px) rotateX(-68deg);
  opacity: 0;
}
.roll-track i::after {
  content: attr(data-text);
}
@media (prefers-reduced-motion: no-preference) and (hover: hover) {
  html:not(.quiet) body:not(:has(.landing.paused)) :is(a, button) .roll-track {
    transition: transform 0.46s var(--ease-out);
  }
  html:not(.quiet) body:not(:has(.landing.paused)) :is(a, button) :is(.roll-face, .roll-track i) {
    transition:
      opacity 0.32s,
      transform 0.46s var(--ease-out);
  }
  html:not(.quiet) body:not(:has(.landing.paused)) :is(a, button):is(:hover, :focus-visible) .roll-track {
    transform: translate3d(0, -100%, 0);
  }
  html:not(.quiet) body:not(:has(.landing.paused)) :is(a, button):is(:hover, :focus-visible) .roll-face {
    transform: perspective(180px) rotateX(68deg);
    opacity: 0;
  }
  html:not(.quiet) body:not(:has(.landing.paused)) :is(a, button):is(:hover, :focus-visible) .roll-track i {
    transform: perspective(180px) rotateX(0);
    opacity: 1;
  }
}
</style>

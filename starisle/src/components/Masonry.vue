<script setup lang="ts">
import { ref, onBeforeUnmount, onMounted, onUpdated } from 'vue';
const grid = ref<HTMLDivElement>();
// Preserve source/keyboard order. Each grid item spans its own measured height plus the gutter.
const observed = new Set<HTMLElement>();
function fit(element: HTMLElement, height: number) {
  const gap = parseFloat(getComputedStyle(element).paddingBottom);
  const span = Math.ceil((height + gap) / 3);
  const rows = 'span ' + span;
  if (element.style.gridRowEnd !== rows) element.style.gridRowEnd = rows;
}
const ro = new ResizeObserver((changes) => {
  for (const { target, contentRect } of changes)
    fit(target as HTMLElement, contentRect.height);
});
function sync() {
  if (!grid.value) return;
  for (const el of observed)
    if (el.parentElement !== grid.value) {
      ro.unobserve(el);
      observed.delete(el);
    }
  const additions = Array.from(grid.value.children).filter(
    (el) => !observed.has(el as HTMLElement),
  ) as HTMLElement[];
  const heights = additions.map(
    (el) => el.offsetHeight - parseFloat(getComputedStyle(el).paddingBottom),
  );
  additions.forEach((el, i) => {
    fit(el, heights[i]);
    ro.observe(el);
    observed.add(el);
  });
}
onMounted(sync);
onUpdated(sync);
onBeforeUnmount(() => {
  ro.disconnect();
  observed.clear();
});
</script>
<template>
  <div ref="grid" class="masonry"><slot /></div>
</template>
<style>
.masonry {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  grid-auto-rows: 3px;
  column-gap: clamp(16px, 1.5vw, 24px);
  align-items: start;
}
.masonry > * {
  min-width: 0;
  grid-row-end: span 104;
  padding-bottom: 23px;
}
@container feed (max-width: 1070px) {
  .masonry {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@container feed (max-width: 738px) {
  .masonry {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    column-gap: 17px;
  }
}
@container feed (max-width: 500px) {
  .masonry {
    column-gap: 11px;
  }
  .masonry > * {
    padding-bottom: 14px;
  }
}
@container feed (max-width: 323px) {
  .masonry {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

import { nextTick, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue';

/**
 * The plane behind the current row of a list; it travels when the choice changes.
 * The current row carries `aria-current`; `root` must be its positioned ancestor.
 */
export function useWaterline(root: Ref<HTMLElement | null>, current: () => unknown) {
  const line = ref<Record<string, string>>({ opacity: '0' });
  let sized: ResizeObserver | undefined;
  let placed = false;
  function place() {
    const row = root.value?.querySelector<HTMLElement>('[aria-current]');
    if (!row?.offsetWidth) { line.value = { ...line.value, opacity: '0' }; return; }
    line.value = {
      opacity: '1', height: `${row.offsetHeight}px`, transform: `translateY(${row.offsetTop}px)`,
      ...(placed ? {} : { transition: 'none' }),
    };
    placed = true;
  }
  watch(current, () => nextTick(place), { deep: true });
  onMounted(() => {
    place();
    sized = new ResizeObserver(place);
    if (root.value) sized.observe(root.value);
  });
  onBeforeUnmount(() => sized?.disconnect());
  return line;
}

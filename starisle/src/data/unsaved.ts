import { onBeforeUnmount, watch } from 'vue';

// Router guards cover in-app navigation. Prompt on closing or reloading a tab only while edits can be lost.
export function warnOnUnload(hasEdits: () => boolean) {
  const warn = (event: BeforeUnloadEvent) => {
    event.preventDefault();
    event.returnValue = true;
  };
  function remove() {
    window.removeEventListener('beforeunload', warn);
  }
  watch(
    hasEdits,
    (active) => {
      if (active) window.addEventListener('beforeunload', warn);
      else remove();
    },
    { immediate: true },
  );
  onBeforeUnmount(remove);
}

<!--
  Pull-down menu. Default slot is the trigger (one focusable element).
  Until a menu is first used only the trigger exists: there is one on every post.
-->
<script lang="ts">
import { cloneVNode, defineAsyncComponent, defineComponent, h, ref, type PropType } from 'vue';
import type { MenuOption } from './types';

const load = () => import('./SMenuPanel.vue');
const Panel = defineAsyncComponent(load);

export default defineComponent({
  name: 'SMenu',
  props: {
    options: { type: Array as PropType<MenuOption[]>, required: true },
    align: { type: String as PropType<'start' | 'center' | 'end'>, default: 'end' },
    title: { type: String, default: '' },
    disabled: Boolean,
  },
  emits: { select: (_key: string) => true },
  setup(props, { slots, emit }) {
    const used = ref(false);
    const warm = () => { void load(); };
    const start = async (event: Event) => {
      event.stopPropagation();
      if (props.disabled) return;
      await load();
      used.value = true;
    };
    return () => {
      if (used.value) return h(Panel, { ...props, onSelect: (key: string) => emit('select', key) }, slots);
      const trigger = slots.default?.({ open: false }).find((node) => typeof node.type !== 'symbol');
      return trigger && cloneVNode(trigger, { 'aria-haspopup': 'menu', 'aria-expanded': false, onClick: start, onPointerenter: warm, onFocus: warm });
    };
  },
});
</script>

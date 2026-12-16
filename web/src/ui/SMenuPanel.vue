<!-- The menu itself; SMenu swaps it in the first time a menu is used. Opens as soon as it is mounted. -->
<template>
  <DropdownMenuRoot v-model:open="open" :modal="false">
    <DropdownMenuTrigger as-child :disabled="disabled" @click.stop><slot :open="open" /></DropdownMenuTrigger>
    <DropdownMenuPortal>
      <DropdownMenuContent class="s-menu glass" :align="align" :side-offset="8" :collision-padding="12" @click.stop>
        <p v-if="title" class="s-menu-title">{{ title }}</p>
        <template v-for="option in options" :key="option.key">
          <DropdownMenuSeparator v-if="option.type === 'divider'" class="s-menu-line" />
          <DropdownMenuItem v-else class="s-menu-item" :class="{ 'is-danger': option.danger }" :disabled="option.disabled" :text-value="option.label" @select="emit('select', option.key)">
            <span class="s-menu-label">{{ option.label }}</span><i-ph-check-bold v-if="option.checked" /><component :is="option.icon" v-else-if="option.icon" />
          </DropdownMenuItem>
        </template>
      </DropdownMenuContent>
    </DropdownMenuPortal>
  </DropdownMenuRoot>
</template>
<script setup lang="ts">
import { DropdownMenuContent, DropdownMenuItem, DropdownMenuPortal, DropdownMenuRoot, DropdownMenuSeparator, DropdownMenuTrigger } from 'reka-ui';
import { onMounted, ref } from 'vue';
import type { MenuOption } from './types';
withDefaults(defineProps<{ options: MenuOption[]; align?: 'start' | 'center' | 'end'; title?: string; disabled?: boolean }>(), { align: 'end', title: '' });
const emit = defineEmits<{ select: [key: string] }>();
const open = ref(false);
onMounted(() => { open.value = true; });
</script>

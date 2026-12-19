<script setup lang="ts">
import { computed } from 'vue';
import Badge from '../components/Badge.vue';
import { user } from '../data/catalog';
import type { PublicUser } from './client';
const props = defineProps<{ author: PublicUser; stamp?: string }>();
const person = computed(() => user(props.author));
</script>
<template>
  <div class="byline">
    <PersonLink :id="person.id"
      ><Art set="people" :index="person.avatar" :label="person.name" /><strong class="truncate">{{
        person.name
      }}</strong
      ><Badge :badge="person.badge"
    /></PersonLink>
    <template v-if="stamp"
      ><i class="dot" /><time>{{ stamp }}</time></template
    >
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { Target } from './comments';
import { feedItem } from './publications';
import { t } from '../locales';
import type { FeedItem } from '../data/feed';
import CommentThread from '../components/CommentThread.vue';
const props = defineProps<{ item: Target }>();
const entry = computed<FeedItem>(() =>
  props.item.kind === 'course'
    ? {
        key: 'course/' + props.item.id,
        kind: 'course',
        label: t('common.course'),
        title: '',
        body: '',
        date: '',
        created: 0,
        person: { id: 0, name: '', avatar: '', badge: '' },
        images: [],
        tags: [],
        likes: 0,
        comments: 0,
        courseId: props.item.id,
      }
    : feedItem(props.item),
);
</script>
<template><CommentThread :key="entry.key" :item="entry" :target="item" /></template>

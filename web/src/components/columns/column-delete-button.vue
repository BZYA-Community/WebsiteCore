<template>
  <SButton v-if="!bare" size="sm" variant="plain" tone="danger" :loading="deleting" @click="open">{{ t('columns.delete') }}</SButton>
  <SSheet v-model:show="show" :title="requiresReason ? t('columns.deleteAndReturn') : t('columns.confirmDeleteTitle', { title: item.title })" :width="460" :mask-closable="!deleting">
    <div class="column-delete">
      <p>{{ requiresReason ? t('columns.deleteReturnHint') : t(item.kind === 'article' ? 'columns.confirmDeleteArticle' : 'columns.confirmDeleteCollection') }}</p>
      <SInput v-if="requiresReason" v-model:value="reason" type="textarea" :maxlength="255" show-count :disabled="deleting" :placeholder="t('columns.deleteReasonPlaceholder')" :aria-label="t('columns.deleteReason')" />
    </div>
    <template #footer>
      <SButton :disabled="deleting" @click="show = false">{{ t('common.cancel') }}</SButton>
      <SButton variant="prominent" tone="danger" :loading="deleting" :disabled="requiresReason && !reason.trim()" @click="remove">{{ requiresReason ? t('columns.deleteAndReturn') : t('columns.delete') }}</SButton>
    </template>
  </SSheet>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreUser } from '@/store/user';
import { columnAction, type ColumnItem } from '@/api/columns';
const props = defineProps<{ item: Pick<ColumnItem, 'id' | 'kind' | 'user_id' | 'title'>; /** no button of its own; the parent calls open() */ bare?: boolean }>();
const emit = defineEmits<{ deleted: [] }>();
const { t } = useI18n();
const user = useStoreUser();
const requiresReason = computed(() => props.item.kind === 'article' && props.item.user_id !== user.userInfo.id);
const show = ref(false), reason = ref(''), deleting = ref(false);
function open() {
  reason.value = '';
  show.value = true;
}
async function remove() {
  if (deleting.value || (requiresReason.value && !reason.value.trim())) return false;
  deleting.value = true;
  try {
    await columnAction(props.item.id, 'delete', requiresReason.value ? reason.value.trim() : '');
    show.value = false;
    emit('deleted');
    return true;
  } catch {
    return false;
  } finally {
    deleting.value = false;
  }
}
defineExpose({ open });
</script>
<style>.column-delete { display: grid; gap: 14px; color: var(--label-2); font: var(--text-callout); }</style>

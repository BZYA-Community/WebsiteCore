<template>
  <SPage class="columns-page col-returned" back :back-to="backTo" :back-label="t('columns.back')" :title="item?.title || ''">
    <div v-if="loading" class="col-wait" aria-busy="true"><SSkeleton width="70%" :height="84" /><SSkeleton :height="220" /><SSkeleton v-for="n in 5" :key="n" :width="`${100 - n * 7}%`" /></div>
    <SEmpty v-else-if="error" :title="t('columns.listFailedTitle')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
    <article v-else-if="item" class="returned-column">
      <section class="return-plane">
        <div class="return-why"><h2>{{ t('columns.returnedTitle') }}</h2><span>{{ t('columns.deletedAt') }} {{ formatPrettyTime(item.admin_deleted_on || 0) }}</span></div>
        <div class="return-said">
          <p class="return-reason"><small>{{ t('columns.deleteReason') }}</small>{{ item.admin_delete_reason }}</p>
          <p>{{ t('columns.returnNotice') }}</p>
          <div class="return-actions">
            <SButton v-if="user.hasPermission('column.publish')" size="lg" variant="prominent" @click="recreate">{{ t('columns.recreate') }}</SButton>
            <SButton size="lg" @click="copy"><template #icon><i-ph-copy /></template>{{ t('columns.copyMarkdown') }}</SButton>
            <SButton size="lg" @click="download"><template #icon><i-ph-download-simple /></template>{{ t('columns.downloadMarkdown') }}</SButton>
          </div>
        </div>
      </section>
      <div class="return-body col-body"><column-content :body="item.body" :attachments="item.attachments" :column-id="item.id" returned /></div>
    </article>
  </SPage>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter, type RouteLocationRaw } from 'vue-router';
import { useStoreUser } from '@/store/user';
import { getReturnedColumn, type ColumnItem } from '@/api/columns';
import { formatPrettyTime } from '@/utils/formatTime';
import ColumnContent from './column-content.vue';
const props = defineProps<{ id: number; backTo?: RouteLocationRaw }>();
const { t } = useI18n(), router = useRouter(), user = useStoreUser();
const item = ref<ColumnItem>(), loading = ref(true), error = ref(false);
let requestId = 0;
async function load() {
  const current = ++requestId;
  loading.value = true;
  error.value = false;
  try {
    const result = await getReturnedColumn(props.id);
    if (current === requestId) item.value = result.item;
  } catch {
    if (current === requestId) error.value = true;
  } finally {
    if (current === requestId) loading.value = false;
  }
}
async function copy() {
  try {
    await navigator.clipboard.writeText(item.value?.body || '');
    window.$message.success(t('columns.markdownCopied'));
  } catch {
    window.$message.info(t('columns.downloadMarkdown'));
  }
}
function download() {
  if (!item.value) return;
  const url = URL.createObjectURL(new Blob([item.value.body], { type: 'text/markdown;charset=utf-8' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = (item.value.title.replace(/[\\/:*?"<>|]/g, '_') || 'article') + '.md';
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
function recreate() {
  router.push({ name: 'columns', query: { view: 'edit', kind: 'article', source: props.id, draft: crypto.randomUUID() } });
}
onMounted(load);
onBeforeUnmount(() => { requestId++; });
</script>
<style>
.return-plane { display: grid; gap: 28px clamp(24px, 4vw, 64px); margin: 0 calc(50% - 50vw); padding: clamp(28px, 4vw, 64px) calc(50vw - 50%); background: var(--accent); grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); } .return-why { display: grid; align-content: start; gap: 6px; } .return-why h2 { font: var(--text-headline); font-size: 1.0625rem; }
.return-said { display: grid; gap: 20px; grid-template-columns: minmax(0, 1fr); } .return-said > p { max-width: 38em; } .return-said > .return-reason { max-width: none; font: 700 clamp(1.375rem, 1.1rem + 0.8vw, 1.75rem) / 1.4 var(--font-display); letter-spacing: -0.03em; white-space: pre-wrap; overflow-wrap: anywhere; } .return-reason small { display: block; margin-bottom: 10px; font: 600 1rem / 1.5 var(--font); letter-spacing: 0; } .return-actions { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 12px; } .return-actions .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
.return-body { max-width: var(--reading-max); margin: clamp(48px, 6vw, 96px) auto 0; }
@media (max-width: 821px) { .return-plane { grid-template-columns: minmax(0, 1fr); } }
</style>

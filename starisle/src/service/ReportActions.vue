<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { can, api, me, signed, problem } from './client';
import { deleteOwn, reasons, reportType, reportEvent } from './reporting';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
const props = defineProps<{
  kind: string;
  target: number;
  author: number;
  postId?: number;
  pending?: boolean;
  compact?: boolean;
  back?: string;
}>();
const emit = defineEmits<{ removed: [] }>();
const router = useRouter();
const own = computed(() => signed.value && me.value.id === props.author);
const mode = ref<'report' | 'remove' | 'delete'>(),
  category = ref(''),
  details = ref(''),
  busy = ref(false),
  error = ref(''),
  version = ref(''),
  excerpt = ref('');
const name = computed(() => reportType(props.kind));
function close() {
  if (!busy.value) mode.value = undefined;
}
async function open(m: 'report' | 'remove' | 'delete') {
  if (busy.value) return;
  category.value =
    details.value =
    error.value =
    version.value =
    excerpt.value =
      '';
  mode.value = m;
  if (m !== 'remove') return;
  busy.value = true;
  try {
    const info = await api<{ version: string; excerpt: string }>(
      'admin/community/report',
      { action: 'inspect', kind: props.kind, target_id: props.target },
    );
    version.value = info.version;
    excerpt.value = info.excerpt;
  } catch (e) {
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
async function submit() {
  if (busy.value) return;
  const selfDelete = mode.value === 'delete';
  if (!mode.value || (selfDelete && !own.value)) return;
  const remove = selfDelete || mode.value === 'remove';
  const common = { kind: props.kind, target_id: props.target };
  busy.value = true;
  error.value = '';
  try {
    if (remove) {
      if (selfDelete) {
        await deleteOwn(props.kind, props.target, props.postId);
      } else {
        await api('admin/community/report', {
          ...common,
          action: 'remove',
          version: version.value,
          resolution: details.value.trim(),
        });
      }
      emit('removed');
      window.dispatchEvent(new CustomEvent(reportEvent, { detail: common }));
      if (props.back) await router.replace(props.back);
    } else {
      await api('community/report', {
        ...common,
        category: category.value,
        details: details.value.trim(),
      });
    }
    mode.value = undefined;
    notify(
      selfDelete
        ? t('adminAudit.removed')
        : remove
          ? t('adminAudit.removedAndLogged')
          : t('adminAudit.sentForHumanReview'),
    );
  } catch (e) {
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
<span class="report-actions" v-if="target > 0 && signed && (own ? kind !== 'user' : !pending && (can('post.view') || can('content.manage')))" @click.stop>
 <button v-if="own" type="button" class="flag-delete own-delete" @click="open('delete')" :title="t('adminAudit.remove')+name" :aria-label="t('adminAudit.remove')+name">
   <Icon name="trash"/><span v-if="!compact">{{ t('adminAudit.remove') }}</span>
 </button>
 <template v-else>
 <button v-if="can('post.view')" type="button" class="flag-report" @click="open('report')" :aria-label="t('adminAudit.report')+name" :title="t('adminAudit.report')+name"><Icon name="flag"/><span v-if="!compact">{{t('adminAudit.reportContent')}}</span></button>
 <button v-if="kind!=='user' && can('content.manage')" type="button" class="flag-delete" @click="open('remove')" :title="t('adminAudit.remove')+name" :aria-label="t('adminAudit.remove')+name"><Icon name="trash"/></button>
 </template>
 <Teleport to="body">
 <Dialog v-if="mode" :title="(mode==='report'?t('adminAudit.report'):t('adminAudit.remove'))+name" @close="close">
 <form @submit.prevent="submit" class="core-form flag-form">
 <template v-if="mode==='report'">
 <p class="muted">{{t('adminAudit.moderatorWillReviewReportOmitNamesPhone')}}</p>
 <label class="field">{{t('adminAudit.reason')}}<select v-model="category" required><option value="" disabled>{{t('adminAudit.selectAReason')}}</option><option v-for="(v,k) in reasons()" :key="k" :value="k">{{v}}</option></select></label>
 </template>
 <p v-else-if="mode==='delete'" class="muted">{{ t('adminAudit.deleteOwnWarning') }}</p>
 <template v-else><p class="muted">{{t('adminAudit.contentAndItsRepliesWillBeHidden')}}</p><blockquote v-if="excerpt">{{excerpt.slice(0,200)}}</blockquote></template>
 <label v-if="mode!=='delete'" class="field">{{mode==='remove'?t('adminAudit.reasonForRemoval'):category==='other'?t('adminAudit.details'):t('adminAudit.detailsOptional')}}<textarea v-model="details" rows="3" :maxlength="mode==='remove'?240:800" :required="mode==='remove'||category==='other'"/></label>
 <p v-if="error" role="alert">{{error}}</p>
 <div class="actions"><button type="button" class="btn border" @click="close">{{t('common.cancel')}}</button>
 <button class="btn primary" :class="{remove:mode!=='report'}" :disabled="busy || (mode==='remove' && (!version||!details.trim())) || (mode==='report' && (!category||category==='other'&&!details.trim()))">{{mode!=='report'?t('adminAudit.confirmRemoval'):t('adminAudit.submitReport')}}</button></div>
 </form>
 </Dialog>
 </Teleport>
</span>
</template>
<style scoped>
.report-actions{display:inline-flex;gap:4px;align-items:center;vertical-align:middle;color:var(--muted);font-size:13px}
.report-actions button{display:inline-flex;align-items:center;gap:4px;padding:6px;border-radius:9px;min-width:28px;min-height:30px;justify-content:center;color:inherit;font-size:13px}
.report-actions button:hover{background:var(--soft);color:var(--ink)}
.report-actions .flag-delete:hover{color:#a43e35}
.flag-form blockquote{border-left:3px solid var(--line);padding:4px 10px;overflow-wrap:anywhere;margin:0}
.flag-form .actions{justify-content:flex-end}.flag-form .remove{background:#9c3d35}
</style>

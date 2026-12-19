<script setup lang="ts">
import { computed,ref } from 'vue'
import { useRouter } from 'vue-router'
import { can, api, me, signed, problem } from './client'
import { reasons,reportType,reportEvent } from './reporting'
import { notify,t } from '../state'
import Dialog from '../components/Dialog.vue'
const props=defineProps<{kind:string;target:number;author:number;compact?:boolean;back?:string}>()
const emit=defineEmits<{removed:[]}>()
const router=useRouter()
const mode=ref<'report'|'remove'>(),category=ref(''),details=ref(''),busy=ref(false),error=ref(''),version=ref(''),excerpt=ref('')
const name=computed(()=>reportType(props.kind))
function close(){if(!busy.value)mode.value=undefined}
async function open(m:'report'|'remove'){
 if(busy.value)return
 category.value=details.value=error.value=version.value=excerpt.value=''
 mode.value=m
 if(m!=='remove')return
 busy.value=true
 try {
 const info=await api<{version:string;excerpt:string}>('admin/community/report',{action:'inspect',kind:props.kind,target_id:props.target})
 version.value=info.version
 excerpt.value=info.excerpt
 }catch(e){error.value=problem(e)}
 finally{busy.value=false}
}
async function submit(){
 if(busy.value)return
 const remove=mode.value==='remove'
 const common={kind:props.kind,target_id:props.target}
 busy.value=true
 error.value=''
 try {
 if(remove){
 await api('admin/community/report',{...common,action:'remove',version:version.value,resolution:details.value.trim()})
 emit('removed')
 window.dispatchEvent(new CustomEvent(reportEvent,{detail:common}))
 if(props.back)await router.replace(props.back)
 }else {
 await api('community/report',{...common,category:category.value,details:details.value.trim()})
 }
 mode.value=undefined
 notify(remove?t('已删除并记录原因','Removed and logged'):t('举报已提交人工审核','Sent for human review'))
 }catch(e){error.value=problem(e)}
 finally{busy.value=false}
}
</script>
<template>
<span class="report-actions" v-if="target>0 && signed && me.id!==author && (can('post.view')||can('content.manage'))" @click.stop>
 <button v-if="can('post.view')" type="button" class="flag-report" @click="open('report')" :aria-label="t('举报','Report ')+name" :title="t('举报','Report ')+name"><Icon name="flag"/><span v-if="!compact">{{t('举报','Report')}}</span></button>
 <button v-if="kind!=='user' && can('content.manage')" type="button" class="flag-delete" @click="open('remove')" :title="t('删除','Remove ')+name" :aria-label="t('删除','Remove ')+name"><Icon name="trash"/></button>
 <Teleport to="body">
 <Dialog v-if="mode" :title="(mode==='report'?t('举报','Report '):t('删除','Remove '))+name" @close="close">
 <form @submit.prevent="submit" class="core-form flag-form">
 <template v-if="mode==='report'">
 <p class="muted">{{t('由内容管理员人工处理。请勿在说明中填写真实姓名、电话或住址。','A moderator will review this report. Omit names, phone numbers and addresses.')}}</p>
 <label class="field">{{t('举报原因','Reason')}}<select v-model="category" required><option value="" disabled>{{t('选择原因','Select a reason')}}</option><option v-for="(v,k) in reasons()" :key="k" :value="k">{{v}}</option></select></label>
 </template>
 <template v-else><p class="muted">{{t('删除后内容和下属回复将不再公开。操作及原因会被记录。','The content and its replies will be hidden. This action and your reason are logged.')}}</p><blockquote v-if="excerpt">{{excerpt.slice(0,200)}}</blockquote></template>
 <label class="field">{{mode==='remove'?t('删除原因','Reason for removal'):category==='other'?t('补充说明','Details'):t('补充说明（选填）','Details (optional)')}}<textarea v-model="details" rows="3" :maxlength="mode==='remove'?240:800" :required="mode==='remove'||category==='other'"/></label>
 <p v-if="error" role="alert">{{error}}</p>
 <div class="actions"><button type="button" class="btn border" @click="close">{{t('取消','Cancel')}}</button>
 <button class="btn primary" :class="{remove:mode==='remove'}" :disabled="busy||(mode==='remove'?(!version||!details.trim()):(!category||category==='other'&&!details.trim()))">{{mode==='remove'?t('确认删除','Confirm removal'):t('提交举报','Submit report')}}</button></div>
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

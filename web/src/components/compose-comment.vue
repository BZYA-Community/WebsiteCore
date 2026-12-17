<!-- Comment composer. A line to write on; with `dock` it lies along the bottom of the window, and the tide comes in while you write. -->
<template>
  <div ref="rootRef" class="cc" :class="{ 'is-dock': dock, 'is-open': showBtn && props.lock !== 1 }">
    <div v-if="userInfo.id > 0 && storeUser.hasPermission('comment.create')" class="compose-wrap" @keydown.esc="onEscape" @keydown.ctrl.enter="submitPost" @keydown.meta.enter="submitPost">
      <div class="cc-line">
        <i-ph-lock-simple-fill v-if="props.lock === 1" class="cc-lock" />
        <SAvatar v-else :src="userInfo.avatar" :name="userInfo.nickname" :size="36" />
        <SMention
          ref="inputRef" :options="optionsRef" :prefix="['@']" :loading="loading" :value="content" :disabled="props.lock === 1" :max-rows="dock ? 7 : 12"
          :placeholder="props.lock === 1 ? t('comment.compose.placeholderLocked') : t('comment.compose.placeholder')" :aria-label="t('comment.action.write')"
          @update:value="changeContent" @search="handleSearch" @focus="focusComment"
        />
        <div v-if="$slots.actions && !(showBtn && props.lock !== 1)" class="cc-side"><slot name="actions" /></div>
      </div>

      <Transition name="expand">
        <div v-if="showBtn && props.lock !== 1" class="cc-more">
          <SUpload
            ref="uploadRef" :multiple="true" :max="9" accept="image/webp,image/png,image/jpeg,image/gif" :action="uploadGateway" :headers="{ Authorization: uploadToken }" :data="{ type: uploadType }" :file-list="fileQueue"
            @before-upload="beforeUpload" @finish="finishUpload" @error="failUpload" @remove="removeUpload" @update:file-list="updateUpload"
          >
            <template #default="{ open }">
              <SUploadList v-if="fileQueue.length" class="cc-files" card :files="fileQueue" @remove="(file) => uploadRef?.remove(file)" />
              <div class="cc-tools">
                <SButton v-if="storeUser.hasPermission('content.upload')" icon size="lg" variant="plain" tone="neutral" :aria-label="t('comment.action.addImage')" :disabled="(fileQueue.length > 0 && uploadType === 'public/video') || fileQueue.length === 9" @click="() => { setUploadType('public/image'); open(); }"><i-ph-image /></SButton>
                <span v-if="content.length" class="cc-count num" :class="{ 'is-full': content.length >= defaultCommentMaxLength }">{{ content.length }} / {{ defaultCommentMaxLength }}</span>
                <SButton class="cc-cancel" variant="plain" tone="neutral" @click="cancelComment">{{ t('common.cancel') }}</SButton>
                <SButton variant="prominent" :loading="submitting" :disabled="fileQueue.some((file) => file.status !== 'finished')" @click="submitPost">{{ t('comment.action.publish') }}</SButton>
              </div>
            </template>
          </SUpload>
        </div>
      </Transition>
    </div>

    <GuestVerifyHint v-else-if="userInfo.id > 0" />
    <div v-else class="compose-wrap cc-guest">
      <span>{{ t('comment.compose.loginBanner') }}</span>
      <SButton variant="prominent" @click="triggerAuth('signin')">{{ t('comment.action.login') }}</SButton>
      <SButton v-if="allowUserRegister" variant="gray" @click="triggerAuth('signup')">{{ t('comment.action.register') }}</SButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import GuestVerifyHint from '@/components/guest-verify-hint.vue';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { debounce } from '@/utils/debounce';
import { createComment } from '@/api/post';
import { createColumnComment } from '@/api/columns';
import { parsePostTag } from '@/utils/content';
import { textInputError } from '@/utils/text-input';
import type { Focusable, MentionOption, UploadFileInfo, UploadInst } from '@/ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const emit = defineEmits<{
  (e: 'post-success', id?: number): void;
}>();
const props = withDefaults(
  defineProps<{
    lock: number;
    postId: number;
    columnId?: number;
    /** Bar along the bottom edge: folds to one line and opens while writing. */
    dock?: boolean;
  }>(),
  {
    columnId: 0,
    lock: 0,
    postId: 0,
  },
);

const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { userInfo } = storeToRefs(storeUser);

const optionsRef = ref<MentionOption[]>([]);
const showBtn = ref(false);
const loading = ref(false);
const submitting = ref(false);
const content = ref('');
const uploadRef = ref<UploadInst & { remove: (file: UploadFileInfo) => void }>();
const rootRef = ref<HTMLElement | null>(null);
const inputRef = ref<Focusable & { el: HTMLTextAreaElement | null }>();
const uploadType = ref('public/image');
const { beforeUpload } = useMediaUpload(uploadType);
const fileQueue = ref<UploadFileInfo[]>([]);
const imageContents = ref<Item.CommentItemProps[]>([]);
const allowUserRegister = ref(
  import.meta.env.VITE_ALLOW_USER_REGISTER.toLowerCase() === 'true',
);
const defaultCommentMaxLength = Number(
  import.meta.env.VITE_DEFAULT_COMMENT_MAX_LENGTH,
);
const uploadGateway = import.meta.env.VITE_HOST + '/v1/attachment';

const uploadToken = computed(() => {
  return storeUser.userInfo.id ? 'Bearer ' + localStorage.getItem(TOKEN_KEY) : '';
});
// 加载at用户列表
let suggestQuery = '';
const loadSuggestionUsers = debounce((k: string) => {
  Api.v1.suggest.get.users({
    k,
  })
    .then((res) => {
      // 只认最后一次输入的结果
      if (k !== suggestQuery) return;
      let options: MentionOption[] = [];
      res.suggest.map((i) => {
        options.push({
          label: i,
          value: i,
        });
      });
      optionsRef.value = options;
      loading.value = false;
    })
    .catch((_err) => {
      loading.value = false;
    });
}, 200);
const handleSearch = (k: string, prefix: string) => {
  if (prefix === '@') {
    loading.value = true;
    suggestQuery = k;
    loadSuggestionUsers(k);
  }
};
const changeContent = (v: string) => {
  if (v.length > defaultCommentMaxLength) {
    content.value = v.substring(0, defaultCommentMaxLength);
  } else {
    content.value = v;
  }
};
const setUploadType = (type: string) => {
  uploadType.value = type;
};
const updateUpload = (list: UploadFileInfo[]) => {
  for (let i = 0; i < list.length; i++) {
    var name = list[i].name;
    var basename: string = name.split('.').slice(0, -1).join('.');
    var ext: string = name.split('.').pop()!;
    if (basename.length > 30) {
      list[i].name =
        basename.substring(0, 18) +
        '...' +
        basename.substring(basename.length - 9) +
        '.' +
        ext;
    }
  }
  fileQueue.value = list;
};
const finishUpload = ({ file, event }: any): any => {
  try {
    let data = JSON.parse(event.target?.response);

    if (data.code === 0) {
      if (uploadType.value === 'public/image') {
        imageContents.value.push({
          id: file.id,
          content: data.data.content,
        } as Item.CommentItemProps);
      }
    }
  } catch {
    window.$message.error(t('comment.upload.uploadFailed'));
  }
};
const failUpload = ({ file, event }: any): any => {
  try {
    let data = JSON.parse(event.target?.response);

    if (data.code !== 0) {
      let errMsg = data.msg || t('comment.upload.uploadFailed');
      if (data.details && data.details.length > 0) {
        data.details.map((detail: string) => {
          errMsg += ':' + detail;
        });
      }
      window.$message.error(errMsg);
    }
  } catch {
    window.$message.error(t('comment.upload.uploadFailed'));
  }
};
const removeUpload = ({ file }: any) => {
  let idx = imageContents.value.findIndex((item) => item.id === file.id);
  if (idx > -1) {
    imageContents.value.splice(idx, 1);
  }
};

const focusComment = () => {
  showBtn.value = true;
};
const focus = () => {
  if (!inputRef.value || props.lock === 1) return false;
  inputRef.value.focus();
  return true;
};
// 没写内容时 点到别处就收起
const foldIfEmpty = (event: PointerEvent) => {
  if (!showBtn.value || content.value || fileQueue.value.length || rootRef.value?.contains(event.target as Node)) return;
  showBtn.value = false;
  inputRef.value?.el?.blur();
};
const onEscape = () => {
  if (content.value || fileQueue.value.length) return;
  showBtn.value = false;
  inputRef.value?.el?.blur();
};
onMounted(() => document.addEventListener('pointerdown', foldIfEmpty));
onBeforeUnmount(() => document.removeEventListener('pointerdown', foldIfEmpty));
const cancelComment = () => {
  showBtn.value = false;
  // 置空
  uploadRef.value?.clear();
  fileQueue.value = [];
  content.value = '';
  imageContents.value = [];
};

// 发布动态
const submitPost = () => {
  if (props.lock === 1 || submitting.value || fileQueue.value.some((file) => file.status !== 'finished')) return;
  const error = textInputError(content.value);
  if (error) return window.$message.warning(t(error));

  // 解析用户at
  let { users } = parsePostTag(content.value);

  const contents = [];
  let sort = 100;

  contents.push({
    content: content.value,
    type: 2, // 文字
    sort,
  });
  imageContents.value.map((img) => {
    sort++;
    contents.push({
      content: img.content,
      type: 3, // 图片
      sort,
    });
  });

  submitting.value = true;
  (props.columnId
    ? createColumnComment({ column_id: props.columnId, contents, users: Array.from(new Set(users)) })
    : createComment({ contents, post_id: props.postId, users: Array.from(new Set(users)) }))
    .then((res) => {
      if (res.audit_status === 0) {
        window.$message.success(t('comment.msg.commentPendingAudit'));
      } else {
        window.$message.success(t('comment.msg.publishSuccess'));
      }
      submitting.value = false;
      emit('post-success', 'id' in res ? res.id : undefined);

      // 置空
      cancelComment();
    })
    .catch((_err) => {
      submitting.value = false;
    });
};
const triggerAuth = (key: string) => {
  storeMain.triggerAuth(true);
  storeMain.triggerAuthKey(key);
};
defineExpose({ focus });
</script>

<style>
.compose-wrap { position: relative; min-width: 0; } .cc-line { position: relative; display: flex; align-items: flex-start; gap: 16px; min-width: 0; padding: 14px 0; border-bottom: 1px solid var(--label); } .cc-line::after { content: ''; position: absolute; right: 0; bottom: -2px; left: 0; height: 3px; background: var(--label); transform: scaleX(0); transform-origin: 0 50%; transition: transform 620ms var(--tide); } .cc.is-open .cc-line::after { transform: none; }
.cc-line > .s-mention { flex: 1; padding-top: 3px; } .cc-line textarea { min-height: 30px; font: 500 1.25rem / 1.5 var(--font); } .cc-line textarea::placeholder { transition: color 200ms ease; } .cc-line textarea:disabled { cursor: not-allowed; } .cc-lock { flex: none; margin-top: 6px; font-size: 22px; }
.cc-files.s-uploads.is-card { grid-template-columns: repeat(auto-fill, minmax(84px, 104px)); padding-top: 16px; }
.cc-tools { display: flex; align-items: center; gap: 10px; padding: 14px 0 18px; } .cc-tools > .s-btn.is-icon { margin-left: -12px; } .cc-cancel { margin-left: auto; } .cc-count { color: var(--label-2); font: var(--text-subhead); } .cc-count.is-full { color: var(--label); font-weight: 700; }
.cc-guest { display: flex; align-items: center; gap: 12px; padding: 14px 0; border-bottom: 1px solid var(--label); } .cc-guest > span { flex: 1; min-width: 0; font: 500 1.125rem / 1.4 var(--font); }

.cc.is-dock { margin: 0 calc(50% - 50vw); padding: 0 calc(50vw - 50%); border-top: 1px solid var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat var(--surface); transition: background-size 560ms var(--tide); } .cc.is-dock.is-open { background-size: 100% 100%; }
.cc.is-dock .compose-wrap { padding-left: clamp(200px, 23vw, 350px); } .cc.is-dock .cc-line { position: static; min-height: 72px; padding: 18px 0 0; border: 0; } .cc.is-dock .cc-line::after { display: none; } .cc.is-dock .cc-side { position: absolute; top: 12px; left: 0; } .cc.is-dock .cc-guest { min-height: 72px; border: 0; } .cc.is-dock.is-open textarea::placeholder { color: var(--label-2); } .cc.is-dock.is-open .s-btn.is-plain { color: var(--label); } .cc.is-dock.is-open .cc-tools { padding: 8px 0 14px; } .cc.is-dock .verify-hint { border: 0; }
/* The dock sits at the bottom edge, so names open upwards. */
.cc.is-dock .s-mention-pop { top: auto !important; bottom: calc(100% + 24px); transform-origin: 0 100%; }
@media (max-width: 821px) {
  .cc-line { gap: 12px; } .cc-line textarea { font-size: 1.125rem; } .cc.is-dock .compose-wrap { padding-left: 0; } .cc.is-dock .cc-line { min-height: 60px; padding: 12px 0; } .cc.is-dock .cc-side { position: static; margin: -5px -10px -5px 0; } .cc.is-dock .cc-guest { min-height: 60px; padding: 8px 0; } .cc.is-dock .cc-guest > span { font-size: 1rem; } .cc.is-dock .post-dock-acts .pd-act { min-width: 48px; padding: 0 8px; }
  .cc.is-dock.is-open .cc-tools { padding-bottom: calc(12px + var(--safe-b)); }
}
</style>

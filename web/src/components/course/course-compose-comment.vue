<template>
<div v-if="userInfo.id > 0 && storeUser.hasPermission('comment.create')" class="course-ask" :class="{ 'is-open': showBtn }">
    <div class="course-ask-line">
      <SAvatar :size="40" :src="userInfo.avatar" :name="userInfo.nickname" />
      <SMention :options="optionsRef" :prefix="['@']" :loading="loading" :value="content" :placeholder="t('course.comment.placeholder')" :aria-label="t('course.comment.placeholder')" @update:value="changeContent" @search="handleSearch" @focus="focusComment" />
    </div>
    <Transition name="expand">
      <div v-if="showBtn">
        <SUpload ref="uploadRef" accept="image/webp,image/png,image/jpeg,image/gif" multiple :max="9" :action="uploadGateway" :headers="{ Authorization: uploadToken }" :data="{ type: uploadType }" :file-list="fileQueue" @before-upload="beforeUpload" @finish="finishUpload" @error="failUpload" @remove="removeUpload" @update:file-list="updateUpload">
          <template #default="{ open }">
            <SUploadList v-if="fileQueue.length" class="course-ask-files" :files="fileQueue" card @remove="(file) => uploadRef?.remove(file)" />
            <div class="course-ask-bar">
              <SButton v-if="storeUser.hasPermission('content.upload')" icon variant="plain" :aria-label="t('compose.addImage')" :disabled="fileQueue.length === 9" @click="() => { setUploadType('public/image'); open(); }"><i-ph-image-bold /></SButton>
              <span class="course-ask-count num" :class="{ 'is-full': content.length >= defaultCommentMaxLength }"><SProgress ring :size="20" :value="(content.length / defaultCommentMaxLength) * 100" :tone="content.length >= defaultCommentMaxLength ? 'orange' : 'accent'" />{{ content.length }} / {{ defaultCommentMaxLength }}</span>
              <SButton class="cancel-btn" variant="plain" tone="neutral" @click="cancelComment">{{ t('common.cancel') }}</SButton>
              <SButton variant="prominent" :loading="submitting" :disabled="fileQueue.some((file) => file.status !== 'finished')" @click="submitPost">{{ t('course.action.publish') }}</SButton>
            </div>
          </template>
        </SUpload>
      </div>
    </Transition>
  </div>
  <GuestVerifyHint v-else-if="userInfo.id > 0" />
  <div v-else class="course-ask is-guest">
    <p>{{ t('course.loginBanner') }}</p>
    <SButton variant="prominent" @click="triggerAuth('signin')">{{ t('course.action.login') }}</SButton>
    <SButton v-if="allowUserRegister" variant="gray" @click="triggerAuth('signup')">{{ t('course.action.register') }}</SButton>
  </div>
</template>

<script setup lang="ts">
import GuestVerifyHint from '@/components/guest-verify-hint.vue';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { computed, ref } from 'vue';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { debounce } from '@/utils/debounce';
import { createCourseComment } from '@/api/course';
import { parsePostTag } from '@/utils/content';
import { textInputError } from '@/utils/text-input';
import type { MentionOption, UploadFileInfo, UploadInst } from '@/ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const emit = defineEmits<{
  (e: 'post-success'): void;
}>();
const props = withDefaults(
  defineProps<{
    courseId: number;
  }>(),
  {
    courseId: 0,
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
const uploadType = ref('public/image');
const { beforeUpload } = useMediaUpload(uploadType);
const fileQueue = ref<UploadFileInfo[]>([]);
const imageContents = ref<{ id: string; content: string }[]>([]);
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
const loadSuggestionUsers = debounce((k: string) => {
  Api.v1.suggest.get
    .users({
      k,
    })
    .then((res) => {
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
    .catch(() => {
      loading.value = false;
    });
}, 200);
const handleSearch = (k: string, prefix: string) => {
  if (loading.value) {
    return;
  }
  loading.value = true;
  if (prefix === '@') {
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
        });
      }
    } else {
      // The server can refuse a file with HTTP 200; do not let it look attached.
      window.$message.error(data.msg || t('course.upload.failed'));
      return { status: 'error' };
    }
  } catch (error) {
    window.$message.error(t('course.upload.failed'));
  }
};
const failUpload = ({ file, event }: any): any => {
  try {
    let data = JSON.parse(event.target?.response);

    if (data.code !== 0) {
      let errMsg = data.msg || t('course.upload.failed');
      if (data.details && data.details.length > 0) {
        data.details.map((detail: string) => {
          errMsg += ':' + detail;
        });
      }
      window.$message.error(errMsg);
    }
  } catch (error) {
    window.$message.error(t('course.upload.failed'));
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
const cancelComment = () => {
  showBtn.value = false;
  // 置空
  uploadRef.value?.clear();
  fileQueue.value = [];
  content.value = '';
  imageContents.value = [];
};

// 发布评论
const submitPost = () => {
  if (submitting.value || fileQueue.value.some((file) => file.status !== 'finished')) return;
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
  createCourseComment({
    contents,
    course_id: props.courseId,
    users: Array.from(new Set(users)),
  })
    .then((res) => {
      if (res.audit_status === 0) {
        window.$message.success(t('course.comment.auditSubmitted'));
      } else {
        window.$message.success(t('course.comment.publishSuccess'));
      }
      submitting.value = false;
      emit('post-success');

      // 置空
      cancelComment();
    })
    .catch(() => {
      submitting.value = false;
    });
};
const triggerAuth = (key: string) => {
  storeMain.triggerAuth(true);
  storeMain.triggerAuthKey(key);
};
</script>

<style>
.course-ask { padding: 4px 0 14px; border-bottom: 1px solid var(--label); } .course-ask-line { display: flex; align-items: flex-start; gap: 16px; } .course-ask-line .s-mention textarea { padding: 6px 0; font: 500 1.125rem / 1.55 var(--font); } .course-ask.is-open .s-mention textarea { min-height: 120px; } .course-ask-files { margin-top: 12px; }
.course-ask-bar { display: flex; align-items: center; gap: 8px; padding: 10px 0 2px; } .course-ask-count { display: flex; flex: 1; align-items: center; gap: 8px; color: var(--label-3); font: var(--text-footnote); } .course-ask-count.is-full { color: var(--orange); }
.course-ask.is-guest { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; } .course-ask.is-guest p { flex: 1 1 180px; font: 600 1.0625rem / 1.5 var(--font); }
</style>

<template>
    <div>
        <div class="compose-wrap" v-if="userInfo.id > 0 && storeUser.hasPermission('comment.create')">
            <div class="compose-line">
                <div class="compose-user">
                    <n-avatar
                        round
                        :size="30"
                        :src="userInfo.avatar"
                    />
                </div>
                <n-mention
                    type="textarea"
                    size="large"
                    autosize
                    :bordered="false"
                    :options="optionsRef"
                    :prefix="['@']"
                    :loading="loading"
                    :value="content"
                    :disabled="props.lock === 1"
                    @update:value="changeContent"
                    @search="handleSearch"
                    @focus="focusComment"
                    :placeholder="
                        props.lock === 1
                            ? t('comment.compose.placeholderLocked')
                            : t('comment.compose.placeholder')
                    "
                />
            </div>

            <n-upload
                v-if="showBtn && props.lock !== 1"
                ref="uploadRef"
                abstract
                list-type="image"
                :multiple="true"
                :max="9"
                :action="uploadGateway"
                :headers="{
                    Authorization: uploadToken,
                }"
                :data="{
                    type: uploadType,
                }"
                :file-list="fileQueue"
                @before-upload="beforeUpload"
                @finish="finishUpload"
                @error="failUpload"
                @remove="removeUpload"
                @update:file-list="updateUpload"
            >
                <div class="compose-line compose-options">
                    <div class="attachment" v-if="storeUser.hasPermission('content.upload')">
                        <n-upload-trigger #="{ handleClick }" abstract>
                            <n-button
                                :disabled="
                                    (fileQueue.length > 0 &&
                                        uploadType === 'public/video') ||
                                    fileQueue.length === 9
                                "
                                @click="
                                    () => {
                                        setUploadType('public/image');
                                        handleClick();
                                    }
                                "
                                quaternary
                                circle
                                type="primary"
                            >
                                <template #icon>
                                    <n-icon
                                        size="20"
                                        color="var(--primary-color)"
                                    >
                                        <image-outline />
                                    </n-icon>
                                </template>
                            </n-button>
                        </n-upload-trigger>

                        <n-tooltip trigger="hover" placement="bottom">
                            <template #trigger>
                                <n-progress
                                    class="text-statistic"
                                    type="circle"
                                    :show-indicator="false"
                                    status="success"
                                    :stroke-width="10"
                                    :percentage="(content.length / defaultCommentMaxLength) * 100"
                                />
                            </template>
                            {{ content.length }} / {{ defaultCommentMaxLength }}
                        </n-tooltip>
                    </div>

                    <div class="submit-wrap">
                        <n-button
                            quaternary
                            round
                            type="tertiary"
                            class="cancel-btn"
                            size="small"
                            @click="cancelComment"
                        >
                            {{ t('common.cancel') }}
                        </n-button>
                        <n-button
                            :loading="submitting"
                            :disabled="fileQueue.some((file) => file.status !== 'finished')"
                            @click="submitPost"
                            type="primary"
                            secondary
                            size="small"
                            round
                        >
                            {{ t('comment.action.publish') }}
                        </n-button>
                    </div>
                </div>

                <div class="attachment-list-wrap">
                    <n-upload-file-list />
                </div>
            </n-upload>
        </div>

        <GuestVerifyHint v-else-if="userInfo.id > 0" />
        <div class="compose-wrap" v-else>
            <div class="login-wrap">
                <span class="login-banner">{{ t('comment.compose.loginBanner') }}</span>
            </div>
            <div v-if="!allowUserRegister" class="login-only-wrap">
                <n-button
                    strong
                    secondary
                    round
                    type="primary"
                    @click="triggerAuth('signin')"
                >
                    {{ t('comment.action.login') }}
                </n-button>
            </div>
            <div v-if="allowUserRegister" class="login-wrap">
                <n-button
                    strong
                    secondary
                    round
                    type="primary"
                    @click="triggerAuth('signin')"
                >
                    {{ t('comment.action.login') }}
                </n-button>
                <n-button
                    strong
                    secondary
                    round
                    type="info"
                    @click="triggerAuth('signup')"
                >
                    {{ t('comment.action.register') }}
                </n-button>
            </div>
        </div>
    </div>
</template>


<script setup lang="ts">
import GuestVerifyHint from '@/components/guest-verify-hint.vue';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { computed, ref } from 'vue';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { debounce } from 'lodash';
import { ImageOutline } from '@vicons/ionicons5';
import { createComment } from '@/api/post';
import { createColumnComment } from '@/api/columns';
import { parsePostTag } from '@/utils/content';
import { textInputError } from '@/utils/text-input';
import type { MentionOption, UploadFileInfo, UploadInst } from 'naive-ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const emit = defineEmits<{
  (e: 'post-success'): void;
}>();
const props = withDefaults(
  defineProps<{
    lock: number;
    postId: number;
    columnId?: number;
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
const uploadRef = ref<UploadInst>();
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
const loadSuggestionUsers = debounce((k) => {
  Api.v1.suggest.get.users({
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
    .catch((err) => {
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
        } as Item.CommentItemProps);
      }
    }
  } catch (error) {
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
  } catch (error) {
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
      emit('post-success');

      // 置空
      cancelComment();
    })
    .catch((err) => {
      submitting.value = false;
    });
};
const triggerAuth = (key: string) => {
  storeMain.triggerAuth(true);
  storeMain.triggerAuthKey(key);
};
</script>

<style lang="less" scoped>
.compose-wrap {
    width: 100%;
    padding: 16px;
    box-sizing: border-box;

    .compose-line {
        display: flex;
        flex-direction: row;

        .compose-user {
            width: 42px;
            height: 42px;
            display: flex;
            align-items: center;
        }

        &.compose-options {
            margin-top: 6px;
            padding-left: 42px;
            display: flex;
            justify-content: space-between;

            .submit-wrap {
                display: flex;
                align-items: center;

                .cancel-btn {
                    margin-right: 8px;
                }
            }
        }
    }
    .login-only-wrap {
        display: flex;
        justify-content: center;
        width: 100%;
        button {
            margin: 0 4px;
            width: 50%
        }
    }
    .login-wrap {
        display: flex;
        justify-content: center;
        width: 100%;
        .login-banner {
            margin-bottom: 12px;
            opacity: 0.8;
        }
        button {
            margin: 0 4px;
        }
    }
}
.attachment {
    display: flex;
    align-items: center;
    .text-statistic {
        margin-left: 8px;
        width: 18px;
        height: 18px;
        transform: rotate(180deg);
    }
}
.attachment-list-wrap {
    margin-top: 12px;
    margin-left: 42px;
    .n-upload-file-info__thumbnail {
        overflow: hidden;
    }
}
.dark {
    .compose-mention {
        background-color: var(--dark-surface);
    }
    .compose-wrap {
        background-color: var(--dark-surface);
    }
}
</style>

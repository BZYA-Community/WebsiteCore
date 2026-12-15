<template>
    <div>
        <div class="compose-wrap" v-if="userInfo.id > 0 && storeUser.hasPermission('post.create')">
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
                    :loading="loading"
                    :value="content"
                    :prefix="['@', '#']"
                    :options="optionsRef"
                    @search="handleSearch"
                    @update:value="changeContent"
                    :placeholder="t('compose.placeholder')"
                />
            </div>

            <n-alert v-if="processingVideo" type="info" style="margin: 12px 0" aria-live="polite">
                {{ t('compose.compressionProgress') }}
                <n-progress type="line" :percentage="videoProgress" />
                <n-button size="small" @click="cancelVideo">{{ t('common.cancel') }}</n-button>
            </n-alert>
            <n-upload
                :disabled="processingVideo"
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
                                :aria-label="t('compose.addImage')"
                                :disabled="
                                    processingVideo || fileQueue.some((file) => file.status === 'uploading' || file.status === 'pending') ||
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

                        <n-upload-trigger
                          v-if="profile.allowTweetVideo"
                          #="{ handleClick }" abstract>
                            <n-button
                                :aria-label="t('compose.addVideo')"
                                :disabled="
                                    processingVideo || fileQueue.some((file) => file.status === 'uploading' || file.status === 'pending') ||
                                    (fileQueue.length > 0 &&
                                        uploadType !== 'public/video') ||
                                    fileQueue.length === 9
                                "
                                @click="
                                    () => {
                                        setUploadType('public/video');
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
                                        <videocam-outline />
                                    </n-icon>
                                </template>
                            </n-button>
                        </n-upload-trigger>

                        <n-upload-trigger
                          v-if="profile.allowTweetAttachment"
                          #="{ handleClick }" abstract>
                            <n-button
                                :aria-label="t('compose.addAttachment')"
                                :disabled="
                                    processingVideo || fileQueue.some((file) => file.status === 'uploading' || file.status === 'pending') ||
                                    (fileQueue.length > 0 &&
                                        uploadType === 'public/video') ||
                                    fileQueue.length === 9
                                "
                                @click="
                                    () => {
                                        setUploadType('attachment');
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
                                        <attach-outline />
                                    </n-icon>
                                </template>
                            </n-button>
                        </n-upload-trigger>

                        <n-button
                            quaternary
                            circle
                            type="primary"
                            @click.stop="switchLink"
                        >
                            <template #icon>
                                <n-icon size="20" color="var(--primary-color)">
                                    <compass-outline />
                                </n-icon>
                            </template>
                        </n-button>

                         <n-button
                            v-if="allowTweetVisibility"
                            quaternary
                            circle
                            type="primary"
                            @click.stop="switchEye"
                        >
                            <template #icon>
                                <n-icon size="20" color="var(--primary-color)">
                                    <eye-outline />
                                </n-icon>
                            </template>
                        </n-button>
                    </div>

                    <div class="submit-wrap">
                        <n-tooltip trigger="hover" placement="bottom">
                            <template #trigger>
                                <n-button
                                    quaternary
                                    circle
                                    type="primary"
                                    @click.stop="goMarkdownEditor"
                                >
                                    <template #icon>
                                        <n-icon
                                            size="20"
                                            color="var(--primary-color)"
                                        >
                                            <create-outline />
                                        </n-icon>
                                    </template>
                                </n-button>
                            </template>
                            {{ t('compose.enterMarkdownEditor') }}
                        </n-tooltip>

                        <n-tooltip trigger="hover" placement="bottom">
                            <template #trigger>
                                <n-progress
                                    class="text-statistic"
                                    type="circle"
                                    :show-indicator="false"
                                    status="success"
                                    :stroke-width="10"
                                    :percentage="(content.length / maxInputLength) * 100"
                                />
                            </template>
                            {{ t('compose.charCount', { count: content.length }) }}
                        </n-tooltip>

                        <n-button
                            :loading="submitting"
                            :disabled="processingVideo || fileQueue.some((file) => file.status !== 'finished')"
                            @click="submitPost"
                            type="primary"
                            secondary
                            round
                        >
                            {{ t('compose.publish') }}
                        </n-button>
                    </div>
                </div>

                <div class="attachment-list-wrap">
                    <n-upload-file-list />
                </div>
            </n-upload>

            <div class="eye-wrap" v-if="showEyeSet">
                <n-radio-group v-model:value="visitType" name="radiogroup">
                    <n-space>
                        <n-radio
                            v-for="visit in visibilities"
                            :key="visit.value"
                            :value="visit.value"
                            :label="visit.label"
                        />
                    </n-space>
                </n-radio-group>
            </div>

            <div class="link-wrap" v-if="showLinkSet">
                <n-dynamic-input
                    v-model:value="links"
                    :placeholder="t('compose.linkPlaceholder')"
                    :min="0"
                    :max="3"
                >
                    <template #create-button-default> {{ t('compose.createLink') }} </template>
                </n-dynamic-input>
            </div>
        </div>

        <GuestVerifyHint v-else-if="userInfo.id > 0" />
        <div class="compose-wrap" v-else>
            <div class="login-wrap">
                <span class="login-banner"> {{ t('compose.loginBanner') }}</span>
            </div>
            <div v-if="!profile.allowUserRegister" class="login-only-wrap">
                <n-button
                    strong
                    secondary
                    round
                    type="primary"
                    @click="triggerAuth('signin')"
                >
                    {{ t('compose.login') }}
                </n-button>
            </div>
            <div v-if="profile.allowUserRegister" class="login-wrap">
                <n-button
                    strong
                    secondary
                    round
                    type="primary"
                    @click="triggerAuth('signin')"
                >
                    {{ t('compose.login') }}
                </n-button>
                <n-button
                    strong
                    secondary
                    round
                    type="info"
                    @click="triggerAuth('signup')"
                >
                    {{ t('compose.register') }}
                </n-button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import GuestVerifyHint from '@/components/guest-verify-hint.vue';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { ref, computed, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';
import { debounce } from 'lodash';

import {
  ImageOutline,
  VideocamOutline,
  AttachOutline,
  CompassOutline,
  EyeOutline,
  CreateOutline,
} from '@vicons/ionicons5';
import { createPost } from '@/api/post';
import { parsePostTag, redirectPostEasterEgg } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { textInputError } from '@/utils/text-input';
import type { MentionOption, UploadFileInfo, UploadInst } from 'naive-ui';
import { VisibilityEnum, PostItemTypeEnum } from '@/utils/IEnum';
import { storeToRefs } from 'pinia';
import { useRouter } from 'vue-router';
import { Api } from '@/utils/request';

const emit = defineEmits<{
  (e: 'post-success', post: Item.PostProps): void;
}>();

const { t } = useI18n();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { userInfo } = storeToRefs(storeUser);
const { profile } = storeToRefs(storeProfile);

const router = useRouter();

const optionsRef = ref<MentionOption[]>([]);
const loading = ref(false);
const submitting = ref(false);
const showLinkSet = ref(false);
const showEyeSet = ref(false);
const content = ref('');
const links = ref([]);
const maxInputLength = computed(
  () => profile.value.defaultTweetMaxLength,
);

const uploadRef = ref<UploadInst>();
const uploadType = ref('public/image');
const { beforeUpload, processingVideo, videoProgress, cancelVideo } = useMediaUpload(uploadType);
const fileQueue = ref<UploadFileInfo[]>([]);
const imageContents = ref<Item.CommentItemProps[]>([]);
const videoContents = ref<Item.CommentItemProps[]>([]);
const attachmentContents = ref<Item.AttachmentProps[]>([]);
const visitType = ref<VisibilityEnum>(VisibilityEnum.PUBLIC);
const defaultVisitType = ref<VisibilityEnum>(VisibilityEnum.PUBLIC);

const allowTweetVisibility = ref(
  import.meta.env.VITE_ALLOW_TWEET_VISIBILITY.toLowerCase() === 'true',
);
const uploadGateway = import.meta.env.VITE_HOST + '/v1/attachment';

const uploadToken = computed(() => {
  return storeUser.userInfo.id ? 'Bearer ' + localStorage.getItem(TOKEN_KEY) : '';
});

const visibilities = computed(() => {
  let res = [
    { value: VisibilityEnum.PUBLIC, label: t('compose.visibilityPublic') },
    { value: VisibilityEnum.PRIVATE, label: t('compose.visibilityPrivate') },
    { value: VisibilityEnum.Following, label: t('compose.visibilityFollowing') },
  ];
  return res;
});

const switchLink = () => {
  showLinkSet.value = !showLinkSet.value;
  if (showLinkSet.value && showEyeSet.value) {
    showEyeSet.value = false;
  }
};

const switchEye = () => {
  showEyeSet.value = !showEyeSet.value;
  if (showEyeSet.value && showLinkSet.value) {
    showLinkSet.value = false;
  }
};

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

// 加载推荐tag列表
const loadSuggestionTags = debounce((k) => {
  Api.v1.suggest.get.tags({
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
  } else {
    loadSuggestionTags(k);
  }
};
// 跳转独立的Markdown长文编辑页
const goMarkdownEditor = () => {
  router.push({
    name: 'compose-md',
  });
};
const changeContent = (v: string) => {
  if (v.length > maxInputLength.value) {
    content.value = v.substring(0, maxInputLength.value);
  } else {
    content.value = v;
  }
  redirectPostEasterEgg(v, (url) => {
    if (!openExternalLink(router, url, {
      trustedDomains: profile.value.trustedExternalDomains,
    })) window.location.assign(url);
  });
};
const setUploadType = (type: string) => {
  if (processingVideo.value || fileQueue.value.some((file) => file.status === 'uploading' || file.status === 'pending')) return;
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
      if (uploadType.value === 'public/video') {
        videoContents.value.push({
          id: file.id,
          content: data.data.content,
        } as Item.CommentItemProps);
      }
      if (uploadType.value === 'attachment') {
        attachmentContents.value.push({
          id: file.id,
          content: data.data.content,
        } as Item.AttachmentProps);
      }
    }
  } catch (error) {
    window.$message.error(t('compose.uploadFailed'));
  }
};
const failUpload = ({ file, event }: any): any => {
  try {
    let data = JSON.parse(event.target?.response);

    if (data.code !== 0) {
      let errMsg = data.msg || t('compose.uploadFailed');
      if (data.details && data.details.length > 0) {
        data.details.map((detail: string) => {
          errMsg += ':' + detail;
        });
      }
      window.$message.error(errMsg);
    }
  } catch (error) {
    window.$message.error(t('compose.uploadFailed'));
  }
};
const removeUpload = ({ file }: any) => {
  let idx = imageContents.value.findIndex((item) => item.id === file.id);
  if (idx > -1) {
    imageContents.value.splice(idx, 1);
  }
  idx = videoContents.value.findIndex((item) => item.id === file.id);
  if (idx > -1) {
    videoContents.value.splice(idx, 1);
  }
  idx = attachmentContents.value.findIndex((item) => item.id === file.id);
  if (idx > -1) {
    attachmentContents.value.splice(idx, 1);
  }
};

// 发布动态
const submitPost = () => {
  if (processingVideo.value || fileQueue.value.some((file) => file.status !== 'finished')) return;
  const error = textInputError(content.value);
  if (error) return window.$message.warning(t(error));

  // 解析用户at及tag
  let { tags, users } = parsePostTag(content.value);

  const contents = [];
  let sort = 100;

  contents.push({
    content: content.value,
    type: PostItemTypeEnum.TEXT, // 文字
    sort,
  });

  imageContents.value.map((img) => {
    sort++;
    contents.push({
      content: img.content,
      type: PostItemTypeEnum.IMAGEURL, // 图片
      sort,
    });
  });
  videoContents.value.map((video) => {
    sort++;
    contents.push({
      content: video.content,
      type: PostItemTypeEnum.VIDEOURL, // 视频
      sort,
    });
  });
  attachmentContents.value.map((attachment) => {
    sort++;
    contents.push({
      content: attachment.content,
      type: PostItemTypeEnum.ATTACHMENT, // 附件
      sort,
    });
  });
  if (links.value.length > 0) {
    links.value.map((link) => {
      sort++;
      contents.push({
        content: link,
        type: PostItemTypeEnum.LINKURL, // 链接
        sort,
      });
    });
  }

  submitting.value = true;
  createPost({
    contents,
    tags: Array.from(new Set(tags)),
    users: Array.from(new Set(users)),
    visibility: visitType.value,
  })
    .then((res) => {
      if (res.audit_status === 0) {
        window.$message.success(t('compose.publishSuccessAudit'));
      } else {
        window.$message.success(t('compose.publishSuccess'));
      }
      submitting.value = false;
      emit('post-success', res);

      // 置空
      showLinkSet.value = false;
      showEyeSet.value = false;
      uploadRef.value?.clear();
      fileQueue.value = [];
      content.value = '';
      links.value = [];
      imageContents.value = [];
      videoContents.value = [];
      attachmentContents.value = [];
      visitType.value = defaultVisitType.value;
    })
    .catch((err) => {
      submitting.value = false;
    });
};
const triggerAuth = (key: string) => {
  storeMain.triggerAuth(true);
  storeMain.triggerAuthKey(key);
};
onMounted(() => {
  const defaultVisibility = profile.value.defaultTweetVisibility;
  if (defaultVisibility === 'following') {
    defaultVisitType.value = VisibilityEnum.Following;
  } else if (defaultVisibility === 'public') {
    defaultVisitType.value = VisibilityEnum.PUBLIC;
  } else {
    defaultVisitType.value = VisibilityEnum.PRIVATE;
  }
  visitType.value = defaultVisitType.value;
});
</script>

<style lang="less">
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
                .text-statistic {
                    flex: 0 0 20px;
                    margin-right: 8px;
                    width: 20px;
                    height: 20px;
                    transform: rotate(180deg);

                    // Keep the ring out of the text line box before rotation.
                    svg {
                        display: block;
                    }
                }
            }
        }
    }
    .link-wrap {
        margin-left: 42px;
        margin-right: 42px;
    }
    .eye-wrap {
        margin-left: 64px;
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
.attachment-list-wrap {
    margin-top: 12px;
    margin-left: 42px;
    .n-upload-file-info__thumbnail {
        overflow: hidden;
    }
}
.dark {
    .compose-wrap {
        background-color: var(--dark-surface);
    }
}
</style>

<template>
    <div>
        <main-nav :title="t('compose.md.pageTitle')" :back="true" />

        <n-card size="small" class="main-content-wrap compose-md-card">
            <div class="compose-md-editor-wrap">
                <md-editor
                    class="compose-md-page-editor"
                    :model-value="content"
                    :theme="editorTheme"
                    language="zh-CN"
                    :placeholder="t('compose.md.editorPlaceholder')"
                    :toolbars-exclude="mdToolbarsExclude"
                    no-mermaid
                    no-html
                    @update:model-value="changeContent"
                />
                <div class="draft-tip">{{ t('compose.md.draftTip') }}</div>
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
                <div class="compose-md-toolbar">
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
                                <n-progress
                                    class="text-statistic"
                                    type="circle"
                                    :show-indicator="false"
                                    status="success"
                                    :stroke-width="10"
                                    :percentage="
                                        (content.length / MD_MAX_LENGTH) * 100
                                    "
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
        </n-card>
    </div>
</template>

<script setup lang="ts">
import { useMediaUpload } from '@/composables/useMediaUpload';
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { debounce } from 'lodash';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';

import {
  ImageOutline,
  VideocamOutline,
  AttachOutline,
  CompassOutline,
  EyeOutline,
} from '@vicons/ionicons5';
import { MdEditor } from 'md-editor-v3';
import type { ToolbarNames } from 'md-editor-v3';
import 'md-editor-v3/lib/style.css';
import { createPost } from '@/api/post';
import { parsePostTag, redirectPostEasterEgg } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { textInputError } from '@/utils/text-input';
import { MD_MAX_LENGTH, mdTheme } from '@/utils/markdown';
import { userInfo as fetchUserInfo } from '@/api/auth';
import type { UploadFileInfo, UploadInst } from 'naive-ui';
import { VisibilityEnum, PostItemTypeEnum } from '@/utils/IEnum';

const { t } = useI18n();

const MD_DRAFT_KEY = 'paopao-md-draft';

const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { theme } = storeToRefs(storeMain);
const { userInfo } = storeToRefs(storeUser);
const { profile } = storeToRefs(storeProfile);

const editorTheme = computed(() => mdTheme(theme.value));
// 精简工具栏: 去掉依赖外部CDN或与站点能力重复的项
const mdToolbarsExclude: ToolbarNames[] = [
  'mermaid',
  'katex',
  'image',
  'github',
  'htmlPreview',
  'fullscreen',
];

const submitting = ref(false);
const showLinkSet = ref(false);
const showEyeSet = ref(false);
const content = ref('');
const links = ref([]);

const uploadRef = ref<UploadInst>();
const uploadType = ref('public/image');
const { beforeUpload, processingVideo, videoProgress, cancelVideo } = useMediaUpload(uploadType);
const fileQueue = ref<UploadFileInfo[]>([]);
const imageContents = ref<Item.CommentItemProps[]>([]);
const videoContents = ref<Item.CommentItemProps[]>([]);
const attachmentContents = ref<Item.AttachmentProps[]>([]);
const visitType = ref<VisibilityEnum>(VisibilityEnum.PUBLIC);
const defaultVisitType = ref<VisibilityEnum>(VisibilityEnum);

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

// 草稿自动保存(防误退出丢失长文) 发布成功后清除
const saveDraft = debounce(() => {
  if (content.value.trim().length > 0) {
    localStorage.setItem(MD_DRAFT_KEY, content.value);
  } else {
    localStorage.removeItem(MD_DRAFT_KEY);
  }
}, 500);

const changeContent = (v: string) => {
  if (v.length > MD_MAX_LENGTH) {
    content.value = v.substring(0, MD_MAX_LENGTH);
  } else {
    content.value = v;
  }
  saveDraft();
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

// 发布Markdown长文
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
    type: PostItemTypeEnum.MARKDOWN, // Markdown长文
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

      // 置空并清除草稿
      localStorage.removeItem(MD_DRAFT_KEY);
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

      // 回广场并刷新
      router.replace('/');
      setTimeout(() => {
        storeMain.doRefresh();
      }, 50);
    })
    .catch((err) => {
      submitting.value = false;
    });
};

const ensureLogin = async () => {
  if (!localStorage.getItem(TOKEN_KEY) && userInfo.value.id === 0) {
    storeMain.triggerAuth(true);
    storeMain.triggerAuthKey('signin');
    router.replace({
      name: 'home',
    });
    return false;
  }

  if (userInfo.value.id === 0) {
    try {
      const currentUser = await fetchUserInfo();
      storeUser.updateUserinfo(currentUser);
    } catch (_err) {
      storeUser.userLogout();
      router.replace({
        name: 'home',
      });
      return false;
    }
  }

  return true;
};

onMounted(async () => {
  const allowed = await ensureLogin();
  if (!allowed) {
    return;
  }

  const defaultVisibility = profile.value.defaultTweetVisibility;
  if (defaultVisibility === 'following') {
    defaultVisitType.value = VisibilityEnum.Following;
  } else if (defaultVisibility === 'public') {
    defaultVisitType.value = VisibilityEnum.PUBLIC;
  } else {
    defaultVisitType.value = VisibilityEnum.PRIVATE;
  }
  visitType.value = defaultVisitType.value;

  // 恢复未发布草稿
  const draft = localStorage.getItem(MD_DRAFT_KEY);
  if (draft && draft.trim().length > 0) {
    content.value = draft;
    window.$message.info(t('compose.md.draftRecovered'));
  }
});
</script>

<style lang="less" scoped>
.compose-md-card {
    margin-top: -1px;
    border-radius: 0;

    .compose-md-editor-wrap {
        .compose-md-page-editor {
            height: 560px;
        }
        .draft-tip {
            margin-top: 6px;
            font-size: 12px;
            opacity: 0.55;
        }
    }

    .compose-md-toolbar {
        margin-top: 12px;
        display: flex;
        justify-content: space-between;

        .attachment {
            display: flex;
            align-items: center;
        }

        .submit-wrap {
            display: flex;
            align-items: center;
            .text-statistic {
                margin-right: 8px;
                width: 20px;
                height: 20px;
                transform: rotate(180deg);
            }
        }
    }

    .attachment-list-wrap {
        margin-top: 12px;
        .n-upload-file-info__thumbnail {
            overflow: hidden;
        }
    }

    .link-wrap {
        margin-top: 12px;
    }
    .eye-wrap {
        margin-top: 12px;
    }
}

@media (max-width: 821px) {
    .compose-md-card {
        .compose-md-editor-wrap {
            .compose-md-page-editor {
                height: 420px;
            }
        }
    }
}
</style>

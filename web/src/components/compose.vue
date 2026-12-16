<!-- Writing a post. The words and the photos lead; everything around them stays quiet. A short text is set a little larger and settles to reading size as it grows. -->
<template>
  <div class="compose">
    <form v-if="userInfo.id > 0 && storeUser.hasPermission('post.create')" class="compose-form" @submit.prevent="submitPost" @dragover="onDragOver" @dragleave="onDragLeave" @drop="onDrop" @paste="onPaste" @keydown.ctrl.enter="submitPost" @keydown.meta.enter="submitPost">
      <header class="compose-head">
        <SAvatar :src="userInfo.avatar" :name="userInfo.nickname" :size="40" />
        <b class="truncate">{{ userInfo.nickname }}</b>
        <SMenu v-if="allowTweetVisibility && storeUser.hasPermission('content.upload')" :align="'start'" :title="t('compose.visibilityTitle')" :options="visibilityMenu" @select="(key) => { visitType = Number(key) }">
          <button type="button" class="composer-visibility" :aria-label="`${t('compose.visibilityTitle')} ${visibility.label}`"><component :is="visibility.icon" /><span>{{ visibility.label }}</span><i-ph-caret-down-bold class="composer-caret" /></button>
        </SMenu>
        <button type="button" class="compose-long" :aria-label="t('compose.enterMarkdownEditor')" @click.stop="goMarkdownEditor"><span class="roll"><span :data-text="t('compose.writeLong')">{{ t('compose.writeLong') }}</span></span><i-ph-arrow-up-right-bold /></button>
      </header>

      <div ref="scrollRef" class="compose-page" :class="{ 'has-tray': fileQueue.length > 0 || processingVideo || panel }">
        <div class="compose-words">
          <div ref="sheetRef" class="compose-sheet" :style="type">
            <SMention ref="inputRef" class="compose-text" :value="content" :loading="loading" :prefix="['@', '#']" :options="optionsRef" :min-rows="1" :max-rows="999" :placeholder="hint" :aria-label="hint" @search="handleSearch" @update:value="changeContent" />
          </div>
          <Transition name="expand">
            <div v-if="showLinkSet" class="compose-links"><div class="composer-links"><SDynamicInput v-model:value="links" :placeholder="t('compose.linkPlaceholder')" :min="0" :max="3" :add-label="t('compose.createLink')" /></div></div>
          </Transition>
        </div>
        <div class="compose-side"><compose-panel v-if="panel" v-model:draft="panel" @remove="panel = undefined" /><compose-tray :files="fileQueue" :processing="processingVideo" :progress="videoProgress" :busy="uploading || processingVideo" @remove="(file) => uploadRef?.remove(file)" @retry="retryFailed" @cancel="cancelVideo" /></div>
      </div>

      <footer class="compose-bar">
        <SUpload
          ref="uploadRef" class="composer-tools" list="none" :disabled="processingVideo" multiple :max="9" :accept="accept"
          :action="uploadGateway" :headers="{ Authorization: uploadToken }" :data="{ type: uploadType }" :file-list="fileQueue"
          @before-upload="prepareUpload" @finish="finishUpload" @error="failUpload" @remove="removeUpload" @update:file-list="updateUpload"
        >
          <template #default="{ open }">
            <template v-if="storeUser.hasPermission('content.upload')">
              <STooltip v-for="tool in mediaTools" :key="tool.type" :text="tool.label">
                <SButton icon variant="plain" :aria-label="tool.label" :disabled="tool.disabled" @click="pickFiles(tool.type, open)"><component :is="tool.icon" /></SButton>
              </STooltip>
              <STooltip :text="t('compose.addLink')">
                <SButton icon variant="plain" :aria-label="t('compose.addLink')" :aria-expanded="showLinkSet" @click.stop="switchLink"><i-ph-link-simple /></SButton>
              </STooltip>
            </template>
            <SMenu align="start" :title="t('panel.add')" :options="panelMenu" @select="(key) => startPanel(key as PanelKind)"><SButton icon variant="plain" :aria-label="t('panel.add')" :aria-expanded="!!panel"><i-ph-hand-waving /></SButton></SMenu>
          </template>
        </SUpload>
        <Transition name="pop"><span v-if="remaining <= 100" class="composer-count num" :class="{ 'is-full': remaining <= 0 }">{{ remaining }}</span></Transition>
        <SButton type="submit" variant="prominent" size="lg" :loading="submitting" :disabled="processingVideo || fileQueue.some((file) => file.status !== 'finished')">{{ t('compose.publish') }}</SButton>
        <SProgress class="composer-line" :value="fill" :tone="fill >= 100 ? 'red' : 'accent'" :label="t('compose.charCount', { count: content.length })" />
      </footer>
      <Transition name="flood"><div v-if="dropping" class="compose-drop" aria-hidden="true"><b class="lift"><span>{{ t('compose.dropImages') }}</span></b></div></Transition>
    </form>

    <div v-else-if="userInfo.id > 0" class="compose-gate"><GuestVerifyHint /></div>
    <div v-else class="compose-gate">
      <h2 class="lift"><span>{{ t('compose.loginBanner') }}</span></h2>
      <p>{{ t('compose.loginHint') }}</p>
      <div class="row wrap">
        <SButton variant="prominent" size="lg" @click="triggerAuth('signin')">{{ t('compose.login') }}</SButton>
        <SButton v-if="profile.allowUserRegister" variant="gray" size="lg" @click="triggerAuth('signup')">{{ t('compose.register') }}</SButton>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
interface Draft {
  userId: number;
  content: string;
  links: string[];
  visibility: number;
  uploadType: string;
  files: import('@/ui').UploadFileInfo[];
  images: Item.CommentItemProps[];
  videos: Item.CommentItemProps[];
  attachments: Item.AttachmentProps[];
  panel?: import('@/utils/panel').PanelDraft;
}
let draft: Draft | undefined;
</script>

<script setup lang="ts">
import GuestVerifyHint from '@/components/guest-verify-hint.vue';
import '@/design/composer.css';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { ref, computed, nextTick, onBeforeUnmount, onMounted, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';
import { debounce } from '@/utils/debounce';

import { createPost } from '@/api/post';
import { parsePostTag, redirectPostEasterEgg } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { textInputError } from '@/utils/text-input';
import type { MentionOption, UploadFileInfo, UploadInst } from '@/ui';
import ComposePanel from '@/components/compose-panel.vue';
import { buildPanel, newPanelDraft, type PanelDraft } from '@/utils/panel';
import type { PanelKind } from '@/api/community';
import { PANEL_CONTENT } from '@/composables/usePanels';
import PollIcon from '~icons/ph/chart-bar-horizontal';
import AskIcon from '~icons/ph/question';
import TeamIcon from '~icons/ph/users-three';
import { videoPoster } from '@/utils/videoPoster';
import ImageIcon from '~icons/ph/image';
import VideoIcon from '~icons/ph/video-camera';
import ZipIcon from '~icons/ph/paperclip';
import PublicIcon from '~icons/ph/globe-simple-bold';
import PrivateIcon from '~icons/ph/lock-simple-bold';
import FollowingIcon from '~icons/ph/users-bold';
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
const content = ref('');
const links = ref<string[]>([]);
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

/* ---------- 投票 / 求助 / 招募 / 项目进展 ---------- */
const panel = ref<PanelDraft>();
const hint = computed(() => t(panel.value ? `panel.placeholder.${panel.value.kind}` : 'compose.placeholder'));
const panelMenu = computed(() => [{ kind: 'poll', icon: PollIcon }, { kind: 'question', icon: AskIcon }, { kind: 'team', icon: TeamIcon }].map(({ kind, icon }) => ({ key: kind, label: t(`panel.kind.${kind}`), icon, checked: panel.value?.kind === kind })));
const startPanel = (kind: PanelKind, project?: { id: number; title: string }) => {
  if (panel.value?.kind !== kind || project) panel.value = newPanelDraft(kind, project);
};

const visibilities = computed(() => {
  let res = [
    { value: VisibilityEnum.PUBLIC, label: t('compose.visibilityPublic'), icon: PublicIcon },
    { value: VisibilityEnum.PRIVATE, label: t('compose.visibilityPrivate'), icon: PrivateIcon },
    { value: VisibilityEnum.Following, label: t('compose.visibilityFollowing'), icon: FollowingIcon },
  ];
  return res;
});

const visibility = computed(() => visibilities.value.find((item) => item.value === visitType.value) ?? visibilities.value[0]);
const visibilityMenu = computed(() => visibilities.value.map((item) => ({ key: String(item.value), label: item.label, icon: item.icon, checked: item.value === visitType.value })));

// Closing the panel drops blank rows but keeps it open while a link is still attached,
// so nothing is published that the writer cannot see.
const focusLink = async () => {
  await nextTick();
  scrollRef.value?.querySelector<HTMLInputElement>('.composer-links input')?.focus({ preventScroll: true });
};
const switchLink = () => {
  if (!showLinkSet.value) {
    if (!links.value.length) links.value = [''];
    showLinkSet.value = true;
    void focusLink();
    return;
  }
  links.value = links.value.filter((link) => link.trim());
  showLinkSet.value = links.value.length > 0;
};

// Only the latest query may fill the list.
let suggestRun = 0;
// 加载at用户列表
const loadSuggestionUsers = debounce((k: string) => {
  const run = suggestRun;
  Api.v1.suggest.get.users({
    k,
  })
    .then((res) => {
      if (run !== suggestRun) return;
      let options: MentionOption[] = [];
      res.suggest.forEach((i) => {
        options.push({
          label: i,
          value: i,
        });
      });
      optionsRef.value = options;
      void revealSuggestions();
      loading.value = false;
    })
    .catch(() => {
      if (run !== suggestRun) return;
      loading.value = false;
    });
}, 200);

// 加载推荐tag列表
const loadSuggestionTags = debounce((k: string) => {
  const run = suggestRun;
  Api.v1.suggest.get.tags({
    k,
  })
    .then((res) => {
      if (run !== suggestRun) return;
      let options: MentionOption[] = [];
      res.suggest.forEach((i) => {
        options.push({
          label: i,
          value: i,
        });
      });
      optionsRef.value = options;
      void revealSuggestions();
      loading.value = false;
    })
    .catch(() => {
      if (run !== suggestRun) return;
      loading.value = false;
    });
}, 200);

let searchedPrefix = '';
const handleSearch = (k: string, prefix: string) => {
  // People must not linger in the list once a topic is being typed.
  if (prefix !== searchedPrefix) optionsRef.value = [];
  searchedPrefix = prefix;
  suggestRun++;
  loading.value = true;
  if (prefix === '@') {
    loadSuggestionUsers(k);
  } else {
    loadSuggestionTags(k);
  }
};
// 跳转独立的Markdown长文编辑页
const goMarkdownEditor = () => {
  // Already there means no route change to close the sheet for us.
  storeMain.triggerCompose(false);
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

const uploading = computed(() => fileQueue.value.some((file) => file.status === 'uploading' || file.status === 'pending'));
const mediaTools = computed(() => {
  const full = processingVideo.value || uploading.value || fileQueue.value.length === 9;
  const started = fileQueue.value.length > 0;
  return [
    { type: 'public/image', label: t('compose.addImage'), icon: ImageIcon, disabled: full || (started && uploadType.value === 'public/video'), shown: true },
    { type: 'public/video', label: t('compose.addVideo'), icon: VideoIcon, disabled: full || (started && uploadType.value !== 'public/video'), shown: profile.value.allowTweetVideo },
    { type: 'attachment', label: t('compose.addAttachment'), icon: ZipIcon, disabled: full || (started && uploadType.value === 'public/video'), shown: profile.value.allowTweetAttachment },
  ].filter((tool) => tool.shown);
});
const accept = computed(() => ({
  'public/image': 'image/png,image/jpeg,image/gif,image/webp',
  'public/video': 'video/mp4,video/quicktime,video/webm',
})[uploadType.value] ?? '.zip,application/zip');
const pickFiles = async (type: string, open: () => void) => {
  setUploadType(type);
  // The file dialog reads `accept` from the DOM.
  await nextTick();
  open();
};
/** Pasted or dropped pictures follow the same rules as the picture button. */
const addImages = async (files: File[]) => {
  const images = files.filter((file) => file.type.startsWith('image/'));
  if (!images.length || !storeUser.hasPermission('content.upload') || mediaTools.value[0].disabled) return;
  setUploadType('public/image');
  await nextTick();
  await uploadRef.value?.add(images);
};
const prepareUpload = async (data: { file: UploadFileInfo }) => {
  const allowed = await beforeUpload(data);
  if (allowed && uploadType.value === 'public/video' && data.file.file) data.file.thumbnailUrl = await videoPoster(data.file.file);
  return allowed;
};
const kindOf = (file: UploadFileInfo) => (file.type?.startsWith('image/') ? 'public/image' : file.type?.startsWith('video/') ? 'public/video' : 'attachment');
// One request type at a time: every file of the first failed kind goes again.
const retryFailed = async () => {
  if (uploading.value || processingVideo.value) return;
  const failed = fileQueue.value.filter((file) => file.status === 'error');
  if (!failed.length) return;
  const type = kindOf(failed[0]);
  const again = failed.filter((file) => kindOf(file) === type);
  setUploadType(type);
  await nextTick();
  for (const file of again) await uploadRef.value?.remove(file);
  await uploadRef.value?.add(again.flatMap((file) => (file.file ? [file.file] : [])));
};
/** Uploads finish in any order; publish them in the order the writer sees. */
const inQueueOrder = <T extends { id: unknown }>(items: T[]) => {
  const at = (item: T) => fileQueue.value.findIndex((file) => file.id === item.id);
  return [...items].sort((a, b) => at(a) - at(b));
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
      return;
    }
    window.$message.error(data.msg || t('compose.uploadFailed'));
  } catch {
    window.$message.error(t('compose.uploadFailed'));
  }
  // Without a stored address the file would silently be missing from the post.
  return { ...file, status: 'error' };
};
const failUpload = ({ event }: any): any => {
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
  } catch {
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
  if (submitting.value || processingVideo.value || fileQueue.value.some((file) => file.status !== 'finished')) return;
  const error = textInputError(content.value);
  if (error) return window.$message.warning(t(error));
  const filledLinks = links.value.map((link) => link.trim()).filter(Boolean);
  if (filledLinks.some((link) => !/^https?:\/\/\S+$/.test(link))) {
    showLinkSet.value = true;
    return window.$message.warning(t('compose.linkInvalid'));
  }

  const spec = panel.value && buildPanel(panel.value);
  if (typeof spec === 'string') return window.$message.warning(t(spec));

  // 解析用户at及tag
  let { tags, users } = parsePostTag(content.value);

  const contents = [];
  let sort = 100;

  contents.push({
    content: content.value,
    type: PostItemTypeEnum.TEXT, // 文字
    sort,
  });

  inQueueOrder(imageContents.value).map((img) => {
    sort++;
    contents.push({
      content: img.content,
      type: PostItemTypeEnum.IMAGEURL, // 图片
      sort,
    });
  });
  inQueueOrder(videoContents.value).map((video) => {
    sort++;
    contents.push({
      content: video.content,
      type: PostItemTypeEnum.VIDEOURL, // 视频
      sort,
    });
  });
  inQueueOrder(attachmentContents.value).map((attachment) => {
    sort++;
    contents.push({
      content: attachment.content,
      type: PostItemTypeEnum.ATTACHMENT, // 附件
      sort,
    });
  });
  if (filledLinks.length > 0) {
    filledLinks.map((link) => {
      sort++;
      contents.push({
        content: link,
        type: PostItemTypeEnum.LINKURL, // 链接
        sort,
      });
    });
  }

  if (spec) contents.push({ content: JSON.stringify(spec), type: PANEL_CONTENT, sort: ++sort });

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
      uploadRef.value?.clear();
      fileQueue.value = [];
      content.value = '';
      links.value = [];
      panel.value = undefined;
      imageContents.value = [];
      videoContents.value = [];
      attachmentContents.value = [];
      visitType.value = defaultVisitType.value;
      draft = undefined;
    })
    .catch(() => {
      submitting.value = false;
    });
};
const inputRef = ref<{ focus: () => void; el: HTMLTextAreaElement | null }>();
const scrollRef = ref<HTMLElement>();
// Near the toolbar the list opens above the line being typed.
const revealSuggestions = async () => {
  await nextTick();
  const list = scrollRef.value?.querySelector<HTMLElement>('.s-mention-pop');
  const floor = scrollRef.value?.getBoundingClientRect().bottom ?? 0;
  if (!list) return;
  list.style.translate = '';
  const line = Number.parseFloat(getComputedStyle(inputRef.value!.el!).lineHeight) || 24;
  if (list.getBoundingClientRect().bottom > floor) list.style.translate = `0 calc(-100% - ${line + 12}px)`;
};
// The largest size at which the text still fills its sheet without scrolling, between
// 1.75rem and reading size. Estimated from character widths, so it costs nothing to run per key.
const sheetRef = ref<HTMLElement>();
const sheet = ref({ width: 0, height: 0 });
const weigh = (line: string) => [...line].reduce((sum, char) => sum + (char.charCodeAt(0) > 0x2e7f ? 1 : /[A-Z@#%&MW]/.test(char) ? 0.7 : 0.54), 0);
const type = computed(() => {
  const { width, height } = sheet.value;
  if (!width) return {};
  const least = 18;
  const most = width < 600 ? 24 : 28;
  const lines = (content.value || t('compose.placeholder')).split('\n').map(weigh);
  const leading = (size: number) => 1.65 - 0.2 * (size - least) / (28 - least);
  const fits = (size: number) => lines.reduce((sum, line) => sum + Math.max(1, Math.ceil((line * size) / (width * 0.97))), 0) * size * leading(size) <= height * 0.94;
  let low = least; let high = most;
  if (fits(most)) low = most;
  else for (let i = 0; i < 7; i++) { const mid = (low + high) / 2; if (fits(mid)) low = mid; else high = mid; }
  const large = low >= 22;
  return { '--fs': `${low.toFixed(1)}px`, '--lh': leading(low).toFixed(3), '--fw': large ? '600' : '400', '--ls': large ? '-0.015em' : '0em' };
});
const sized = new ResizeObserver(([entry]) => { sheet.value = { width: entry.contentRect.width, height: entry.contentRect.height }; });
watch(sheetRef, (node) => { sized.disconnect(); if (node) sized.observe(node); }, { flush: 'post' });
onBeforeUnmount(() => sized.disconnect());
const remaining = computed(() => maxInputLength.value - content.value.length);
const fill = computed(() => (content.value.length / maxInputLength.value) * 100);

const dropping = ref(false);
const hasFiles = (event: DragEvent) => !!event.dataTransfer?.types.includes('Files');
const onDragOver = (event: DragEvent) => { if (hasFiles(event)) { event.preventDefault(); dropping.value = true; } };
const onDragLeave = (event: DragEvent) => { if (!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node)) dropping.value = false; };
const onDrop = (event: DragEvent) => {
  dropping.value = false;
  if (!hasFiles(event)) return;
  event.preventDefault();
  void addImages([...(event.dataTransfer?.files ?? [])]);
};
const onPaste = (event: ClipboardEvent) => {
  const files = [...(event.clipboardData?.files ?? [])];
  // Rich text can carry a rendered picture of itself; the text is what was meant.
  if (!files.length || event.clipboardData?.getData('text/plain')) return;
  event.preventDefault();
  void addImages(files);
};

// The sheet unmounts when it closes. What was written stays until it is published.
const keepDraft = () => {
  const files = fileQueue.value.filter((file) => file.status === 'finished');
  const filledLinks = links.value.filter((link) => link.trim());
  if (!content.value && !files.length && !filledLinks.length && !panel.value) { draft = undefined; return; }
  draft = {
    userId: userInfo.value.id, content: content.value, links: filledLinks, visibility: visitType.value, uploadType: uploadType.value, files,
    images: [...imageContents.value], videos: [...videoContents.value], attachments: [...attachmentContents.value], panel: panel.value,
  };
};
const restoreDraft = () => {
  if (!draft || draft.userId !== userInfo.value.id) return;
  content.value = draft.content;
  links.value = draft.links;
  showLinkSet.value = draft.links.length > 0;
  visitType.value = draft.visibility;
  uploadType.value = draft.uploadType;
  fileQueue.value = draft.files;
  imageContents.value = draft.images;
  videoContents.value = draft.videos;
  attachmentContents.value = draft.attachments;
  panel.value = draft.panel;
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
  restoreDraft();
  const begin = storeMain.composeStart;
  if (begin) startPanel(begin.kind, begin.project);
  // Phones keep the keyboard down until the writer asks for it.
  if (window.matchMedia('(pointer: fine)').matches) void nextTick(() => inputRef.value?.focus());
});
onBeforeUnmount(keepDraft);
</script>

<style>
.compose { display: flex; flex: 1; flex-direction: column; min-width: 0; min-height: 0; } .compose-form { position: relative; display: flex; flex: 1; flex-direction: column; min-height: 0; }
.compose-head { display: flex; flex: none; align-items: center; gap: 14px; min-height: 92px; padding: 0 calc(var(--gutter) + 56px) 0 var(--gutter); } .compose-head > b { min-width: 0; font: 600 1rem / 1.4 var(--font); }
.compose-long { display: inline-flex; flex: none; align-items: center; gap: 6px; min-height: 44px; margin-left: auto; font: 600 1rem / 1.4 var(--font); } .compose-long svg { transition: transform 420ms var(--ease-out); } .compose-long:hover svg { transform: translate(3px, -3px); }
.compose-page { display: grid; flex: 1; gap: clamp(32px, 5vw, 88px); grid-template-columns: minmax(0, 1fr); min-height: 0; padding: 8px var(--gutter) 24px; } .compose-page.has-tray { grid-template-columns: minmax(0, 1fr) clamp(340px, 41vw, 600px); }
.compose-words { display: flex; flex-direction: column; gap: 20px; min-width: 0; min-height: 0; } .compose-sheet { position: relative; flex: 1; max-width: 46rem; min-height: 0; } .compose-sheet .s-mention { height: 100%; }
/* The type settles; the box it sits in never moves. */
.compose-sheet textarea.compose-text { height: 100% !important; overflow: auto; overscroll-behavior: contain; font-family: var(--font-display); font-size: var(--fs, 1.75rem); font-weight: var(--fw, 600); line-height: var(--lh, 1.45); letter-spacing: var(--ls, -0.015em); transition: font-size 420ms var(--ease-out), line-height 420ms var(--ease-out), letter-spacing 420ms var(--ease-out); caret-color: var(--label); scrollbar-width: none; } .compose-sheet textarea.compose-text::placeholder { color: color-mix(in srgb, var(--label) 66%, var(--accent)); }
.compose .s-mention-pop { max-height: 236px; letter-spacing: 0; } .compose-links { flex: none; max-width: 640px; } .compose .s-input { border-color: color-mix(in srgb, var(--label) 45%, transparent); } .compose ::placeholder { color: color-mix(in srgb, var(--label) 72%, var(--accent)); }
.compose-side { display: grid; align-content: start; gap: 24px; grid-template-columns: minmax(0, 1fr); min-height: 0; overflow: auto; overscroll-behavior: contain; scrollbar-width: none; }
.compose-bar { position: relative; display: flex; flex: none; align-items: center; gap: 20px; margin: 0 var(--gutter); padding: 16px 0 calc(26px + var(--safe-b)); border-top: 1px solid var(--label); transform-origin: 0 50%; } .compose-bar .composer-line { right: calc(var(--gutter) * -1); left: calc(var(--gutter) * -1); width: auto; }
/* On green, the flood is white. */
.compose .s-btn.is-prominent, .compose-gate .s-btn.is-tinted { background-image: linear-gradient(#fff, #fff); } .compose .s-btn.is-tinted { background: none; padding: 0; } .compose-gate .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
.compose-drop { position: absolute; inset: 0; z-index: 2; display: flex; align-items: flex-end; padding: var(--gutter); background: var(--surface); font: 750 clamp(2.5rem, 1.5rem + 3vw, 4.5rem) / 1.05 var(--font-display); letter-spacing: -0.035em; pointer-events: none; } .flood-enter-active { transition: clip-path 520ms var(--tide); } .flood-leave-active { transition: clip-path 360ms var(--tide); } .flood-enter-from, .flood-leave-to { clip-path: inset(100% 0 0 0); } .flood-enter-to, .flood-leave-from { clip-path: inset(0); }
.compose-gate { display: flex; flex: 1; flex-direction: column; justify-content: flex-end; gap: 20px; padding: 92px var(--gutter) var(--gutter); } .compose-gate h2 { font: var(--text-title-1); } .compose-gate .verify-hint { align-items: flex-end; border: 0; flex-wrap: wrap; gap: 28px; padding: 0; background: none; } .compose-gate .verify-hint-icon { display: none; } .compose-gate .verify-hint-text { flex: 1 1 320px; } .compose-gate .verify-hint-text p { max-width: 26em; color: var(--label); font: var(--text-title-2); letter-spacing: -0.02em; } .compose-gate .verify-hint .s-btn { --h: var(--control-lg); margin: 0; padding: 0 24px; color: #fff; background-color: var(--label); } .compose-gate .verify-hint .s-btn:hover { color: var(--label); }
@media (max-width: 821px) {
  .compose-head { min-height: calc(64px + var(--safe-t)); padding-top: var(--safe-t); gap: 10px; touch-action: none; } .compose-head > b { display: none; }
  .compose-page.has-tray { display: flex; flex-direction: column; gap: 16px; } .compose-page.has-tray .compose-words { flex: 1 1 0; min-height: 96px; } .compose-side:empty { display: none; } .compose-side { flex: 0 1 auto; max-height: 62%; margin: 0 calc(var(--gutter) * -1); } .compose-side > .cpanel { margin: 0 var(--gutter); } .compose-page { padding-bottom: 16px; }
  .compose-bar { gap: 14px; padding: 10px 0 calc(18px + var(--safe-b)); }
}
</style>

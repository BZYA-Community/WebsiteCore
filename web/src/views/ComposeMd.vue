<!-- The article writer: white paper, one large line for the title, and the page itself scrolls. -->
<template>
  <SPage class="writer" :title="t('compose.md.pageTitle')" back :large="false">
    <template #toolbar>
      <SSegmented class="writer-modes" :value="shownMode" :options="modes" :label="t('compose.md.modeLabel')" @update:value="setMode" />
      <SButton variant="prominent" :loading="submitting" :disabled="processingVideo || fileQueue.some((file) => file.status !== 'finished')" @click="submitPost">{{ t('compose.publish') }}</SButton>
    </template>

    <div class="writer-title"><textarea ref="titleRef" :value="title" rows="1" :readonly="shownMode === 'preview'" :placeholder="t('compose.md.titlePlaceholder')" :aria-label="t('compose.md.titlePlaceholder')" @input="changeTitle(($event.target as HTMLTextAreaElement).value)" @keydown.enter="leaveTitle" @keydown.down="downFromTitle" @paste="pasteImages" @keydown.ctrl.s.prevent="saveNow" @keydown.meta.s.prevent="saveNow" /></div>

    <div class="writer-desk" :class="[`is-${shownMode}`, { 'has-extras': fileQueue.length || processingVideo || showLinkSet }]">
      <md-editor
        ref="editorRef" class="writer-editor" :class="`is-${shownMode}`" :model-value="body" :theme="editorTheme" :language="locale === 'en' ? 'en-US' : 'zh-CN'" :placeholder="t('compose.md.editorPlaceholder')"
        :toolbars-exclude="mdToolbarsExclude" :footers="[]" :preview="false" no-mermaid no-echarts no-html @update:model-value="changeBody" @on-save="saveNow" @on-upload-img="addImages"
      />
      <aside v-if="fileQueue.length || processingVideo || showLinkSet" class="writer-extras">
        <compose-tray :files="fileQueue" :processing="processingVideo" :progress="videoProgress" :busy="uploading || processingVideo" @remove="(file) => uploadRef?.remove(file)" @retry="retryFailed" @cancel="cancelVideo" />
        <Transition name="expand">
          <div v-if="showLinkSet"><div class="composer-links"><SDynamicInput v-model:value="links" :placeholder="t('compose.linkPlaceholder')" :min="0" :max="3" :add-label="t('compose.createLink')" /></div></div>
        </Transition>
      </aside>
    </div>

    <footer class="writer-dock">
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
        </template>
      </SUpload>
      <p class="writer-draft" :title="t('compose.md.draftTip')" role="status"><Transition name="fade" mode="out-in"><span :key="draftState">{{ draftState === 'saving' ? t('compose.md.draftSaving') : draftState === 'saved' ? t('compose.md.draftSavedState') : t('compose.md.draftTip') }}</span></Transition></p>
      <b v-if="content.length" class="num writer-words">{{ t('compose.md.length', { count: content.length.toLocaleString() }) }}</b>
      <SMenu v-if="allowTweetVisibility && storeUser.hasPermission('content.upload')" :align="'end'" :title="t('compose.visibilityTitle')" :options="visibilityMenu" @select="(key) => { visitType = Number(key) }">
        <button type="button" class="composer-visibility" :aria-label="`${t('compose.visibilityTitle')} ${visibility.label}`"><component :is="visibility.icon" /><span>{{ visibility.label }}</span><i-ph-caret-down-bold class="composer-caret" /></button>
      </SMenu>
      <SProgress class="composer-line" :value="(content.length / MD_MAX_LENGTH) * 100" :tone="content.length >= MD_MAX_LENGTH ? 'red' : 'accent'" :label="t('compose.charCount', { count: content.length })" />
    </footer>
  </SPage>
</template>

<script setup lang="ts">
import { useMediaUpload } from '@/composables/useMediaUpload';
import { ref, computed, nextTick, onBeforeUnmount, onMounted, watch } from 'vue';
import { onBeforeRouteLeave, useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { debounce } from '@/utils/debounce';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';

import { MdEditor } from 'md-editor-v3';
import type { ExposeParam, ToolbarNames } from 'md-editor-v3';
import 'md-editor-v3/lib/style.css';
import '@/design/editor.css';
import '@/design/composer.css';
import { createPost } from '@/api/post';
import { parsePostTag, redirectPostEasterEgg } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { textInputError } from '@/utils/text-input';
import { MD_MAX_LENGTH, mdTheme } from '@/utils/markdown';
import { userInfo as fetchUserInfo } from '@/api/auth';
import { mediaQuery, useDialog } from '@/ui';
import type { UploadFileInfo, UploadInst } from '@/ui';
import { videoPoster } from '@/utils/videoPoster';
import ImageIcon from '~icons/ph/image';
import VideoIcon from '~icons/ph/video-camera';
import ZipIcon from '~icons/ph/paperclip';
import PublicIcon from '~icons/ph/globe-simple-bold';
import PrivateIcon from '~icons/ph/lock-simple-bold';
import FollowingIcon from '~icons/ph/users-bold';
import { VisibilityEnum, PostItemTypeEnum } from '@/utils/IEnum';

const { t, locale } = useI18n();
const dialog = useDialog();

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
  // The switch in the top bar does this, on phones too.
  'preview',
  'previewOnly',
];

type WriterMode = 'edit' | 'split' | 'preview';
const MODE_KEY = 'starisle-writer-mode';
const editorRef = ref<ExposeParam>();
const narrow = mediaQuery('(max-width: 1100px)');
const mode = ref<WriterMode>(localStorage.getItem(MODE_KEY) === 'split' ? 'split' : 'edit');
const shownMode = computed<WriterMode>(() => (narrow.value && mode.value === 'split' ? 'edit' : mode.value));
const modes = computed(() => [
  { value: 'edit', label: t('compose.md.modeEdit') },
  ...(narrow.value ? [] : [{ value: 'split', label: t('compose.md.modeSplit') }]),
  { value: 'preview', label: t('compose.md.modePreview') },
]);
const setMode = (value: string | number) => {
  mode.value = value as WriterMode;
  if (value !== 'preview') localStorage.setItem(MODE_KEY, String(value));
};
const applyMode = async () => {
  const editor = editorRef.value;
  if (!editor) return;
  if (shownMode.value === 'preview') { editor.togglePreviewOnly(true); return; }
  editor.togglePreviewOnly(false);
  await nextTick();
  editor.togglePreview(shownMode.value === 'split');
};
watch(shownMode, applyMode);

const submitting = ref(false);
const showLinkSet = ref(false);
const content = ref('');
const links = ref<string[]>([]);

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
  const input = document.querySelector<HTMLInputElement>('.writer-extras .composer-links input');
  input?.focus({ preventScroll: true });
  window.setTimeout(() => input?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }), 340);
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

const draftState = ref<'' | 'saving' | 'saved'>('');
watch(content, () => { draftState.value = 'saving'; }, { flush: 'sync' });

// 草稿自动保存(防误退出丢失长文) 发布成功后清除
const saveDraft = debounce(() => {
  if (content.value.trim().length > 0) {
    localStorage.setItem(MD_DRAFT_KEY, content.value);
  } else {
    localStorage.removeItem(MD_DRAFT_KEY);
  }
  draftState.value = content.value.trim().length > 0 ? 'saved' : '';
}, 500);
const flushDraft = () => saveDraft.flush();
const saveNow = () => {
  saveDraft();
  saveDraft.flush();
  if (draftState.value) window.$message.success(t('compose.md.draftSaved'));
};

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

// The title is the article's first heading: `# Title`. Both fields write into the one
// Markdown text that is drafted and published.
const title = ref('');
const body = ref('');
const titleRef = ref<HTMLTextAreaElement>();
const article = (head: string, text: string) => (head.trim() ? `# ${head}\n\n${text}` : text);
const openArticle = (text: string) => {
  const found = text.match(/^# +([^\n]+)(?:\n+|$)/);
  title.value = found ? found[1].trimEnd() : '';
  body.value = found ? text.slice(found[0].length) : text;
  content.value = text;
};
const changeBody = (text: string) => {
  const head = article(title.value, '');
  changeContent(head + text);
  body.value = content.value.slice(head.length);
};
const fitTitle = () => { const node = titleRef.value; if (node) { node.style.height = 'auto'; node.style.height = `${node.scrollHeight}px`; } };
const changeTitle = (text: string) => {
  // A whole article pasted here: its first line is the title, the rest is the text.
  const [first, ...rest] = text.replace(/^\s*\n/, '').split(/\r?\n/);
  if (rest.some((line) => line.trim())) {
    title.value = '';
    openArticle(article(first.replace(/^#+\s+/, ''), rest.join('\n').trim() + (body.value ? `\n\n${body.value}` : '')).slice(0, MD_MAX_LENGTH));
    changeContent(content.value);
    return;
  }
  const room = MD_MAX_LENGTH - body.value.length - 4;
  title.value = text.replace(/\s*\n\s*/g, ' ').slice(0, Math.max(0, Math.min(200, room)));
  if (titleRef.value && titleRef.value.value !== title.value) titleRef.value.value = title.value;
  changeContent(article(title.value, body.value));
};
const toBody = () => editorRef.value?.focus('start');
const leaveTitle = (event: KeyboardEvent) => { if (event.isComposing) return; event.preventDefault(); toBody(); };
const downFromTitle = (event: KeyboardEvent) => { if (!event.isComposing && titleRef.value?.selectionStart === title.value.length) { event.preventDefault(); toBody(); } };
const pasteImages = (event: ClipboardEvent) => {
  const files = [...(event.clipboardData?.files ?? [])];
  if (!files.length || event.clipboardData?.getData('text/plain')) return;
  event.preventDefault();
  void addImages(files);
};
// On narrow screens attachments sit below the text; show where the first one went.
watch(() => fileQueue.value.length, async (now, before) => {
  if (before || !now || !narrow.value) return;
  await nextTick();
  document.querySelector('.writer-extras')?.scrollIntoView({ block: 'center', behavior: 'smooth' });
});
watch([title, locale], () => nextTick(fitTitle));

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

// 发布Markdown长文
const submitPost = () => {
  if (submitting.value || processingVideo.value || fileQueue.value.some((file) => file.status !== 'finished')) return;
  const error = textInputError(content.value);
  if (error) return window.$message.warning(t(error));
  const filledLinks = links.value.map((link) => link.trim()).filter(Boolean);
  if (filledLinks.some((link) => !/^https?:\/\/\S+$/.test(link))) {
    showLinkSet.value = true;
    return window.$message.warning(t('compose.linkInvalid'));
  }

  // 解析用户at及tag
  let { tags, users } = parsePostTag(content.value);

  const contents = [];
  let sort = 100;

  contents.push({
    content: content.value,
    type: PostItemTypeEnum.MARKDOWN, // Markdown长文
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
      uploadRef.value?.clear();
      fileQueue.value = [];
      openArticle('');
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
    .catch(() => {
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
    } catch {
      storeUser.userLogout();
      router.replace({
        name: 'home',
      });
      return false;
    }
  }

  return true;
};

// Text is drafted; uploads and links are not, so leaving would lose them.
onBeforeRouteLeave(() => {
  flushDraft();
  if (!fileQueue.value.length && !processingVideo.value && !links.value.some((link) => link.trim())) return true;
  return new Promise<boolean>((resolve) => {
    dialog.warning({
      title: t('compose.md.leaveTitle'), content: t('compose.md.leaveContent'),
      positiveText: t('compose.md.leaveConfirm'), negativeText: t('compose.md.leaveStay'),
      onPositiveClick: () => resolve(true), onNegativeClick: () => resolve(false), onClose: () => resolve(false),
    });
  });
});
let titleSized: ResizeObserver | undefined;
onBeforeUnmount(() => {
  titleSized?.disconnect();
  flushDraft();
  window.removeEventListener('pagehide', flushDraft);
});

onMounted(async () => {
  window.addEventListener('pagehide', flushDraft);
  void applyMode();
  titleSized = new ResizeObserver(fitTitle);
  if (titleRef.value) titleSized.observe(titleRef.value.parentElement!);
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
    openArticle(draft);
    draftState.value = 'saved';
    window.$message.info(t('compose.md.draftRecovered'));
  }
});
</script>

<style>
.writer.s-page { --dock-h: 72px; padding-bottom: 0; } .writer-modes.s-seg { margin-right: 12px; }
.writer-title { padding: clamp(24px, 3.4vw, 52px) 0 clamp(16px, 2vw, 32px); } .writer-title textarea { display: block; width: 100%; max-width: 22em; padding: 0; border: 0; outline: 0; overflow: hidden; background: none; resize: none; font: 750 clamp(1.875rem, 1.2rem + 2.4vw, 3.25rem) / 1.18 var(--font-display); letter-spacing: -0.03em; caret-color: var(--label); } .writer-title ::placeholder { color: var(--label-4); }
.writer-desk { position: relative; z-index: 0; min-height: calc(100dvh - var(--nav-h) - var(--dock-h) - 60px); } .writer-desk.has-extras { display: grid; gap: clamp(32px, 5vw, 88px); grid-template-columns: minmax(0, 1fr) clamp(300px, 32vw, 480px); align-items: start; }
/* The editor takes its own height, so the window is the only thing that scrolls. Split view keeps two panes. */
.writer-editor.md-editor { height: auto; min-height: 60dvh; border: 0; overflow: visible; } .writer-editor.md-editor .md-editor-toolbar-wrapper { position: sticky; z-index: 5; top: calc(var(--nav-h) + 58px); }
.writer-editor.md-editor:not(.is-split) :is(.md-editor-content, .md-editor-content-wrapper, .md-editor-input-wrapper, .cm-editor) { height: auto; overflow: visible; } .writer-editor.md-editor:not(.is-split) .cm-scroller { overflow: visible; } .writer-editor.md-editor:not(.is-split) .md-editor-content { min-height: 50dvh; }
.writer-editor.md-editor.is-split { display: flex; height: calc(100dvh - var(--nav-h) - var(--dock-h) - 60px); min-height: 420px; } .writer-editor.md-editor.is-split .md-editor-content { flex: 1; min-height: 0; }
.writer-editor.is-preview .md-editor-toolbar-wrapper { visibility: hidden; height: 0; padding: 0; border: 0; } .writer-editor.md-editor.is-preview :is(.md-editor-content, .md-editor-content-wrapper, .md-editor-preview-wrapper) { height: auto; overflow: visible; } .writer-editor.md-editor.is-preview .md-editor-input-wrapper, .writer-editor.md-editor:not(.is-split) .md-editor-custom-scrollbar__track { display: none !important; } .writer-editor.is-preview .md-editor-preview-wrapper { animation: s-unmask 720ms var(--tide) both; }
.writer-extras { position: sticky; top: calc(var(--nav-h) + 76px); display: grid; gap: 24px; grid-template-columns: minmax(0, 1fr); max-height: calc(100dvh - var(--nav-h) - var(--dock-h) - 92px); margin-top: 16px; overflow: auto; scrollbar-width: none; }
.writer-dock { position: sticky; z-index: 20; bottom: 0; display: flex; align-items: center; gap: 24px; min-height: var(--dock-h); margin: 0 calc(var(--gutter) * -1); padding: 6px var(--gutter) 10px; background: var(--surface); } .writer-dock::before { content: ''; position: absolute; top: 0; right: var(--gutter); left: var(--gutter); height: 1px; background: var(--line); }
.writer-dock .composer-line { right: calc(50% - 50vw); left: calc(50% - 50vw); }
.writer-draft { flex: 1; min-width: 0; color: var(--label-3); font: var(--text-subhead); text-align: end; } .writer-words { flex: none; font: 600 1rem / 1.4 var(--font); }
@media (max-width: 1000px) { .writer-desk.has-extras { display: block; } .writer-extras { position: static; max-height: none; margin: 24px 0 40px; } }
@media (max-width: 821px) {
  .writer.s-page { --dock-h: 60px; } .writer .s-topbar { gap: 8px; } .writer .s-topbar-title { display: none; } .writer .s-topbar-tools { flex: 1; justify-content: flex-end; } .writer-modes.s-seg { gap: 20px; margin-right: 6px; }
  .writer-editor.md-editor .md-editor-toolbar-wrapper { top: calc(54px + var(--safe-t)); }
  .writer-dock { bottom: calc(var(--tabbar-h) + var(--safe-b)); gap: 12px; padding-block: 4px 8px; } .writer-dock .composer-tools { gap: 2px; } .writer-draft { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); } .writer-words { display: none; }
}
</style>

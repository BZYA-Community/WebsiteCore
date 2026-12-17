<template>
  <ul class="post-files"><li v-for="attachment in attachments" :key="attachment.id"><button type="button" @click.stop="download(attachment)"><span><i-ph-file-zip-duotone /></span><b>{{ t('post.attachment') }}</b><i-ph-download-simple-bold /></button></li></ul>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useDialog } from '@/ui';
import { Api } from '@/utils/request';
import { normalizeHttpUrl, openExternalLink } from '@/utils/external-link';
import { useRouter } from 'vue-router';
import { useStoreProfile } from '@/store/profile';

const { t } = useI18n();
const router = useRouter();
const storeProfile = useStoreProfile();

withDefaults(
  defineProps<{
    attachments: Item.PostItemProps[];
  }>(),
  {
    attachments: () => [],
  },
);
const dialog = useDialog();
const attachmentID = ref(0);

const download = (attachment: Item.PostItemProps) => {
  attachmentID.value = attachment.id;
  dialog.info({ title: t('post.downloadTipTitle'), content: t('post.downloadTipContent'), positiveText: t('post.action.confirmDownload'), negativeText: t('common.cancel'), onPositiveClick: execDownloadAction });
};
const execDownloadAction = () => {
  return Api.v1.attachment.get._self({
    id: attachmentID.value,
  })
    .then((res) => {
      const url = normalizeHttpUrl(res.signed_url.replace('http://', 'https://'));
      if (url && !openExternalLink(router, url, {
        trustedDomains: storeProfile.profile.trustedExternalDomains,
      })) window.location.assign(url);
    })
    .catch((err) => {
      console.log(err);
    });
};
</script>

<style>
.post-files { display: grid; } .post-files button { display: flex; align-items: center; gap: 14px; width: 100%; min-height: 56px; border-block: 1px solid var(--line); text-align: start; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 360ms var(--ease-out), padding 420ms var(--ease-out); } .post-files li + li button { border-top: 0; } .post-files button > span { font-size: 24px; } .post-files b { flex: 1; font: 600 1rem / 1.4 var(--font); } .post-files button > svg { font-size: 19px; } @media (hover: hover) { .post-files button:hover { padding-inline: 12px; background-size: 100% 100%; } }
</style>

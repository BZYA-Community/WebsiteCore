<script setup lang="ts">
import { computed } from 'vue';
import { t } from '../locales';
import { can, type Card } from '../service/client';
import type { PublicProfile, portfolioRows } from '../service/profile';
import RichText from './RichText.vue';
import ContributionCalendar from './ContributionCalendar.vue';

const props = defineProps<{
  profile: PublicProfile;
  pins: ReturnType<typeof portfolioRows>;
  works: Card[];
  visitor: boolean;
  busy: boolean;
}>();
const readme = computed(() => props.profile.data.about.readme?.trim());
const edit = computed(() => !props.visitor && can('profile.edit'));
</script>
<template>
  <div class="profile-overview">
    <section v-if="readme" class="profile-readme">
      <div class="spread">
        <div class="row">
          <Icon name="book-open" />
          <span>{{ profile.handle }} <span class="muted">/</span> README.md</span>
        </div>
        <router-link v-if="edit" class="icon-btn" to="/settings?edit=readme" :aria-label="t('settingsPage.profileReadme')">
          <Icon name="pencil-simple" />
        </router-link>
      </div>
      <RichText :body="readme" />
    </section>
    <router-link v-else-if="edit" class="readme-link" to="/settings?edit=readme">
      <Icon name="book-open" />
      <span>{{ t('user.addReadme') }}</span>
      <Icon name="arrow-right" />
    </router-link>
    <section v-if="pins.length || (edit && works.some((work) => work.kind !== 'post'))" class="highlights">
      <div class="spread">
        <h2>{{ t('user.pinned') }}</h2>
        <router-link class="text-link" v-if="edit" to="/settings?tab=visibility">
          <Icon name="push-pin" />{{ t('user.editPinned') }}
        </router-link>
      </div>
      <div v-if="pins.length" class="highlight-grid">
        <router-link v-for="pin of pins" :key="pin.path" :to="pin.path" class="highlight-card">
          <div class="highlight-title">
            <Icon :name="pin.item.kind === 'story' ? 'newspaper' : pin.item.workType === 'paper' ? 'file-text' : 'cube'" />
            <h3>{{ pin.title }}</h3>
          </div>
          <p v-if="pin.item.body" class="clamp">{{ pin.item.body }}</p>
          <div class="highlight-meta">
            <span>{{ pin.label }}</span>
            <span v-if="pin.item.tags?.[0]">{{ pin.item.tags[0] }}</span>
            <span><Icon name="heart" /><span class="sr-only">{{ t('user.likes') }}</span>{{ pin.item.remote?.likes || 0 }}</span>
            <span><Icon name="chat-circle" /><span class="sr-only">{{ t('common.comments') }}</span>{{ pin.item.remote?.comments || 0 }}</span>
          </div>
        </router-link>
      </div>
      <p v-else class="muted">{{ t('settingsPage.pinsHelp') }}</p>
    </section>
    <ContributionCalendar v-if="!busy && can('post.view')" :works="works" />
  </div>
</template>

<style scoped>
.profile-overview { min-width: 0; margin-top: 24px; }
.profile-readme, .highlight-card, .readme-link { border: 1px solid var(--edge); border-radius: 14px; overflow-wrap: anywhere; }
.profile-readme { padding: 0 clamp(16px, 2.5vw, 28px) 20px; }
.profile-readme > .spread { min-height: 54px; font-size: 13px; font-weight: 570; gap: 12px; border-bottom: 1px solid var(--edge); }
.profile-readme .row, .highlight-title { align-items: center; gap: 8px; min-width: 0; }
.profile-readme :deep(.prose) { font-size: 15px; line-height: 1.85; margin-top: 16px; }
.profile-readme :deep(.prose h1) { font-size: 24px; letter-spacing: normal; }
.profile-readme :deep(.prose h2) { font-size: 20px; }
.readme-link { display: flex; align-items: center; gap: 11px; padding: 15px 18px; font-size: 14px; border-style: dashed; color: var(--link); }
.readme-link > .icon:last-child { margin-left: auto; }
.readme-link:hover { background: var(--wash); }
.highlights { margin-top: 26px; }
.highlights h2 { font-size: 18px; }
.highlights .spread { margin-bottom: 14px; }
.highlights .text-link, .highlights > p { font-size: 13px; }
.highlight-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.highlight-card { padding: 18px 20px; display: flex; flex-direction: column; gap: 10px; }
.highlight-card:hover { border-color: #aec3d2; }
.highlight-title { display: flex; color: var(--link); align-items: baseline; }
.highlight-title .icon { flex: none; transform: translateY(2px); }
.highlight-title h3 { font-size: 16px; line-height: 1.6; }
.highlight-card p { font-size: 14px; line-height: 1.65; color: var(--muted); }
.highlight-meta, .highlight-meta > span { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.highlight-meta { font-size: 12px; color: var(--muted); gap: 14px; margin-top: auto; padding-top: 9px; }
.highlight-meta > span:first-child::before { content: ''; width: 8px; height: 8px; border-radius: 50%; background: #498882; }
.highlight-meta > span:nth-last-child(2) { margin-left: auto; }
@media(max-width: 760px) { .highlight-grid { grid-template-columns: minmax(0, 1fr); } }
</style>

<script setup lang="ts">
import { connected } from '../service/env';
import {
  can,
  me,
  signOut,
  wallet,
  getWallet,
  paying,
  identity,
  readIdentity,
  signed,
} from '../service/client';
import { usePreferences } from '../service/profile';
import GitHubAccount from '../service/GitHubAccount.vue';
import Passkeys from '../service/Passkeys.vue';
import ContactVerification from '../service/ContactVerification.vue';
import Access from '../service/Access.vue';
import { computed, reactive, ref, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { state, account, name, avatar, download, notify } from '../store';
import { t } from '../locales';
import { localPreview, syncState, refreshCatalog } from '../data/catalog';
import { viewer } from '../data/people';
import { portfolio, handleFor } from '../data/profile';
import { today } from '../data/study';
import Badge from '../components/Badge.vue';
import ProfileForm from '../components/ProfileForm.vue';
import SettingSwitch from '../components/SettingSwitch.vue';
const hasPassword = ref(true);
const route = useRoute(),
  router = useRouter();
const remote = connected ? reactive(usePreferences()) : null;
const sections = computed(() => ({
  profile: t('settingsPage.editProfile'),
  visibility: t('settingsPage.visibility'),
  preferences: t('settingsPage.preferences'),
  account: t('settingsPage.accountAndData'),
}));
const tab = computed(() => {
  if (connected && (route.query.access || route.query.tab === 'access'))
    return 'account';
  if (connected && route.query.tab === 'prefs') return 'preferences';
  return Object.hasOwn(sections.value, String(route.query.tab))
    ? String(route.query.tab)
    : 'profile';
});
// Keep the account tab visible when a verification link opens on narrow screens.
const navigation = ref<HTMLElement>();
watch(
  [navigation, tab, () => state.lang],
  () => {
    const nav = navigation.value;
    if (nav && nav.scrollWidth > nav.clientWidth)
      nav.querySelector('[aria-current="page"]')?.scrollIntoView({
        block: 'nearest',
        inline: 'nearest',
      });
  },
  { flush: 'post' },
);
async function verified() {
  const current = route.fullPath;
  await readIdentity();
  if (current !== route.fullPath || !signed.value) return;
  if (identity.value.needs_contact_verification) {
    notify(t('auth.contactReload'));
    return;
  }
  notify(t('auth.contactVerified'));
  const next = route.query.verify;
  if (typeof next === 'string') {
    const safe =
      /^\/(?:home|settings|courses|learn\/\d+(?:\/[\w-]+)?|messages(?:\/\d+)?|write|projects\/new)(?:\?[^#]*)?$/;
    const target = safe.test(next) ? next : '/home';
    if (target === '/settings') await remote?.load();
    await router.replace(target);
  } else await remote?.load();
}
const active = computed(() => account.value.profile);
const works = computed(() =>
  remote ? remote.works : state.role ? portfolio(state.role) : [],
);
const visible = computed(() =>
  remote ? remote.info?.visibility || {} : active.value,
);
type VisibleKey = 'showStreak' | 'showLevel' | 'showLinks' | 'showCertificates';
function showField(key: VisibleKey, value: boolean | undefined) {
  if (remote) {
    void remote.visibility({ [key]: !!value });
    return;
  }
  active.value[key] = !!value;
}
function setProfile(info: import('../service/profile').Info) {
  if (remote) remote.info = info;
}
const personalized = computed({
  get: () =>
    connected
      ? !!wallet.value?.personalized
      : active.value.personalized !== false,
  set: (v) => {
    if (connected) {
      void getWallet(v ? 'personalize' : 'unpersonalize');
      return;
    }
    active.value.personalized = v;
  },
});
const reminder = computed({
  get: () => active.value.studyReminder || 0,
  set: (v) => (active.value.studyReminder = v),
});
const pins = computed(() => {
  const value = visible.value;
  return value.pins || (value.pin ? [value.pin] : []);
});
const featured = computed(() =>
  pins.value.flatMap((path) => {
    const item = works.value.find((entry) => entry.path === path);
    return item ? [item] : [];
  }),
);
function changePins(paths: string[]) {
  if (remote && !remote.saving && paths.length <= 6)
    void remote.visibility({ pin: paths[0] || '', pins: paths });
}
function addPin(event: Event) {
  const select = event.target as HTMLSelectElement;
  if (select.value && !pins.value.includes(select.value))
    changePins([...pins.value, select.value]);
  select.value = '';
}
function movePin(index: number, direction: number) {
  const order = [...pins.value];
  const [path] = order.splice(index, 1);
  order.splice(index + direction, 0, path);
  changePins(order);
}
const pin = computed({
  get: () => visible.value.pin || '',
  set: (v: string) => {
    if (remote) void remote.visibility({ pin: v });
    else active.value.pin = v;
  },
});
function replayGuide() {
  account.value.guideStep = 0;
  account.value.guideNext = undefined;
  void router.push('/home');
}
function exportRecords() {
  if (!state.role) return;
  download(
    'starisle-' +
      (connected ? me.value.id : handleFor(state.role)) +
      '-' +
      today.value +
      '.json',
    JSON.stringify(
      {
        exportedAt: new Date().toISOString(),
        name: connected ? me.value.name : name.value,
        records: account.value,
        ...(connected ? { profile: remote?.info } : {}),
      },
      null,
      2,
    ),
  );
}
function logout() {
  if (connected) {
    signOut();
    return;
  }
  state.role = null;
  router.replace('/');
}
</script>
<template>
  <section class="content settings">
    <header class="page-head">
      <h1>{{ t('common.settings') }}</h1>
      <router-link class="text-link" to="/profile?view=public"
        ><Icon name="eye" />{{ t('common.viewAsVisitor') }}</router-link
      >
    </header>
    <nav ref="navigation" class="menu-tabs" :aria-label="t('settingsPage.settingsSections')">
      <router-link
        v-for="(label, id) in sections"
        :key="id"
        :class="{ active: tab === id }"
        :to="id === 'profile' ? '/settings' : '/settings?tab=' + id"
        :aria-current="tab === id ? 'page' : undefined"
        >{{ label }}</router-link
      >
    </nav>
    <div class="settings-inner" :key="String(tab)">
      <div
        v-if="remote && ['profile', 'visibility'].includes(tab) && (!remote.info || remote.error)"
        :class="remote.waiting ? 'core-skeleton' : 'empty'"
      >
        <template v-if="remote.waiting"><i /><i /></template>
        <template v-else-if="remote.error"
          >{{ remote.error
          }}<button class="text-link" @click="remote.load">{{ t('common.retry') }}</button></template
        >
        <router-link v-else-if="identity.needs_contact_verification" class="text-link" to="/settings?tab=account">
          {{ t('auth.verifyContact') }} <Icon name="arrow-right" />
        </router-link>
        <template v-else>{{
          t('settingsPage.accountDoesNotHaveProfileEditingAccess')
        }}</template>
      </div>
      <ProfileForm v-else-if="tab === 'profile'" :live="remote?.info" @saved="setProfile" />
      <template v-else-if="tab === 'visibility'">
        <div class="setting-row">
          <h2>{{ t('settingsPage.onYourProfile') }}</h2>
          <p class="muted">
            {{
              t('settingsPage.changesSaveAutomaticallyVisitorsSeeProfileAnd')
            }}
          </p>
          <div v-if="remote" class="pins-edit">
            <div class="spread">
              <strong>{{ t('settingsPage.featuredWork') }}</strong>
              <span class="muted">{{ pins.length }} / 6</span>
            </div>
            <p class="muted">{{ t('settingsPage.pinsHelp') }}</p>
            <ol v-if="featured.length">
              <li v-for="(work, index) in featured" :key="work.path">
                <span class="pin-label">{{ work.label }}</span>
                <router-link :to="work.path">{{ work.title }}</router-link>
                <button type="button" class="icon-btn" :aria-label="t('settingsPage.moveUp') + ' ' + work.title"
                  :disabled="!index || remote.saving" @click="movePin(index, -1)"><Icon name="arrow-up" /></button>
                <button type="button" class="icon-btn" :aria-label="t('settingsPage.moveDown') + ' ' + work.title"
                  :disabled="index === featured.length - 1 || remote.saving" @click="movePin(index, 1)"><Icon name="arrow-down" /></button>
                <button type="button" class="icon-btn" :aria-label="t('settingsPage.removePin') + ' ' + work.title"
                  :disabled="remote.saving" @click="changePins(pins.filter((path) => path !== work.path))"><Icon name="x" /></button>
              </li>
            </ol>
            <label v-if="pins.length < 6" class="field">
              <select :aria-label="t('settingsPage.featuredWork')" :disabled="works.length === pins.length || remote.saving" @change="addPin">
                <option value="">{{ !works.length ? t('settingsPage.publishAProjectOrStoryFirst') : works.length === pins.length ? t('settingsPage.allPinned') : t('settingsPage.addPin') }}</option>
                <option v-for="x in works.filter((item) => !pins.includes(item.path))" :key="x.path" :value="x.path">{{ x.label }} · {{ x.title }}</option>
              </select>
            </label>
          </div>
          <label v-else class="field"
            >{{ t('settingsPage.featuredWork') }}
            <select v-model="pin" :disabled="!works.length" :aria-label="t('settingsPage.featuredWork')">
              <option value="">
                {{
                  works.length
                    ? t('settingsPage.none')
                    : t('settingsPage.publishAProjectOrStoryFirst')
                }}
              </option>
              <option v-for="x in works" :key="x.path" :value="x.path">{{ x.label }} · {{ x.title }}</option>
            </select>
          </label>
        </div>
        <SettingSwitch
          :model-value="visible.showLevel"
          :disabled="remote?.saving"
          @update:model-value="showField('showLevel', $event)"
          :label="t('settingsPage.levelAndTitle')"
          :help="t('settingsPage.onlyShowTitleAndLevelColor')"
        />
        <SettingSwitch
          :model-value="visible.showStreak"
          :disabled="remote?.saving"
          @update:model-value="showField('showStreak', $event)"
          :label="t('settingsPage.checkInTrophy')"
          :help="
            t('settingsPage.showHighestTrophyKeepingCalendarPrivate')
          "
        />
        <SettingSwitch
          :model-value="visible.showCertificates"
          :disabled="remote?.saving"
          @update:model-value="showField('showCertificates', $event)"
          :label="t('common.certificates')"
          :help="
            t('settingsPage.shareCourseIssuerAndDateScoresAnd')
          "
        />
        <SettingSwitch
          :model-value="visible.showLinks"
          :disabled="remote?.saving"
          @update:model-value="showField('showLinks', $event)"
          :label="t('settingsPage.externalLinks')"
          :help="
            t('settingsPage.includesGithubAndPersonalSitesCheckThem')
          "
        />
      </template>
      <template v-else-if="tab === 'preferences'">
        <label class="setting-row spread"
          ><strong>{{ t('settingsPage.language') }}</strong>
          <select v-model="state.lang" aria-label="Language">
            <option value="zh">简体中文</option>
            <option value="en">English</option>
          </select>
        </label>
        <SettingSwitch
          v-model="state.motion"
          :label="t('settingsPage.pageAnimations')"
          :help="
            t('settingsPage.systemsReducedMotionPreferenceTakesPriority')
          "
        />
        <SettingSwitch
          v-if="!connected || (wallet && can('community.interact'))"
          class="personalization"
          :disabled="paying"
          v-model="personalized"
          :label="t('settingsPage.personalizedRecommendations')"
          :help="
            t('settingsPage.turnOffIgnoreLikesBookmarksFollowsAnd')
          "
        />
        <router-link
          class="text-link hidden-settings"
          v-if="connected && can('community.interact')"
          to="/home?tab=hidden"
          >{{ t('settingsPage.manageHiddenPosts') }}<Icon name="arrow-right"
        /></router-link>
        <SettingSwitch
          v-model="active.quietStreak"
          :label="t('settingsPage.hideStreakReminders')"
          :help="
            t('settingsPage.hideRemindersAroundSiteYouCanStill')
          "
        />
        <label class="setting-row spread">
          <span
            ><strong>{{ t('settingsPage.breakReminders') }}</strong
            ><span class="muted">{{
              t('settingsPage.countsVisibleTimeTabAndResetsOn')
            }}</span></span
          >
          <select v-model.number="reminder" aria-label="Break reminders">
            <option :value="0">{{ t('settingsPage.off') }}</option>
            <option v-for="n in [20, 30, 45, 60]" :key="n" :value="n">{{ n }} {{ t('settingsPage.min') }}</option>
          </select>
        </label>
        <div class="setting-row spread">
          <strong>{{ t('common.welcomeTour') }}</strong>
          <button class="btn border replay-guide" @click="replayGuide">
            <Icon name="compass" />{{ t('settingsPage.replayTour') }}
          </button>
        </div>
      </template>
      <template v-else>
        <ContactVerification
          v-if="connected && identity.needs_contact_verification"
          @verified="verified"
        />
        <div class="setting-row">
          <div class="row">
            <PersonLink v-if="connected" :id="me.id"
              ><Art set="people" :index="me.avatar" :label="me.name"
            /></PersonLink>
            <PersonLink v-else :name="name"><Art set="people" :index="avatar" :label="name" /></PersonLink>
            <div>
              <h2>
                <PersonLink v-if="connected" :id="me.id">{{ me.name }}</PersonLink
                ><PersonLink v-else>{{ name }}</PersonLink>
                <Badge :badge="connected ? me.badge : viewer.badge" />
              </h2>
              <p class="muted" v-if="connected">@{{ identity.user?.username }} · #{{ me.id }}</p>
              <p v-else class="muted">
                {{
                  t('settingsPage.localDemoProgressAndNotesAreKept')
                }}
              </p>
            </div>
          </div>
          <div class="actions">
            <router-link v-if="!connected" to="/login?next=/courses" class="btn soft"
              >{{ t('settingsPage.switchDemoProfile') }} <Icon name="arrow-right"
            /></router-link>
            <button class="btn border sign-out logout" @click="logout">
              <Icon name="sign-out" />{{ t('settingsPage.signOut') }}
            </button>
          </div>
        </div>
        <GitHubAccount v-if="connected && !identity.oauth_phone_pending" @password="hasPassword = $event" />
        <Passkeys v-if="connected && hasPassword && !identity.oauth_phone_pending" />
        <Access v-if="connected && !identity.oauth_phone_pending" class="setting-row" :key="String(route.query.access || '')" />
        <div class="setting-row">
          <h2>{{ t('common.termsAndSafety') }}</h2>
          <p v-if="account.consent" class="muted">
            {{ t('settingsPage.lastAccepted')
            }}{{ new Date(account.consent.at).toLocaleDateString(t('common.enGb')) }} ·
            {{ account.consent.version }}
          </p>
          <div class="actions">
            <router-link class="text-link" to="/agreement">{{ t('settingsPage.userAgreement') }}</router-link
            ><router-link class="text-link" to="/agreement?tab=privacy">{{
              t('settingsPage.privacyNotice')
            }}</router-link
            ><router-link class="text-link" to="/agreement?tab=youth">{{
              t('settingsPage.youthProtection')
            }}</router-link>
          </div>
        </div>
        <div class="setting-row">
          <h2>{{ t('settingsPage.exportMyData') }}</h2>
          <p class="muted">
            {{
              connected
                ? t('settingsPage.downloadProfileAndDeviceRecordsServerMessages')
                : t('settingsPage.downloadJsonFileProfileNotesProgressPublications')
            }}
          </p>
          <div class="actions">
            <button class="btn border export-data" @click="exportRecords">
              <Icon name="download-simple" />{{ t('settingsPage.exportRecords') }}
            </button>
          </div>
        </div>
        <div v-if="!connected" class="setting-row">
          <h2>{{ t('settingsPage.communityContent') }}</h2>
          <p aria-live="polite" class="muted">
            {{
              syncState === 'live'
                ? t('settingsPage.publicContentLoadedFromLocalWebsitecoreServer')
                : syncState === 'loading'
                  ? t('settingsPage.refreshing')
                  : t('settingsPage.showingOfflineCopyPublicCommunityContent')
            }}
          </p>
          <p class="muted">
            {{
              t('settingsPage.newPostsAndRepliesAreSharedOnly')
            }}
          </p>
          <div class="actions" v-if="localPreview">
            <button class="btn soft" :disabled="syncState === 'loading'" @click="refreshCatalog">
              <Icon name="arrows-counter-clockwise" />{{ t('settingsPage.refreshContent') }}
            </button>
          </div>
        </div>
      </template>
    </div>
  </section>
</template>
<style>
.settings {
  max-width: 1110px;
}
.settings-inner {
  max-width: 900px;
  --face: 56px;
  padding-top: 16px;
  animation: rise 0.35s var(--ease-out);
}
.settings h2 {
  font-size: 18px;
}
.settings .setting-row {
  padding: 24px 0;
  border-bottom: 1px solid var(--edge);
  font-size: 15px;
}
.settings .setting-row .muted {
  font-size: 14px;
  font-weight: 400;
  margin-top: 6px;
  max-width: 650px;
  line-height: 1.7;
  display: block;
}
.settings .setting-row .actions {
  margin-top: 18px;
  gap: 15px;
}
.settings .setting-row.spread {
  gap: 22px;
}
.settings .setting-row .field {
  margin-top: 22px;
  margin-bottom: 0;
  max-width: 580px;
}
.settings .setting-row select {
  min-width: 0;
  max-width: 100%;
}
.settings .setting-row.spread select {
  flex: none;
  font-weight: 500;
  font-size: 14px;
}
.settings .setting-row .row > div {
  min-width: 0;
  overflow-wrap: anywhere;
}
@media (max-width: 540px) {
  .settings .menu-tabs {
    gap: 17px;
  }
  .settings .menu-tabs a {
    font-size: 14px;
  }
  .settings .setting-row.spread {
    gap: 12px;
  }
  .settings .setting-row .muted {
    font-size: 13px;
  }
  .settings .setting-row .actions {
    gap: 10px;
  }
  .settings .setting-row {
    padding: 20px 0;
  }
  .settings-inner {
    padding-top: 12px;
  }
}
.pins-edit { margin-top: 26px; }
.pins-edit ol { padding: 0; margin: 12px 0 8px; }
.pins-edit li { display: flex; gap: 4px; align-items: center; font-size: 14px; border-bottom: 1px solid var(--edge); padding-block: 8px; }
.pins-edit li a { flex: 1; min-width: 0; overflow-wrap: anywhere; font-weight: 570; }
.pins-edit li a:hover { color: var(--link); }
.pins-edit .pin-label { font-size: 12px; color: var(--muted); margin-right: 8px; }
.pins-edit button:disabled { opacity: .25; }
.pins-edit .icon-btn { width: 32px; height: 32px; flex-shrink: 0; }
</style>

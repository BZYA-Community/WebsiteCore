<script setup lang="ts">
import ReportActions from '../service/ReportActions.vue';
import type { PublicProfile } from '../service/profile';
import { wallet } from '../service/client';
import { sameOriginMedia } from '../service/env';
import { computed } from 'vue';
import { state, type Role, localize } from '../store';
import { t } from '../locales';
import { handleFor, linksFor, portfolio } from '../data/profile';
import { localPerson } from '../data/people';
import { balance, tiers, trophies } from '../data/points';
import Badge from './Badge.vue';
const props = defineProps<{
  role: Role;
  visitor: boolean;
  live?: PublicProfile;
  items?: ReturnType<typeof portfolio>;
}>();
const person = computed(() => props.live?.person ?? localPerson(props.role));
const user = computed(() => state[props.role]);
const profile = computed(() => {
  if (!props.live) return user.value.profile;
  const { cover: _cover, ...data } = props.live.data.about;
  return {
    ...data,
    ...props.live.data.visibility,
    cover: undefined,
    quietStreak: !props.visitor && user.value.profile.quietStreak,
  };
});
const banner = computed(() =>
  props.live
    ? sameOriginMedia(props.live.data.about.cover)
    : profile.value.cover
      ? 'upload:' + profile.value.cover.id
      : '',
);
const links = computed(() => linksFor(profile.value));
const featured = computed(() =>
  (props.items ?? portfolio(props.role)).find(
    (x) => x.path === profile.value.pin,
  ),
);
const level = computed(() =>
  props.live
    ? Math.max(
        0,
        Math.min(
          tiers.length - 1,
          (props.visitor
            ? props.live.data.level || 1
            : wallet.value?.level || 1) - 1,
        ),
      )
    : tiers.filter((l) => l.min <= user.value.levelRecord).length - 1,
);
const award = computed(() =>
  trophies
    .filter(
      (x) =>
        x.days <=
        (props.live
          ? props.visitor
            ? props.live.data.trophy || 0
            : wallet.value?.longest || 0
          : user.value.streakRecord),
    )
    .at(-1),
);
const info = computed(() =>
  [
    [t('common.interests'), profile.value.interests?.join(' · ')],
    [t('common.skillsTools'), profile.value.skills?.join(' · ')],
    [t('user.learning'), profile.value.learning],
    [t('user.collaboration'), profile.value.collaboration],
    [t('common.languages'), profile.value.language],
  ].filter((row) => row[1]),
);
</script>
<template>
  <div class="profile-header" :class="{ covered: banner }">
    <Art set="community" class="banner" v-if="banner" :index="banner" />
    <div class="profile-identity">
      <Art set="people" :index="person.avatar" :label="person.name" />
      <div>
        <div class="row"><h2>{{ person.name }} <Badge :badge="person.badge" /></h2><ReportActions v-if="live&&visitor" kind="user" :target="person.id" :author="person.id"/></div>
        <p v-if="live" class="muted username">@{{ live.handle }}</p>
        <p v-else class="muted username">
          @{{ handleFor(role) }} ·
          {{ role === 'admin' ? t('user.courseAdministrator') : t('common.student') }}
        </p>
        <div class="profile-balance" v-if="!live || (visitor ? live.data.level || live.data.trophy : wallet)">
          <span
            class="points-rank"
            :style="{ color: tiers[level].color }"
            v-if="!visitor || profile.showLevel"
            ><Icon name="medal-fill" /> Lv.{{ level + 1 }} {{ localize(tiers[level].name) }}</span
          >
          <router-link to="/points" v-if="!visitor"
            >{{ live ? wallet?.balance : balance }} {{ t('common.points') }} <Icon name="caret-right"
          /></router-link>
          <span class="trophy-mark" v-if="award && (visitor ? profile.showStreak : !profile.quietStreak)"
            ><Icon name="trophy-fill" /> {{ localize(award.title) }}</span
          >
        </div>
      </div>
      <slot />
    </div>
    <div class="personal-copy">
      <p class="status" v-if="profile.status"><Icon name="smiley" /> {{ profile.status }}</p>
      <p v-if="live ? live.data.about.bio : user.bio">{{ live ? live.data.about.bio : user.bio }}</p>
      <p class="muted" v-if="!visitor && live?.data.pending">
        {{ t('user.newProfileDetailsAreUnderReview') }}
      </p>
      <dl v-if="info.length">
        <template v-for="[key, value] of info" :key="key"
          ><dt>{{ key }}</dt>
          <dd>{{ value }}</dd></template
        >
      </dl>
      <div class="personal-links" v-if="links.length && (!visitor || profile.showLinks)">
        <span v-if="!visitor && !profile.showLinks"
          ><Icon name="lock-simple" /> {{ t('user.private') }}</span
        >
        <a
          v-for="link in links"
          :key="link.url"
          :href="link.url"
          target="_blank"
          rel="noopener noreferrer nofollow"
          ><Icon :name="link.icon" /> {{ link.label }} <Icon name="arrow-up-right"
        /></a>
      </div>
    </div>
  </div>
  <router-link class="featured" :to="featured.path" v-if="!live && featured">
    <span><Icon name="push-pin-fill" /> {{ t('user.pinned') }}</span>
    <strong>{{ featured.title }}</strong
    ><Icon name="arrow-up-right" />
  </router-link>
</template>
<style scoped>
.profile-header {
  --face: 86px;
  border-radius: 16px;
  margin-bottom: 20px;
  background: var(--wash);
  padding: 28px;
  overflow-wrap: anywhere;
}
.profile-header.covered {
  background: none;
  padding: 0;
}
.banner {
  width: 100%;
  aspect-ratio: 5/1;
  min-height: 128px;
  max-height: 215px;
  border-radius: 15px;
}
.profile-identity {
  display: flex;
  align-items: center;
  gap: 21px;
}
.profile-identity > div {
  min-width: 0;
}
.covered .profile-identity {
  margin-top: -28px;
  padding-left: 22px;
  align-items: flex-start;
}
.covered .profile-identity > div {
  margin-top: 44px;
}
.profile-identity > .art {
  box-shadow: 0 0 0 4px white;
}
.username {
  margin-top: 5px;
  line-height: 1.6;
  font-size: 14px;
}
.profile-balance,
.personal-links {
  display: flex;
  gap: 8px 15px;
  flex-wrap: wrap;
  color: var(--link);
  font-size: 13px;
  align-items: center;
}
.profile-balance:not(:empty) {
  margin-top: 6px;
}
.profile-balance a,
.personal-links a,
.personal-links span,
.trophy-mark,
.status,
.featured span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.trophy-mark {
  color: #925924;
}
.personal-copy {
  max-width: 810px;
  font-size: 15px;
  line-height: 1.7;
}
.personal-copy > p {
  margin-top: 15px;
  white-space: pre-wrap;
}
.personal-copy > .status {
  background: white;
  box-shadow: inset 0 0 0 1px var(--edge);
  font-size: 14px;
  border-radius: 10px;
  padding: 4px 10px;
  gap: 7px;
}
dl {
  margin: 16px 0 0;
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 7px 20px;
  font-size: 14px;
}
dt,
.personal-links span {
  color: var(--muted);
}
dd {
  margin: 0;
}
.personal-links {
  margin-top: 20px;
  font-size: 14px;
}
.personal-links a,
.status {
  min-width: 0;
}
.personal-links a:hover,
.profile-balance a:hover {
  text-decoration: underline;
}
.featured {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 0 20px;
  overflow-wrap: anywhere;
}
.featured span {
  color: var(--link);
  font-size: 14px;
  flex: none;
}
.featured strong {
  font-weight: 590;
}
.featured > .icon {
  margin-left: auto;
}
@media (max-width: 580px) {
  .profile-header {
    padding: 18px;
    --face: 62px;
  }
  .covered .profile-identity {
    padding-left: 10px;
    gap: 12px;
  }
  .profile-identity {
    gap: 14px;
  }
  .profile-balance {
    gap: 6px 11px;
  }
  .username {
    font-size: 13px;
  }
  dl {
    gap: 8px 13px;
    grid-template-columns: minmax(72px, max-content) 1fr;
  }
  dt {
    max-width: 90px;
  }
}
</style>

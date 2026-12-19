<script setup lang="ts">
import { connected } from '../service/env'
import { can, me, signOut, wallet, getWallet, paying, identity } from '../service/client'
import { usePreferences } from '../service/profile'
import Passkeys from '../service/Passkeys.vue'
import Access from '../service/Access.vue'
import { computed, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { t, words as w, state, account, name, avatar, download } from '../state'
import { localPreview, syncState, refreshCatalog } from '../data/catalog'
import { viewer } from '../data/people'
import { portfolio, handleFor } from '../data/profile'
import { today } from '../data/study'
import Badge from '../components/Badge.vue'
import ProfileForm from '../components/ProfileForm.vue'
import SettingSwitch from '../components/SettingSwitch.vue'
const route = useRoute(),
  router = useRouter()
const remote = connected ? reactive(usePreferences()) : null
const sections = {
  profile: w('个人资料', 'Edit profile'),
  visibility: w('主页展示', 'Profile visibility'),
  preferences: w('使用偏好', 'Preferences'),
  account: w('账号与数据', 'Account & data'),
}
const tab = computed(() => {
  if (connected && (route.query.access || route.query.tab === 'access')) return 'account'
  if (connected && route.query.tab === 'prefs') return 'preferences'
  return Object.hasOwn(sections, String(route.query.tab)) ? String(route.query.tab) : 'profile'
})
const active = computed(() => account.value.profile)
const works = computed(() => (remote ? remote.works : state.role ? portfolio(state.role) : []))
const visible = computed(() => (remote ? remote.info?.visibility || {} : active.value))
type VisibleKey = 'showStreak' | 'showLevel' | 'showLinks' | 'showCertificates'
function showField(key: VisibleKey, value: boolean | undefined) {
  if (remote) {
    void remote.visibility({ [key]: !!value })
    return
  }
  active.value[key] = !!value
}
function setProfile(info: import('../service/profile').Info) {
  if (remote) remote.info = info
}
const personalized = computed({
  get: () => (connected ? !!wallet.value?.personalized : active.value.personalized !== false),
  set: (v) => {
    if (connected) {
      void getWallet(v ? 'personalize' : 'unpersonalize')
      return
    }
    active.value.personalized = v
  },
})
const reminder = computed({
  get: () => active.value.studyReminder || 0,
  set: (v) => (active.value.studyReminder = v),
})
const pin = computed({
  get: () => visible.value.pin || '',
  set: (v: string) => {
    if (remote) void remote.visibility({ pin: v })
    else active.value.pin = v
  },
})
function replayGuide() {
  account.value.guideStep = 0
  account.value.guideNext = undefined
  void router.push('/home')
}
function exportRecords() {
  if (!state.role) return
  download(
    'starisle-' + (connected ? me.value.id : handleFor(state.role)) + '-' + today.value + '.json',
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
  )
}
function logout() {
  if (connected) {
    signOut()
    return
  }
  state.role = null
  router.replace('/')
}
</script>
<template>
  <section class="content settings">
    <header class="page-head">
      <h1>{{ t('设置', 'Settings') }}</h1>
      <router-link class="text-link" to="/profile?view=public"
        ><Icon name="eye" />{{ t('访客视角', 'View as visitor') }}</router-link
      >
    </header>
    <nav class="menu-tabs" :aria-label="t('设置分类', 'Settings sections')">
      <router-link
        v-for="(label, id) in sections"
        :key="id"
        :class="{ active: tab === id }"
        :to="id === 'profile' ? '/settings' : '/settings?tab=' + id"
        :aria-current="tab === id ? 'page' : undefined"
        >{{ t(label) }}</router-link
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
          }}<button class="text-link" @click="remote.load">{{ t('重试', 'Retry') }}</button></template
        >
        <template v-else>{{
          t('当前账号未开通资料编辑。', 'This account does not have profile editing access.')
        }}</template>
      </div>
      <ProfileForm v-else-if="tab === 'profile'" :live="remote?.info" @saved="setProfile" />
      <template v-else-if="tab === 'visibility'">
        <div class="setting-row">
          <h2>{{ t('在主页上展示', 'On your profile') }}</h2>
          <p class="muted">
            {{
              t(
                '选项更改后立即保存。访客能看见你的基本资料与已发布作品，学习进度、笔记和积分余额只在自己的视角显示。',
                'Changes save automatically. Visitors see your profile and published work. Progress, notes and points balance stay in your own view.',
              )
            }}
          </p>
          <label class="field"
            >{{ t('置顶作品', 'Featured work') }}
            <select v-model="pin" :disabled="!works.length || remote?.saving" aria-label="Pinned work">
              <option value="">
                {{
                  works.length
                    ? t('不置顶', 'None')
                    : t('发布项目或文章后可置顶', 'Publish a project or story first')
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
          :label="t('积分等级与称号', 'Level and title')"
          :help="t('只展示称号与颜色标识。', 'Only show your title and level color.')"
        />
        <SettingSwitch
          :model-value="visible.showStreak"
          :disabled="remote?.saving"
          @update:model-value="showField('showStreak', $event)"
          :label="t('连续打卡奖杯', 'Check-in trophy')"
          :help="
            t(
              '仅展示已获得的最高奖杯，不显示每日记录。',
              'Show your highest trophy, keeping the calendar private.',
            )
          "
        />
        <SettingSwitch
          :model-value="visible.showCertificates"
          :disabled="remote?.saving"
          @update:model-value="showField('showCertificates', $event)"
          :label="t('结业证书', 'Certificates')"
          :help="
            t(
              '展示课程名、签发方和日期。成绩与证书编号仅自己可见。',
              'Share the course, issuer and date. Scores and certificate numbers stay private.',
            )
          "
        />
        <SettingSwitch
          :model-value="visible.showLinks"
          :disabled="remote?.saving"
          @update:model-value="showField('showLinks', $event)"
          :label="t('外部链接', 'External links')"
          :help="
            t(
              '包括 GitHub 和个人网站。请确认链接适合公开分享。',
              'Includes GitHub and personal sites. Check them before sharing.',
            )
          "
        />
      </template>
      <template v-else-if="tab === 'preferences'">
        <label class="setting-row spread"
          ><strong>{{ t('界面语言', 'Language') }}</strong>
          <select v-model="state.lang" aria-label="Language">
            <option value="zh">简体中文</option>
            <option value="en">English</option>
          </select>
        </label>
        <SettingSwitch
          v-model="state.motion"
          :label="t('页面动效', 'Page animations')"
          :help="
            t('同时遵循系统的减少动态效果设置。', 'Your system’s reduced motion preference takes priority.')
          "
        />
        <SettingSwitch
          v-if="!connected || (wallet && can('community.interact'))"
          class="personalization"
          :disabled="paying"
          v-model="personalized"
          :label="t('个性化推荐', 'Personalized recommendations')"
          :help="
            t(
              '关闭后，推荐排序不再参考你的点赞、收藏、关注和学习记录。',
              'Turn off to ignore likes, bookmarks, follows and course history when ranking posts.',
            )
          "
        />
        <router-link
          class="text-link hidden-settings"
          v-if="connected && can('community.interact')"
          to="/home?tab=hidden"
          >{{ t('管理不感兴趣', 'Manage hidden posts') }}<Icon name="arrow-right"
        /></router-link>
        <SettingSwitch
          v-model="active.quietStreak"
          :label="t('隐藏连胜提示', 'Hide streak reminders')"
          :help="
            t(
              '在日常页面隐藏打卡提示，仍可在积分中心打卡。',
              'Hide reminders around the site. You can still check in from Points.',
            )
          "
        />
        <label class="setting-row spread">
          <span
            ><strong>{{ t('休息提醒', 'Break reminders') }}</strong
            ><span class="muted">{{
              t(
                '仅在当前网页可见时计时，重新载入后重新开始。',
                'Counts visible time in this tab and resets on reload.',
              )
            }}</span></span
          >
          <select v-model.number="reminder" aria-label="Break reminders">
            <option :value="0">{{ t('关闭', 'Off') }}</option>
            <option v-for="n in [20, 30, 45, 60]" :key="n" :value="n">{{ n }} {{ t('分钟', 'min') }}</option>
          </select>
        </label>
        <div class="setting-row spread">
          <strong>{{ t('新手引导', 'Welcome tour') }}</strong>
          <button class="btn border replay-guide" @click="replayGuide">
            <Icon name="compass" />{{ t('重新查看', 'Replay tour') }}
          </button>
        </div>
      </template>
      <template v-else>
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
                  t(
                    '当前为本机体验身份。切换身份后，笔记和进度分别保存。',
                    'Local demo. Progress and notes are kept separately for each profile.',
                  )
                }}
              </p>
            </div>
          </div>
          <div class="actions">
            <router-link v-if="!connected" to="/login?next=/courses" class="btn soft"
              >{{ t('切换体验身份', 'Switch demo profile') }} <Icon name="arrow-right"
            /></router-link>
            <button class="btn border sign-out logout" @click="logout">
              <Icon name="sign-out" />{{ t('退出登录', 'Sign out') }}
            </button>
          </div>
        </div>
        <Passkeys v-if="connected" />
        <div class="setting-row">
          <Access v-if="connected" :key="String(route.query.access || '')" />
          <h2>{{ t('协议与保护', 'Terms and safety') }}</h2>
          <p v-if="account.consent" class="muted">
            {{ t('上次确认于 ', 'Last accepted ')
            }}{{ new Date(account.consent.at).toLocaleDateString(t('zh-CN', 'en-GB')) }} ·
            {{ account.consent.version }}
          </p>
          <div class="actions">
            <router-link class="text-link" to="/agreement">{{ t('用户协议', 'Terms of use') }}</router-link
            ><router-link class="text-link" to="/agreement?tab=privacy">{{
              t('隐私说明', 'Privacy notice')
            }}</router-link
            ><router-link class="text-link" to="/agreement?tab=youth">{{
              t('未成年人保护规则', 'Youth protection')
            }}</router-link>
          </div>
        </div>
        <div class="setting-row">
          <h2>{{ t('导出我的数据', 'Export my data') }}</h2>
          <p class="muted">
            {{
              connected
                ? t(
                    '导出本账号的个人资料、本机草稿和笔记，不包含服务器上的私信或附件原件。请妥善保管。',
                    'Download this profile and device records. Server messages and attachments are excluded. Keep the file private.',
                  )
                : t(
                    '下载此体验身份的资料、笔记、学习记录、发布内容与互动记录。JSON 文件不包含图片、视频等附件原件，请妥善保管。',
                    'Download a JSON file of your profile, notes, progress, publications and interactions. Original attachments are excluded. Keep the file private.',
                  )
            }}
          </p>
          <div class="actions">
            <button class="btn border export-data" @click="exportRecords">
              <Icon name="download-simple" />{{ t('导出本地记录', 'Export records') }}
            </button>
          </div>
        </div>
        <div v-if="!connected" class="setting-row">
          <h2>{{ t('社区内容', 'Community content') }}</h2>
          <p aria-live="polite" class="muted">
            {{
              syncState === 'live'
                ? t(
                    '已从本机 WebsiteCore 读取公开内容。',
                    'Public content loaded from the local WebsiteCore server.',
                  )
                : syncState === 'loading'
                  ? t('正在刷新…', 'Refreshing…')
                  : t(
                      '当前显示社区公开内容的本地快照。',
                      'Showing an offline copy of public community content.',
                    )
            }}
          </p>
          <p class="muted">
            {{
              t(
                '新发布的内容和回复只在本浏览器的体验身份之间共享。',
                'New posts and replies are shared only among demo profiles in this browser.',
              )
            }}
          </p>
          <div class="actions" v-if="localPreview">
            <button class="btn soft" :disabled="syncState === 'loading'" @click="refreshCatalog">
              <Icon name="arrows-counter-clockwise" />{{ t('刷新内容', 'Refresh content') }}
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
</style>

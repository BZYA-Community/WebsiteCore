<script setup lang="ts">
import { allowedPeer, chatPath } from '../data/collaboration'
import { connected } from '../service/env'
import { canOpenChat } from '../data/collaboration'
import { me, can, signed, day, label, routeFor, canCreateWork } from '../service/client'
import { usePersonPage } from '../service/profile'
import { computed, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { t, state } from '../state'
import ProfileHeader from '../components/ProfileHeader.vue'
import CertificateShelf from '../components/CertificateShelf.vue'
import { directory } from '../data/people'
import Badge from '../components/Badge.vue'
import { portfolio, portfolioFor, localRoleFor, drafts } from '../data/profile'
import { courses, started, progress, classroom } from '../data/courses'
import ScheduleList from '../components/ScheduleList.vue'
import PortfolioGrid from '../components/PortfolioGrid.vue'
const route = useRoute()
const router = useRouter()
const tab = computed({
  get: () =>
    ['certificates', 'works', 'schedule', 'drafts', ...(connected ? ['submissions'] : [])].includes(
      String(route.query.tab),
    )
      ? String(route.query.tab)
      : 'learning',
  set: (id: string) => {
    void router.replace({ path: '/profile', query: { tab: id === 'learning' ? undefined : id } })
  },
})
const updatedAt = (time: number) =>
  new Date(time).toLocaleString(t('zh-CN', 'en-GB'), {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })
const role = computed(() =>
  connected ? 'member' : route.params.id ? localRoleFor(Number(route.params.id)) : state.role,
)
const visitor = computed(() => !!route.params.id || route.query.view === 'public')
const own = computed(() => !route.params.id || (connected && Number(route.params.id) === me.value.id))
const remote = connected
  ? reactive(usePersonPage(route.params.id ? Number(route.params.id) : me.value.id, visitor, tab))
  : null
const lessons = computed(
  () =>
    remote?.learning ??
    started.value.map((c) => ({
      id: c.id,
      cover: c.cover,
      title: c.title,
      to: classroom(c),
      info: progress(c),
    })),
)
const member = computed(() => directory.value.get(Number(route.params.id)))
const teaching = computed(() => courses.filter((c) => c.teacherId === Number(route.params.id)))
const personal = computed(() =>
  remote
    ? remote.portfolio
    : role.value
      ? portfolio(role.value)
      : member.value
        ? portfolioFor(member.value.id)
        : [],
)
const certificates = computed(() =>
  remote
    ? remote.certificates
    : role.value && state[role.value].profile.showCertificates
      ? Object.values(state[role.value].certificates)
      : [],
)
</script>
<template>
  <section class="content profile">
    <header class="page-head">
      <h1>{{ visitor ? t('社区主页', 'Community profile') : t('个人主页', 'Profile') }}</h1>
      <div class="actions" v-if="connected ? own : role && role === state.role">
        <router-link v-if="visitor" to="/profile" class="text-link"
          ><Icon name="arrow-left" />{{ t('返回我的主页', 'Back to my profile') }}</router-link
        >
        <router-link v-else to="/profile?view=public" class="text-link"
          ><Icon name="eye" />{{ t('访客视角', 'View as visitor') }}</router-link
        >
        <router-link to="/settings" class="btn soft"
          ><Icon name="gear" />{{ t('设置', 'Settings') }}</router-link
        >
      </div>
      <router-link
        v-else-if="remote && (can('identity.manage') || can('user.manage'))"
        class="text-link"
        :to="'/settings?access=' + route.params.id"
        ><Icon name="shield-check" />{{ t('查看权限', 'Inspect access') }}</router-link
      >
      <router-link v-else to="/home" class="text-link"
        ><Icon name="house" />{{ t('主页', 'Home') }}</router-link
      >
    </header>
    <div v-if="remote?.error" role="alert" class="empty">
      {{ remote.error }} <button class="text-link" @click="remote.load()">{{ t('重试', 'Retry') }}</button>
    </div>
    <div v-else-if="remote && !remote.profile" class="core-skeleton" aria-busy="true"><i /><i /></div>
    <template v-else-if="role">
      <ProfileHeader :role="role" :visitor="visitor" :live="remote?.profile" :items="personal"
        ><div v-if="remote && signed && !own && remote.profile" class="actions">
          <router-link
            v-if="remote.canChat && canOpenChat"
            :to="chatPath(remote.profile.person.id)"
            class="btn border profile-chat"
            ><Icon name="chat-circle" />{{ t('私聊', 'Message') }}</router-link
          >
          <button
            v-if="can('community.interact')"
            type="button"
            class="btn profile-follow"
            :class="remote.following ? 'soft' : 'primary'"
            :disabled="remote.followingBusy"
            :aria-pressed="remote.following"
            @click="remote.toggleFollow"
          >
            <Icon :name="remote.following ? 'check' : 'plus'" />{{
              remote.following ? t('已关注', 'Following') : t('关注', 'Follow')
            }}
          </button>
        </div>
      </ProfileHeader>
      <section v-if="remote?.teaching.length && visitor" class="member-courses">
        <h2>{{ t('讲授课程', 'Courses taught') }}</h2>
        <router-link class="profile-item" v-for="c in remote.teaching" :key="c.id" :to="'/learn/' + c.id"
          ><Art set="courses" :index="c.cover" />
          <h3>{{ c.title }}</h3>
          <Icon name="arrow-up-right"
        /></router-link>
      </section>
      <template v-if="visitor">
        <h2 class="section-head" v-if="certificates.length">{{ t('结业证书', 'Certificates') }}</h2>
        <div class="profile-item public-certificate" v-for="entry in certificates" :key="entry.code">
          <Icon name="certificate" />
          <div>
            <h3>{{ t(entry.course) }}</h3>
            <p class="muted">{{ t(entry.template.issuer) }} · {{ entry.date }}</p>
          </div>
        </div>
        <h2 class="section-head">{{ t('作品集', 'Portfolio') }}</h2>
        <PortfolioGrid v-if="personal.length" :items="personal" />
        <p class="muted" v-if="!personal.length">{{ t('还没有公开作品。', 'No public work yet.') }}</p>
        <section v-if="remote?.posts.length" class="public-posts">
          <h2 class="section-head">{{ t('动态', 'Posts') }}</h2>
          <router-link v-for="p in remote.posts" :key="p.key" class="profile-item" :to="p.url!"
            ><Icon name="chat-circle" />
            <div>
              <strong class="clamp">{{ p.title || p.body }}</strong
              ><small class="muted">{{ p.date }}</small>
            </div>
            <Icon name="arrow-up-right"
          /></router-link>
        </section>
      </template>
      <template v-else>
        <div class="menu-tabs">
          <button
            v-for="(label, id) of {
              learning: t('我的学习', 'My learning'),
              certificates: t('我的证书', 'Certificates'),
              works: t('作品集', 'Portfolio'),
              schedule: t('我的日程', 'Schedule'),
              drafts: t('草稿箱', 'Drafts'),
              ...(connected ? { submissions: t('我的投稿', 'Submissions') } : {}),
            }"
            :key="id"
            :class="{ active: tab === id }"
            :aria-pressed="tab === id"
            @click="tab = id"
          >
            {{ label }} <span class="draft-count" v-if="id === 'drafts'">{{ drafts.length }}</span>
          </button>
          <button
            v-if="remote && tab === 'submissions'"
            class="refresh"
            :disabled="remote.busy"
            :aria-label="t('刷新', 'Refresh')"
            @click="remote.load()"
          >
            <Icon name="arrows-clockwise" />
          </button>
          <nav class="profile-shortcuts" :aria-label="t('社区快捷入口', 'Community shortcuts')">
            <router-link to="/home?tab=mine"
              >{{ t('我的动态', 'My posts') }} <Icon name="arrow-up-right"
            /></router-link>
            <router-link to="/home?tab=saved"
              >{{ t('我的收藏', 'Saved') }} <Icon name="arrow-up-right"
            /></router-link>
            <router-link to="/home?tab=following"
              >{{ t('我的关注', 'Following') }} <Icon name="arrow-up-right"
            /></router-link>
          </nav>
        </div>
        <div class="profile-rows" :key="tab">
          <div
            v-if="remote?.busy && tab !== 'drafts' && !remote.submissions.length"
            class="core-skeleton"
            aria-busy="true"
          >
            <i /><i />
          </div>
          <template v-else-if="tab === 'learning'">
            <router-link class="profile-item" v-for="c in lessons" :key="c.id" :to="c.to">
              <Art set="courses" :index="c.cover" />
              <div>
                <h3>{{ t(c.title) }}</h3>
                <p class="muted">{{ c.info.count }} / {{ c.info.total }} {{ t('课节', 'lessons') }}</p>
                <div class="progress"><i :style="{ width: c.info.percent + '%' }" /></div>
              </div>
              <Icon name="caret-right" />
            </router-link>
            <div class="empty" v-if="!lessons.length">
              <Icon name="graduation-cap" />
              <h2>{{ t('还没有开始学习', 'No lessons started yet') }}</h2>
              <router-link class="btn primary" to="/courses">{{
                t('选择第一门课程', 'Choose a course')
              }}</router-link>
            </div>
          </template>
          <CertificateShelf :records="remote?.certificates" v-else-if="tab === 'certificates'" />
          <template v-else-if="tab === 'works'">
            <PortfolioGrid v-if="personal.length" :items="personal" />
            <div class="empty" v-if="!personal.length">
              <Icon name="stack" />
              <h2>{{ t('把自己的探索留在这里', 'Share your work') }}</h2>
              <div class="actions">
                <router-link v-if="!connected || canCreateWork" class="btn primary" to="/projects/new">{{
                  t('发布项目', 'Share project')
                }}</router-link>
                <router-link v-if="!connected || can('column.publish')" class="btn soft" to="/write">{{
                  t('写文章', 'Write a story')
                }}</router-link>
              </div>
            </div>
          </template>
          <section v-else-if="tab === 'drafts'" class="private-drafts">
            <p class="draft-privacy">
              <Icon name="lock-simple" />{{
                t(
                  '草稿仅保存在此浏览器，访客看不到。',
                  'Drafts stay in this browser and are hidden from visitors.',
                )
              }}
            </p>
            <router-link v-for="entry in drafts" :key="entry.path" :to="entry.path" class="draft-item">
              <span class="draft-symbol"><Icon :name="entry.icon" /></span>
              <div>
                <div class="draft-data">
                  <strong>{{ entry.label }}</strong
                  ><time v-if="entry.updated">{{ updatedAt(entry.updated) }}</time>
                  <span v-if="entry.attachments"><Icon name="paperclip" /> {{ entry.attachments }}</span>
                </div>
                <h3 class="clamp">{{ entry.title }}</h3>
              </div>
              <span class="text-link"
                ><span>{{ t('继续编辑', 'Resume') }}</span> <Icon name="arrow-right"
              /></span>
            </router-link>
            <div v-if="!drafts.length" class="empty">
              <Icon name="folder-open" />
              <h2>{{ t('还没有草稿', 'No drafts yet') }}</h2>
              <div class="actions">
                <router-link v-if="!connected || can('column.publish')" class="btn primary" to="/write">{{
                  t('写文章', 'Write a story')
                }}</router-link>
                <router-link v-if="!connected || canCreateWork" class="btn soft" to="/projects/new">{{
                  t('发布项目', 'Share project')
                }}</router-link>
              </div>
            </div>
          </section>
          <template v-else-if="tab === 'submissions' && remote">
            <div class="submission-row" v-for="s in remote.submissions" :key="s.kind + s.id">
              <div>
                <div class="byline">{{ label(s.kind) }} · {{ day(s.updated_on) }}</div>
                <h2>{{ s.title }}</h2>
            <p v-if="s.feedback" class="review-feedback"><strong>{{s.audit_status===2?t('修改建议','Suggested changes'):t('审核意见','Feedback')}}</strong>{{s.feedback}}</p>
                <router-link v-if="s.has_public" class="text-link" :to="routeFor(s.kind, s.id)"
                  >{{ t('查看公开版本', 'Public version') }} <Icon name="arrow-up-right"
                /></router-link>
              </div>
              <span
                class="core-kind"
                :class="{ approved: s.audit_status === 1, returned: s.audit_status === 2 }"
                >{{
                  [
                    s.manual?t('人工待审','Manual review'):t('AI 审核中', 'AI review'),
                    t('已通过', 'Approved'),
                    t('未通过', 'Rejected'),
                    t('已撤回', 'Withdrawn'),
                  ][s.audit_status]
                }}</span
              >
            </div>
            <div v-if="!remote.busy && !remote.submissions.length" class="core-empty">
              {{ t('还没有投稿', 'No submissions') }}
            </div>
            <button v-if="remote.more && !remote.busy" @click="remote.load(true)" class="btn soft">
              {{ t('加载更多', 'Load more') }}
            </button></template
          >
          <ScheduleList v-else :entries="remote?.agenda" />
        </div>
      </template>
    </template>
    <template v-else-if="member">
      <header class="member-intro row">
        <Art set="people" :index="member.avatar" :label="member.name" />
        <div>
          <h2>{{ member.name }} <Badge :badge="member.badge" expanded /></h2>
          <router-link v-if="allowedPeer(member)" :to="chatPath(member.id)" class="text-link"
            ><Icon name="chat-circle" />{{ t('私聊', 'Message') }}</router-link
          >
          <p v-if="teaching.length || personal.length" class="muted">
            {{ t(personal.length + ' 件作品', personal.length + ' works')
            }}<span v-if="teaching.length">
              · {{ t(teaching.length + ' 门课程', teaching.length + ' courses') }}</span
            >
          </p>
        </div>
      </header>
      <section v-if="teaching.length" class="member-courses">
        <h2>{{ t('讲授课程', 'Courses taught') }}</h2>
        <router-link v-for="c of teaching" :key="c.id" class="profile-item" :to="classroom(c)">
          <Art set="courses" :index="c.cover" />
          <h3>{{ t(c.title) }}</h3>
          <Icon name="arrow-up-right" />
        </router-link>
      </section>
      <h2>{{ t('公开作品', 'Public work') }}</h2>
      <PortfolioGrid v-if="personal.length" :items="personal" />
      <p v-else class="muted">{{ t('还没有公开作品。', 'No public work yet.') }}</p>
    </template>
    <div class="empty" v-else>
      <h2>{{ t('暂时无法查看此主页', 'This profile is unavailable') }}</h2>
    </div>
  </section>
</template>
<style>
.member-intro {
  gap: 20px;
  padding: 20px 0 32px;
  border-bottom: 1px solid var(--edge);
  margin-bottom: 28px;
}
.member-intro .people {
  width: 76px;
  height: 76px;
}
.member-intro h2 {
  overflow-wrap: anywhere;
}
.member-courses {
  margin-bottom: 36px;
}
.profile-item h3 {
  overflow-wrap: anywhere;
}
.profile-item.public-certificate > .icon {
  margin-left: 0;
  color: var(--link);
  font-size: 26px;
}
.profile-rows {
  animation: rise 0.44s var(--ease-out);
}
.profile-item {
  display: flex;
  align-items: center;
  gap: 22px;
  padding: 24px 0;
  border-bottom: 1px solid var(--edge);
}
.profile-item > .art {
  width: clamp(106px, 14vw, 178px);
  border-radius: 10px;
}
.profile-item > div {
  flex: 1;
}
.profile-item p {
  margin-top: 8px;
}
.profile-item .progress {
  margin-top: 12px;
  max-width: 220px;
}
.profile-item > .icon {
  margin-left: auto;
}
.profile-item:hover h3 {
  color: var(--link);
}
@media (max-width: 660px) {
  .profile-item {
    gap: 13px;
  }
  .profile-item h3 {
    font-size: 16px;
  }
  .profile-item .muted {
    font-size: 12px;
  }
}
.profile .agenda-entry.profile-item {
  align-items: stretch;
  gap: 8px;
}
.profile .menu-tabs {
  flex-wrap: wrap;
  gap: 0 clamp(15px, 1.7vw, 25px);
}
.profile .menu-tabs a {
  font-size: 14px;
}
.profile-shortcuts {
  margin-left: auto;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: inherit;
  max-width: 100%;
}
.profile .menu-tabs .draft-count {
  font-variant-numeric: tabular-nums;
  background: var(--wash);
  border-radius: 12px;
  font-size: 12px;
  line-height: 20px;
  padding-inline: 7px;
}
.draft-privacy,
.draft-item,
.draft-data,
.draft-symbol {
  display: flex;
  align-items: center;
  gap: 8px;
}
.draft-privacy {
  margin-top: 22px;
  font-size: 13px;
  color: var(--muted);
  line-height: 1.6;
}
.draft-item {
  gap: 18px;
  padding: 24px 0;
  border-bottom: 1px solid var(--edge);
}
.draft-symbol {
  width: 48px;
  height: 48px;
  justify-content: center;
  font-size: 22px;
  background: var(--wash);
  color: var(--action);
  border-radius: 12px;
  flex: none;
}
.draft-item > div {
  flex: 1;
  min-width: 0;
}
.draft-data {
  font-size: 13px;
  gap: 6px 15px;
  flex-wrap: wrap;
  color: var(--muted);
}
.draft-data strong {
  color: var(--action);
}
.draft-data .icon {
  vertical-align: middle;
}
.draft-item h3 {
  font-size: 17px;
  margin-top: 6px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.draft-item:hover h3,
.draft-item .text-link {
  color: var(--link);
}
@media (max-width: 660px) {
  .profile .menu-tabs {
    column-gap: clamp(6px, calc(20vw - 58px), 20px);
  }
  .profile-shortcuts {
    margin-left: 0;
    width: 100%;
    gap: 0 18px;
  }
  .profile .menu-tabs .draft-count {
    font-size: 11px;
    padding-inline: 4px;
  }
  .profile .menu-tabs button,
  .profile .menu-tabs a {
    font-size: 13px;
    min-height: 40px;
    gap: 4px;
  }
  .draft-item {
    gap: 12px;
    padding: 18px 0;
  }
  .draft-symbol {
    width: 36px;
    height: 36px;
    font-size: 18px;
  }
  .draft-item .text-link span {
    display: none;
  }
  .draft-item h3 {
    font-size: 15px;
  }
  .draft-data {
    font-size: 12px;
  }
}
.review-feedback{font-size:14px;line-height:1.65;white-space:pre-wrap;overflow-wrap:anywhere;color:var(--muted);margin:8px 0}
.review-feedback strong{color:var(--ink);margin-right:8px}
</style>

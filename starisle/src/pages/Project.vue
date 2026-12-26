<script setup lang="ts">
import ReportActions from '../service/ReportActions.vue';
import { named } from '../service/operations';
import { computed, ref } from 'vue';
import { connected } from '../service/env';
import { api, can, me, signed, problem } from '../service/client';
import { feedback, blocked } from '../service/feedback';
import { usePublication, projectEntry } from '../service/publications';
import { courses, classroom } from '../data/courses';
import { useRoute, useRouter } from 'vue-router';
import { entries, labelFor, subjects } from '../data/projects';
import { account, toggle, notify, state, localize } from '../store';
import { t } from '../locales';
import { localCredits } from '../data/collaboration';
import { localRoles } from '../data/people';
import ProjectTeam from '../components/ProjectTeam.vue';
import WorkLinks from '../components/WorkLinks.vue';
import RichText from '../components/RichText.vue';
import Gallery from '../components/Gallery.vue';
import Badge from '../components/Badge.vue';
import { viewer } from '../data/people';
import CommentThread from '../components/CommentThread.vue';
import ItemLike from '../components/ItemLike.vue';
import ItemShare from '../components/ItemShare.vue';
import { itemMap } from '../data/feed';
const route = useRoute();
const router = useRouter();
const remote = connected
  ? usePublication(Number(route.params.id), 'work')
  : undefined;
const item = computed(() =>
  remote
    ? remote.record.value
      ? projectEntry(remote.record.value, remote.detail.value)
      : undefined
    : entries.value.find((e) => e.id === route.params.id),
);
const credits = computed(() => {
  if (remote) return remote.detail.value?.credits || [];
  const w = localRoles.value
    .flatMap((r) => state[r].works)
    .find((w) => w.id === item.value?.id);
  return w && item.value ? localCredits(w, item.value.person) : [];
});
const relatedCourse = computed(() =>
  courses.find((c) => c.id === item.value?.courseId),
);
const key = computed(() => 'work/' + item.value?.id);
const discussion = computed(() =>
  remote ? remote.item.value : itemMap.value.get(key.value),
);
const saved = computed(() =>
  remote
    ? !!remote.record.value?.saved
    : account.value.saved.includes(key.value),
);
function save() {
  if (remote?.record.value)
    return feedback(remote.record.value, saved.value ? 'unsave' : 'save');
  if (!connected) toggle(account.value.saved, key.value);
}
const following = computed(() =>
  remote
    ? !!remote.detail.value?.followed
    : account.value.follows.includes(key.value),
);
const pending = ref(false);
async function follow() {
  if (remote) {
    if (!signed.value)
      return router.push({ path: '/login', query: { next: route.fullPath } });
    if (!remote.detail.value || pending.value || !can('community.interact'))
      return;
    pending.value = true;
    try {
      const res = await api<{ status: boolean }>(
        'project/' + (following.value ? 'unfollow' : 'follow'),
        {
          id: Number(item.value?.id),
        },
      );
      remote.detail.value.followed = res.status;
      notify(
        res.status
          ? t('project.followingThisProject')
          : t('project.unfollowed'),
      );
    } catch (e) {
      notify(problem(e));
    } finally {
      pending.value = false;
    }
    return;
  }
  toggle(account.value.follows, key.value);
  notify(
    following.value
      ? state.role
        ? t('project.followingViewItInYourProfile')
        : t('project.followingAsAGuest')
      : t('project.unfollowed'),
  );
}
</script>
<template>
  <section class="content work-page">
    <router-link :to="{ path: '/projects', query: { tag: route.query.tag } }" class="text-link"
      ><Icon name="arrow-left" />{{ t('project.projects') }}</router-link
    >
    <div v-if="item" class="work-layout">
      <article>
        <div class="row">
          <span class="tag blue">{{ labelFor(item) }}</span>
          <span class="muted">{{
            item.subject
              ? localize(named('subject', item.subject, subjects[item.subject]))
              : t('project.communityWork')
          }}</span>
        </div>
        <h1>{{ localize(item.title) }}</h1>
        <p v-if="!item.autoSummary && item.summary[0] !== item.body" class="project-abstract">
          {{ localize(item.summary) }}
        </p>
        <div class="actions">
          <button
            v-if="
              connected
                ? item.person.id !== me.id && (!signed || can('community.interact'))
                : !item.local || item.person.id !== viewer.id
            "
            :disabled="pending"
            class="btn primary"
            :aria-pressed="following"
            @click="follow"
          >
            <Icon :name="following ? 'check' : 'plus'" />{{
              following ? t('common.following') : t('project.followUpdates')
            }}
          </button>
          <WorkLinks :work="item" />
          <div class="row work-feedback">
            <button class="btn border" :aria-pressed="saved" @click="save" :disabled="blocked(item.remote)">
              <Icon :name="saved ? 'bookmark-simple-fill' : 'bookmark-simple'" />{{
                saved ? t('common.bookmarked') : t('common.bookmark')
              }}
            </button>
            <ItemLike v-if="discussion" :item="discussion" />
            <ItemShare v-if="discussion" :item="discussion" />
<ReportActions v-if="remote?.record.value" :kind="remote.record.value.kind" :target="remote.record.value.id" :post-id="remote.record.value.post_id" :author="remote.record.value.author_id" back="/projects"/>
          </div>
        </div>
        <RichText v-if="item.body" :body="item.body" :assets="item.assets" />
        <router-link
          v-if="item.story"
          :to="'/columns/' + item.story"
          class="btn soft"
          style="margin-top: 22px"
          ><Icon name="newspaper" />{{ t('project.readTheStudentsJournal') }}</router-link
        >
      </article>
      <aside>
        <Gallery
          v-if="item.images.length && !item.assets?.length"
          :images="item.images"
          :title="localize(item.title)"
        />
        <div class="row">
          <PersonLink :id="item.person.id" :name="localize(item.author)"
            ><Art set="people" :index="item.face" :label="localize(item.author)"
          /></PersonLink>
          <div>
            <PersonLink :id="item.person.id"
              ><strong>{{ localize(item.author) }}</strong></PersonLink
            >
            <Badge :badge="item.person.badge" />
            <p class="muted">{{ item.date }}</p>
          </div>
        </div>
        <div class="actions work-tags" v-if="item.tags.length">
          <router-link
            v-for="tag in item.tags"
            :key="tag"
            class="tag"
            :to="{ path: '/projects', query: { tag } }"
            >#{{ tag }}</router-link
          >
        </div>
        <router-link v-if="relatedCourse" class="work-course" :to="classroom(relatedCourse)">
          <span class="row muted"><Icon name="graduation-cap" /> {{ t('project.relatedCourse') }}</span>
          <strong>{{ localize(relatedCourse.title) }} <Icon name="arrow-up-right" /></strong>
        </router-link>
        <ProjectTeam
          v-if="credits.length"
          :project-id="item.id"
          :owner-id="item.person.id"
          :credits="credits"
        />
        <p v-else-if="item.members.length > 1" class="muted">
          {{ t('project.team') }} ·
          <template v-for="(m, i) in item.members" :key="m.id"
            >{{ i ? '、' : '' }}<PersonLink :id="m.id">{{ m.name }}</PersonLink></template
          >
        </p>
        <p class="preview-note">
          {{
            item.local
              ? t('project.onThisDevice')
              : item.discussion
                ? t('project.sharedReadingNotes')
                : t('project.fromStarisleProjects')
          }}
        </p>
      </aside>
      <CommentThread v-if="discussion" :item="discussion" :key="discussion.key" />
    </div>
    <div v-else-if="remote?.loading.value" class="core-skeleton" role="status"><i /><i /></div>
    <div v-else-if="remote?.error.value" class="empty" role="alert">
      {{ remote.error.value }}
      <button class="text-link" @click="remote.load()">{{ t('common.retry') }}</button>
    </div>
    <section class="empty" v-else>
      <h2>{{ t('project.workUnavailableProfile') }}</h2>
    </section>
  </section>
</template>
<style>
.work-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(260px, 32%);
  gap: clamp(32px, 5vw, 86px);
  margin-top: 36px;
}
.work-layout > :is(article, aside) {
  min-width: 0;
  overflow-wrap: anywhere;
}
.work-feedback {
  gap: inherit;
  flex-wrap: wrap;
}
.work-tags {
  gap: 7px;
}
.work-tags a:hover {
  color: var(--link);
  background: var(--accent);
}
.work-course {
  display: grid;
  gap: 8px;
  margin: 22px 0;
  padding: 18px 0;
  border-block: 1px solid var(--edge);
}
.work-course > .row {
  font-size: 13px;
  gap: 6px;
}
.work-course strong {
  font-weight: 600;
}
.work-course:hover {
  color: var(--link);
}
.work-page h1 {
  margin: 18px 0;
  font-size: clamp(30px, 3vw, 48px);
}
.project-abstract {
  font-size: 19px;
  color: #435167;
  line-height: 1.85;
  margin-bottom: 25px;
  white-space: pre-wrap;
}
.work-layout .prose {
  border-top: 1px solid var(--edge);
  margin-top: 30px;
}
.work-layout h2 {
  color: var(--ink);
  font-size: 22px;
  margin: 28px 0 12px;
}
.work-layout .art.community {
  border-radius: 14px;
}
.work-layout aside > .row {
  margin: 22px 0;
  --face: 44px;
}
.work-page .work-layout {
  row-gap: 0;
  grid-template-rows: auto 1fr;
}
.work-page .work-layout > aside {
  grid-column: 2;
  grid-row: 1 / 3;
}
.work-page .comment-thread {
  grid-column: 1;
}
@media (max-width: 550px) {
  .work-page article > .actions {
    gap: 7px;
  }
  .work-page article > .actions .btn {
    font-size: 13px;
    min-height: 38px;
    gap: 4px;
    padding-inline: 11px;
  }
}
@media (max-width: 850px) {
  .work-page .work-layout > aside {
    grid-column: 1;
    grid-row: auto;
    margin-top: 14px;
  }
  .work-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 28px;
    margin-top: 24px;
  }
  .work-layout aside {
    max-width: 420px;
  }
  .project-abstract {
    font-size: 17px;
  }
}
</style>

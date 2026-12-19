<script setup lang="ts">
import { computed, ref, watchPostEffect } from 'vue'
import { useRoute } from 'vue-router'
import { can, identity, me } from '../service/client'
import { supportsOps } from '../service/operations'
import { t } from '../state'
import Access from '../service/Access.vue'
import PolicyGroups from '../service/PolicyGroups.vue'
import LabelManager from '../service/LabelManager.vue'
import RewardCatalog from '../service/RewardCatalog.vue'
import { canManageCourses } from '../service/library'

const route = useRoute()
const tabs = computed(() =>
  [
    { id: 'courses', label: t('课程', 'Courses'), allow: canManageCourses.value },
    { id: 'programs', label: t('活动', 'Programs'), allow: can('content.manage') },
    {
      id: 'labels',
      label: t('分类与标签', 'Categories & tags'),
      allow: supportsOps.value && can('taxonomy.manage'),
    },
    { id: 'rewards', label: t('积分兑换', 'Rewards'), allow: supportsOps.value && can('rewards.manage') },
    { id: 'groups', label: t('权限组', 'Groups'), allow: can('identity.manage') },
    {
      id: 'access',
      label: t('成员权限', 'Member access'),
      allow: can('identity.manage') || can('user.manage'),
    },
  ].filter((i) => i.allow),
)
const tab = computed(() => tabs.value.find((i) => i.id === route.query.tab)?.id || tabs.value[0]?.id)
const navigation = ref<HTMLElement>()
watchPostEffect(() => {
  const active = navigation.value?.querySelector<HTMLElement>('[aria-current="page"]')
  if (tab.value && active && navigation.value && navigation.value.scrollWidth > navigation.value.clientWidth)
    active.scrollIntoView({ block: 'nearest', inline: 'nearest' })
})
</script>
<template>
  <section class="content management">
    <header class="page-head">
      <h1>{{ t('管理', 'Manage') }}</h1>
      <router-link class="row managed-identity" to="/settings?tab=account"
        ><Icon name="shield-check" />{{ identity.user?.is_operator ? t('运维账号', 'Operator') : me.name
        }}<Icon name="caret-right"
      /></router-link>
    </header>
    <nav ref="navigation" class="menu-tabs" :aria-label="t('管理功能', 'Tools')">
      <router-link
        v-for="v of tabs"
        :key="v.id"
        :to="{ path: '/manage', query: { tab: v.id } }"
        :class="{ active: v.id === tab }"
        :aria-current="v.id === tab ? 'page' : undefined"
        >{{ v.label }}</router-link
      >
    </nav>
    <div class="manage-inner enter" :key="tab">
      <template v-if="tab === 'courses'">
        <div class="manager-intro spread">
          <div>
            <h2>
              {{
                can('course.manage') ? t('课程管理', 'Course management') : t('我教授的课程', 'My courses')
              }}
            </h2>
            <p>
              {{
                can('course.upload')
                  ? t(
                      '为课节上传视频、文件，调整顺序。测验和证书均为可选项。',
                      'Add videos and files, then arrange lessons. Quizzes and certificates are optional.',
                    )
                  : t(
                      '可编辑课程和编排课节。上传新文件需另行授权。',
                      'Edit lessons and their order. Uploading new files requires a separate grant.',
                    )
              }}
            </p>
          </div>
          <div class="actions">
            <router-link class="btn border" to="/studio">{{ t('编排课程', 'Edit courses') }}</router-link
            ><router-link class="btn primary" to="/studio/new"
              ><Icon name="plus" />{{ t('新建课程', 'New course') }}</router-link
            >
          </div>
        </div>
        <LabelManager v-if="can('course.manage')" course />
      </template>
      <div class="manager-intro spread" v-else-if="tab === 'programs'">
        <div>
          <h2>{{ t('活动管理', 'Programs') }}</h2>
          <p>
            {{
              t(
                '设置活动时间、地点和参与积分，在报名名单里确认出席。',
                'Set dates, location and points. Confirm attendance in the roster.',
              )
            }}
          </p>
        </div>
        <div class="actions">
          <router-link to="/programs" class="btn border">{{ t('管理活动', 'View programs') }}</router-link
          ><router-link class="btn primary" to="/programs/new"
            ><Icon name="plus" />{{ t('发布活动', 'New program') }}</router-link
          >
        </div>
      </div>
      <LabelManager v-else-if="tab === 'labels'" />
      <PolicyGroups v-else-if="tab === 'groups'" />
      <Access v-else-if="tab === 'access'" />
      <RewardCatalog v-else-if="tab === 'rewards'" manage />
    </div>
  </section>
</template>
<style>
.management {
  max-width: 1180px;
}
.managed-identity {
  font-size: 13px;
  gap: 5px;
  color: var(--link);
}
.management .menu-tabs {
  overflow: auto;
  white-space: nowrap;
}
.manage-inner {
  padding-block: 26px 70px;
}
.manager-intro {
  padding: 4px 0 26px;
  border-bottom: 1px solid var(--edge);
  margin-bottom: 28px;
}
.manager-intro,
.manager-heading {
  gap: 16px;
  flex-wrap: wrap;
}
.manager-intro > div:first-child,
.manager-heading > div:first-child {
  flex: 1;
  min-width: min(100%, 220px);
}
.manage-inner h2,
.manager-heading h2 {
  font-size: 18px;
  line-height: 1.6;
}
.manager-intro p,
.manager-heading p,
.management .edit-info {
  margin-top: 5px;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
}
.admin-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 17px 1px;
  border-bottom: 1px solid var(--edge);
  overflow-wrap: anywhere;
}
.admin-row > div:first-child,
.admin-row .row-main {
  min-width: 0;
  flex: 1;
}
.admin-row p,
.admin-row small {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.7;
  margin-top: 4px;
}
.admin-row .btn,
.manager-heading .btn {
  flex: none;
}
.manager-heading {
  margin: 8px 0 14px;
}
.manager-heading select,
.ops-form select,
.ops-form input:not([type='checkbox']),
.ops-form textarea,
.asset-select input {
  background: var(--wash);
  border: 1px solid var(--edge);
  border-radius: 9px;
  padding: 10px 12px;
  color: inherit;
  max-width: 100%;
  font: inherit;
  min-width: 0;
}
.ops-form {
  display: grid;
  gap: 18px;
  font-size: 14px;
  text-align: left;
}
.ops-form .field {
  display: grid;
  gap: 7px;
  min-width: 0;
}
.ops-form .actions,
.manager-intro .actions {
  display: flex;
  gap: 9px;
  flex-wrap: wrap;
}
.ops-form .actions {
  justify-content: flex-end;
}
.ops-form .split {
  display: grid;
  gap: 14px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.ops-form .flag {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  line-height: 1.5;
}
.ops-form input[type='checkbox'] {
  accent-color: var(--action);
  width: 16px;
  height: 16px;
  flex: none;
}
.ops-form .muted {
  font-size: 13px;
  line-height: 1.7;
}
.ops-form [role='alert'],
.manage-inner [role='alert'] {
  color: #963d2f;
  font-size: 14px;
  overflow-wrap: anywhere;
}
.manage-inner .access-panel {
  margin: 0;
}
@media (max-width: 540px) {
  .admin-row {
    gap: 7px;
  }
  .admin-row .btn {
    padding-inline: 12px;
  }
  .ops-form .split {
    grid-template-columns: 1fr;
  }
  .admin-row .muted {
    font-size: 12px;
  }
  .management .menu-tabs {
    gap: 20px;
  }
  .manager-intro .actions {
    width: 100%;
  }
}
</style>

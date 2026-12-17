<template>
    <SPage :title="t('adminAudit.pageTitle')" :large="false" width="content" class="rv-page">
        <div class="rv-bench" :class="{ 'is-records': category === 'logs' }">
            <header class="rv-top">
                <SSegmented class="rv-cats" :value="category" :label="t('adminAudit.categories')" :options="categories" @update:value="handleCategoryChange(String($event))" />
                <div class="rv-tools">
                    <SPopover align="end" :width="320"><template #trigger><SButton icon size="lg" variant="plain" :aria-label="t('adminAudit.help')"><i-ph-question /></SButton></template><p class="rv-help">{{ t('adminAudit.task.assignmentHelp') }}</p></SPopover>
                    <SButton icon size="lg" variant="plain" :loading="loading && category !== 'columns'" :aria-label="t('adminAudit.task.refresh')" @click="refresh"><i-ph-arrow-clockwise /></SButton>
                </div>
            </header>

            <column-review-queue v-if="category === 'columns'" ref="columnQueue" @count="pending.columns = $event"><template #empty><audit-clear /></template></column-review-queue>

            <review-inbox
                v-else-if="queue" :key="category" v-model:selected="selectedKey" :items="queue.items" :present="present" :decide="decide" :can-decide="canReview" :note="reviewNote" :loading="loading" :error="loadError" :acting="acting"
                :page="queue.pager.page" :page-size="queue.pager.pageSize" :total="queue.pager.itemCount" :reasons="phrases" @reload="loadActiveTab" @update:page="queue.turn"
            >
                <template v-if="category === 'post' || category === 'comment'" #filter>
                    <SSegmented :value="activeTab" :label="t('adminAudit.statusFilter')" :options="[{ value: 'pending', label: t('adminAudit.status.pending') }, { value: 'approved', label: t('adminAudit.status.approved') }, { value: 'rejected', label: t('adminAudit.status.rejected') }]" @update:value="handleTabChange(String($event))" />
                </template>
                <template #empty><audit-clear /></template>
                <template #detail>
                    <template v-if="selectedReview">
                        <section v-if="selectedProject" class="rv-project">
                            <h2>{{ selectedProject.title }}</h2>
                            <div v-if="selectedProject.tags.length" class="row wrap"><STag v-for="tag in selectedProject.tags" :key="tag" large tone="accent">{{ tag }}</STag></div>
                            <div v-if="selectedProject.images.length" class="rv-images" :class="{ 'is-single': selectedProject.images.length === 1 }">
                                <SImage v-for="(image, index) in selectedProject.images" :key="`${image}-${index}`" :src="image" :group="selectedProject.images" :alt="selectedProject.title" fit="contain" />
                            </div>
                            <md-preview :model-value="prepareMdRender(selectedProject.intro)" :theme="editorTheme" no-mermaid no-echarts no-html />
                            <a class="rv-file" :href="selectedProject.url" target="_blank" rel="noopener noreferrer"><span><b>{{ t('adminAudit.project.address') }}</b><small>{{ selectedProject.url }}</small></span><i-ph-arrow-up-right /></a>
                        </section>
                        <review-content v-if="!selectedProject || reviewContents.length" :contents="reviewContents" :signed="selectedReview.kind === 'post'" />
                    </template>
                    <div v-else-if="selectedNickname" class="rv-swap is-name">
                        <p><small>{{ t('adminAudit.change.current') }}</small><span>{{ selectedNickname.nickname || t('adminAudit.emptyText') }}</span></p>
                        <p class="is-new"><small>{{ t('adminAudit.change.next') }}</small><span :style="{ '--n': Math.max(3, nameWidth(selectedNickname.pending_nickname)) }">{{ selectedNickname.pending_nickname }}</span></p>
                    </div>
                    <div v-else-if="selectedAvatar" class="rv-swap is-avatar">
                        <figure class="is-new"><SImage :src="selectedAvatar.pending_avatar" :alt="t('adminAudit.change.next')" /><figcaption>{{ t('adminAudit.change.next') }}</figcaption></figure>
                        <figure><SImage v-if="selectedAvatar.avatar" :src="selectedAvatar.avatar" :alt="t('adminAudit.change.current')" /><SAvatar v-else :name="selectedAvatar.username" :size="132" /><figcaption>{{ t('adminAudit.change.current') }}</figcaption></figure>
                    </div>
                </template>
            </review-inbox>

            <div v-else class="rv-records">
                <section class="rv-stats">
                    <h2 class="sr-only">{{ t('adminAudit.task.statistics') }}</h2>
                    <div v-for="(item, i) in outcomes" :key="item.label" class="rv-outcome" :style="{ '--i': i }">
                        <h3>{{ item.label }}</h3>
                        <p class="rv-big"><span class="lift"><span><b class="num">{{ item.approved }}</b></span></span>{{ t('adminAudit.status.approved') }}</p>
                        <div class="rv-bar" aria-hidden="true"><i :style="{ width: `${(item.approved / Math.max(1, item.approved + item.rejected)) * 100}%` }" /></div>
                        <p class="rv-rest"><b class="num">{{ item.rejected }}</b>{{ t('adminAudit.status.rejected') }}</p>
                    </div>
                    <div class="rv-outcome" :style="{ '--i': 2 }">
                        <h3>{{ t('adminAudit.task.timeouts') }}</h3>
                        <template v-if="statisticsFailed && !statistics.length"><p class="rv-rest">{{ t('adminAudit.inbox.loadFailed') }}</p><SButton variant="prominent" @click="loadStatistics">{{ t('common.retry') }}</SButton></template>
                        <template v-else>
                            <p class="rv-big"><span class="lift"><span><b class="num">{{ statistics.reduce((sum, item) => sum + item.timeout_count, 0) }}</b></span></span></p>
                            <template v-if="!statistics.length"><div class="rv-bar" aria-hidden="true" /><p class="rv-rest">{{ t('adminAudit.log.noTimeouts') }}</p></template>
                            <ul v-else class="rv-late"><li v-for="item in lateRanking" :key="item.user_id"><span>{{ personName(item.user_id) }}</span><b class="num">{{ item.timeout_count }}</b><div class="rv-bar" aria-hidden="true"><i :style="{ width: `${item.share}%` }" /></div></li></ul>
                        </template>
                    </div>
                </section>
                <section class="rv-log" :aria-busy="loading">
                    <div v-if="loading && !logItems.length" class="rv-log-wait"><SSkeleton v-for="n in 8" :key="n" :height="44" :radius="0" /></div>
                    <SEmpty v-else-if="loadError && !logItems.length" :title="t('adminAudit.inbox.loadFailed')" :description="t('adminAudit.inbox.loadFailedHint')"><template #action><SButton variant="prominent" @click="loadLogs">{{ t('common.retry') }}</SButton></template></SEmpty>
                    <SEmpty v-else-if="!logItems.length" :title="t('adminAudit.log.empty')" :description="t('adminAudit.log.emptyHint')" />
                    <template v-else>
                        <section v-for="day in logDays" :key="day.date" class="rv-day">
                            <h2 :aria-label="day.date"><span aria-hidden="true">{{ Number(day.date.slice(5, 7)) }}.{{ Number(day.date.slice(8)) }}</span><small aria-hidden="true">{{ day.date.slice(0, 4) }}</small></h2>
                            <ul>
                                <li v-for="row in day.rows" :key="row.id" :class="`is-${logTone(row)}`">
                                    <time>{{ formatTime(row.created_on).slice(11) }}</time>
                                    <div>
                                        <p><b>{{ actionText(row.action) }}</b><a v-if="row.post_id > 0" class="tide-link" :href="row.action.startsWith('course_') ? router.resolve({ name: 'course', query: { id: row.post_id } }).href : postHref(row.post_id)" target="_blank" rel="noopener noreferrer">{{ row.action.startsWith('course_') ? `${t('adminAudit.action.viewCourse')} #${row.post_id}` : t('adminAudit.log.post', { id: row.post_id }) }}</a><a v-if="row.column_id" class="tide-link" :href="router.resolve({ name: 'columns', query: { view: 'read', id: row.column_id } }).href" target="_blank" rel="noopener noreferrer">{{ t('nav.columns') }} #{{ row.column_id }}</a></p>
                                        <p v-if="row.reason" class="rv-log-reason">{{ row.reason }}</p>
                                    </div>
                                    <p class="rv-log-sub">{{ operatorName(row) }}<span v-if="row.old_status !== row.new_status">{{ statusText(row.old_status) }} → {{ statusText(row.new_status) }}</span></p>
                                </li>
                            </ul>
                        </section>
                        <SPagination :page="logPagination.page" :page-size="logPagination.pageSize" :item-count="logPagination.itemCount" :disabled="loading" @update:page="handleLogPageChange" />
                    </template>
                </section>
            </div>
        </div>
    </SPage>
</template>

<script setup lang="ts">
import ColumnReviewQueue from '@/components/columns/column-review-queue.vue';
import { useRoute, useRouter } from 'vue-router';
import { defineAsyncComponent, computed, defineComponent, h, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { formatTime } from '@/utils/formatTime';
import { mdPlainText, mdTheme, prepareMdRender } from '@/utils/md-text';
import { Api, request } from '@/utils/request';
import { listColumnReviews } from '@/api/columns';
import ReviewInbox, { type ReviewCard } from '@/components/review-inbox.vue';
import ReviewContent from '@/components/review-content.vue';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import SButton from '@/ui/SButton.vue';
import SEmpty from '@/ui/SEmpty.vue';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));

type AuditPostItem = Api.Admin.NetReq.AuditPostItem;
type AuditCommentItem = Api.Admin.NetReq.AuditCommentItem;
type AuditNicknameItem = Api.Admin.NetReq.AuditNicknameItem;
type AuditAvatarItem = Api.Admin.NetReq.AuditAvatarItem;
type AuditLogItem = Api.Admin.NetReq.AuditLogItem;
type AuditRow = AuditPostItem | AuditCommentItem | AuditNicknameItem | AuditAvatarItem;

const { t } = useI18n();
const storeMain = useStoreMain();
const route = useRoute();
const router = useRouter();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const editorTheme = computed(() => mdTheme(storeMain.theme));
const canReview = (row: { review_task?: Api.Admin.NetReq.ReviewTask }) => {
    const task = row.review_task;
    return !!task && task.state === 'pending' && storeUser.hasPermission('content.review') && (task.assignee_id === storeUser.userInfo.id || storeUser.userInfo.is_operator);
};
const selectedKey = ref('');
const keyOf = (kind: string, row: { id?: number; user_id?: number; comment_type?: number; review_task?: Api.Admin.NetReq.ReviewTask }) =>
    `${kind}:${row.comment_type ?? 0}:${row.id ?? row.user_id}:${row.review_task?.revision ?? 0}`;
// What is on screen is always the loaded row itself, so a decision carries the revision that was read.
const selectedReview = computed<{ kind: 'post' | 'comment'; row: AuditPostItem | AuditCommentItem } | undefined>(() => {
    const kind = category.value;
    if (kind !== 'post' && kind !== 'comment') return undefined;
    const row = (kind === 'post' ? postItems.value : commentItems.value).find((item) => keyOf(kind, item) === selectedKey.value);
    return row && { kind, row };
});
const selectedNickname = computed(() => category.value === 'nickname' ? nicknameItems.value.find((row) => keyOf('nickname', row) === selectedKey.value) : undefined);
const selectedAvatar = computed(() => category.value === 'avatar' ? avatarItems.value.find((row) => keyOf('avatar', row) === selectedKey.value) : undefined);
const reviewContents = computed(() => {
    const selected = selectedReview.value;
    if (!selected) return [];
    if (selected.kind === 'post') {
        const post = selected.row as AuditPostItem;
        // The project block below already shows what this internal marker points to.
        return (post.contents || []).filter((item) => !(post.project && item.type === 6 && /^project:\d+$/.test(item.content)));
    }
    const row = selected.row as AuditCommentItem;
    return row.contents?.length ? row.contents : [{ id: row.id, content: row.content, type: 2, sort: 0 }];
});
const selectedProject = computed(() => selectedReview.value?.kind === 'post'
    ? (selectedReview.value.row as AuditPostItem).project
    : undefined);
const statistics = ref<{ user_id: number; timeout_count: number }[]>([]);
const statisticsFailed = ref(false);
async function loadStatistics() {
    statisticsFailed.value = false;
    try { statistics.value = (await request<unknown, { items: typeof statistics.value }>({ method: 'get', url: '/v1/admin/audit/statistics' })).items || []; }
    catch { statisticsFailed.value = true; /* Request errors preserve the last successful statistics. */ }
}
const lateRanking = computed(() => {
    const most = Math.max(1, ...statistics.value.map((item) => item.timeout_count));
    return [...statistics.value].sort((a, b) => b.timeout_count - a.timeout_count).map((item) => ({ ...item, share: (item.timeout_count / most) * 100 }));
});
const outcomes = ref<{ label: string; approved: number; rejected: number }[]>([]);
async function loadOutcomes() {
    const count = async (kind: 'posts' | 'comments', status: number) => (await Api.v1.admin.get.audit[kind]({ status, page: 1, page_size: 1 })).pager?.total_rows || 0;
    try {
        const [posts, refusedPosts, comments, refusedComments] = await Promise.all([count('posts', 1), count('posts', 2), count('comments', 1), count('comments', 2)]);
        outcomes.value = [
            { label: t('adminAudit.tab.post'), approved: posts, rejected: refusedPosts },
            { label: t('adminAudit.tab.comment'), approved: comments, rejected: refusedComments },
        ];
    } catch { /* The log itself stays readable without totals. */ }
}

const loading = ref(true);
const loadError = ref(false);
let listRequestRevision = 0;
const acting = ref(false);
type Category = 'post' | 'comment' | 'nickname' | 'avatar' | 'logs' | 'columns';
const categoryKeys: Category[] = ['post', 'comment', 'nickname', 'avatar', 'columns', 'logs'];
const category = ref<Category>(categoryKeys.find((key) => key === route.query.tab) ?? 'post');
/** Open tasks per queue, shown beside each category. */
const pending = reactive<Record<Exclude<Category, 'logs'>, number>>({ post: 0, comment: 0, nickname: 0, avatar: 0, columns: 0 });
const activeTab = ref('pending');
const postItems = ref<AuditPostItem[]>([]);
const commentItems = ref<AuditCommentItem[]>([]);
const nicknameItems = ref<AuditNicknameItem[]>([]);
const avatarItems = ref<AuditAvatarItem[]>([]);
const logItems = ref<AuditLogItem[]>([]);

const rejectReason = ref('');
const rejectTarget = ref<{ kind: 'post' | 'comment' | 'nickname' | 'avatar'; row: AuditPostItem | AuditCommentItem | AuditNicknameItem | AuditAvatarItem } | null>(null);

const tabStatusMap: Record<string, number> = {
    pending: 0,
    approved: 1,
    rejected: 2,
};

const postPagination = reactive({
    page: 1,
    pageSize: 10,
    itemCount: 0,
});

const commentPagination = reactive({
    page: 1,
    pageSize: 10,
    itemCount: 0,
});

const nicknamePagination = reactive({
    page: 1,
    pageSize: 10,
    itemCount: 0,
});

const avatarPagination = reactive({
    page: 1,
    pageSize: 10,
    itemCount: 0,
});

const logPagination = reactive({
    page: 1,
    pageSize: 10,
    itemCount: 0,
});

const statusText = (status: number) => {
    switch (status) {
        case 0:
            return t('adminAudit.status.pending');
        case 1:
            return t('adminAudit.status.approved');
        case 2:
            return t('adminAudit.status.rejected');
        default:
            return String(status);
    }
};

// comment_type: 0帖子评论 1帖子回复 2课程评论 3课程回复
const commentTypeText = (type: number) => {
    switch (type) {
        case 1:
            return t('adminAudit.commentType.reply');
        case 2:
            return t('adminAudit.commentType.courseComment');
        case 3:
            return t('adminAudit.commentType.courseReply');
        default:
            return t('adminAudit.commentType.comment');
    }
};

const actionText = (action: string) => {
    const columnActions: Record<string, string> = {
        column_approve: t('columns.approve'), column_reject: t('columns.reject'),
        column_comment_approve: t('columns.reviewComment') + ' · ' + t('columns.approve'),
        column_comment_reject: t('columns.reviewComment') + ' · ' + t('columns.reject'),
        column_invite: t('columns.invite'), column_uninvite: t('columns.uninvite'),
        column_delete: t('columns.delete'), column_takedown: t('columns.takedown'),
        column_restore: t('columns.restore'), column_lock: t('columns.lock'),
        column_unlock: t('columns.unlock'), column_withdraw: t('columns.withdraw'),
    };
    if (columnActions[action]) return columnActions[action];
    switch (action) {
        case 'approve':
            return t('adminAudit.action.approveAction');
        case 'reject':
            return t('adminAudit.action.rejectAction');
        case 'delete':
            return t('adminAudit.action.deleteAction');
        case 'comment_approve':
            return t('adminAudit.action.commentApprove');
        case 'comment_reject':
            return t('adminAudit.action.commentReject');
        case 'reply_approve':
            return t('adminAudit.action.replyApprove');
        case 'reply_reject':
            return t('adminAudit.action.replyReject');
        case 'nickname_approve':
            return t('adminAudit.action.nicknameApprove');
        case 'nickname_reject':
            return t('adminAudit.action.nicknameReject');
        case 'avatar_approve':
            return t('adminAudit.action.avatarApprove');
        case 'avatar_reject':
            return t('adminAudit.action.avatarReject');
        case 'course_question_approve':
        case 'course_comment_approve':
            return t('adminAudit.action.courseCommentApprove');
        case 'course_question_reject':
        case 'course_comment_reject':
            return t('adminAudit.action.courseCommentReject');
        case 'course_answer_approve':
        case 'course_reply_approve':
            return t('adminAudit.action.courseReplyApprove');
        case 'course_answer_reject':
        case 'course_reply_reject':
            return t('adminAudit.action.courseReplyReject');
        case 'course_delete':
            return t('adminAudit.action.courseDelete');
        default:
            return action;
    }
};

const contentTypeText = (type: number) => {
    switch (type) {
        case 1:
            return t('adminAudit.contentType.title');
        case 2:
            return t('adminAudit.contentType.text');
        case 3:
            return t('adminAudit.contentType.image');
        case 4:
            return t('adminAudit.contentType.video');
        case 5:
            return t('adminAudit.contentType.audio');
        case 6:
            return t('adminAudit.contentType.link');
        case 7:
            return t('adminAudit.contentType.attachment');
        case 8:
            return t('adminAudit.contentType.paidAttachment');
        case 9:
            return t('adminAudit.contentType.markdownLong');
        default:
            return t('adminAudit.contentType.typeN', { n: type });
    }
};

const visibilityText = (visibility: number) => {
    switch (visibility) {
        case 0:
            return t('adminAudit.visibility.private');
        case 50:
            return t('adminAudit.visibility.friendsOnly');
        case 60:
            return t('adminAudit.visibility.followOnly');
        case 90:
            return t('adminAudit.visibility.public');
        default:
            return String(visibility);
    }
};

const postSummary = (row: AuditPostItem) => {
    const contents = row.contents || [];
    const texts = contents
        .filter((c) => c.type === 1 || c.type === 2 || c.type === 9)
        .map((c) => (c.type === 9 ? mdPlainText(c.content) : c.content))
        .join(' ')
        .trim();
    if (texts !== '') {
        return texts;
    }
    const media = contents.filter((c) => c.type !== 1 && c.type !== 2 && c.type !== 9);
    if (media.length > 0) {
        const kinds = Array.from(new Set(media.map((c) => contentTypeText(c.type))));
        return t('adminAudit.mediaCount', { count: media.length, kinds: kinds.join('/') });
    }
    return t('adminAudit.noContent');
};

const postHref = (id: number) => router.resolve({ name: 'post', query: { id } }).href;
const homeHref = (username: string) => router.resolve({ name: 'user', query: { s: username } }).href;

// Deciding the last item of the last page would otherwise leave an empty page behind.
const stepBack = (list: unknown[], pager: { page: number; pageSize: number; itemCount: number }) => {
    const last = Math.max(1, Math.ceil(pager.itemCount / pager.pageSize));
    if (list.length || pager.page <= last) return false;
    pager.page = last;
    return true;
};

const loadPosts = async () => {
    const revision = ++listRequestRevision;
    const params = {
        status: tabStatusMap[activeTab.value] ?? 0,
        page: postPagination.page,
        page_size: postPagination.pageSize,
    };
    loading.value = true;
    loadError.value = false;
    try {
        const resp = await Api.v1.admin.get.audit.posts(params);
        if (revision !== listRequestRevision) return;
        postItems.value = resp.list || [];
        postPagination.itemCount = resp.pager?.total_rows || 0;
        if (params.status === 0) pending.post = postPagination.itemCount;
        if (stepBack(postItems.value, postPagination)) void loadPosts();
    } catch {
        // The interceptor reports the reason; the page keeps what it had and offers a retry.
        if (revision === listRequestRevision) loadError.value = true;
    } finally {
        if (revision === listRequestRevision) loading.value = false;
    }
};

const loadComments = async () => {
    const revision = ++listRequestRevision;
    const params = {
        status: tabStatusMap[activeTab.value] ?? 0,
        page: commentPagination.page,
        page_size: commentPagination.pageSize,
    };
    loading.value = true;
    loadError.value = false;
    try {
        const resp = await Api.v1.admin.get.audit.comments(params);
        if (revision !== listRequestRevision) return;
        commentItems.value = resp.list || [];
        commentPagination.itemCount = resp.pager?.total_rows || 0;
        if (params.status === 0) pending.comment = commentPagination.itemCount;
        if (stepBack(commentItems.value, commentPagination)) void loadComments();
    } catch {
        // The interceptor reports the reason; the page keeps what it had and offers a retry.
        if (revision === listRequestRevision) loadError.value = true;
    } finally {
        if (revision === listRequestRevision) loading.value = false;
    }
};

const loadNicknames = async () => {
    const revision = ++listRequestRevision;
    const params = {
        page: nicknamePagination.page,
        page_size: nicknamePagination.pageSize,
    };
    loading.value = true;
    loadError.value = false;
    try {
        const resp = await Api.v1.admin.get.audit.nicknames(params);
        if (revision !== listRequestRevision) return;
        nicknameItems.value = resp.list || [];
        nicknamePagination.itemCount = resp.pager?.total_rows || 0;
        pending.nickname = nicknamePagination.itemCount;
        if (stepBack(nicknameItems.value, nicknamePagination)) void loadNicknames();
    } catch {
        // The interceptor reports the reason; the page keeps what it had and offers a retry.
        if (revision === listRequestRevision) loadError.value = true;
    } finally {
        if (revision === listRequestRevision) loading.value = false;
    }
};

const loadAvatars = async () => {
    const revision = ++listRequestRevision;
    const params = {
        page: avatarPagination.page,
        page_size: avatarPagination.pageSize,
    };
    loading.value = true;
    loadError.value = false;
    try {
        const resp = await Api.v1.admin.get.audit.avatars(params);
        if (revision !== listRequestRevision) return;
        avatarItems.value = resp.list || [];
        avatarPagination.itemCount = resp.pager?.total_rows || 0;
        pending.avatar = avatarPagination.itemCount;
        if (stepBack(avatarItems.value, avatarPagination)) void loadAvatars();
    } catch {
        // The interceptor reports the reason; the page keeps what it had and offers a retry.
        if (revision === listRequestRevision) loadError.value = true;
    } finally {
        if (revision === listRequestRevision) loading.value = false;
    }
};

const loadLogs = async () => {
    const revision = ++listRequestRevision;
    const params = {
        page: logPagination.page,
        page_size: logPagination.pageSize,
    };
    loading.value = true;
    loadError.value = false;
    try {
        const resp = await Api.v1.admin.get.audit.logs(params);
        if (revision !== listRequestRevision) return;
        logItems.value = resp.list || [];
        logPagination.itemCount = resp.pager?.total_rows || 0;
        if (stepBack(logItems.value, logPagination)) void loadLogs();
    } catch {
        // The interceptor reports the reason; the page keeps what it had and offers a retry.
        if (revision === listRequestRevision) loadError.value = true;
    } finally {
        if (revision === listRequestRevision) loading.value = false;
    }
};

const columnQueue = ref<InstanceType<typeof ColumnReviewQueue>>();
const loadActiveTab = () => {
    switch (category.value) {
        case 'columns':
            columnQueue.value?.load();
            break;
        case 'logs':
            loadLogs();
            break;
        case 'nickname':
            loadNicknames();
            break;
        case 'avatar':
            loadAvatars();
            break;
        case 'comment':
            loadComments();
            break;
        default:
            loadPosts();
            break;
    }
};

const handleCategoryChange = (tab: string) => {
    category.value = tab as typeof category.value;
    selectedKey.value = '';
    void router.replace({ query: tab === 'post' ? {} : { tab } });
    if (tab === 'logs') {
        logPagination.page = 1;
        void loadStatistics();
        void loadOutcomes();
    } else if (tab === 'nickname') {
        nicknamePagination.page = 1;
    } else if (tab === 'avatar') {
        avatarPagination.page = 1;
    } else if (tab === 'comment') {
        commentPagination.page = 1;
    } else {
        postPagination.page = 1;
    }
    loadActiveTab();
};

const handleTabChange = (tab: string) => {
    activeTab.value = tab;
    selectedKey.value = '';
    if (category.value === 'comment') {
        commentPagination.page = 1;
        commentItems.value = [];
        loadComments();
    } else {
        postPagination.page = 1;
        postItems.value = [];
        loadPosts();
    }
};

const handlePostPageChange = (page: number) => {
    postPagination.page = page;
    loadPosts();
};

const handleCommentPageChange = (page: number) => {
    commentPagination.page = page;
    loadComments();
};

const handleNicknamePageChange = (page: number) => {
    nicknamePagination.page = page;
    loadNicknames();
};

const handleAvatarPageChange = (page: number) => {
    avatarPagination.page = page;
    loadAvatars();
};

const handleLogPageChange = (page: number) => {
    logPagination.page = page;
    loadLogs();
};

// The person may have moved on while the request was in flight; never supersede the queue they opened.
const afterDecision = (kind: Exclude<Category, 'logs' | 'columns'>) => {
    if (category.value === kind) loadActiveTab();
    else pending[kind] = Math.max(0, pending[kind] - 1);
};

const approvePost = async (row: AuditPostItem) => {
    if (!canReview(row)) return false;
    acting.value = true;
    try {
        await Api.v1.admin.post.audit.post({ post_id: row.id, task_id: row.review_task!.id, revision: row.review_task!.revision, action: 'approve' });
        window.$message.success(t('adminAudit.msg.approved'));
        postItems.value = postItems.value.filter((item) => item !== row);
        afterDecision('post');
        return true;
    } catch { /* The request interceptor displays stale or reassigned tasks. */ return false; }
    finally { acting.value = false; }
};

const approveComment = async (row: AuditCommentItem) => {
    if (!canReview(row)) return false;
    acting.value = true;
    try {
        await Api.v1.admin.post.audit.comment({
            task_id: row.review_task!.id, revision: row.review_task!.revision,
            id: row.id,
            comment_type: row.comment_type,
            action: 'approve',
        });
        window.$message.success(t('adminAudit.msg.approved'));
        commentItems.value = commentItems.value.filter((item) => item !== row);
        afterDecision('comment');
        return true;
    } catch {
        // 错误提示由请求拦截器统一处理
        return false;
    } finally {
        acting.value = false;
    }
};

const approveNickname = async (row: AuditNicknameItem) => {
    if (!canReview(row)) return false;
    acting.value = true;
    try {
        await Api.v1.admin.post.audit.nickname({
            task_id: row.review_task!.id, revision: row.review_task!.revision,
            user_id: row.user_id,
            action: 'approve',
        });
        window.$message.success(t('adminAudit.msg.nicknameApproved'));
        nicknameItems.value = nicknameItems.value.filter((item) => item !== row);
        afterDecision('nickname');
        return true;
    } catch {
        // 错误提示由请求拦截器统一处理
        return false;
    } finally {
        acting.value = false;
    }
};

const approveAvatar = async (row: AuditAvatarItem) => {
    if (!canReview(row)) return false;
    acting.value = true;
    try {
        await Api.v1.admin.post.audit.avatar({
            task_id: row.review_task!.id, revision: row.review_task!.revision,
            user_id: row.user_id,
            action: 'approve',
        });
        window.$message.success(t('adminAudit.msg.avatarApproved'));
        avatarItems.value = avatarItems.value.filter((item) => item !== row);
        afterDecision('avatar');
        return true;
    } catch {
        // 错误提示由请求拦截器统一处理
        return false;
    } finally {
        acting.value = false;
    }
};

const confirmReject = async () => {
    const target = rejectTarget.value;
    if (!target || !canReview(target.row)) return false;
    const reason = rejectReason.value.trim();
    if (!reason) {
        window.$message.warning(t('adminAudit.msg.fillRejectReason'));
        return false;
    }
    acting.value = true;
    try {
        if (target.kind === 'post') {
            const row = target.row as AuditPostItem;
            await Api.v1.admin.post.audit.post({ post_id: row.id, task_id: row.review_task!.id, revision: row.review_task!.revision, action: 'reject', reason });
            postItems.value = postItems.value.filter((item) => item !== row);
            afterDecision('post');
        } else if (target.kind === 'comment') {
            const row = target.row as AuditCommentItem;
            await Api.v1.admin.post.audit.comment({
                task_id: row.review_task!.id, revision: row.review_task!.revision,
                id: row.id,
                comment_type: row.comment_type,
                action: 'reject',
                reason,
            });
            commentItems.value = commentItems.value.filter((item) => item !== row);
            afterDecision('comment');
        } else if (target.kind === 'nickname') {
            const row = target.row as AuditNicknameItem;
            await Api.v1.admin.post.audit.nickname({
                task_id: row.review_task!.id, revision: row.review_task!.revision,
                user_id: row.user_id,
                action: 'reject',
                reason,
            });
            nicknameItems.value = nicknameItems.value.filter((item) => item !== row);
            afterDecision('nickname');
        } else {
            const row = target.row as AuditAvatarItem;
            await Api.v1.admin.post.audit.avatar({
                task_id: row.review_task!.id, revision: row.review_task!.revision,
                user_id: row.user_id,
                action: 'reject',
                reason,
            });
            avatarItems.value = avatarItems.value.filter((item) => item !== row);
            afterDecision('avatar');
        }
        window.$message.success(t('adminAudit.msg.rejected'));
    } catch {
        return false;
    } finally {
        acting.value = false;
    }
    return true;
};

/** One entry point for the inbox: both verdicts resolve to whether the server accepted them. */
const decide = async (row: AuditRow, action: 'approve' | 'reject', reason: string) => {
    if (acting.value) return false;
    const kind = category.value;
    if (kind === 'logs' || kind === 'columns') return false;
    if (action === 'reject') {
        rejectTarget.value = { kind, row };
        rejectReason.value = reason;
        return confirmReject();
    }
    if (kind === 'post') return approvePost(row as AuditPostItem);
    if (kind === 'comment') return approveComment(row as AuditCommentItem);
    if (kind === 'nickname') return approveNickname(row as AuditNicknameItem);
    return approveAvatar(row as AuditAvatarItem);
};

const reviewNote = (row: AuditRow) => {
    const task = row.review_task;
    if (!task || task.state !== 'pending') return t('adminAudit.note.done');
    if (!storeUser.hasPermission('content.review')) return t('adminAudit.note.noPermission');
    return task.assignee_id ? t('adminAudit.note.assigned', { id: task.assignee_id }) : t('adminAudit.note.unassigned');
};

const phrases = computed(() => {
    if (category.value === 'nickname') return [t('adminAudit.phrase.nameWords'), t('adminAudit.phrase.impersonate'), t('adminAudit.phrase.nameAds')];
    if (category.value === 'avatar') return [t('adminAudit.phrase.avatarUnfit'), t('adminAudit.phrase.avatarCode'), t('adminAudit.phrase.impersonate')];
    return [t('adminAudit.phrase.ads'), t('adminAudit.phrase.attack'), t('adminAudit.phrase.minors'), t('adminAudit.phrase.privacy'), t('adminAudit.phrase.offTopic'), t('adminAudit.phrase.broken')];
});

const statusTags = (status: number): NonNullable<ReviewCard['tags']> => status === 0 ? [] : [{ label: statusText(status), tone: status === 1 ? 'accent' : 'red' }];
const present = (row: AuditRow): ReviewCard => {
    const task = row.review_task;
    const key = keyOf(category.value, row);
    if (category.value === 'post') {
        const post = row as AuditPostItem;
        return {
            key, task, time: post.created_on,
            name: post.user?.nickname || post.user?.username || `#${post.id}`,
            username: post.user?.username,
            avatar: (post.user as { avatar?: string } | undefined)?.avatar,
            text: post.project ? post.project.title : postSummary(post),
            label: `#${post.id}`,
            thumb: post.project?.images[0] ?? post.contents?.find((item) => item.type === 3)?.content,
            tags: [...statusTags(post.audit_status), ...(post.project ? [{ label: t('adminAudit.project.badge'), tone: 'accent' as const }] : []), ...(post.visibility === 90 ? [] : [{ label: visibilityText(post.visibility) }])],
            links: [{ label: t('adminAudit.action.viewPost'), href: postHref(post.id) }, ...(post.user?.username ? [{ label: t('adminAudit.action.viewHome'), href: homeHref(post.user.username) }] : [])],
        };
    }
    if (category.value === 'comment') {
        const comment = row as AuditCommentItem;
        // For course discussions the same field carries the course id.
        const course = comment.comment_type >= 2;
        return {
            key, task, time: comment.created_on,
            name: comment.user?.nickname || comment.user?.username || `#${comment.id}`,
            username: comment.user?.username,
            text: comment.content || t('adminAudit.noTextContent'),
            label: `${commentTypeText(comment.comment_type)} #${comment.id}`,
            thumb: comment.contents?.find((item) => item.type === 3)?.content,
            tags: [...statusTags(comment.audit_status), ...(comment.comment_type ? [{ label: commentTypeText(comment.comment_type) }] : [])],
            links: [
                ...(course ? (storeProfile.profile.coursesEnabled ? [{ label: t('adminAudit.action.viewCourse'), href: router.resolve({ name: 'course', query: { id: comment.post_id } }).href }] : []) : [{ label: t('adminAudit.action.viewPost'), href: postHref(comment.post_id) }]),
                ...(comment.user?.username ? [{ label: t('adminAudit.action.viewHome'), href: homeHref(comment.user.username) }] : []),
            ],
        };
    }
    // These rows carry the account's sign-up time; the task knows when the change was requested.
    const asked = (task as { modified_on?: number } | undefined)?.modified_on || row.created_on;
    const links = [{ label: t('adminAudit.action.viewHome'), href: homeHref((row as AuditNicknameItem).username) }];
    if (category.value === 'nickname') {
        const name = row as AuditNicknameItem;
        return { key, task, links, time: asked, name: name.nickname || name.username, username: name.username, text: `${name.nickname || t('adminAudit.emptyText')} → ${name.pending_nickname}`, label: t('adminAudit.nicknameChangeRequest') };
    }
    const avatar = row as AuditAvatarItem;
    return { key, task, links, time: asked, name: avatar.username, username: avatar.username, avatar: avatar.avatar, text: avatar.username, label: t('adminAudit.avatarChangeRequest'), thumb: avatar.pending_avatar };
};

const queue = computed<{ items: AuditRow[]; pager: typeof postPagination; turn: (page: number) => void } | undefined>(() => {
    switch (category.value) {
        case 'post': return { items: postItems.value, pager: postPagination, turn: handlePostPageChange };
        case 'comment': return { items: commentItems.value, pager: commentPagination, turn: handleCommentPageChange };
        case 'nickname': return { items: nicknameItems.value, pager: nicknamePagination, turn: handleNicknamePageChange };
        case 'avatar': return { items: avatarItems.value, pager: avatarPagination, turn: handleAvatarPageChange };
        default: return undefined;
    }
});
const categories = computed(() => categoryKeys.map((key) => ({ value: key, key, label: t(`adminAudit.tab.${key}`), count: (key !== 'logs' && pending[key]) || undefined })));
/** Roughly how many full-width characters a name takes up, to set it as large as it fits. */
const nameWidth = (name: string) => [...name].reduce((sum, char) => sum + (char.codePointAt(0)! > 0x2e7f ? 1 : 0.6), 0);

// An empty queue points at the next one that still has work.
const AuditClear = defineComponent(() => () => {
    const filtered = ['post', 'comment'].includes(category.value) && activeTab.value !== 'pending';
    const next = categories.value.find((item) => !!item.count && item.key !== category.value);
    return h(SEmpty, {
        title: t(filtered ? 'adminAudit.inbox.nothing' : 'adminAudit.inbox.clear'),
        description: t(filtered ? 'adminAudit.inbox.nothingHint' : next ? 'adminAudit.inbox.elsewhere' : 'adminAudit.inbox.clearHint'),
    }, filtered || !next ? {} : { action: () => h(SButton, { variant: 'prominent', size: 'lg', onClick: () => handleCategoryChange(next.key) }, () => t('adminAudit.inbox.goTo', { name: next.label, count: next.count })) });
});

const logTone = (row: AuditLogItem) => row.action.endsWith('approve') ? 'good' : row.action.endsWith('reject') ? 'bad' : 'plain';
// Automatic review writes its decisions without an operator.
const operatorName = (row: AuditLogItem) => row.operator_name || (row.operator_id ? `#${row.operator_id}` : t('adminAudit.task.system'));
const personName = (id: number) => id === storeUser.userInfo.id ? t('adminAudit.task.me') : logItems.value.find((row) => row.operator_id === id)?.operator_name || `#${id}`;
const logDays = computed(() => {
    const days: { date: string; rows: AuditLogItem[] }[] = [];
    for (const row of logItems.value) {
        const date = formatTime(row.created_on).slice(0, 10);
        if (days[days.length - 1]?.date === date) days[days.length - 1].rows.push(row);
        else days.push({ date, rows: [row] });
    }
    return days;
});

async function refreshCounts() {
    const one = { page: 1, page_size: 1 };
    const readers: Record<keyof typeof pending, () => Promise<number>> = {
        post: async () => (await Api.v1.admin.get.audit.posts({ status: 0, ...one })).pager?.total_rows || 0,
        comment: async () => (await Api.v1.admin.get.audit.comments({ status: 0, ...one })).pager?.total_rows || 0,
        nickname: async () => (await Api.v1.admin.get.audit.nicknames(one)).pager?.total_rows || 0,
        avatar: async () => (await Api.v1.admin.get.audit.avatars(one)).pager?.total_rows || 0,
        columns: async () => (await listColumnReviews(1)).total,
    };
    await Promise.allSettled((Object.keys(readers) as (keyof typeof pending)[]).map(async (key) => {
        // The open queue reports its own, fresher total.
        const listed = () => key === category.value && (activeTab.value === 'pending' || !['post', 'comment'].includes(key));
        if (listed()) return;
        const total = await readers[key]();
        if (!listed()) pending[key] = total;
    }));
}
const refresh = () => {
    loadActiveTab();
    void refreshCounts();
    if (category.value === 'logs') { void loadStatistics(); void loadOutcomes(); }
};

onMounted(refresh);
</script>

<style>
.s-page.rv-page { max-width: none; padding: 0; } .rv-help { color: var(--label-2); font: var(--text-subhead); line-height: 1.65; }
.rv-bench { display: grid; grid-template: auto minmax(0, 1fr) / minmax(0, 1fr); height: var(--view-h-full); min-height: 540px; } .rv-bench.is-records { display: block; height: auto; }
.rv-top { display: flex; align-items: flex-end; gap: 24px; padding: clamp(8px, 1.6vw, 24px) var(--gutter) 0; border-bottom: 1px solid var(--label); } .rv-tools { display: flex; flex: none; margin: 0 -12px 8px auto; } .rv-top .s-btn { font-size: 24px; }
.rv-cats.s-seg { min-width: 0; gap: clamp(20px, 2.9vw, 48px); } .rv-cats.s-seg:lang(en), :lang(en) .rv-cats.s-seg { gap: clamp(20px, 2.2vw, 40px); } .rv-cats.s-seg button { align-items: flex-start; gap: 6px; min-height: 0; padding: 4px 0 16px; font: 800 clamp(2.25rem, 4.1vw, 4.25rem) / 1.1 var(--font-display); letter-spacing: -0.045em; } .rv-cats.s-seg:lang(en) button, :lang(en) .rv-cats.s-seg button { font-size: clamp(2rem, 2.75vw, 3rem); } .rv-cats.s-seg small { align-self: flex-start; margin: 0.3em 0 0; font: 700 clamp(1rem, 1.5vw, 1.5rem) / 1 var(--font-display); letter-spacing: 0; } .rv-cats .s-seg-thumb::after { height: 6px; }

.rv-project { display: grid; gap: 28px; grid-template-columns: minmax(0, 1fr); } .rv-project > h2 { font: 800 clamp(2.25rem, 9.2cqi, 5.5rem) / 1.06 var(--font-display); letter-spacing: -0.05em; } .rv-project + .rv-content { margin-top: 28px; } .rv-project .md-editor-preview { font-size: 1.25rem; }
/* The requested name or face is the picture; what it replaces stays small beside it. */
.rv-swap small, .rv-swap figcaption { display: block; color: var(--label-2); font: 500 1rem / 1.5 var(--font); } .rv-swap.is-name { display: grid; align-content: space-between; gap: 40px; min-height: 100%; } .rv-swap.is-name p > span { display: block; overflow-wrap: anywhere; font: 600 clamp(1.5rem, 5cqi, 2.5rem) / 1.2 var(--font-display); letter-spacing: -0.03em; } .rv-swap.is-name .is-new > span { width: fit-content; max-width: 100%; padding: 0 0.04em; font-size: clamp(2.75rem, calc(96cqi / var(--n)), 13rem); font-weight: 800; line-height: 1.16; letter-spacing: -0.05em; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.42em no-repeat; animation: rv-level 900ms var(--tide) 160ms backwards; } @keyframes rv-level { from { background-size: 0% 0.42em; } }
.rv-swap.is-avatar { display: flex; align-items: flex-end; gap: clamp(20px, 5cqi, 56px); } .rv-swap figure { display: grid; gap: 14px; min-width: 0; } .rv-swap .s-image { width: clamp(72px, 16cqi, 132px); aspect-ratio: 1; border-radius: 50%; } .rv-swap .is-new .s-image { width: min(70cqi, 100dvh - 430px); min-width: 200px; } .rv-swap .is-new figcaption { color: var(--label); font-weight: 600; }

/* Records: the totals fill a plane, then one line per decision. */
.rv-stats { display: grid; grid-template-columns: 1.15fr 1.15fr 1fr; gap: 32px clamp(28px, 5vw, 88px); padding: clamp(28px, 3.6vw, 56px) var(--gutter) clamp(32px, 4vw, 64px); background: var(--accent); } .rv-outcome { display: flex; flex-direction: column; align-items: stretch; min-width: 0; } .rv-outcome > .s-btn { align-self: flex-start; margin-top: 16px; } .rv-outcome h3 { font: var(--text-title-3); letter-spacing: -0.01em; }
.rv-big { display: flex; align-items: baseline; gap: 12px; font: 600 1rem / 1.4 var(--font); } .rv-big .lift { flex: none; } .rv-big b { display: block; padding-right: 0.07em; font: 800 clamp(5.5rem, 13.5vw, 12.5rem) / 1 var(--font-display); letter-spacing: -0.065em; } .rv-bar { height: 5px; margin-top: 10px; background: linear-gradient(var(--label), var(--label)) 0 100% / 100% 1px no-repeat; } .rv-bar i { display: block; height: 100%; background: var(--label); transform-origin: 0 50%; animation: s-draw 1100ms var(--tide) calc(200ms + var(--i, 0) * 90ms) both; transition: width 620ms var(--tide); } .rv-rest { margin-top: 12px; font: 500 1rem / 1.5 var(--font); } .rv-rest b { margin-right: 8px; font: 750 1.5rem / 1.2 var(--font-display); }
.rv-late li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 0 12px; padding-top: 12px; font: 600 1rem / 1.4 var(--font); } .rv-late .rv-bar { grid-column: 1 / -1; margin-top: 6px; }
.rv-log { padding: 0 var(--gutter) 120px; } .rv-log-wait { display: grid; gap: 12px; padding: 48px 0; } .rv-day { display: grid; grid-template-columns: var(--q, clamp(220px, 27vw, 400px)) minmax(0, 1fr); padding-top: clamp(36px, 4.4vw, 72px); } .rv-day > h2 { position: sticky; top: calc(var(--nav-h) + 20px); align-self: start; font: 800 clamp(3.5rem, 7.4vw, 7rem) / 0.95 var(--font-display); letter-spacing: -0.06em; font-variant-numeric: tabular-nums; } .rv-day > h2 small { display: block; margin-top: 10px; color: var(--label-2); font: 600 1rem / 1.4 var(--font); letter-spacing: 0; }
.rv-log ul { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--label); } .rv-log li { display: grid; grid-template-columns: 64px minmax(0, 1fr) auto; align-items: baseline; gap: 4px 20px; padding: 18px 0; border-bottom: 1px solid var(--line); } .rv-log li p:first-child { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 16px; } .rv-log li b { font: 650 1.1875rem / 1.4 var(--font-display); letter-spacing: -0.015em; } .rv-log time, .rv-log-sub { color: var(--label-2); font: var(--text-subhead); font-variant-numeric: tabular-nums; } .rv-log-sub span { margin-left: 16px; } .rv-log-reason { margin-top: 4px; color: var(--label-2); font: var(--text-callout); } .rv-log .s-pages { justify-content: flex-start; margin-left: var(--q, clamp(220px, 27vw, 400px)); padding-top: 28px; }

@media (max-width: 1180px) { .rv-swap .is-new .s-image { width: min(64cqi, 100dvh - 540px); } }
@media (max-width: 821px) {
    .s-page.rv-page { padding-bottom: calc(var(--tabbar-h) + 40px + var(--safe-b)); } .rv-bench { display: block; height: auto; min-height: 0; } .rv-top { flex-direction: column-reverse; align-items: stretch; gap: 0; padding-top: calc(8px + var(--safe-t)); } .rv-cats.s-seg { gap: 24px; max-width: none; margin: 0 calc(var(--gutter) * -1); padding: 0 var(--gutter); } .rv-cats.s-seg button { padding-bottom: 12px; font-size: 2.75rem; } .rv-cats.s-seg small { font-size: 1.125rem; } .rv-tools { margin-bottom: 4px; }
    .rv-swap.is-name { gap: 28px; min-height: 0; } .rv-swap.is-avatar { align-items: flex-end; gap: 18px; } .rv-swap .is-new .s-image { width: 68cqi; }
    .rv-stats { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 28px 20px; } .rv-stats > :last-child { grid-column: 1 / -1; } .rv-big { gap: 4px; } .rv-big b { font-size: 5.5rem; }
    .rv-day { grid-template-columns: minmax(0, 1fr); gap: 16px; } .rv-day > h2 { position: static; } .rv-log { padding-bottom: 20px; } .rv-log li { grid-template-columns: 52px minmax(0, 1fr); gap: 2px 12px; } .rv-log-sub { grid-column: 2; } .rv-log .s-pages { margin-left: 0; }
}
</style>

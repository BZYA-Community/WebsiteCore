import { commentType, reportEvent } from './reporting';
import { ref, watch, onBeforeUnmount } from 'vue';
import { submissionChange } from './updates';
import { user } from '../data/catalog';
import type { Reply } from '../data/discussion';
import { notify } from '../store';
import { t } from '../locales';
import {
  type Card,
  type PublicUser,
  api,
  can,
  signed,
  problem,
} from './client';
import { withWriteCaptcha } from './write-captcha';
export type Target = Card | { kind: 'course'; id: number; post_id?: never };
type Comment = {
  id: number;
  user?: PublicUser;
  user_id: number;
  created_on: number;
  at_user?: PublicUser;
  content?: string;
  contents?: { content: string; type: number }[];
  replies?: Comment[];
  audit_status: number;
  likes?: number;
  thumbs_up_count?: number;
  reaction?: number;
  is_thumbs_up?: boolean;
  is_thumbs_down?: boolean;
};

const text = (c: Comment) =>
  c.content ||
  c.contents
    ?.filter((x) => [1, 2, 9].includes(x.type))
    .map((x) => x.content)
    .join('\n') ||
  '';

function asReply(row: Comment, item: Target, root?: Comment): Reply {
  const author = user(
    row.user || { id: row.user_id, nickname: '#' + row.user_id },
  );
  return {
    id: (root ? 'r-' : 'c-') + row.id,
    person: author,
    body: text(row),
    created: row.created_on * 1000,
    parentId: root ? 'c-' + root.id : undefined,
    replyTo: row.at_user ? user(row.at_user).name : undefined,
    replyToId: row.at_user?.id,
    server: {
      child: !!root,
      id: row.id,
      root: root?.id || row.id,
      postId: item.post_id || 0,
      kind: item.kind,
      pending: row.audit_status === 0,
      likes: row.likes ?? row.thumbs_up_count ?? 0,
      vote:
        row.reaction ?? (row.is_thumbs_up ? 1 : row.is_thumbs_down ? -1 : 0),
    },
  };
}
export function useConversation(item: Target) {
  const course = item.kind === 'course',
    article = item.kind === 'article';
  const rows = ref<Reply[]>([]),
    more = ref(false),
    error = ref(''),
    loading = ref(false),
    busy = ref(false);
  let page = 1,
    total = 0,
    controller: AbortController | undefined;
  const onRemoved = (ev: Event) => {
    const { target_id, kind } = (ev as CustomEvent).detail;
    const removed = rows.value.find(
      (x) =>
        x.server &&
        x.server.id === target_id &&
        commentType(x.server.kind, x.server.child) === kind,
    );
    if (!removed) return;
    if (item.kind !== 'course') {
      const count = rows.value.filter(
        (x) =>
          (x === removed || x.parentId === removed.id) && !x.server?.pending,
      ).length;
      item.comments = Math.max(0, item.comments - count);
    }
    void load();
  };
  window.addEventListener(reportEvent, onRemoved);
  onBeforeUnmount(() => {
    window.removeEventListener(reportEvent, onRemoved);
    controller?.abort();
  });
  async function load(append = false) {
    if (append && loading.value) return;
    controller?.abort();
    const signal = (controller = new AbortController()).signal;
    error.value = '';
    if (!append) {
      page = 1;
      total = 0;
    }
    loading.value = true;
    const path =
      (course
        ? 'course/comments?id=' + item.id
        : article
          ? 'column/comments?id=' + item.id
          : 'post/comments?id=' + item.post_id) +
      '&page_size=20&page=' +
      page;
    try {
      const data = await api<{
        items?: Comment[];
        list?: Comment[];
        total?: number;
        pager?: { total_rows: number };
      }>(path, undefined, signal);
      const list = data.items || data.list || [];

      if (signal.aborted) return;
      const mapped = list.flatMap((root) => [
        asReply(root, item),
        ...(root.replies || []).map((r) => asReply(r, item, root)),
      ]);
      rows.value = append ? [...rows.value, ...mapped] : mapped;
      total += list.length;
      more.value =
        !!list.length && total < (data.total ?? data.pager?.total_rows ?? 0);
      page++;
    } catch (e) {
      if (!signal.aborted) error.value = problem(e);
    } finally {
      if (!signal.aborted) loading.value = false;
    }
  }
  async function send(content: string, parent?: Reply) {
    if (!content || busy.value || !signed.value || !can('comment.create'))
      return false;
    const reply = parent?.server
      ? { root: parent.server.root, user: parent.person }
      : undefined;
    busy.value = true;
    try {
      const pending = course
        ? (
            await api<Comment>(
              reply ? 'course/comment/reply' : 'course/comment',
              reply
                ? { comment_id: reply.root, at_user_id: reply.user.id, content }
                : {
                    course_id: item.id,
                    contents: [{ content, type: 2, sort: 1 }],
                    users: [],
                  },
            )
          ).audit_status === 0
        : article
          ? (
              await api<{ item: Comment }>('column/comment', {
                column_id: item.id,
                ...(reply
                  ? { content }
                  : { contents: [{ type: 2, sort: 1, content }], users: [] }),
                parent_id: reply?.root || 0,
                at_user_id: reply?.user.id || 0,
              })
            ).item.audit_status === 0
          : (
              await withWriteCaptcha('comment', (proof) =>
                api<Comment>(
                  reply ? 'post/comment/reply' : 'post/comment',
                  reply
                    ? {
                        comment_id: reply.root,
                        at_user_id: reply.user.id,
                        content,
                        captcha_verify_param: proof,
                      }
                    : {
                        post_id: item.post_id,
                        users: [],
                        contents: [{ content, type: 2, sort: 1 }],
                        captcha_verify_param: proof,
                      },
                ),
              )
            ).audit_status === 0;

      notify(
        pending
          ? t('comment.commentAwaitingReview')
          : t('comment.commentPublished'),
      );
      if (!pending && item.kind !== 'course') item.comments++;
      await load();
      return true;
    } catch (e) {
      notify(problem(e));
      return false;
    } finally {
      busy.value = false;
    }
  }
  watch(submissionChange, () => void load());
  void load();
  return { rows, error, loading, busy, more, load, send };
}

export async function voteComment(
  row: NonNullable<Reply['server']>,
  value: 1 | -1,
) {
  if (
    row.kind === 'course' ||
    row.sending ||
    row.pending ||
    !can('community.interact')
  )
    return;
  row.sending = true;
  try {
    if (row.kind === 'article')
      await api('column/comment/action', {
        id: row.id,
        action: value === 1 ? 'up' : 'down',
      });
    else
      await api(
        'tweet/' +
          (row.child ? 'reply' : 'comment') +
          '/thumbs' +
          (value === 1 ? 'up' : 'down'),
        {
          tweet_id: row.postId,
          comment_id: row.root,
          reply_id: row.child ? row.id : undefined,
        },
      );
    const old = row.vote;
    row.vote = old === value ? 0 : value;
    row.likes = Math.max(
      0,
      row.likes + Number(row.vote === 1) - Number(old === 1),
    );
  } catch (e) {
    notify(problem(e));
  } finally {
    row.sending = false;
  }
}

import { type Person, user, localPreview } from './catalog';
import { rememberPerson } from './people';
import snapshot from './threads.json';
export type Reply = {
  server?: {
    child: boolean;
    id: number;
    root: number;
    postId: number;
    kind: string;
    pending: boolean;
    likes: number;
    vote: number;
    sending?: boolean;
  };
  id: string;
  person: Person;
  body: string;
  created: number;
  replyTo?: string;
  replyToId?: number;
  parentId?: string;
};
type RemoteUser = Parameters<typeof user>[0];
type Thread = {
  id: number;
  user: RemoteUser;
  created_on: number;
  audit_status: number;
  contents: { type: number; content: string }[];
  replies?: {
    id: number;
    user: RemoteUser;
    at_user?: RemoteUser;
    content: string;
    audit_status: number;
    created_on: number;
  }[];
};
const stored: Record<string, Reply[]> = snapshot;
export const cachedReplies = (id?: number) => (id ? stored[id] || [] : []);
export async function publicReplies(id: number, signal: AbortSignal) {
  if (!localPreview || !navigator.onLine || !Number.isSafeInteger(id))
    return cachedReplies(id);
  try {
    const url =
      'http://127.0.0.1:8008/v1/post/comments?id=' +
      id +
      '&page=1&page_size=50';
    const response = await fetch(url, {
      credentials: 'omit',
      redirect: 'error',
      referrerPolicy: 'no-referrer',
      signal,
    });
    if (!response.ok) return cachedReplies(id);
    const data = await response.json();
    if (data.code !== 0 || !Array.isArray(data.data?.list))
      return cachedReplies(id);
    const out: Reply[] = [];
    for (const thread of data.data.list as Thread[]) {
      if (thread.audit_status !== 1) continue;
      const person = user(thread.user);
      const body = (thread.contents || [])
        .filter((c) => c.type === 2)
        .map((c) => c.content)
        .join('\n')
        .trim();
      if (body)
        out.push({
          id: 'c-' + thread.id,
          person,
          body,
          created: thread.created_on * 1000,
        });
      for (const reply of thread.replies || []) {
        if (reply.audit_status !== 1 || !reply.content) continue;
        out.push({
          id: 'r-' + reply.id,
          person: user(reply.user),
          body: reply.content,
          created: reply.created_on * 1000,
          parentId: 'c-' + thread.id,
          replyTo: reply.at_user?.nickname || person.name,
          replyToId: reply.at_user?.id || person.id,
        });
      }
    }
    for (const row of out) rememberPerson(row.person);
    return out;
  } catch {
    return cachedReplies(id);
  }
}

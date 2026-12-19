import { computed, ref } from 'vue';
import {
  state,
  account,
  type AuthorRole,
  type Work,
  type DirectMessage,
} from '../store';
import { t } from '../locales';
import { connected } from '../service/env';
import {
  api,
  me,
  can,
  identity,
  signed,
  type PublicUser,
} from '../service/client';
import {
  directory,
  profilePerson,
  localPerson,
  localRoles,
  viewer,
} from './people';
import { user, type Person } from './catalog';

export type Credit = { person: Person; role: AuthorRole };
export type Invitation = {
  id: number;
  project_id: string | number;
  role: AuthorRole;
  incoming: boolean;
  title: string;
  person: Person;
};
export type Act =
  | 'accept'
  | 'decline'
  | 'withdraw'
  | 'invite'
  | 'role'
  | 'remove'
  | 'leave';
export const authorRoles: AuthorRole[] = ['first', 'second', 'author'];
export function creditName(role: string) {
  return (
    {
      first: t('project.firstAuthor'),
      second: t('project.secondAuthor'),
      author: t('project.coAuthor'),
    }[role] || t('project.member')
  );
}
export const self = computed(() => (connected ? me.value : viewer.value));
export const selfStaff = computed(() =>
  connected ? !!identity.value.user?.community_role : state.role === 'admin',
);
export const canOpenChat = computed(() =>
  connected
    ? signed.value &&
      can('profile.edit') &&
      (can('message.initiate') || can('message.reply'))
    : !!state.role,
);
export function allowedPeer(p?: Person) {
  return (
    !!p &&
    p.id !== self.value.id &&
    !!p.id &&
    canOpenChat.value &&
    (selfStaff.value ||
      (connected ? !!p.contactRole : ['teacher', 'admin'].includes(p.badge)))
  );
}
export const chatPath = (id: number) => '/messages/' + id;
export function localContacts() {
  const peers = new Map(
    [...directory.value.entries()].map(
      ([id, p]) => [id, profilePerson(p)] as const,
    ),
  );
  for (const role of localRoles.value) {
    const p = localPerson(role);
    peers.set(p.id, p);
  }
  peers.delete(self.value.id);
  return peers;
}
export async function findPeople(scope: 'contact' | 'authors', q = '') {
  if (connected) {
    const p = await api<{ people: PublicUser[] }>(
      'community/directory?' + new URLSearchParams({ scope, q: q.trim() }),
    );
    return p.people.map(user);
  }
  const query = q.trim().toLowerCase().replace(/^@/, '');
  return [...localContacts().values()]
    .filter((p) => {
      const match =
        !query ||
        p.name.toLowerCase().includes(query) ||
        p.id.toString() === query;
      if (scope === 'contact')
        return (
          allowedPeer(p) &&
          match &&
          (!!query || ['admin', 'teacher'].includes(p.badge))
        );
      return match && !!query;
    })
    .slice(0, 20);
}
export const team = ref<{ invitations: Invitation[] }>({ invitations: [] });
const localWorks = () =>
  localRoles.value.flatMap((r) =>
    state[r].works.map((work) => ({ work, owner: localPerson(r) })),
  );
export function localCredits(work: Work, owner: Person): Credit[] {
  const result: Credit[] = [
    { person: owner, role: work.creatorRole || 'first' },
  ];
  for (const inv of work.invites || []) {
    const person =
      inv.user_id === self.value.id
        ? self.value
        : localContacts().get(inv.user_id);
    if (person && inv.accepted) result.push({ person, role: inv.role });
  }
  return result;
}
let version = 0;
export async function refreshTeam() {
  const current = ++version,
    uid = self.value.id;
  if (connected) {
    if (!signed.value || !can('post.view')) {
      team.value = { invitations: [] };
      return;
    }
    const data = await api<{
      invitations: (Omit<Invitation, 'person'> & { peer: PublicUser })[];
    }>('community/team');
    if (current === version && self.value.id === uid)
      team.value = {
        invitations: data.invitations.map((row) => ({
          ...row,
          person: user(row.peer),
        })),
      };
  } else {
    const invitations: Invitation[] = [];
    for (const { work, owner } of localWorks()) {
      for (const inv of work.invites || []) {
        const incoming = inv.user_id === uid;
        if (inv.accepted || (!incoming && uid !== owner.id)) continue;
        const person = incoming ? owner : localContacts().get(inv.user_id);
        if (person)
          invitations.push({
            id: inv.user_id,
            project_id: work.id,
            role: inv.role,
            title: work.title,
            incoming,
            person,
          });
      }
    }
    team.value = { invitations };
  }
}
export async function changeTeam(
  project_id: number | string,
  action: Act,
  invite_id = 0,
  user_id = 0,
  role?: AuthorRole,
) {
  if (connected)
    await api('community/team/change', {
      project_id,
      action,
      invite_id,
      user_id,
      role,
    });
  else {
    const row = localWorks().find((x) => x.work.id === project_id);
    if (!row) throw new Error('missing project');
    const { work, owner } = row,
      uid = self.value.id;
    const invites = (work.invites ??= []);
    if (action === 'accept' || action === 'decline') {
      const inv = invites.find((i) => i.user_id === uid && !i.accepted);
      if (!inv || uid !== invite_id) throw new Error('not invited');
      if (action === 'accept') inv.accepted = true;
      else work.invites = invites.filter((i) => i !== inv);
    } else if (action === 'leave' && owner.id !== uid)
      work.invites = invites.filter((i) => i.user_id !== uid);
    else if (uid === owner.id) {
      if (action === 'role' && role) work.creatorRole = role;
      if (action === 'invite' && role) {
        const p = localContacts().get(user_id);
        if (!p || invites.some((i) => i.user_id === user_id))
          throw new Error('bad person');
        invites.push({ user_id, name: p.name, role });
      }
      if (action === 'withdraw' || action === 'remove')
        work.invites = invites.filter(
          (i) => i.user_id !== (invite_id || user_id),
        );
    }
  }
  await refreshTeam();
}
export type ChatEntry = {
  person: Person;
  last_time: number;
  last_content: string;
  unread: number;
};
export type ChatHistory = {
  messages: DirectMessage[];
  can_send: boolean;
  can_send_tip: string;
  total_rows: number;
  peer?: Person;
};
type WirePerson = PublicUser & { user_id: number };
function peer(w: WirePerson) {
  return user({ ...w, id: w.user_id });
}
function localHistory(id: number) {
  const uid = self.value.id;
  return localRoles.value
    .flatMap((r) => state[r].privateMessages || [])
    .filter(
      (x) =>
        (x.sender_id === id && x.to === uid) ||
        (x.sender_id === uid && x.to === id),
    )
    .sort((a, b) => a.id - b.id);
}
export async function chatContacts(): Promise<ChatEntry[]> {
  if (connected) {
    const data = await api<{
      contacts: (Omit<ChatEntry, 'person'> & WirePerson)[];
    }>('user/chat/contacts');
    return data.contacts.map((row) => ({ ...row, person: peer(row) }));
  }
  return [...localContacts().values()]
    .filter(allowedPeer)
    .flatMap((person) => {
      const msgs = localHistory(person.id),
        last = msgs.at(-1);
      return last
        ? [
            {
              person,
              last_content: last.content,
              last_time: last.timestamp,
              unread: msgs.filter((x) => x.to === self.value.id && !x.seen)
                .length,
            },
          ]
        : [];
    })
    .sort((a, b) => b.last_time - a.last_time);
}
export async function chatHistory(id: number, page = 1): Promise<ChatHistory> {
  if (connected) {
    const data = await api<Omit<ChatHistory, 'peer'> & { peer: WirePerson }>(
      'user/chat/history?user_id=' + id + '&page_size=40&page=' + page,
    );
    return { ...data, peer: peer(data.peer) };
  }
  const p = localContacts().get(id);
  if (!allowedPeer(p)) throw new Error('ineligible contact');
  const messages = localHistory(id);
  for (const m of messages) if (!m.seen && m.sender_id === id) m.seen = true;
  const can_send =
    selfStaff.value ||
    !messages.length ||
    messages.some((m) => m.sender_id === id);
  return {
    messages,
    peer: p,
    can_send,
    total_rows: messages.length,
    can_send_tip: can_send ? '' : t('project.waitReplyBeforeWritingAgain'),
  };
}
export async function sendChat(id: number, content: string) {
  if (connected) {
    await api('user/chat/send', { user_id: id, content });
    return;
  }
  if (
    !(await chatHistory(id)).can_send ||
    !content.trim() ||
    Array.from(content).length > 500
  )
    return;
  (account.value.privateMessages ??= []).push({
    id: Date.now(),
    timestamp: Math.floor(Date.now() / 1000),
    to: id,
    sender_id: self.value.id,
    content,
    seen: false,
  });
}

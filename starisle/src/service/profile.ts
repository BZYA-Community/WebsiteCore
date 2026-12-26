import { submissionChange } from './updates';
import { computed, onBeforeUnmount, ref, watch, type Ref } from 'vue';
import { type Person, user } from '../data/catalog';
import { type Profile, notify, words } from '../store';
import { t } from '../locales';
import { type Certificate, type Asset } from '../data/config';
import { readAsset } from '../data/attachments';
import {
  api,
  can,
  identity,
  me,
  readIdentity,
  problem,
  courses,
  getCourses,
  type PublicUser,
  type Page,
  type Feed,
  type Card,
  type Program,
} from './client';
import { feedItem } from './publications';
import { eventFrom } from './programs';
import { type Dashboard, type Resume } from './useDashboard';
import { type Program as CalendarItem } from '../data/programs';
import { sameOriginMedia } from './env';

export type About = Pick<
  Profile,
  | 'readme'
  | 'status'
  | 'interests'
  | 'skills'
  | 'learning'
  | 'language'
  | 'collaboration'
  | 'github'
  | 'website'
  | 'other'
> & { bio?: string; cover?: string };
type Visibility = Pick<
  Profile,
  'pin' | 'pins' | 'showLinks' | 'showCertificates' | 'showLevel' | 'showStreak'
>;
type Award = Pick<Resume, 'id' | 'title' | 'certificate' | 'awarded_on'>;
export type Info = {
  about: About;
  pending?: About;
  visibility: Visibility;
  level?: number;
  trophy?: number;
  certificates?: Award[];
};
export type PublicProfile = { person: Person; handle: string; data: Info };
type Submission = {
  post_id?: number;
  manual?: boolean;
  feedback?: string;
  id: number;
  kind: string;
  title: string;
  audit_status: number;
  updated_on: number;
  has_public: boolean;
};
const pair = (str: string) => words(str, str);
export function award(a: Award, name: string, uid: number): Certificate {
  return {
    holder: pair(name),
    course: pair(a.title),
    courseId: a.id,
    code: 'SI-' + a.id + '-' + uid + '-' + a.awarded_on,
    date: new Date((a.awarded_on + 28800) * 1000).toISOString().slice(0, 10),
    template: {
      enabled: true,
      title: pair(a.certificate),
      issuer: words('星屿', 'Starisle'),
      message: words(
        '已完成课程并通过结课测验。',
        'Completed the course and passed the final quiz.',
      ),
      accent: 'navy',
    },
  };
}
export async function publicWorks(id: number, signal: AbortSignal) {
  const cards: Card[] = [];
  for (let offset = 0; offset <= 10000; ) {
    const p = await api<Feed>(
      'community/feed?view=all&author_id=' + id + '&offset=' + offset,
      undefined,
      signal,
    );
    cards.push(...(p.items || []));
    if (!p.has_more || !p.items?.length) break;
    offset += p.items.length;
  }
  return cards;
}
export function portfolioRows(cards: Card[]) {
  return cards
    .filter((c) => c.kind !== 'post')
    .map((c) => {
      const item = feedItem(c);
      return { title: item.title, label: item.label, path: item.url!, item };
    });
}
export async function scheduleItems(signal: AbortSignal) {
  const items: CalendarItem[] = [];
  for (let offset = 0; offset <= 10000; offset += 60) {
    const p = await api<Page<Program>>(
      'community/programs?id=0&offset=' + offset,
      undefined,
      signal,
    );
    items.push(
      ...(p.items || [])
        .filter((row) => row.attended || row.joined)
        .map(eventFrom),
    );
    if (!p.has_more) break;
  }
  return items.sort(
    (a, b) => a.starts.localeCompare(b.starts) || a.ends.localeCompare(b.ends),
  );
}
export function usePersonPage(
  id: number,
  visitor: Ref<boolean>,
  tab: Ref<string>,
) {
  const profile = ref<PublicProfile>();
  const canChat = ref(false),
    following = ref(false),
    followingBusy = ref(false);
  const works = ref<Card[]>([]),
    submissions = ref<Submission[]>([]),
    learning = ref<Resume[]>([]),
    agenda = ref<CalendarItem[]>([]);
  const busy = ref(true),
    more = ref(false),
    error = ref('');
  const self = computed(() => id === me.value.id);
  const teaching = computed(() =>
    courses.value.filter((c) => c.teacher_id === id),
  );
  let controller: AbortController | undefined;
  onBeforeUnmount(() => controller?.abort());
  async function toggleFollow() {
    if (followingBusy.value || self.value || !can('community.interact')) return;
    followingBusy.value = true;
    try {
      await api(following.value ? 'user/unfollow' : 'user/follow', {
        user_id: id,
      });
      following.value = !following.value;
    } catch (e) {
      notify(problem(e));
    } finally {
      followingBusy.value = false;
    }
  }
  async function load(append = false) {
    controller?.abort();
    const { signal } = (controller = new AbortController());
    const publicOnly = visitor.value || !self.value;
    busy.value = true;
    error.value = '';
    if (!append) {
      submissions.value = [];
      more.value = false;
    }
    if (publicOnly) {
      profile.value = undefined;
      learning.value = [];
      agenda.value = [];
    }
    try {
      if (!Number.isSafeInteger(id) || id < 1) {
        error.value = t('user.profileNotFound');
        return;
      }
      if (
        !profile.value ||
        publicOnly ||
        (!append && (tab.value === 'works' || tab.value === 'overview'))
      ) {
        const data = await api<{
          user: PublicUser & { is_following?: boolean };
          profile: Info;
          can_chat: boolean;
        }>('community/person?id=' + id, undefined, signal);
        if (signal.aborted) return;
        if (!publicOnly && can('profile.edit'))
          data.profile = await api<Info>(
            'community/profile',
            undefined,
            signal,
          );
        if (signal.aborted) return;
        canChat.value = data.can_chat;
        following.value = !!data.user.is_following;
        profile.value = {
          person: user(data.user),
          handle: data.user.username || String(id),
          data: data.profile,
        };
        if (can('post.view')) works.value = await publicWorks(id, signal);
      }
      if (publicOnly || signal.aborted) return;
      if (tab.value === 'submissions' && can('post.view')) {
        const data = await api<Page<Submission>>(
          'community/submissions?offset=' + submissions.value.length,
          undefined,
          signal,
        );
        if (signal.aborted) return;
        submissions.value.push(...(data.items || []));
        more.value = data.has_more;
      } else if (tab.value === 'schedule')
        agenda.value = await scheduleItems(signal);
      else if (
        (tab.value === 'learning' || tab.value === 'certificates') &&
        can('post.view') &&
        can('course.view')
      ) {
        const [info] = await Promise.all([
          api<Dashboard>('community/dashboard', undefined, signal),
          can('course.catalog') ? getCourses() : null,
        ]);
        if (!signal.aborted) learning.value = info.courses || [];
      }
    } catch (e) {
      if (!signal.aborted) error.value = problem(e);
    } finally {
      if (!signal.aborted) busy.value = false;
    }
  }
  watch(submissionChange, () => {
    if (self.value) void load();
  });
  watch(
    [visitor, tab],
    ([v], [was]) => {
      if (v !== was) profile.value = undefined;
      void load();
    },
    { immediate: true },
  );
  return {
    profile,
    canChat,
    following,
    followingBusy,
    toggleFollow,
    teaching,
    submissions,
    agenda,
    busy,
    more,
    error,
    load,
    works,
    portfolio: computed(() => portfolioRows(works.value)),
    posts: computed(() =>
      works.value.filter((c) => c.kind === 'post').map(feedItem),
    ),
    certificates: computed(() =>
      (visitor.value ? profile.value?.data.certificates || [] : learning.value)
        .filter((c) => !!c.awarded_on && !!c.certificate)
        .map((c) => award(c, profile.value?.person.name || '', id)),
    ),
    learning: computed(() =>
      learning.value.map((c) => {
        const total = c.lessons + Number(c.has_final);
        const count = c.passed + Number(c.has_final && !!c.awarded_on);
        const unit = c.next_id || (c.has_final && !c.awarded_on ? 'final' : '');
        return {
          id: c.id,
          title: pair(c.title),
          cover: sameOriginMedia(
            courses.value.find((row) => row.id === c.id)?.cover,
          ),
          to: '/learn/' + c.id + (unit ? '/' + unit : ''),
          info: {
            count,
            total,
            percent: total ? Math.round((count * 100) / total) : 0,
          },
        };
      }),
    ),
  };
}
export function usePreferences() {
  const info = ref<Info>(),
    works = ref<ReturnType<typeof portfolioRows>>([]),
    error = ref(''),
    waiting = ref(true),
    saving = ref(false);
  const abort = new AbortController();
  onBeforeUnmount(() => abort.abort());
  async function load() {
    waiting.value = true;
    error.value = '';
    try {
      if (can('profile.edit')) {
        info.value = await api<Info>(
          'community/profile',
          undefined,
          abort.signal,
        );
        if (can('post.view'))
          works.value = portfolioRows(
            await publicWorks(me.value.id, abort.signal),
          );
      }
    } catch (e) {
      if (!abort.signal.aborted) error.value = problem(e);
    } finally {
      waiting.value = false;
    }
  }
  async function visibility(fields: Visibility) {
    if (!info.value || saving.value) return;
    saving.value = true;
    try {
      info.value = await api<Info>('community/profile', {
        visibility: { ...info.value.visibility, ...fields },
      });
    } catch (e) {
      notify(problem(e));
    } finally {
      saving.value = false;
    }
  }
  void load();
  return { info, waiting, saving, works, error, visibility, load };
}
export function aboutForm(info: Info) {
  const { cover: _cover, bio, ...about } = info.pending || info.about;
  return {
    ...about,
    display: me.value.name,
    handle: identity.value.user?.username || String(me.value.id),
    bio: bio || '',
  };
}
async function sendImage(a: Asset, kind: 'avatar' | 'image') {
  const file = await readAsset(a.id);
  if (!file || !can('content.upload')) throw new Error();
  const data = new FormData();
  data.append('type', 'public/' + kind);
  const content = new Blob([await file.arrayBuffer()], { type: file.type });
  data.append(
    'file',
    content,
    'profile.' + (file.type === 'image/jpeg' ? 'jpg' : file.type.slice(6)),
  );
  const asset = await api<{ content: string }>('attachment', data);
  if (!asset.content) throw new Error();
  return asset.content;
}
function shape(details: About): About {
  const {
    bio,
    readme,
    status,
    skills,
    interests,
    learning,
    language,
    collaboration,
    github,
    website,
    other,
    cover,
  } = details;
  return {
    bio: bio || '',
    readme: readme || '',
    status: status || '',
    skills: skills || [],
    interests: interests || [],
    learning: learning || '',
    language: language || '',
    collaboration: collaboration || '',
    github: github || '',
    website: website || '',
    other: other || '',
    cover: cover || '',
  };
}
export async function saveAbout(info: Info, p: Profile, bio: string) {
  const previous = shape(info.pending || info.about);
  const { cover, photo, ...data } = p;
  const about = shape({
    ...data,
    bio,
    cover: cover ? await sendImage(cover, 'image') : previous.cover,
  });
  let result = info,
    pending = false;
  if (JSON.stringify(about) !== JSON.stringify(previous)) {
    result = await api<Info>('community/profile', { about });
    pending = !!result.pending;
  }
  if (photo) {
    const next = await api<{ pending: boolean }>('user/avatar', {
      avatar: await sendImage(photo, 'avatar'),
    });
    pending = pending || next.pending;
    if (!next.pending) await readIdentity();
  }
  if (p.display && p.display !== me.value.name) {
    await api('user/nickname', { nickname: p.display });
    await readIdentity();
    pending = pending || me.value.name !== p.display;
  }
  return { result, pending };
}

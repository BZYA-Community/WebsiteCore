import { connected } from '../service/env';
import { computed } from 'vue';
import {
  state,
  type Role,
  words as w,
  type Pair,
  type Work,
  type StoryAsset,
  localize,
} from '../store';
import { t } from '../locales';
import { rankedTags } from './tags';
import { day, derive, type Person, type ProjectRecord } from './catalog';
import { localRoles, localPerson, localByline, profilePerson } from './people';
export const subjects = [
  w('全部方向', 'All topics'),
  w('智能体', 'Agents'),
  w('机器学习', 'Machine learning'),
  w('计算机视觉', 'Vision'),
  w('自然语言处理', 'Language'),
  w('人机交互', 'HCI'),
  w('游戏', 'Games'),
];
export const workTypes = {
  project: w('项目', 'Project'),
  paper: w('论文', 'Paper'),
  both: w('项目（含论文）', 'Project with paper'),
};
export type Entry = {
  remote?: import('../service/client').Card;
  id: string;
  type: Work['type'];
  subject: number;
  local: boolean;
  title: Pair;
  summary: Pair;
  body: string;
  autoSummary?: boolean;
  assets?: StoryAsset[];
  github?: string;
  face: string;
  author: Pair;
  tags: string[];
  person: Person;
  created: number;
  postId?: number;
  date: string;
  url: string;
  images: string[];
  members: Person[];
  courseId?: number;
  source?: number;
  story?: string;
  discussion?: boolean;
};
const works: Record<number, [string, number, number, string, string]> =
  connected
    ? {}
    : {
        1: [
          'starcraft',
          1,
          1,
          'Multi-agent self-play in StarCraft II',
          'What strategies emerge when two groups of 100 agents learn to work as teams?',
        ],
        2: [
          'sorter',
          3,
          1,
          'Campus waste sorter',
          'A camera, LEDs and spoken directions help students choose the correct recycling bin at lunch.',
        ],
        3: [
          'shuihu',
          6,
          5,
          'Shuihu tower defense',
          'A tower defense project in Godot.',
        ],
        4: [
          'dialect',
          4,
          3,
          'Xiangyin dialect dataset',
          'A consent-based speech dataset with Mandarin transcriptions and regional speaker labels.',
        ],
        5: [
          'vision',
          5,
          4,
          'Mingtu · Accessible navigation',
          'A wearable system uses a phone camera and bone-conduction headphones to describe obstacles.',
        ],
        6: [
          'poems',
          4,
          3,
          'Poetry tutor',
          'A reading assistant asks students to interpret a line before showing commentary and sources.',
        ],
        7: [
          'solar',
          3,
          4,
          'Drone inspection of solar panels',
          'A small drone searches rooftop solar panels for unusual heat and obstructions.',
        ],
        8: [
          'birds',
          2,
          1,
          'A city in birdsong',
          'Identify birds from phone recordings and see where they live on a map.',
        ],
        9: [
          'math',
          3,
          3,
          'AI math notebook',
          'Photograph a problem to find where a solution went wrong and get related practice questions.',
        ],
        10: [
          'fox',
          1,
          3,
          'Fox-Agent',
          'An LLM agent harness shared on GitHub.',
        ],
      };
const readable = (body: string) =>
  body
    .split(/\n+/)
    .map((s) => s.trim())
    .find((s) => s && !s.startsWith('#'))
    ?.replaceAll('**', '');
function fromProject(p: ProjectRecord): Entry {
  const extra = works[p.id];
  const slug = extra?.[0] || 'project-' + p.id;
  const description =
    readable(p.intro) ||
    (slug === 'fox'
      ? '在 GitHub 上开源的大语言模型智能体框架。'
      : slug === 'shuihu'
        ? '使用 Godot 开发的水浒题材塔防游戏。'
        : p.tags.join(' · '));
  const body = p.intro.startsWith('## 做什么')
    ? p.intro.split('\n\n').slice(1).join('\n\n')
    : p.intro.startsWith('# ')
      ? ''
      : p.intro;
  return {
    id: slug,
    type: p.tags.includes('论文') ? 'both' : 'project',
    source: p.id,
    local: false,
    subject: extra?.[1] || 0,
    courseId: extra?.[2],
    title: w(p.title, extra?.[3] || p.title),
    summary: w(description, extra?.[4] || description),
    body,
    person: p.creator,
    created: p.created_on * 1000,
    postId: p.post_id,
    face: p.creator.avatar,
    author: w(p.creator.name, p.creator.name),
    members: p.members,
    tags: p.tags,
    images: p.images,
    url: p.url,
    date: day(p.created_on),
    story: slug === 'sorter' ? 'diary' : undefined,
  };
}
export const examples = derive<Entry>((data) => {
  const projects = data.projects.map(fromProject);
  // The paper filter includes clearly labelled community reading notes.
  const papers = data.posts
    .filter((p) => p.body.startsWith('【论文分享】'))
    .map((p): Entry => {
      const [title, ...lines] = p.body.split(/\n\n/);
      return {
        id: 'paper-' + p.id,
        type: 'paper',
        discussion: true,
        subject: 4,
        courseId: 3,
        local: false,
        title: w(
          title.slice(6),
          p.body.includes('LoRA')
            ? 'LoRA: Can we train just a few parameters?'
            : title.slice(6),
        ),
        summary: w(
          lines[0] || title,
          'A community reading note on efficient fine-tuning.',
        ),
        body: lines.slice(1).join('\n\n'),
        person: p.author,
        created: p.created_on * 1000,
        postId: p.id,
        face: p.author.avatar,
        author: w(p.author.name, p.author.name),
        images: p.images,
        tags: ['LoRA', 'LLM'],
        members: [],
        date: day(p.created_on),
        url: '',
      };
    });
  return [...projects, ...papers];
});
function fromLocal(work: Work, role: Role): Entry {
  const person = localPerson(role);
  return {
    ...work,
    title: w(work.title, work.title),
    summary: w(work.summary, work.summary),
    body: work.body || '',
    person,
    created: work.created || Date.parse(work.date) || 0,
    author: w(person.name, person.name),
    face: person.avatar,
    subject: work.subject || 0,
    local: true,
    tags: work.tags || [],
    images: (work.assets || [])
      .filter((a) => a.kind === 'image')
      .map((a) => 'upload:' + a.id),
    members: [],
  };
}
export const entries = computed(() => [
  ...localRoles.value
    .flatMap((role) =>
      state[role].works
        .filter((w) => role === state.role || w.shared)
        .map((w) => fromLocal(w, role)),
    )
    .sort((a, b) => b.created - a.created),
  ...examples.map((item) => ({
    ...localByline(item),
    members: item.members.map(profilePerson),
  })),
]);
export const labelFor = (item: Entry) =>
  item.discussion ? t('project.paperNotes') : localize(workTypes[item.type]);
export const projectTags = computed(() => rankedTags(entries.value));
export function safeLink(value: string) {
  if (!/^https:\/\/[^/\\\s]/i.test(value) || /[\s\\]/.test(value)) return '';
  try {
    const url = new URL(value);
    return url.protocol === 'https:' && !url.username && !url.password
      ? url.href
      : '';
  } catch {
    return '';
  }
}

// Resolve repository shorthand locally. Never send drafts to GitHub or fetch link previews.
export function githubRepository(value?: string) {
  const raw = value?.trim();
  if (!raw) return '';
  const valueWithHost = /^(?:www\.)?github\.com\//i.test(raw)
    ? 'https://' + raw
    : /^[a-z\d-]+\/[\w.-]+$/i.test(raw)
      ? 'https://github.com/' + raw
      : raw;
  const href = safeLink(valueWithHost);
  if (!href) return '';
  const url = new URL(href);
  if (!/^(?:www\.)?github\.com$/.test(url.host)) return '';
  const [, user, repo, ...rest] = url.pathname.split('/');
  if (!/^[a-z\d][a-z\d-]*$/i.test(user) || !repo || !/^[\w.-]+$/.test(repo))
    return '';
  url.hostname = 'github.com';
  if (!rest.join('')) {
    const project = repo.replace(/\.git$/i, '');
    if (!project || project === '.' || project === '..') return '';
    url.pathname = '/' + user + '/' + project;
  }
  return url.href;
}

export function workLinks(work: Pick<Work, 'github' | 'url' | 'type'>) {
  const extra = safeLink(work.url?.trim() || '');
  // Older locally saved works and the catalog put their only link in url.
  const repo =
    githubRepository(work.github) ||
    (work.type === 'paper' ? '' : githubRepository(extra));
  const links = [];
  if (repo) {
    links.push({
      href: repo,
      icon: 'github-logo',
      label: t('common.githubRepo'),
    });
  }
  if (extra && (!repo || githubRepository(extra) !== repo)) {
    const paper = work.type === 'paper';
    links.push({
      href: extra,
      icon: paper ? 'file-text' : 'globe',
      label: paper ? t('project.readPaper') : t('project.liveDemo'),
    });
  }
  return links;
}

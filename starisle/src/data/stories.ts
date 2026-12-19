import { connected } from '../service/env';
import { computed } from 'vue';
import { rankedTags } from './tags';
import { state, words as w, type Pair, type StoryAsset } from '../store';

import { localRoles, localPerson, localByline } from './people';
import {
  catalog,
  day,
  type PostRecord,
  type ColumnRecord,
  type Person,
} from './catalog';
export const storyKinds = {
  official: w('官方专栏', 'Official'),
  teacher: w('老师分享', 'Teacher notes'),
  blog: w('学生博客', 'Student blog'),
  journal: w('项目手记', 'Lab journal'),
  post: w('社区动态', 'Community post'),
};
// Topics group stories by subject. A verification mark is independent of this choice.
export const storyCategories: Record<string, ReturnType<typeof w>> = {
  note: w('技术笔记', 'Tech notes'),
  project: w('项目手记', 'Project journals'),
  guide: w('学习指南', 'Guides'),
  news: w('资讯访谈', 'News & interviews'),
  essay: w('随笔', 'Essays'),
};
export type StoryCategory = string;
export const categoryIds = Object.keys(storyCategories) as StoryCategory[];
export function storyCategory(value?: string): StoryCategory {
  return value &&
    (Object.hasOwn(storyCategories, value) || /^c_[a-z0-9]{1,14}$/.test(value))
    ? (value as StoryCategory)
    : 'essay';
}
export const storyTags = computed(() => rankedTags(articles.value));
const metadata: Record<number, { category: StoryCategory; tags: string[] }> =
  connected
    ? {}
    : {
        4: { category: 'project', tags: ['计算机视觉', '垃圾分类'] },
        3: { category: 'project', tags: ['机器人', '仿真', '体验营'] },
        2: { category: 'guide', tags: ['README', '开源'] },
        1: { category: 'guide', tags: ['AI 入门', '学习路线'] },
      };
export type Story = {
  remote?: import('../service/client').Card;
  category: StoryCategory;
  assets?: StoryAsset[];
  id: string;
  local: boolean;
  title: Pair;
  intro: Pair;
  body: string;
  images: string[];
  author: Pair;
  face: string;
  date: string;
  kind: keyof typeof storyKinds;
  link?: string;
  created: number;
  person: Person;
  tags: string[];
  postId?: number;
};
const articleMap: Record<number, [string, string, string, string]> = connected
  ? {}
  : {
      4: [
        'diary',
        'Building a waste sorter: My first vision project',
        'A student diary on collecting data, training a detector and taking a prototype to the school cafeteria.',
        '/projects/sorter',
      ],
      3: [
        'robotics',
        'Three weeks of robotics: From simulation to hardware',
        'Nine teams document the gap between a successful simulation and a working robot.',
        '/learn/2/intro',
      ],
      2: [
        'readme',
        'Writing a project README in five parts',
        'A guide to showing reviewers, teachers and teammates what a project does in its first minute.',
        '/learn/5/lesson-6',
      ],
      1: [
        'roadmap',
        'A student’s guide to learning AI in 2026',
        'A teacher’s roadmap for making steady progress from a first program to a first project.',
        '/learn/1/intro',
      ],
    };
function fromColumn(x: ColumnRecord): Story {
  const extra = articleMap[x.id];
  return {
    id: extra?.[0] || 'column-' + x.id,
    kind: x.official
      ? 'official'
      : x.author.badge === 'teacher'
        ? 'teacher'
        : 'blog',
    local: false,
    title: w(x.title, extra?.[1] || x.title),
    intro: w(
      (x.summary || x.body.slice(0, 138)).replaceAll('**', ''),
      extra?.[2] || x.summary || '',
    ),
    body: x.body,
    images: x.images,
    face: x.author.avatar,
    author: w(x.author.name, x.author.name),
    date: day(x.published_on),
    person: x.author,
    tags: metadata[x.id]?.tags || [],
    category: metadata[x.id]?.category || 'essay',
    created: x.published_on * 1000,
    link: extra?.[3],
  };
}
const journals: Record<number, [string, string, string]> = connected
  ? {}
  : {
      1080018032: [
        '体验营第三周：模型塞进树莓派了',
        'The model now runs on a Raspberry Pi',
        '/projects/sorter',
      ],
      1080018023: [
        '城市鸟鸣地图的两周采集记录',
        'Two weeks of birdsong',
        '/projects/birds',
      ],
      1080018004: [
        '用《静夜思》理解注意力机制',
        'Learning attention with a poem',
        '/projects/poems',
      ],
      1080018013: [
        '乡音数据集采集进展',
        'Collecting the Xiangyin dialect dataset',
        '/projects/dialect',
      ],
    };
export function fromPost(x: PostRecord): Story {
  const note = journals[x.id];
  const [head, ...rest] = x.body
    .split(/\n+/)
    .map((s) => s.trim())
    .filter(Boolean);
  const intro = rest.join(' ') || head;
  const title =
    head
      .replace(/^#+\s*/, '')
      .split(/[。！？]/)[0]
      .slice(0, 55) || head.slice(0, 30);
  return {
    id: 'post-' + x.id,
    category: x.id === 1080018004 || x.id === 1080018032 ? 'note' : 'project',
    kind: note ? 'journal' : 'post',
    title: w(note?.[0] || title, note?.[1] || title),
    local: false,
    link: note?.[2],
    body: x.body,
    images: x.images,
    intro: w(intro, intro),
    person: x.author,
    postId: x.id,
    tags: x.tags,
    created: x.created_on * 1000,
    author: w(x.author.name, x.author.name),
    face: x.author.avatar,
    date: day(x.created_on),
  };
}
export const reading = computed<Story[]>(() =>
  [
    ...localRoles.value.flatMap((role) => {
      const person = localPerson(role);
      return state[role].blogs
        .filter((s) => role === state.role || s.shared)
        .map(
          (x): Story => ({
            id: x.id,
            local: true,
            kind: 'blog',
            person,
            face: person.avatar,
            title: w(x.title, x.title),
            date: x.date,
            tags: x.tags || [],
            category: storyCategory(x.category),
            assets: x.assets,
            intro: w(x.intro, x.intro),
            body: x.body,
            images: (x.assets || [])
              .filter((a) => a.kind === 'image')
              .map((a) => 'upload:' + a.id),
            author: w(person.name, person.name),
            created: x.created || Date.parse(x.date) || 0,
          }),
        );
    }),
    ...catalog.value.columns.map(fromColumn).map(localByline),
    ...catalog.value.posts.map(fromPost).map(localByline),
  ].sort((a, b) => b.created - a.created),
);
export const articles = computed(() =>
  reading.value.filter((s) => s.kind !== 'post'),
);

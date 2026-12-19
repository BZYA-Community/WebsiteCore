import type { Asset, Certificate } from '../data/config';
export type Pair = readonly [string, string];
export function words(zh: string, en: string): Pair {
  return [zh, en];
}
export type Role = 'student' | 'admin' | 'member';
export type Profile = {
  display?: string;
  handle?: string;
  photo?: Asset;
  cover?: Asset;
  status?: string;
  interests?: string[];
  skills?: string[];
  learning?: string;
  language?: string;
  collaboration?: string;
  github?: string;
  website?: string;
  other?: string;
  pin?: string;
  pins?: string[];
  readme?: string;
  showLinks?: boolean;
  showStreak?: boolean;
  showCertificates?: boolean;
  showLevel?: boolean;
  personalized?: boolean;
  quietStreak?: boolean;
  studyReminder?: number;
  youth?: boolean;
};
export type Lab = { id: string; title: string; text: string; minutes: number };
export type Message = {
  id: string;
  body: string;
  created: number;
  topic: string;
  attachment?: string;
};
export type Comment = {
  id: string;
  key: string;
  body: string;
  created: number;
  replyTo?: string;
  replyToId?: number;
  parentId?: string;
};
export type StoryAsset = Asset & {
  slot: number;
  kind: 'image' | 'video' | 'file';
};
type WritingDraft = {
  title: string;
  body: string;
  tags?: string[];
  summary?: string;
  assets?: StoryAsset[];
  updated?: number;
};
export type StoryDraft = WritingDraft & { category?: string };
export type AuthorRole = 'first' | 'second' | 'author';
export type Invite = {
  user_id: number;
  role: AuthorRole;
  name: string;
  accepted?: boolean;
};
type TeamDraft = { creatorRole?: AuthorRole; invites?: Invite[] };
export type DirectMessage = {
  id: number;
  sender_id: number;
  to: number;
  content: string;
  timestamp: number;
  seen: boolean;
};
export type WorkDraft = WritingDraft &
  TeamDraft & {
    type: 'project' | 'paper';
    github: string;
    url: string;
    subject: number;
    courseId: number;
  };
export type Blog = StoryDraft & {
  id: string;
  intro: string;
  date: string;
  created?: number;
  shared?: boolean;
};
export type Work = TeamDraft & {
  created?: number;
  shared?: boolean;
  id: string;
  title: string;
  summary: string;
  body?: string;
  autoSummary?: boolean;
  tags?: string[];
  assets?: StoryAsset[];
  github?: string;
  type: 'project' | 'paper' | 'both';
  url: string;
  date: string;
  subject?: number;
  courseId?: number;
};
export type Credit = {
  kind: 'quiz' | 'course' | 'event';
  title: Pair;
  day: string;
  amount: number;
  path: string;
};
export type Learner = {
  privateMessages?: DirectMessage[];
  profile: Profile;
  consent?: { version: string; at: number; action: 'signup' | 'login' };
  watched: Record<
    string,
    { ranges: [number, number][]; duration: number; ended: boolean }
  >;
  tasks: Record<string, { text: string; submitted: number }>;
  downloads: string[];
  taskDrafts: Record<string, string>;
  articleDraft?: StoryDraft;
  workDraft?: WorkDraft;
  guideStep?: number;
  guideNext?: string;
  credits: Record<string, Credit>;
  cards: { day: string; price: number }[];
  levelRecord: number;
  streakRecord: number;
  scores: Record<
    number,
    { version: string; score: number; attempts: number; passed: boolean }
  >;
  certificates: Record<number, Certificate>;
  done: string[];
  notes: Record<string, string>;
  saved: string[];
  joined: string[];
  recentCourse?: number;
  last: Record<number, string>;
  seconds: Record<string, number>;
  follows: string[];
  works: Work[];
  blogs: Blog[];
  posts: Message[];
  replies: Comment[];
  votes: Record<string, 1 | -1>;
  liked: string[];
  shares: string[];
  checkins: Record<string, number>;
  legacyDays: string[] | null;
  days: Record<string, string[]>;
  postDraft?: {
    body: string;
    topic: string;
    attachment: string;
    updated?: number;
  };
  bio: string;
};

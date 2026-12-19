import { kinds } from '../data/courses';
import { t } from '../locales';
import { localize } from '../store';

export type Material = {
  courseVideo?: boolean;
  id: number;
  attachment_id: number;
  name: string;
  kind: string;
  mime_type: string;
};
export type Lesson = {
  id: number;
  title: string;
  intro: string;
  kind?: 'lab' | 'read' | 'file' | 'video' | 'quiz';
  module?: string;
  minutes?: number;
  attachments: Material[];
};
export type Checkpoint = {
  questions?: { question: string; choices: string[] }[];
  threshold?: number;
  score?: number;
  files_opened?: boolean;
  explanations?: string[];
  id: number;
  lesson_id: number;
  revision: number;
  question: string;
  choices: string[];
  points: number;
  bonus: number;
  certificate: string;
  passed_on: number;
};
export type ResourceState = {
  lesson_id: number;
  revision: number;
  completed_on: number;
  files_opened: boolean;
  available: boolean;
};
export type Checks = {
  completion_certificate?: string;
  resources?: ResourceState[];
  items: Checkpoint[];
  lessons: number;
  passed: number;
};

export type CheckpointDraft = {
  question: string;
  choices: string[];
  solution: number;
  points: number;
  bonus: number;
  certificate: string;
  revision: number;
};

export const isVideo = (m: Material) =>
  m.mime_type?.startsWith('video/') || m.kind === 'video';

export function lessonFormat(l: Lesson) {
  if (l.kind && kinds[l.kind])
    return { icon: kinds[l.kind].icon, text: localize(kinds[l.kind].label) };
  if (l.attachments?.some(isVideo))
    return { icon: 'play-fill', text: t('courseWatch.video') };
  if (l.attachments?.length)
    return { icon: 'file', text: t('courseWatch.files') };
  return { icon: 'book-open-text', text: t('courseWatch.reading') };
}

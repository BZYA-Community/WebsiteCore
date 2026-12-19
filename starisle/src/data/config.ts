import type { Pair } from '../store';
import type { Course, Unit } from './courses';

export type Asset = { id: string; name: string; type: string; size: number };
export type Question = {
  prompt: Pair;
  options: Pair[];
  answer: number;
  explanation: Pair;
};
export type Quiz = {
  enabled: boolean;
  threshold: number;
  questions: Question[];
  version: string;
  points: number;
};
export type Template = {
  enabled: boolean;
  title: Pair;
  issuer: Pair;
  message: Pair;
  accent: 'navy' | 'pine' | 'bronze';
  background?: Asset;
};
export type Certificate = {
  template: Template;
  course: Pair;
  holder: Pair;
  courseId: number;
  code: string;
  date: string;
  score?: number;
};
export type Edition = {
  /** Revision of the live data when a connected editor saved this local draft. */
  base?: string;
  course: Course;
  outline: Unit[];
  quiz: Quiz;
  template: Template;
  points: number;
};

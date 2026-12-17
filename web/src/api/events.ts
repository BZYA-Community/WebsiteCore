import { request } from '@/utils/request';
import type { ProjectItem } from '@/api/project';

export type EventKind = 'hackathon' | 'contest' | 'talk' | 'meetup';
export const EVENT_KINDS: EventKind[] = ['hackathon', 'contest', 'talk', 'meetup'];

export interface EventInput {
  id: number;
  kind: EventKind;
  title: string;
  summary: string;
  body: string;
  cover: string;
  location: string;
  url: string;
  starts_on: number;
  ends_on: number;
  signup_until: number;
  capacity: number;
}
export interface EventItem extends EventInput {
  cancelled: boolean;
  signup_count: number;
  signed_up: boolean;
  people?: Item.UserInfo[];
}

export const getEvents = (past: boolean, page: number, page_size: number): Promise<{ items: EventItem[]; total: number }> =>
  request({ method: 'get', url: '/v1/events', params: { past, page, page_size } });
export const getEvent = (id: number): Promise<{ item: EventItem }> => request({ method: 'get', url: '/v1/event', params: { id } });
export const signUpEvent = (id: number, join: boolean): Promise<{ item: EventItem }> => request({ method: 'post', url: '/v1/event/signup', data: { id, join } });
export const saveEvent = (data: EventInput): Promise<{ item: EventItem }> => request({ method: 'post', url: '/v1/admin/event', data });
export const eventAction = (id: number, action: 'cancel' | 'restore' | 'delete'): Promise<void> => request({ method: 'post', url: '/v1/admin/event/action', data: { id, action } });
export const calendarUrl = (id: number) => `${import.meta.env.VITE_HOST}/v1/event/calendar?id=${id}`;

export interface DigestIssue { id: number; week_on: number; title: string; intro: string; published_on: number }
export interface DigestColumn { id: number; title: string; summary: string; user?: Item.UserInfo }
export interface DigestItem { kind: 'post' | 'project' | 'column'; target_id: number; note: string; post?: Item.PostProps; project?: ProjectItem; column?: DigestColumn }
export interface DigestPage { digest: DigestIssue; items: DigestItem[] }

export const getDigests = (page: number, page_size: number): Promise<{ items: DigestIssue[]; total: number }> =>
  request({ method: 'get', url: '/v1/digests', params: { page, page_size } });
/** Without an id: the latest published issue. */
export const getDigest = (id = 0): Promise<DigestPage> => request({ method: 'get', url: '/v1/digest', params: id ? { id } : {} });
export const saveDigest = (data: { id: number; title: string; intro: string; publish: boolean; items: { kind: string; target_id: number; note: string }[] }): Promise<DigestPage> =>
  request({ method: 'post', url: '/v1/admin/digest', data });
export const draftDigest = (): Promise<DigestPage> => request({ method: 'post', url: '/v1/admin/digest/draft', data: {} });

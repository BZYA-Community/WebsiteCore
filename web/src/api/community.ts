import { request } from '@/utils/request';

export type PanelKind = 'poll' | 'question' | 'team' | 'update';

/** What was posted; it never changes. Content block type 10 holds it as JSON. */
export interface PanelSpec {
  kind: PanelKind;
  options?: string[];
  multiple?: boolean;
  roles?: { name: string; seats: number }[];
  closes_on?: number;
  project_id?: number;
  version?: string;
}

export interface TeamApplication {
  id: number;
  post_id: number;
  user_id: number;
  user?: Item.UserInfo;
  role: number;
  note: string;
  /** 0 waiting, 1 accepted, 2 declined, 3 withdrawn */
  status: 0 | 1 | 2 | 3;
  created_on: number;
}

/** What has happened since, as this viewer may see it. */
export interface PanelState {
  post_id: number;
  kind: PanelKind;
  closed: boolean;
  closes_on?: number;
  voters?: number;
  counts?: number[];
  voted?: number[];
  answer_id?: number;
  members?: TeamApplication[];
  mine?: TeamApplication;
  waiting?: number;
  project_id?: number;
  project_title?: string;
}

export interface ProjectRelease { tag: string; url: string; published_on: number }

type States = { items: PanelState[] };

export const getPanelStates = (ids: number[]): Promise<States> =>
  request({ method: 'get', url: '/v1/post/panels', params: { ids: ids.join(',') } });

export const getPanelPosts = (params: { kind: 'team' | 'question'; state?: 'open' | 'closed'; page: number; page_size: number }): Promise<{ items: Item.PostProps[]; states: PanelState[]; total: number }> =>
  request({ method: 'get', url: '/v1/post/panel/list', params });

export const votePanel = (id: number, options: number[]): Promise<States> =>
  request({ method: 'post', url: '/v1/post/panel/vote', data: { id, options } });

export const acceptAnswer = (id: number, comment_id: number): Promise<States> =>
  request({ method: 'post', url: '/v1/post/panel/answer', data: { id, comment_id } });

export const closePanel = (id: number, closed: boolean): Promise<States> =>
  request({ method: 'post', url: '/v1/post/panel/close', data: { id, closed } });

export const applyTeam = (id: number, role: number, note: string): Promise<States> =>
  request({ method: 'post', url: '/v1/team/apply', data: { id, role, note } });

export const withdrawTeam = (id: number): Promise<States> =>
  request({ method: 'post', url: '/v1/team/withdraw', data: { id } });

export const decideTeam = (id: number, accept: boolean): Promise<void> =>
  request({ method: 'post', url: '/v1/team/decide', data: { id, accept } });

export const getTeamApplications = (id: number): Promise<{ items: TeamApplication[] }> =>
  request({ method: 'get', url: '/v1/team/applications', params: { id } });

export const getProjectTimeline = (id: number, page: number, page_size: number): Promise<{ updates: Item.PostProps[]; releases: ProjectRelease[]; total: number }> =>
  request({ method: 'get', url: '/v1/project/timeline', params: { id, page, page_size } });

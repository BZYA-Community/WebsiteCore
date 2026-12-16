import { shallowRef } from 'vue';
import type { ProjectItem } from '@/api/project';

/**
 * The project card that is (or just was) open. Its id ties a card to the detail
 * page for the shared-element transition, and its data lets the page paint at once.
 */
export const sharedProject = shallowRef<ProjectItem | null>(null);
export const takeSharedProject = (id: number) => (sharedProject.value?.id === id ? sharedProject.value : null);

/** The last list on screen, so going back shows it (and its scroll position) immediately. */
export interface ProjectListSnapshot { keyword: string; tag: string; page: number; total: number; list: ProjectItem[] }
export const projectListSnapshot = shallowRef<ProjectListSnapshot | null>(null);

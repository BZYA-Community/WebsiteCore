export const feedTypes = ['post', 'comment', 'highlight', 'media', 'star'] as const;
export type FeedType = typeof feedTypes[number];
export type ProfileTab = FeedType | 'columns' | 'collections' | 'github';
/** Values accepted in `?view=`. */
export const activityTabs: readonly ProfileTab[] = [...feedTypes, 'columns', 'collections'];

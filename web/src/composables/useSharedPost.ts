import { shallowRef } from 'vue';

/**
 * The card that is (or just was) open. Its id ties a feed card to the detail
 * page for the shared-element transition, and its data lets the page paint at once.
 */
export const sharedPost = shallowRef<Item.PostProps | null>(null);
export const takeSharedPost = (id: number) => (sharedPost.value?.id === id ? sharedPost.value : null);

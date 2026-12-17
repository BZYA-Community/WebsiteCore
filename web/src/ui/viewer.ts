import { shallowReactive } from 'vue';

export const viewer = shallowReactive<{ images: string[]; index: number; origin: HTMLElement | null }>({ images: [], index: 0, origin: null });

export function openViewer(images: string[], index = 0, origin: HTMLElement | null = null) {
  viewer.origin = origin;
  viewer.index = index;
  viewer.images = images;
}

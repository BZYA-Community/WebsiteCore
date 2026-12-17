import { onBeforeUnmount, onMounted, type Ref } from 'vue';

export interface Photo { src: string; full: string }

/** Pictures found in a list of posts, sized for the page and decoded, so they can be shown without popping in. */
export async function photosOf(posts: Item.PostProps[] | null | undefined, count: number, size = 800): Promise<Photo[]> {
  const suffix = import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', `w_${size},h_${size}`);
  const list = (posts ?? []).flatMap((post) => post.contents.filter((item) => Number(item.type) === 3).map((item) => ({ src: item.content + suffix, full: item.content }))).slice(0, count);
  const ready = await Promise.allSettled(list.map(async (photo) => { const img = new Image(); img.src = photo.src; await img.decode(); return photo; }));
  return ready.flatMap((item) => (item.status === 'fulfilled' ? [item.value] : []));
}

/** Runs `load` the first time the element comes near the window, so long lists only ask for what is looked at. */
export function whenSeen(el: Ref<HTMLElement | null>, load: () => void) {
  const observer = new IntersectionObserver((entries) => {
    if (!entries.some((entry) => entry.isIntersecting)) return;
    observer.disconnect();
    load();
  }, { rootMargin: '120px 0px' });
  onMounted(() => { if (el.value) observer.observe(el.value); });
  onBeforeUnmount(() => observer.disconnect());
}

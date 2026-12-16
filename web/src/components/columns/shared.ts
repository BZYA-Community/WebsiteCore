import { shallowRef } from 'vue';
import type { ColumnItem } from '@/api/columns';
import { TOKEN_KEY } from '@/store/user';

/** The column that is (or just was) open, so the reading page can paint its title at once. */
export const sharedColumn = shallowRef<ColumnItem | null>(null);
/** lead: the opening; row: a line in the contents; feature + brief: an uneven pair; band: a picture with its story */
export type StoryLayout = 'lead' | 'row' | 'feature' | 'brief' | 'band';
/** `from` is the collection being read, which decides what comes next. */
export const readLink = (id: number, from = 0) => ({ name: 'columns', query: { view: 'read', id, ...(from ? { from } : {}) } });
/**
 * Articles cannot be submitted with a cover, so their own first picture stands in:
 * an attached one, or one set in the text. Lists carry neither, only the full article does.
 */
export const pictureOf = (item: ColumnItem) => item.cover || item.attachments?.find((media) => media.type === 3)?.content || item.body?.match(/!\[[^\]]*\]\(\s*<?(https?:\/\/[^\s)>]+)/)?.[1] || '';
/**
 * Reads something the page can do without (a preview, a suggestion). The shared request
 * layer reports every failure to the reader, which would be noise here; callers catch it.
 */
export async function readQuietly<T>(path: string, params: Record<string, string | number>): Promise<T> {
  const token = localStorage.getItem(TOKEN_KEY);
  const query = new URLSearchParams(Object.entries(params).map(([key, value]) => [key, String(value)]));
  const response = await fetch(`${import.meta.env.VITE_HOST}${path}?${query}`, { headers: token ? { Authorization: `Bearer ${token}` } : {} });
  const body = await response.json();
  if (!response.ok || body.code !== 0) throw new Error(body.msg || String(response.status));
  return body.data;
}

/**
 * Article summaries are cut from the Markdown body by the server, which leaves
 * picture syntax in the text, possibly cut off half way through its address.
 */
export const summaryText = (text = '') => text.replace(/!\[[^\]]*\]\([^)]*(?:\)|$)/g, ' ').replace(/!\[[^\]]*\]?$/, ' ').replace(/\s+/g, ' ').trim();

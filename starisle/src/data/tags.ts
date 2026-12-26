export const tagKey = (s: string) => s.trim().normalize('NFKC').toLowerCase();

export function rankedTags(items: { tags: string[] }[]) {
  const topics = new Map<string, { text: string; count: number }>();
  for (const item of items)
    for (const text of item.tags) {
      const key = tagKey(text);
      const topic = topics.get(key);
      if (topic) topic.count++;
      else if (key) topics.set(key, { text, count: 1 });
    }
  return Array.from(topics.values()).sort((a, b) => b.count - a.count);
}

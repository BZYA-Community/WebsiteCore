/**
 * Sets a title as large as its space allows. Lines never split a word and prefer
 * to break after punctuation; the same title in the same space is always set the same way.
 */
export interface Setting { size: number; lines: string[]; }
export interface Room {
  width: number;
  /** Infinity when only the width matters */
  height: number;
  min: number;
  max: number;
  maxLines: number;
  leading: number;
  tracking: number;
  font: string;
  /** Keep every word even if the space overflows, instead of ending in an ellipsis. */
  whole: boolean;
}

const OPENING = /^[“‘「『《〈（(【[]+$/;
const CLOSING = /^[\s\p{P}\p{S}]+$/u;
/** Particles that belong to the word before them. */
const PARTICLE = /^[的了着过们地得吗呢吧啊之]$/;
const PAUSE = /[：，。、；！？—…·:,;!?]\s*$/;

function words(text: string): string[] {
  const out: string[] = [];
  let lead = '';
  for (const { segment } of new Intl.Segmenter('zh', { granularity: 'word' }).segment(text)) {
    if (OPENING.test(segment)) lead += segment;
    else if ((CLOSING.test(segment) || PARTICLE.test(segment)) && out.length && !lead) out[out.length - 1] += segment;
    else { out.push(lead + segment); lead = ''; }
  }
  if (lead) out.push(lead);
  return out;
}

// Text metrics only; nothing is ever drawn.
let ruler: CanvasRenderingContext2D | null | undefined;
function widthOf(text: string, font: string, tracking: number) {
  ruler ??= document.createElement('canvas').getContext('2d');
  if (!ruler) return text.length;
  ruler.font = `750 100px ${font}`;
  return ruler.measureText(text).width / 100 + tracking * [...text].length;
}

/** How much a break after this word hurts: not at all at a pause, most inside what is probably one word. */
function strains(parts: string[]): number[] {
  const single = (part?: string) => !!part && /^\p{Script=Han}[的了着过们地得]?\s*$/u.test(part);
  return parts.map((part, i) => {
    if (i === parts.length - 1 || PAUSE.test(part)) return 0;
    return 1 + (single(parts[i + 1]) ? 0.4 : 0) + (single(part) && single(parts[i + 1]) ? 1.2 : 0) + (single(part) && (!i || PAUSE.test(parts[i - 1])) ? 1 : 0) + (i === parts.length - 2 && single(parts[i + 1]) ? 1 : 0);
  });
}

/** Best break-up into exactly `count` lines: narrowest when no limit is given, otherwise the least strained one within it. */
function split(sums: number[], tight: number[], strain: number[], count: number, limit?: number): number[] | undefined {
  const n = tight.length;
  const line = (from: number, to: number) => sums[to - 1] - sums[from] + tight[to - 1];
  const price = (from: number, to: number) => {
    const width = line(from, to);
    if (limit === undefined) return width;
    return width > limit ? Infinity : strain[to - 1] + 0.9 * ((limit - width) / limit) ** 2;
  };
  let cost = Array.from({ length: n + 1 }, (_, to) => (to ? price(0, to) : Infinity));
  const from: number[][] = [[], Array<number>(n + 1).fill(0)];
  for (let row = 2; row <= count; row++) {
    const next = Array<number>(n + 1).fill(Infinity);
    const back = Array<number>(n + 1).fill(0);
    for (let to = row; to <= n; to++) for (let at = row - 1; at < to; at++) {
      const value = limit === undefined ? Math.max(cost[at], price(at, to)) : cost[at] + price(at, to);
      if (value < next[to]) { next[to] = value; back[to] = at; }
    }
    cost = next; from.push(back);
  }
  if (!Number.isFinite(cost[n])) return undefined;
  const ends: number[] = [];
  for (let row = count, to = n; row > 0; to = from[row][to], row--) ends.unshift(to);
  return ends;
}

export function typeset(text: string, room: Room): Setting {
  const { width, height, min, max, leading, tracking, font } = room;
  const measure = (part: string) => widthOf(part, font, tracking);
  // A word too long for a line of the smallest size may break anywhere.
  const parts = words(text).flatMap((word) => (measure(word.trimEnd()) * min > width ? [...word] : [word]));
  if (!parts.length || width <= 0) return { size: min, lines: [text] };
  const widths = parts.map(measure);
  const tight = parts.map((part) => measure(part.trimEnd()));
  const linesOf = (ends: number[]) => ends.map((end, i) => parts.slice(ends[i - 1] ?? 0, end).join(''));
  const sums = [0];
  for (const w of widths) sums.push(sums.at(-1)! + w);
  const strain = strains(parts);
  const set = (ends: number[]): Setting => {
    const lines = linesOf(ends);
    const widest = Math.max(...lines.map((line) => measure(line.trimEnd())));
    return { lines, size: Math.floor(Math.min(max, (width / widest) * 0.995, height / (lines.length * leading))) };
  };
  const counts = Array.from({ length: Math.min(room.maxLines, parts.length) }, (_, i) => i + 1);
  const largest = Math.max(...counts.map((count) => set(split(sums, tight, strain, count)!).size));
  if (largest >= min) {
    // Give up to a sixth of the size away for better line breaks.
    const floor = Math.max(min, largest * 0.84);
    let best: Setting | undefined;
    let top = -Infinity;
    for (const count of counts) {
      const ends = split(sums, tight, strain, count, width / floor);
      if (!ends) continue;
      const tried = set(ends);
      const score = tried.size / largest - 0.07 * ends.reduce((sum, end) => sum + strain[end - 1], 0);
      if (tried.size >= floor * 0.99 && score > top) { best = tried; top = score; }
    }
    if (best) return best;
  }

  const lines: string[] = [];
  let used = Infinity;
  parts.forEach((part, i) => {
    if ((used + tight[i]) * min > width) { lines.push(''); used = 0; }
    lines[lines.length - 1] += part;
    used += widths[i];
  });
  const fits = Math.max(1, Math.min(Number.isFinite(height) ? Math.floor(height / (min * leading)) : Infinity, room.maxLines));
  if (room.whole || lines.length <= fits) return { size: min, lines };
  const last = [...lines[fits - 1].trimEnd()];
  while (last.length > 1 && measure(`${last.join('')}…`) * min > width) last.pop();
  return { size: min, lines: [...lines.slice(0, fits - 1), `${last.join('')}…`] };
}

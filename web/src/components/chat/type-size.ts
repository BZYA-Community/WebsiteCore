/** Rough set width in ems: CJK glyphs fill the square, Latin about 0.6 of it. */
export function emsOf(text: string): number {
  let ems = 0;
  for (const char of text) ems += /[ᄀ-ᇿ⺀-￯]|\p{Extended_Pictographic}/u.test(char) ? 1 : 0.6;
  return Math.round(ems * 10) / 10;
}

const emojiOnly = /^(?:\p{Extended_Pictographic}|\p{Regional_Indicator}|\p{Emoji_Modifier}|[‍️\s])+$/u;

/** The shorter the line, the larger it is set. */
export function scaleOf(text: string): 'emoji' | 'short' | 'line' | 'text' {
  if (text.length <= 24 && emojiOnly.test(text)) return 'emoji';
  if (/https?:|www\./i.test(text) || text.split('\n').length > 2) return 'text';
  const ems = emsOf(text);
  return ems <= 11 ? 'short' : ems <= 32 ? 'line' : 'text';
}

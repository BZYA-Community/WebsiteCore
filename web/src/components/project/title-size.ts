/** Rough advance width of one glyph in the display face at weight 800, in em, tracking included. */
function advance(char: string) {
  if (/[\u2e80-\u9fff\uac00-\ud7ff\uf900-\ufaff\uff00-\uff60]/.test(char)) return 0.97;
  if (/[\s.,:;'!|()[\]ijlI]/.test(char)) return 0.27;
  if (/[-frt/]/.test(char)) return 0.39;
  if (/[mwMW@%&]/.test(char)) return 0.88;
  if (/[A-Z]/.test(char)) return 0.7;
  return 0.59;
}

/** `--word` is the width of a name's longest unbreakable part, so CSS can keep a large name from breaking inside it. */
export function titleSize(name: string) {
  const words = name.split(/\s+|(?<=[\u2e80-\u9fff])|(?=[\u2e80-\u9fff])/).filter(Boolean);
  return { '--word': Math.max(1, ...words.map((word) => [...word].reduce((sum, char) => sum + advance(char), 0))).toFixed(2) };
}

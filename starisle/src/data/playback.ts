import { account } from '../store';

export function watchedAll(key: string) {
  const record = account.value.watched[key];
  if (!record?.ended || record.duration <= 0 || record.ranges.length !== 1)
    return false;
  const [from, to] = record.ranges[0];
  return from <= 0.08 && to >= record.duration - 0.08;
}
export function captureVideo(
  key: string,
  video: HTMLVideoElement,
  ended = false,
) {
  const duration = video.duration;
  if (!Number.isFinite(duration) || duration <= 0) return;
  const previous = account.value.watched[key];
  const sameFile = !!previous && Math.abs(duration - previous.duration) < 0.08;
  const ranges: [number, number][] = (sameFile ? previous.ranges : []).map(
    ([a, b]) => [a, b],
  );
  for (let i = 0; i < video.played.length; i++) {
    const a = video.played.start(i),
      b = video.played.end(i);
    if (b > a) ranges.push([a, b]);
  }
  const merged: [number, number][] = [];
  for (const [start, end] of ranges.sort((a, b) => a[0] - b[0])) {
    const last = merged.at(-1);
    // Merge continuous playback across media time rounding and resume points, never across a seek gap.
    if (last && start <= last[1] + 0.08) last[1] = Math.max(last[1], end);
    else merged.push([start, end]);
  }
  account.value.watched[key] = {
    duration,
    ranges: merged,
    ended: ended || (sameFile && !!previous.ended),
  };
}

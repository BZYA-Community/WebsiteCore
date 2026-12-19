import { computed, ref, watch, type ComputedRef } from 'vue';
import { useRoute } from 'vue-router';
import { account, notify } from '../store';
import { t } from '../locales';
import { api, me, problem } from '../service/client';
import {
  isVideo as movie,
  type Material,
  type Lesson,
} from '../service/courseLesson';
import { sameOriginMedia } from '../service/env';
import { watchedAll } from '../data/playback';

type MediaContext = {
  id: number;
  active: ComputedRef<number | undefined>;
  lesson: ComputedRef<Lesson | undefined>;
  recording: ComputedRef<boolean>;
  classroomReady: ComputedRef<boolean>;
  confirmed: ComputedRef<boolean>;
  signal: AbortSignal;
};

// Keep one signing ticket per player. A late response for the previous
// lesson must never replace the newly selected clip.
export function useLessonMedia({
  id,
  active,
  lesson,
  recording,
  classroomReady,
  confirmed,
  signal,
}: MediaContext) {
  const route = useRoute();
  const video = ref<{
    source: string;
    material: Material;
    ticket: number;
    record: string;
    rate?: number;
    resumeAt?: number;
  }>();
  const opened = ref(new Set<number>());
  const mediaKey = (m: Material) =>
    ['core-video', me.value.id, id, active.value, m.id, m.attachment_id].join(
      '/',
    );
  const materials = computed<Material[]>(() =>
    recording.value
      ? [
          {
            courseVideo: true,
            id: 0,
            attachment_id: 0,
            name: t('courseWatch.courseVideo'),
            kind: 'video',
            mime_type: 'video/*',
          },
        ]
      : lesson.value?.attachments || [],
  );
  const videos = computed(() => materials.value.filter(movie));
  const watched = computed(() =>
    videos.value.every((m) => watchedAll(mediaKey(m))),
  );
  const playbackReport = () =>
    videos.value.map((m) => {
      const playback = account.value.watched[mediaKey(m)]!;
      const [from, to] = playback.ranges[0]!;
      return {
        ref_id: m.id,
        attachment_id: m.attachment_id,
        from_ms: Math.round(from * 1000),
        to_ms: Math.round(to * 1000),
        duration_ms: Math.round(playback.duration * 1000),
        ended: playback.ended,
      };
    });
  const filesOpened = computed(
    () =>
      confirmed.value ||
      (lesson.value?.attachments || []).every(
        (m) => movie(m) || opened.value.has(m.id),
      ),
  );
  const signing = ref(false);
  let mediaRequest = 0;
  const links = computed(() => materials.value.filter((m) => !movie(m)));
  const firstClip = computed(
    () => videos.value.find((m) => !watchedAll(mediaKey(m))) || videos.value[0],
  );
  const clipIndex = computed(() =>
    videos.value.findIndex((m) => m.id === video.value?.material.id),
  );
  function advance(rate: number) {
    const next = videos.value[clipIndex.value + 1];
    if (next && !signing.value) void openMaterial(next, rate);
  }
  async function openMaterial(m: Material, rate?: number, resumeAt?: number) {
    const ticket = ++mediaRequest;
    const selected = active.value;
    signing.value = true;
    try {
      const { signed_url } = await api<{ signed_url: string }>(
        m.courseVideo
          ? 'course/video?id=' + id
          : 'course/attachment?id=' + m.id + (movie(m) ? '' : '&download=true'),
        undefined,
        signal,
      );
      if (
        selected !== active.value ||
        ticket !== mediaRequest ||
        signal.aborted
      )
        return;
      if (!signed_url) throw new Error();
      const url = new URL(signed_url, location.origin);
      if (
        url.username ||
        url.password ||
        !(url.protocol === 'https:' || sameOriginMedia(url.href))
      )
        throw new Error();
      if (movie(m))
        video.value = {
          source: url.href,
          material: m,
          ticket,
          record: mediaKey(m),
          rate,
          resumeAt,
        };
      else {
        const link = document.createElement('a');
        link.href = url.href;
        link.target = '_blank';
        link.rel = 'noopener noreferrer';
        link.download = m.name;
        link.click();
        opened.value.add(m.id);
      }
    } catch (e) {
      if (ticket === mediaRequest && !signal.aborted) {
        notify(problem(e));
      }
    } finally {
      if (ticket === mediaRequest) signing.value = false;
    }
  }
  watch([lesson, recording, () => route.params.unit, classroomReady], () => {
    ++mediaRequest;
    video.value = undefined;
    signing.value = false;
    const first = firstClip.value;
    if (first && classroomReady.value) void openMaterial(first);
  });

  return {
    materials,
    video,
    videos,
    signing,
    links,
    firstClip,
    clipIndex,
    mediaKey,
    advance,
    openMaterial,
    playbackReport,
    filesOpened,
    watched,
  };
}

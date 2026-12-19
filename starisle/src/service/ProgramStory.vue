<script setup lang="ts">
import { computed } from 'vue';
import type { Program } from './client';
import { sameOriginMedia } from './env';
import { t } from '../locales';
import { programBlocks } from '../data/markdown';
import ProgramGallery from './ProgramGallery.vue';
import RichText from '../components/RichText.vue';
const props = defineProps<{ program: Program }>();
const blocks = computed(() =>
  programBlocks(props.program.description || '', props.program.images || []),
);
const mode = computed(
  () =>
    ({
      online: t('program.online'),
      onsite: t('program.inPerson'),
      hybrid: t('program.hybrid'),
      '': '',
    })[props.program.mode],
);
const link = computed(() => {
  try {
    const url = new URL(props.program.more_url);
    return url.protocol === 'https:' && !url.username && !url.password
      ? url.href
      : '';
  } catch {
    return '';
  }
});
const time = (v: number) =>
  new Date((v + 28800) * 1000).toISOString().slice(0, 16).replace('T', ' ');
</script>
<template>
  <div class="program-story">
    <img
      v-if="sameOriginMedia(program.cover)"
      class="event-cover"
      :src="sameOriginMedia(program.cover)"
      alt=""
    />
    <p class="event-summary" v-if="program.summary">{{ program.summary }}</p>
    <dl
      v-if="
        mode ||
        program.organizer ||
        program.audience ||
        program.capacity ||
        program.opens_on ||
        program.closes_on
      "
    >
      <template v-if="program.organizer"
        ><dt>{{ t('program.organizer') }}</dt>
        <dd>{{ program.organizer }}</dd></template
      >
      <template v-if="mode"
        ><dt>{{ t('program.format') }}</dt>
        <dd>{{ mode }}</dd></template
      >
      <template v-if="program.audience"
        ><dt>{{ t('program.for') }}</dt>
        <dd>{{ program.audience }}</dd></template
      >
      <template v-if="program.opens_on || program.closes_on"
        ><dt>{{ t('program.registrationWindow') }}</dt>
        <dd>
          {{ program.opens_on ? time(program.opens_on) : t('program.now') }} –
          {{ time(program.closes_on || program.ends_on) }} (UTC+8)
        </dd></template
      >
      <template v-if="program.capacity"
        ><dt>{{ t('program.registered') }}</dt>
        <dd>{{ program.participants }} / {{ program.capacity }}</dd></template
      >
    </dl>
    <template v-for="(block, i) in blocks" :key="i">
      <ProgramGallery v-if="block.photos.length" :photos="block.photos" :images="program.images" />
      <RichText v-else :body="block.text" :images="program.images" />
    </template>
    <section v-if="program.agenda?.length" class="agenda">
      <h2>{{ t('program.agenda') }}</h2>
      <div v-for="(item, i) in program.agenda" :key="i" class="agenda-item">
        <time>{{ item.time || String(i + 1).padStart(2, '0') }}</time>
        <div>
          <h3>{{ item.title }}</h3>
          <small v-if="item.speaker">{{ item.speaker }}</small>
          <p v-if="item.detail">{{ item.detail }}</p>
        </div>
      </div>
    </section>
    <a class="text-link more-link" :href="link" v-if="link" target="_blank" rel="noopener noreferrer"
      >{{ t('program.visitProgramWebsite') }}<Icon name="arrow-up-right"
    /></a>
  </div>
</template>
<style scoped>
.program-story {
  overflow-wrap: anywhere;
  margin: 22px 0;
}
.event-cover {
  width: 100%;
  max-height: 480px;
  object-fit: contain;
  background: var(--wash);
  border-radius: 12px;
  display: block;
  margin: 10px 0 22px;
}
.event-summary {
  font-size: 17px;
  line-height: 1.85;
  font-weight: 550;
  margin-bottom: 24px;
  white-space: pre-line;
}
dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  border-left: 3px solid #b4c8da;
  padding: 3px 0 3px 17px;
  gap: 8px 20px;
  font-size: 14px;
  line-height: 1.7;
  margin-bottom: 24px;
}
dt,
time,
.agenda-item small {
  color: var(--muted);
}
dd {
  margin: 0;
}
.agenda {
  margin-top: 30px;
}
.agenda h2 {
  font-size: 21px;
  margin-bottom: 14px;
}
.agenda-item {
  display: grid;
  grid-template-columns: minmax(75px, 24%) 1fr;
  border-top: 1px solid var(--edge);
  gap: 16px;
  padding: 17px 0;
}
.agenda-item h3 {
  font-size: 16px;
  line-height: 1.6;
}
.agenda-item p {
  font-size: 14px;
  line-height: 1.8;
  color: var(--muted);
  white-space: pre-line;
  margin-top: 6px;
}
time {
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  line-height: 1.7;
}
.more-link {
  margin: 22px 0 10px;
}
</style>

<script setup lang="ts">
import { computed } from 'vue';
import { localize } from '../store';
import { t } from '../locales';
import { type Certificate } from '../data/config';
import { useAsset } from '../data/attachments';
import Mark from '../brand/brand-mark.vue';
const props = defineProps<{ record: Certificate }>();
const compact = computed(() => {
  const r = props.record;
  return [
    r.template.title,
    r.holder,
    r.course,
    r.template.message,
    r.template.issuer,
  ].some((pair, i) => {
    const size = Array.from(localize(pair)).reduce(
      (sum, ch) => sum + (ch.charCodeAt(0) > 255 ? 1 : 0.58),
      0,
    );
    return size > [16, 17, 28, 40, 29][i];
  });
});
const { url } = useAsset(() => props.record.template.background?.id);
</script>
<template>
  <article class="certificate-sheet" :class="[record.template.accent, { condensed: compact }]">
    <div class="certificate-paper">
      <img v-if="url" :src="url" alt="" />
      <header>
        <div><Mark /> Starisle</div>
        <span>{{ t('course.localPreview') }}</span>
      </header>
      <div class="certificate-center">
        <Icon name="certificate" />
        <h2>{{ localize(record.template.title) }}</h2>
        <strong>{{ localize(record.holder) }}</strong>
        <p>{{ localize(record.template.message) }}</p>
        <h3>{{ localize(record.course) }}</h3>
      </div>
      <footer>
        <div>
          <strong>{{ localize(record.template.issuer) }}</strong
          ><small>{{ record.date }}</small>
        </div>
        <div>
          <strong v-if="record.score !== undefined"
            >{{ t('course.quizScore') }} {{ record.score }}%</strong
          ><small>{{ record.code }}</small>
        </div>
      </footer>
    </div>
  </article>
</template>
<style>
.certificate-sheet {
  --seal: #274665;
  --line: #a9b9c8;
  --paper: #f5f8fc;
  width: 100%;
  container-type: inline-size;
  isolation: isolate;
  position: relative;
  overflow-wrap: anywhere;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.certificate-sheet.pine {
  --seal: #28574e;
  --line: #a2bfb5;
  --paper: #f6faf6;
}
.certificate-sheet.bronze {
  --seal: #835424;
  --line: #c9ae88;
  --paper: #fdf9f2;
}
.certificate-paper {
  position: relative;
  isolation: isolate;
  color: var(--seal);
  background: var(--paper);
  border: 1px solid var(--line);
  aspect-ratio: 1.52;
  padding: 5cqw 6cqw;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 2.6cqw;
}
.certificate-paper:before {
  content: '';
  position: absolute;
  inset: 2cqw;
  border: 1px solid var(--line);
  pointer-events: none;
}
.certificate-paper > img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0.26;
  z-index: -1;
}
.certificate-paper header,
.certificate-paper footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4cqw;
}
.certificate-paper header div {
  display: flex;
  align-items: center;
  gap: 0.8cqw;
  font-size: 2.45cqw;
  font-weight: 660;
  letter-spacing: -0.04em;
}
.certificate-paper header .mark {
  width: 4cqw;
  height: 4cqw;
}
.certificate-paper header span {
  font-size: 1.65cqw;
  font-weight: 590;
  letter-spacing: 0.16em;
}
.certificate-center {
  text-align: center;
}
.certificate-center > .icon {
  font-size: 4.5cqw;
  color: #a06f32;
}
.certificate-paper .certificate-center h2 {
  color: inherit;
  font-size: 5.1cqw;
  line-height: 1.3;
  font-weight: 640;
  letter-spacing: 0.01em;
  margin: 1.4cqw 0 3.3cqw;
}
.certificate-center strong {
  display: inline-block;
  font-size: 4.4cqw;
  font-weight: 550;
  min-width: 31cqw;
  max-width: 84cqw;
  border-bottom: 1px solid var(--line);
  padding: 0 3cqw 0.5cqw;
}
.certificate-paper .certificate-center p {
  font-size: 2cqw;
  line-height: 1.6;
  margin: 2.3cqw 0 1cqw;
}
.certificate-paper .certificate-center h3 {
  font-size: 2.9cqw;
  color: inherit;
  font-weight: 615;
  letter-spacing: 0;
  margin: 0;
  text-wrap: balance;
}
.certificate-paper footer > div {
  display: grid;
  gap: 0.5cqw;
}
.certificate-paper footer > div:last-child {
  text-align: right;
  flex: none;
}
.certificate-paper footer strong {
  font-size: 1.85cqw;
  font-weight: 560;
}
.certificate-paper footer small {
  font-size: 1.6cqw;
  color: inherit;
  letter-spacing: 0.02em;
}
.certificate-sheet.condensed .certificate-paper {
  padding: 4cqw 5cqw;
  gap: 1cqw;
}
.condensed .certificate-center > .icon {
  font-size: 3cqw;
}
.condensed .certificate-center h2 {
  font-size: 3.4cqw;
  margin: 0.8cqw auto 1.2cqw;
}
.condensed .certificate-center strong {
  font-size: 3cqw;
  line-height: 1.25;
}
.condensed .certificate-center h3 {
  font-size: 2.2cqw;
  line-height: 1.3;
}
.condensed .certificate-center p {
  font-size: 1.8cqw;
  line-height: 1.3;
  margin: 1.1cqw 0;
}
.condensed footer > div {
  min-width: 0;
  line-height: 1.3;
}
.condensed footer strong {
  font-size: 1.7cqw;
}
</style>

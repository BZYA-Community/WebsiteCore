<script setup lang="ts">
import { computed, ref } from 'vue';
import { account, localize } from '../store';
import { t } from '../locales';
import type { Certificate } from '../data/config';
import CertificateDialog from './CertificateDialog.vue';
const props = defineProps<{ compact?: boolean; records?: Certificate[] }>();
const selected = ref<Certificate>();
const shelf = computed(() =>
  (props.records
    ? [...props.records]
    : Object.values(account.value.certificates)
  ).sort((a, b) => b.date.localeCompare(a.date)),
);
</script>
<template>
  <section :class="['certificates', { compact }]" v-if="shelf.length || !compact">
    <h3 v-if="compact"><Icon name="certificate" />{{ t('course.myCertificates') }}</h3>
    <button v-for="entry in shelf" :key="entry.code" class="certificate-entry" @click="selected = entry">
      <Icon v-if="!compact" name="certificate" />
      <div>
        <strong>{{ localize(entry.course) }}</strong
        ><small v-if="!compact">{{ localize(entry.template.issuer) }} · {{ entry.date }}</small>
      </div>
      <Icon name="arrow-up-right" />
    </button>
    <div v-if="!shelf.length" class="empty">
      <Icon name="certificate" />
      <h2>
        {{ t('course.finishEligibleCourseEarnCertificate') }}
      </h2>
      <router-link class="btn soft" to="/courses">{{ t('course.exploreCourses') }}</router-link>
    </div>
    <Teleport to="body"
      ><CertificateDialog v-if="selected" :record="selected" @close="selected = undefined"
    /></Teleport>
  </section>
</template>
<style scoped>
.certificates.compact {
  border-top: 1px solid var(--edge);
  padding: 19px 0;
}
.certificates h3 {
  font-size: 13px;
  color: var(--muted);
  font-weight: 510;
  display: flex;
  gap: 7px;
  align-items: center;
  margin-bottom: 6px;
}
.certificate-entry {
  display: flex;
  gap: 16px;
  width: 100%;
  align-items: center;
  text-align: left;
  padding: 22px 0;
  border-bottom: 1px solid var(--edge);
  font-size: 17px;
  overflow-wrap: anywhere;
}
.certificate-entry > .icon:first-child {
  font-size: 28px;
  color: var(--link);
}
.certificate-entry div {
  flex: 1;
  display: grid;
  gap: 6px;
}
.certificate-entry small {
  font-size: 13px;
  color: var(--muted);
}
.certificate-entry:hover {
  color: var(--link);
}
.certificate-entry strong {
  font-weight: 595;
}
.compact .certificate-entry {
  padding: 5px 0;
  font-size: 14px;
  line-height: 1.65;
  border: none;
}
</style>

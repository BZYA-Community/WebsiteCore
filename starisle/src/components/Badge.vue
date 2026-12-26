<script setup lang="ts">
import { computed } from 'vue';
import { t } from '../locales';
import { primaryBadge } from '../data/catalog';
const props = defineProps<{ badge?: string; expanded?: boolean }>();
const seal = computed(() => primaryBadge(props.badge));
const custom = computed(() => seal.value.startsWith('#'));
const tint = computed(() =>
  custom.value ? seal.value.slice(0, 7) : undefined,
);
const label = computed(() =>
  custom.value
    ? seal.value.slice(8)
    : (
        {
          admin: t('common.administrator'),
          teacher: t('common.teacher'),
          verified: t('common.verifiedCreator'),
        } as Record<string, string>
      )[seal.value],
);
</script>
<template>
  <span
    v-if="label"
    class="identity"
    :class="custom ? 'is-custom' : 'is-' + seal"
    :style="tint ? { '--badge-color': tint } : undefined"
    :aria-label="label"
    role="img"
    :title="label"
  >
    <Icon name="seal-check-fill" /><span v-if="expanded">{{ label }}</span>
  </span>
</template>
<style>
.identity {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  vertical-align: middle;
  flex: none;
  font-size: 12px;
  font-weight: 530;
  color: #255fa5;
}
.identity .icon {
  font-size: 15px;
  color: #2878c5;
}
.identity.is-custom {
  color: var(--ink, #202936);
}
.identity.is-custom .icon {
  color: var(--badge-color);
  filter: drop-shadow(0 0 0.4px #36445091);
}
.identity.is-teacher {
  color: #855908;
}
.identity.is-teacher .icon {
  color: #ce920c;
}
.identity.is-admin {
  color: #6c44a1;
}
.identity.is-admin .icon {
  color: #8656bc;
}
</style>

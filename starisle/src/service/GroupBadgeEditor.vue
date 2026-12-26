<script setup lang="ts">
import { ref } from 'vue';
import { api, readIdentity, problem } from './client';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
import Badge from '../components/Badge.vue';
import { badgeToken, type BadgeStyle } from '../data/catalog';
import BadgeFields from './BadgeFields.vue';
import { type BadgeDraft, badgeDraft, badgeValue } from './group-badge';

const props = defineProps<{
  id: number;
  name: string;
  current?: BadgeStyle;
  operator?: boolean;
}>();
const emit = defineEmits<{ saved: [] }>();
const form = ref<BadgeDraft>();
const busy = ref(false);
const failure = ref('');
function open() {
  failure.value = '';
  form.value = badgeDraft(props.current, props.operator);
  if (!props.current) form.value.mode = 'custom';
}
async function save() {
  if (!form.value || busy.value) return;
  busy.value = true;
  failure.value = '';
  try {
    await api('admin/identity/badge', {
      id: props.id,
      operator: !!props.operator,
      expected: props.current,
      mode: form.value.mode,
      badge: badgeValue(form.value, props.name),
    });
    form.value = undefined;
    notify(t('identity.badgeUpdated'));
    await readIdentity();
    emit('saved');
  } catch (e) {
    failure.value = problem(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <button
    class="btn soft group-seal"
    type="button"
    :aria-label="t('identity.setBadge') + ' · ' + name"
    @click="open"
  >
    <Badge v-if="badgeToken(current)" :badge="badgeToken(current)" expanded />
    <template v-else
      ><Icon name="seal-check-fill" />{{
        current?.hidden ? t('identity.hidden') : t('identity.badgeNameColor')
      }}</template
    >
  </button>
  <Dialog v-if="form" :title="t('identity.badge') + ' · ' + name" @close="!busy && (form = undefined)">
    <form class="ops-form seal-form" @submit.prevent="save">
      <BadgeFields v-model="form" :name="name" :operator="operator"/>
      <p v-if="failure" role="alert">{{ failure }}</p>
      <footer class="row">
        <button class="btn border" type="button" :disabled="busy" @click="form = undefined">
          {{ t('common.cancel') }}
        </button>
        <button class="btn primary" :disabled="busy">
          {{ t('identity.saveBadge') }}
        </button>
      </footer>
    </form>
  </Dialog>
</template>
<style>
.group-seal .identity {
  min-width: 0;
  max-width: 11em;
}
.group-seal .identity > span {
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}
.seal-form footer {
  justify-content: flex-end;
  gap: 10px;
}
</style>

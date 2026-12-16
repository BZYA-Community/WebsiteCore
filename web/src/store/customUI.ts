import { defineStore } from 'pinia';
import { ref, watch } from 'vue';
import { getCustomUI, updateCustomUI, type CustomUIConfig, type CustomUIPreference } from '@/api/custom-ui';
import { useStoreUser } from '@/store/user';

export const useStoreCustomUI = defineStore('custom-ui', () => {
  const user = useStoreUser();
  const preference = ref<CustomUIPreference>({ config: null, shared: false });
  /** Unsaved draft shown live while editing; undefined when nobody is editing. */
  const preview = ref<CustomUIConfig | null>();
  const loading = ref(false);
  let generation = 0;

  watch([() => user.userInfo.id, () => user.needsPhoneVerification], async ([uid, needsPhone]) => {
    const request = ++generation;
    preference.value = { config: null, shared: false };
    preview.value = undefined;
    loading.value = Boolean(uid && !needsPhone);
    if (!uid || needsPhone) return;
    try {
      const current = await getCustomUI();
      if (request === generation) preference.value = current;
    } catch { /* The API client reports errors. */ }
    finally { if (request === generation) loading.value = false; }
  }, { immediate: true });

  async function save(value: CustomUIPreference) {
    const request = ++generation;
    loading.value = false;
    const current = await updateCustomUI(value);
    if (request === generation) preference.value = current;
  }

  return { preference, preview, loading, save };
});

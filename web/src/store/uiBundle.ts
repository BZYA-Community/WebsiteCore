import { defineStore } from 'pinia';
import { ref, watch } from 'vue';
import { deleteUIBundle, getUIBundle, updateUIBundlePreference, uploadUIBundle, type UIBundle } from '@/api/ui-bundle';
import { TOKEN_KEY, useStoreUser } from '@/store/user';

export const useStoreUIBundle = defineStore('ui-bundle', () => {
  const user = useStoreUser();
  const bundle = ref<UIBundle | null>(null);
  const loading = ref(false);
  const saving = ref(false);
  const unavailable = ref(false);
  let loaded = false;
  let read: Promise<UIBundle | null> | undefined;
  let generation = 0;

  watch([() => user.userInfo.id, () => user.needsPhoneVerification], ([userID, needsPhone]) => {
    generation++;
    read = undefined;
    loaded = false;
    bundle.value = null;
    loading.value = false;
    saving.value = false;
    unavailable.value = false;
    if (userID && !needsPhone) void ensureLoaded();
  }, { flush: 'sync' });

  function belongsToCurrentSession(revision: number, token: string | null) {
    return revision === generation && !!token && token === localStorage.getItem(TOKEN_KEY);
  }

  function ensureLoaded(): Promise<UIBundle | null> {
    if (!user.userLogined || user.needsPhoneVerification) return Promise.resolve(null);
    if (loaded || saving.value) return Promise.resolve(bundle.value);
    if (read) return read;

    const revision = generation;
    const token = localStorage.getItem(TOKEN_KEY);
    loading.value = true;
    unavailable.value = false;
    read = getUIBundle().then((result) => {
      if (!belongsToCurrentSession(revision, token)) return null;
      bundle.value = result.bundle ?? null;
      loaded = true;
      return bundle.value;
    }).catch(() => {
      if (belongsToCurrentSession(revision, token)) unavailable.value = true;
      return null;
    }).finally(() => {
      if (revision === generation) {
        loading.value = false;
        read = undefined;
      }
    });
    return read;
  }

  async function change(save: () => Promise<{ bundle: UIBundle | null }>) {
    const token = localStorage.getItem(TOKEN_KEY);
    if (!user.userLogined || user.needsPhoneVerification || !token || saving.value) return false;

    const revision = ++generation;
    read = undefined;
    loading.value = false;
    saving.value = true;
    try {
      const result = await save();
      if (!belongsToCurrentSession(revision, token)) return false;
      bundle.value = result.bundle ?? null;
      loaded = true;
      unavailable.value = false;
      return true;
    } finally {
      if (revision === generation) saving.value = false;
    }
  }

  const upload = (file: File) => change(() => uploadUIBundle(file));
  const setDefaultHome = (enabled: boolean) => change(() => updateUIBundlePreference(enabled));
  const remove = () => change(deleteUIBundle);

  return { bundle, loading, saving, unavailable, ensureLoaded, upload, setDefaultHome, remove };
});

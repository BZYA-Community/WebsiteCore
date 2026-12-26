import { defineStore } from 'pinia';
import { computed, ref, shallowRef } from 'vue';

export type Updates = {
  whispers: number;
  reviews: Record<string, number>;
  my_reports: number;
  pending: number;
  decision_id: number;
  decision: string;
  decision_kind: string;
  queue_version: string;
};

// Review counts, reports and private messages are returned in one snapshot.
export const useMessageStreamStore = defineStore('messageStream', () => {
  const info = shallowRef<Updates>();
  const unreadMessages = computed(() => info.value?.whispers || 0);
  const reviews = computed(() => info.value?.reviews || {});
  const reviewCount = computed(() =>
    Object.values(reviews.value).reduce((n, x) => n + x, 0),
  );
  const manualCount = computed(
    () => reviewCount.value - (reviews.value.reports || 0),
  );
  const myReports = computed(() => info.value?.my_reports || 0);
  const queueChange = ref(0);
  const submissionChange = ref(0);
  const reviewLink = computed(() => {
    if (reviews.value.reports) return '/review?tab=reports';
    if (manualCount.value) return '/review?tab=manual';
    return myReports.value ? '/review?tab=reports' : '/review';
  });

  function apply(next: Updates) {
    const prev = info.value;
    info.value = next;
    if (prev && prev.queue_version !== next.queue_version) ++queueChange.value;
    const decided = !!prev && prev.decision_id !== next.decision_id;
    if (decided || (prev && prev.pending > next.pending))
      ++submissionChange.value;
    return decided;
  }

  function reset() {
    info.value = undefined;
  }
  return {
    info,
    unreadMessages,
    reviews,
    reviewCount,
    manualCount,
    myReports,
    queueChange,
    submissionChange,
    reviewLink,
    apply,
    reset,
  };
});

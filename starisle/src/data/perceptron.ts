import { computed, ref } from 'vue';
export function usePerceptron() {
  const dark = ref(true);
  const person = ref(true);
  const threshold = ref(1);
  const score = computed(
    () => ((dark.value ? 6 : 0) + (person.value ? 5 : 0)) / 10,
  );
  const lit = computed(() => score.value >= threshold.value);
  return { dark, person, threshold, score, lit };
}

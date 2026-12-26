<script setup lang="ts">
import { t } from '../locales';
import { usePerceptron } from '../data/perceptron';
const { dark, person, threshold, score, lit } = usePerceptron();
</script>
<template>
  <div class="perceptron">
    <div class="spread">
      <strong>{{ t('courseWatch.changeTheInputs') }}</strong>
      <div class="actions">
        <button class="pill" :aria-pressed="dark" :class="{ active: dark }" @click="dark = !dark">
          <Icon name="moon" />{{ t('courseWatch.dark') }}
        </button>
        <button class="pill" :aria-pressed="person" :class="{ active: person }" @click="person = !person">
          <Icon name="user" />{{ t('courseWatch.motion') }}
        </button>
      </div>
    </div>
    <label class="threshold">
      <span>{{ t('courseWatch.threshold') }}</span>
      <input type="range" min="0" max="1.2" step="0.05" v-model.number="threshold" />
      <strong>{{ threshold.toFixed(2) }}</strong>
    </label>
    <div class="row" aria-live="polite">
      <code>{{ dark ? 1 : 0 }} × 0.6 + {{ person ? 1 : 0 }} × 0.5 = {{ score.toFixed(1) }}</code>
      <code>{{ lit ? '≥' : '<' }} {{ threshold.toFixed(2) }}</code>
      <Icon name="arrow-right" /><span class="light" :class="{ on: lit }"
        ><Icon name="lightbulb" />{{ lit ? t('courseWatch.on') : t('courseWatch.off') }}</span
      >
    </div>
  </div>
</template>
<style scoped>
.perceptron {
  background: white;
  border-radius: 14px;
  padding: 22px;
  margin-top: 24px;
}
.perceptron > .row {
  justify-content: center;
  flex-wrap: wrap;
  gap: 18px;
  margin-top: 24px;
}
.light {
  display: flex;
  align-items: center;
  gap: 6px;
  background: #f0f2f4;
  border-radius: 10px;
  padding: 5px 12px;
  transition: background 0.4s;
}
.light.on {
  background: #f2e2cd;
}

.threshold {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) 3em;
  gap: 14px;
  align-items: center;
  font-size: 14px;
  margin: 17px 0 0;
  font-weight: 550;
  font-variant-numeric: tabular-nums;
}
.threshold input {
  accent-color: #385b7c;
  cursor: pointer;
  padding: 0;
  width: 100%;
  height: 28px;
}
.threshold strong {
  color: var(--link);
  text-align: right;
}
.perceptron > .row {
  font-size: 16px;
  gap: 12px;
  margin-top: 16px;
  line-height: 1.7;
}
.light.on > .icon {
  filter: drop-shadow(0 0 5px #dca663);
}
@media (max-width: 570px) {
  .perceptron {
    padding: 17px;
  }
  .perceptron > .row {
    font-size: 14px;
    gap: 10px;
  }
  .perceptron code:first-child {
    flex: 0 0 100%;
    text-align: center;
  }
}
</style>

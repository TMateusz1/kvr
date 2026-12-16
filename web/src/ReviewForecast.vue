<script setup>
import { computed, ref } from 'vue';
import { useStorage } from '@vueuse/core';
import { barHeight, formatDay } from './stats.js';
import { FORECAST_DIRECTIONS, reviewForecast } from './forecast.js';

const props = defineProps({
  cards: { type: Array, required: true },
  nowSeconds: { type: Number, required: true },
  today: { type: Date, required: true },
});

const direction = useStorage('kvr.forecast-direction', 'combined');
if (!FORECAST_DIRECTIONS.some(d => d.value === direction.value)) direction.value = 'combined';
const selected = ref(0);
const dueNow = computed(() => props.cards.reduce((count, c) => {
  if (c.suspended || c.buriedUntil > props.nowSeconds) return count;
  if (direction.value !== 'reverse' && c.due <= props.nowSeconds) count++;
  if (direction.value !== 'forward' && (c.revDue ?? c.due) <= props.nowSeconds) count++;
  return count;
}, 0));
const buckets = computed(() => reviewForecast(props.cards, props.today, direction.value));
const max = computed(() => Math.max(0, ...buckets.value.map((b) => b.count)));
const total = computed(() => buckets.value.reduce((sum, b) => sum + b.count, 0));
const dayLabel = (b) => `${formatDay(b.date)}: ${b.count} reviews due`;
</script>

<template>
  <div id="review-forecast" class="panel">
    <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-chevron"/></svg>Forecast</h2>
    <div class="mb-3 flex flex-wrap items-center gap-3">
      <div class="period-picker inline-flex min-w-0 gap-0.5" role="group" aria-label="Forecast direction">
        <button v-for="d in FORECAST_DIRECTIONS" :key="d.value" type="button" class="period-btn"
                :data-direction="d.value" :aria-pressed="String(direction === d.value)"
                @click="direction = d.value">{{ d.label }}</button>
      </div>
      <p class="source-hint">
        <strong>{{ dueNow }}</strong> due now ·
        <strong id="forecast-total">{{ total }}</strong> in the next 30 days, including overdue reviews.
      </p>
    </div>
    <div class="forecast-chart flex items-stretch gap-[3px]" role="group" aria-label="Reviews due per day over the next 30 days">
      <button v-for="(b, i) in buckets" :key="b.key" type="button" @click="selected = i" @focus="selected = i" :aria-pressed="selected === i"
           class="forecast-col flex min-w-0 flex-1 flex-col items-center gap-1"
           :class="{ 'bar-today': b.today, 'forecast-anchor': b.today || i % 7 === 0 }"
           :aria-label="dayLabel(b)" :title="dayLabel(b)">
        <span class="bar-value">{{ b.count || '' }}</span>
        <span class="bar-track-v flex h-[84px] w-full max-w-[26px] items-end"><span class="bar-fill-v w-full" :style="{ height: barHeight(b.count, max) }"></span></span>
        <span class="bar-label">{{ b.date.getDate() }}</span>
      </button>
    </div>
    <p class="panel-text mt-2" role="status">{{ dayLabel(buckets[selected]) }}</p>
  </div>
</template>

<style scoped>
.forecast-col { border: 0; padding: 0; background: transparent; color: inherit; cursor: pointer; }
.forecast-col[aria-pressed="true"] .bar-track-v { border-color: var(--orange); }
.forecast-chart { container-type: inline-size; }
/* 30 columns get too narrow for printed counts and daily labels; keep the
   space so bars stay aligned and rely on each column's title and aria-label. */
@container (max-width: 560px) {
  .forecast-chart .bar-value { visibility: hidden; }
  .forecast-col:not(.forecast-anchor) .bar-label { visibility: hidden; }
}
</style>

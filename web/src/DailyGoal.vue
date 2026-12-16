<script setup>
import { computed } from 'vue';
import { useNow, useStorage } from '@vueuse/core';
import { startOfDay } from './stats.js';
import { DEFAULT_GOAL, GOAL_OPTIONS, goalProgress, normalizeGoal, reviewsToday } from './dailyGoal.js';

const props = defineProps({
  userId: { type: Number, required: true },
  events: { type: Array, required: true },
});

const stored = useStorage(`kvr.goal.${props.userId}`, DEFAULT_GOAL, undefined, { listenToStorageChanges: false });
const goal = computed({
  get: () => normalizeGoal(stored.value),
  set: (value) => { stored.value = value; },
});

const clock = useNow({ interval: 30000 });
const midnight = computed(() => startOfDay(clock.value).getTime());
const count = computed(() => reviewsToday(props.events, new Date(midnight.value)));
const progress = computed(() => goalProgress(count.value, goal.value));
const fillStyle = computed(() => ({
  width: `${progress.value.pct}%`,
  ...(progress.value.reached ? { background: 'var(--green)' } : {}),
}));

</script>

<template>
  <section id="daily-goal" class="flex flex-wrap items-center gap-x-4 gap-y-2"
           aria-label="Daily review goal">
    <div class="control-field flex items-center gap-2">
      <label for="daily-goal-select">Daily goal</label>
      <select id="daily-goal-select" v-model="goal" autocomplete="off">
        <option v-for="option in GOAL_OPTIONS" :key="option" :value="option">
          {{ option === 0 ? 'Off' : `${option} / day` }}
        </option>
      </select>
    </div>
    <template v-if="progress.enabled">
      <span v-if="progress.reached" id="daily-goal-reached" role="status"
            class="inline-flex items-center gap-1.5 text-sm font-semibold text-green">
        <svg class="icon" aria-hidden="true"><use href="#i-check-circle"/></svg>Goal reached
      </span>
      <span v-else id="daily-goal-count" class="progress-count text-sm font-semibold">
        {{ count }} / {{ goal }} today
      </span>
      <div id="daily-goal-track" class="progress-track min-w-[120px] flex-1" role="progressbar"
           aria-label="Daily review goal" aria-valuemin="0" :aria-valuemax="goal"
           :aria-valuenow="Math.min(count, goal)" :aria-valuetext="`${count} of ${goal} reviews today`">
        <div class="progress-fill" :style="fillStyle"></div>
      </div>
    </template>
  </section>
</template>

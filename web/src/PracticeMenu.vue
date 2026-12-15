<script setup>
import { computed } from 'vue';
import { practicePool } from './practice.js';
import { startOfDay } from './stats.js';
import { fmtDue } from './time.js';

const props = defineProps({
  cards: { type: Array, required: true },
  events: { type: Array, required: true },
  nowSeconds: { type: Number, required: true },
});

const emit = defineEmits(['start']);

const MODES = [
  { mode: 'weak', label: 'Weak cards', hint: 'Most Again or Hard', icon: 'i-stats' },
  { mode: 'mistakes', label: 'Recent mistakes', hint: 'Again or Hard in the last 7 days', icon: 'i-alert' },
  { mode: 'ahead', label: 'Ahead', hint: 'Due in the next 7 days', icon: 'i-clock' },
  { mode: 'random', label: 'Random mix', hint: 'Up to 20 shuffled cards', icon: 'i-cards' },
  { mode: 'reverse', label: 'Reverse', hint: 'Up to 20, flipped direction', icon: 'i-flip' },
  { mode: 'endless', label: 'Endless', hint: 'Any number of cards, stop anytime', icon: 'i-sync', continuous: true },
  { mode: 'all', label: 'All cards', hint: 'The whole deck', icon: 'i-study' },
];

const options = computed(() => MODES.map((m) => {
  if (m.continuous) {
    return {
      ...m,
      badge: '∞',
      voice: 'continuous practice',
      summary: props.cards.length ? 'Continuous practice, one card at a time' : 'No cards to practice yet',
      disabled: props.cards.length === 0,
    };
  }
  const count = practicePool(m.mode, props.cards, props.events, props.nowSeconds).length;
  const phrase = `${count} card${count === 1 ? '' : 's'}`;
  return {
    ...m,
    badge: count,
    voice: phrase,
    summary: count ? `${phrase} available` : 'No cards match right now',
    disabled: count === 0,
  };
}));

const todayStart = computed(() => startOfDay(new Date(props.nowSeconds * 1000)).getTime() / 1000);
const todayScheduled = computed(() => props.events.filter((e) => !e.practice && e.at >= todayStart.value));
const todayCount = computed(() => todayScheduled.value.length);
const todayRecall = computed(() => {
  if (!todayCount.value) return '—';
  const kept = todayScheduled.value.filter((e) => e.rating !== 1).length;
  return `${Math.round((kept / todayCount.value) * 100)}%`;
});
const nextDueText = computed(() => {
  if (!props.cards.length) return '—';
  const soonest = props.cards.reduce((min, c) => Math.min(min, c.due), Infinity);
  if (soonest <= props.nowSeconds) return 'Due now';
  return fmtDue(soonest);
});
</script>

<template>
  <section class="practice-menu" aria-label="Bonus practice">
    <div class="practice-head">
      <h3 class="practice-title">
        <svg class="icon" aria-hidden="true"><use href="#i-study"/></svg>
        Bonus practice
      </h3>
      <p class="practice-note">
        <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
        Ratings count toward your stats. Your review schedule stays untouched.
      </p>
    </div>

    <dl class="practice-facts">
      <div>
        <dt>Next due</dt>
        <dd id="practice-next-due">{{ nextDueText }}</dd>
      </div>
      <div>
        <dt>Today</dt>
        <dd id="practice-today-count">{{ todayCount }} scheduled review{{ todayCount === 1 ? '' : 's' }}</dd>
      </div>
      <div>
        <dt>Recall today</dt>
        <dd id="practice-today-recall">{{ todayRecall }}</dd>
      </div>
    </dl>

    <div class="practice-grid" role="group" aria-label="Practice modes">
      <button v-for="m in options" :key="m.mode" type="button" class="practice-btn"
              :id="m.mode === 'all' ? 'practice-all-btn' : null"
              :data-practice="m.mode" :disabled="m.disabled"
              :title="m.summary"
              :aria-label="`${m.label}, ${m.voice}. ${m.hint}`"
              @click="emit('start', m.mode)">
        <svg class="icon" aria-hidden="true"><use :href="'#' + m.icon"/></svg>
        <span class="practice-name">{{ m.label }}</span>
        <span class="practice-count" aria-hidden="true">{{ m.badge }}</span>
        <span class="practice-hint" aria-hidden="true">{{ m.hint }}</span>
      </button>
    </div>
  </section>
</template>

<style scoped>
.practice-menu {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 20px;
  text-align: left;
  background: var(--obsidian);
  border: 1px solid var(--line);
  border-radius: var(--radius);
}

.practice-head { display: flex; flex-direction: column; gap: 6px; }
.practice-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 0.95rem;
  letter-spacing: -0.01em;
}
.practice-title .icon { color: var(--orange); }
.practice-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin: 0;
  font-size: 0.8rem;
  color: var(--muted);
  line-height: 1.5;
}
.practice-note .icon { width: 15px; height: 15px; color: var(--orange); margin-top: 2px; }

.practice-facts {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 26px;
  margin: 0;
}
.practice-facts div { display: flex; flex-direction: column; gap: 2px; }
.practice-facts dt {
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--faint);
}
.practice-facts dd { margin: 0; font-weight: 700; font-variant-numeric: tabular-nums; }

.practice-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 10px;
}

.practice-btn {
  display: grid;
  grid-template-columns: auto 1fr auto;
  grid-template-areas:
    "icon name count"
    "hint hint hint";
  align-items: center;
  gap: 4px 8px;
  padding: 12px 14px;
  font: inherit;
  color: var(--text);
  text-align: left;
  background: var(--slate);
  border: 1px solid var(--line-strong);
  border-radius: var(--radius);
  cursor: pointer;
  transition: transform 0.15s, border-color 0.15s, background 0.15s;
}
.practice-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  background: var(--slate-2);
  border-color: rgba(255, 133, 51, 0.45);
}
.practice-btn:disabled { opacity: 0.45; cursor: not-allowed; }
.practice-btn .icon { grid-area: icon; width: 16px; height: 16px; color: var(--orange); }
.practice-name { grid-area: name; font-weight: 700; font-size: 0.88rem; }
.practice-count {
  grid-area: count;
  font-size: 0.72rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--orange);
  background: var(--orange-dim);
  border: 1px solid rgba(255, 133, 51, 0.25);
  border-radius: 999px;
  padding: 2px 8px;
}
.practice-hint { grid-area: hint; font-size: 0.72rem; color: var(--faint); line-height: 1.4; }

@media (max-width: 640px) {
  .practice-menu { padding: 16px 14px; }
  .practice-facts { gap: 8px 18px; }
}
</style>

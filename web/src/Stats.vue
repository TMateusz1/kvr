<script setup>
import { computed, inject, onBeforeUnmount, ref, shallowRef, watch } from 'vue';
import AiResponse from './AiResponse.vue';
import { api } from './api';
import WordStats from './WordStats.vue';
import {
  RATINGS, WEEKDAYS, addDays, barHeight, busiestDay, currentStreak, dailyCounts, dailySeries,
  dayKey, difficultCards, forecast, formatDay, heatLevel, heatWeeks, keyToDate,
  maturity, peakIndex, percent, percentPrecise, periodStart, practiceModeRows,
  summarize, topReviewed, wordRows,
} from './stats.js';

const props = defineProps({
  aiEnabled: Boolean,
  deckId: { type: Number, required: true },
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  load: { type: Function, required: true },
});

const emit = defineEmits(['error']);

const PERIOD_KEY = 'kvr.stats-period';
const PERIODS = [
  { value: '7', label: '7 days' },
  { value: '30', label: '30 days' },
  { value: '90', label: '90 days' },
  { value: '365', label: 'Year' },
  { value: 'all', label: 'All time' },
];
const period = ref('30');
try {
  const saved = localStorage.getItem(PERIOD_KEY);
  if (PERIODS.some((p) => p.value === saved)) period.value = saved;
} catch { /* storage unavailable — period stays session-only */ }

function setPeriod(value) {
  period.value = value;
  try {
    localStorage.setItem(PERIOD_KEY, value);
  } catch { /* preferences stay session-only */ }
}

const SOURCE_KEY = 'kvr.stats-source';
const SOURCES = [
  { value: 'scheduled', label: 'Scheduled' },
  { value: 'practice', label: 'Practice' },
];
const source = ref('scheduled');
try {
  const saved = localStorage.getItem(SOURCE_KEY);
  if (SOURCES.some((s) => s.value === saved)) source.value = saved;
} catch { /* storage unavailable — source stays session-only */ }

function setSource(value) {
  source.value = value;
  try {
    localStorage.setItem(SOURCE_KEY, value);
  } catch { /* preferences stay session-only */ }
}

// App keeps the injected history live after every rating; the local snapshot
// only gates loading and covers standalone use without a provider.
const history = inject('history', null);
const fetched = shallowRef(null);
const loading = ref(false);
const loadError = ref('');
const clock = ref(Date.now());

// Only the latest refresh applies, so a stale in-flight response never
// clobbers newer data and tab re-entry is not blocked while loading.
let requestId = 0;
async function refresh() {
  const id = ++requestId;
  loading.value = true;
  clock.value = Date.now();
  try {
    const list = await props.load();
    if (id !== requestId) return;
    fetched.value = Array.isArray(list) ? list : (history ? history.value || [] : []);
    loadError.value = '';
  } catch (e) {
    if (id !== requestId) return;
    if (fetched.value) emit('error', e.message);
    else loadError.value = e.message;
  } finally {
    if (id === requestId) loading.value = false;
  }
}

// The API already returns events in chronological order.
const allEvents = computed(() => (history ? history.value : fetched.value) || []);
const mistakeCount = computed(() => {
  const ids = new Set(props.cards.map(c => c.id));
  const mistakes = new Set();
  for (const event of allEvents.value) {
    if (event.rating <= 2 && ids.has(event.cardId)) mistakes.add(event.cardId);
  }
  return mistakes.size;
});
const sourceEvents = computed(() => allEvents.value.filter(
  (e) => (source.value === 'practice' ? e.practice : !e.practice),
));
const hasSourceEvents = computed(() => sourceEvents.value.length > 0);
const sourceDays = computed(() => dailyCounts(sourceEvents.value));
// The key is a stable primitive, so day-based charts recompute only when the
// local day changes, not on every clock tick.
const todayKey = computed(() => dayKey(new Date(clock.value)));
const today = computed(() => keyToDate(todayKey.value));
const start = computed(() => periodStart(period.value, sourceEvents.value, today.value));
const periodEvents = computed(() => {
  const from = start.value.getTime() / 1000;
  return sourceEvents.value.filter((e) => e.at >= from);
});
const hasPeriodEvents = computed(() => periodEvents.value.length > 0);
const summary = computed(() => summarize(periodEvents.value));
const streak = computed(() => currentStreak(sourceDays.value, today.value));
const todayCount = computed(() => sourceDays.value.get(todayKey.value) || 0);
const avgPerActive = computed(() => (summary.value.activeDays
  ? (summary.value.total / summary.value.activeDays).toFixed(1)
  : '0'));
const periodLabel = computed(() => (period.value === 'all' ? 'all time' : `last ${period.value} days`));
const sourceLabel = computed(() => (source.value === 'practice' ? 'practice' : 'scheduled'));

const emptyTitle = computed(() => {
  if (!allEvents.value.length) return 'No activity yet';
  return source.value === 'practice' ? 'No practice yet' : 'No scheduled reviews';
});
const emptyText = computed(() => {
  if (!allEvents.value.length) {
    return 'Reviews are tracked from this KVR version onward. Rate your first card and the charts will light up.';
  }
  return source.value === 'practice'
    ? 'Practice sessions are tracked separately. Start one from the Study tab and it will appear here.'
    : 'Every tracked review so far was practice. Scheduled reviews appear here after regular study sessions.';
});

// Short periods read better as full-width daily bars; long histories keep the
// compact week-by-week heatmap.
const showTrend = computed(() => period.value === '7' || period.value === '30');
const trend = computed(() => (showTrend.value
  ? dailySeries(start.value, today.value, summary.value.days)
  : []));
const maxTrend = computed(() => Math.max(0, ...trend.value.map((d) => d.count)));
function trendLabel(d, i) {
  if (period.value === '7') return WEEKDAYS[(d.date.getDay() + 6) % 7];
  return d.today || i % 5 === 0 ? String(d.date.getDate()) : '';
}

const heat = computed(() => (showTrend.value
  ? []
  : heatWeeks(start.value, today.value, summary.value.days)));
const heatMax = computed(() => Math.max(0, ...heat.value.flatMap(
  (w) => w.cells.map((c) => (c.inRange ? c.count : 0)),
)));
const heatSummary = computed(() => {
  const best = busiestDay(summary.value.days);
  const parts = [`${summary.value.total} reviews on ${summary.value.activeDays} active days.`];
  if (best) parts.push(`Busiest day: ${formatDay(keyToDate(best.key))} with ${best.count} reviews.`);
  return parts.join(' ');
});

const selectedDay = ref('');
const selectedCell = computed(() => {
  const key = selectedDay.value || todayKey.value;
  return { date: keyToDate(key), count: summary.value.days.get(key) || 0 };
});
watch([period, todayKey, source], () => { selectedDay.value = ''; });

function moveDay(event, date) {
  const step = { ArrowLeft: -7, ArrowRight: 7, ArrowUp: -1, ArrowDown: 1 }[event.key];
  if (!step) return;
  event.preventDefault();
  const key = dayKey(addDays(date, step));
  event.currentTarget.closest('.heat-grid').querySelector(`[data-day="${key}"]`)?.focus();
}

function cellLabel(cell) {
  const when = formatDay(cell.date);
  return cell.count
    ? `${cell.count} review${cell.count === 1 ? '' : 's'} on ${when}`
    : `No reviews on ${when}`;
}

const ratingRows = computed(() => RATINGS.map((r) => ({
  ...r,
  count: summary.value.ratings[r.value],
  pct: percentPrecise(summary.value.ratings[r.value], summary.value.total),
})));
const modeRows = computed(() => practiceModeRows(periodEvents.value));

const weekdayPeak = computed(() => peakIndex(summary.value.weekdays));
const hourPeak = computed(() => peakIndex(summary.value.hours));
const maxWeekday = computed(() => Math.max(...summary.value.weekdays));
const maxHour = computed(() => Math.max(...summary.value.hours));
const hourLabel = (h) => `${String(h).padStart(2, '0')}:00`;

const difficult = computed(() => difficultCards(periodEvents.value, props.cards));

const WORDS_PAGE_SIZE = 8;
const wordQuery = ref('');
const wordPage = ref(0);
const words = computed(() => wordRows(periodEvents.value, props.cards));
const filteredWords = computed(() => {
  const q = wordQuery.value.trim().toLowerCase();
  return q ? words.value.filter((w) => w.term.toLowerCase().includes(q)) : words.value;
});
const wordPageCount = computed(() => Math.max(1, Math.ceil(filteredWords.value.length / WORDS_PAGE_SIZE)));
const safeWordPage = computed(() => Math.min(wordPage.value, wordPageCount.value - 1));
const pageWords = computed(() => filteredWords.value.slice(
  safeWordPage.value * WORDS_PAGE_SIZE,
  (safeWordPage.value + 1) * WORDS_PAGE_SIZE,
));
const wordRange = computed(() => {
  const n = filteredWords.value.length;
  if (!n) return '0 cards';
  const from = safeWordPage.value * WORDS_PAGE_SIZE + 1;
  return `${from}–${Math.min(n, from + WORDS_PAGE_SIZE - 1)} of ${n}`;
});
watch([wordQuery, source, period], () => { wordPage.value = 0; });

const deck = computed(() => maturity(props.cards));
const MATURITY = [
  { key: 'fresh', label: 'New', hint: 'no reviews yet' },
  { key: 'learning', label: 'Learning', hint: 'interval under 7 days' },
  { key: 'young', label: 'Young', hint: 'interval 7–20 days' },
  { key: 'mature', label: 'Mature', hint: 'interval 21 days or more' },
];
const maturityRows = computed(() => MATURITY.map((m) => ({
  ...m,
  count: deck.value.buckets[m.key],
  pct: percent(deck.value.buckets[m.key], props.cards.length),
})));

const due = computed(() => forecast(props.cards, today.value));
const dueNow = computed(() => props.cards.filter((c) => c.due <= clock.value / 1000).length);
const maxDue = computed(() => Math.max(...due.value.map((b) => b.count)));
const top = computed(() => topReviewed(props.cards));

let timer = null;
function stopClock() {
  if (timer !== null) {
    clearInterval(timer);
    timer = null;
  }
}

watch(() => props.active, (active) => {
  stopClock();
  if (!active) return;
  refresh();
  timer = setInterval(() => { clock.value = Date.now(); }, 30000);
}, { immediate: true });

onBeforeUnmount(stopClock);
</script>

<template>
  <section id="view-stats" class="min-h-[calc(100vh_-_56px)]" aria-label="Stats" :hidden="!active">
    <div class="mx-auto max-w-[860px] px-5 pb-20 pt-5">
      <div v-if="aiEnabled && active" class="panel mb-5 flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-[min(100%,260px)] flex-1">
          <h2 class="m-0 text-base">Mistake patterns</h2>
          <p class="mb-0 mt-1 text-sm leading-relaxed text-muted">
            <template v-if="mistakeCount">
              Find patterns in this deck’s scheduled reviews and practice across all time.
              <template v-if="mistakeCount > 100">
                Of {{ mistakeCount }} cards rated Again or Hard, the summary covers the 100 with the most such ratings.
              </template>
              <template v-else>
                Includes {{ mistakeCount }} {{ mistakeCount === 1 ? 'card' : 'cards' }} rated Again or Hard.
              </template>
            </template>
            <template v-else>Rate a card Again or Hard to unlock an all-time summary.</template>
          </p>
        </div>
        <AiResponse v-if="mistakeCount" id="ai-summary" :request="signal => api.summary(deckId, signal)">
          Summarize mistakes
        </AiResponse>
      </div>
      <div class="stats-toolbar mb-3 flex flex-wrap items-center justify-between gap-3">
        <div id="stats-period" class="period-picker inline-flex flex-wrap min-w-0 gap-0.5" role="group" aria-label="Stats period">
          <button v-for="p in PERIODS" :key="p.value" type="button" class="period-btn"
                  :data-period="p.value" :aria-pressed="String(period === p.value)"
                  @click="setPeriod(p.value)">{{ p.label }}</button>
        </div>
        <button type="button" id="stats-refresh" class="icon-btn" aria-label="Refresh stats"
                :disabled="loading" @click="refresh">
          <svg class="icon" :class="{ spinning: loading }" aria-hidden="true"><use href="#i-sync"/></svg>
        </button>
      </div>
      <div class="mb-5 flex flex-wrap items-center gap-3">
        <div id="stats-source" class="period-picker inline-flex min-w-0 gap-0.5" role="group" aria-label="Stats source">
          <button v-for="s in SOURCES" :key="s.value" type="button" class="period-btn"
                  :data-source="s.value" :aria-pressed="String(source === s.value)"
                  @click="setSource(s.value)">{{ s.label }}</button>
        </div>
        <p class="source-hint">
          {{ source === 'practice'
            ? 'Practice sessions leave the schedule untouched.'
            : 'Scheduled reviews drive the deck schedule.' }}
        </p>
      </div>

      <div v-if="loadError" class="state-panel flex flex-col items-center gap-3.5 text-center">
        <svg class="state-icon" aria-hidden="true"><use href="#i-alert"/></svg>
        <h2>Stats unavailable</h2>
        <p>{{ loadError }}</p>
        <div class="mt-1.5 flex flex-wrap justify-center gap-2.5">
          <button type="button" id="stats-retry-btn" class="btn btn-primary" @click="refresh">
            <svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg><span>Retry</span>
          </button>
        </div>
      </div>
      <div v-else-if="!fetched" class="state-panel flex flex-col items-center gap-3.5 text-center" role="status">
        <p>Loading stats…</p>
      </div>
      <div v-else-if="!allEvents.length && cards.length === 0" class="state-panel flex flex-col items-center gap-3.5 text-center">
        <svg class="state-icon" aria-hidden="true"><use href="#i-stats"/></svg>
        <h2>Nothing to chart yet</h2>
        <p>Add cards and review them — your activity will appear here.</p>
      </div>

      <div v-else class="stats-grid grid grid-cols-[repeat(2,minmax(0,1fr))] items-start gap-4">
        <div v-if="!hasSourceEvents" class="state-panel col-span-full flex flex-col items-center gap-3.5 text-center">
          <svg class="state-icon" aria-hidden="true"><use href="#i-stats"/></svg>
          <h2>{{ emptyTitle }}</h2>
          <p>{{ emptyText }}</p>
        </div>

        <div v-if="hasSourceEvents" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5">
            <svg class="icon" aria-hidden="true"><use href="#i-stats"/></svg>Overview
            <span class="title-tag">{{ sourceLabel }}</span>
          </h2>
          <div class="stat-grid kpi-grid grid grid-cols-4 gap-2.5">
            <div class="stat-cell flex flex-col gap-0.5">
              <span id="stat-reviews" class="stat-value">{{ summary.total }}</span>
              <span class="stat-name">Reviews</span>
              <span class="stat-hint">{{ periodLabel }}</span>
            </div>
            <div class="stat-cell flex flex-col gap-0.5">
              <span id="stat-recall" class="stat-value">{{ summary.total ? summary.recall + '%' : '—' }}</span>
              <span class="stat-name">Recall</span>
              <span class="stat-hint">not Again</span>
            </div>
            <div class="stat-cell flex flex-col gap-0.5">
              <span id="stat-today" class="stat-value">{{ todayCount }}</span>
              <span class="stat-name">Today</span>
              <span class="stat-hint">reviews so far</span>
            </div>
            <div class="stat-cell flex flex-col gap-0.5">
              <span id="stat-streak" class="stat-value">{{ streak }}</span>
              <span class="stat-name">Current streak</span>
              <span class="stat-hint">days in a row</span>
            </div>
          </div>
          <div class="sub-grid mt-2.5 grid grid-cols-4 gap-2.5">
            <div class="sub-cell flex flex-col gap-0.5" title="Longest run of active days in this period">
              <span id="stat-best" class="sub-value">{{ summary.best }}</span>
              <span class="sub-name">Best streak</span>
            </div>
            <div class="sub-cell flex flex-col gap-0.5" title="Days with at least one review in this period">
              <span id="stat-active-days" class="sub-value">{{ summary.activeDays }}</span>
              <span class="sub-name">Active days</span>
            </div>
            <div class="sub-cell flex flex-col gap-0.5" title="Unique cards reviewed in this period">
              <span id="stat-unique" class="sub-value">{{ summary.uniqueCards }}</span>
              <span class="sub-name">Cards reviewed</span>
            </div>
            <div class="sub-cell flex flex-col gap-0.5" title="Reviews per active day in this period">
              <span id="stat-avg" class="sub-value">{{ avgPerActive }}</span>
              <span class="sub-name">Daily average</span>
            </div>
          </div>
        </div>

        <div v-if="hasSourceEvents && !hasPeriodEvents" class="panel col-span-full">
          <p class="chart-empty">No {{ sourceLabel }} reviews in the {{ periodLabel }}.</p>
        </div>

        <div v-if="hasPeriodEvents || period === '365'" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5">
            <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>Daily activity
            <span class="title-tag">{{ sourceLabel }}</span>
          </h2>
          <p class="sr-only">{{ heatSummary }}</p>
          <div v-if="showTrend" class="trend-chart flex items-stretch gap-[3px]" :class="{ 'trend-short': period === '7' }"
               role="group" aria-label="Reviews per day">
            <div v-for="(d, i) in trend" :key="d.key" class="flex min-w-0 flex-1 flex-col items-center gap-1" :class="{ 'bar-today': d.today }"
                 role="img" :aria-label="`${formatDay(d.date)}: ${d.count} reviews`"
                 :title="`${formatDay(d.date)}: ${d.count} reviews`">
              <span class="bar-value">{{ d.count || '' }}</span>
              <span class="bar-track-v flex h-[84px] w-full max-w-[26px] items-end"><span class="bar-fill-v w-full" :style="{ height: barHeight(d.count, maxTrend) }"></span></span>
              <span class="bar-label">{{ trendLabel(d, i) }}</span>
            </div>
          </div>
          <div v-else class="heatmap" role="group" aria-label="Reviews per day">
            <div class="heat-months" aria-hidden="true">
              <span v-for="w in heat" :key="w.key" class="heat-month">{{ w.label }}</span>
            </div>
            <div class="heat-body">
              <div class="heat-days" aria-hidden="true">
                <span>Mon</span><span></span><span>Wed</span><span></span><span>Fri</span><span></span><span>Sun</span>
              </div>
              <div class="heat-grid">
                <template v-for="w in heat" :key="w.key">
                  <template v-for="c in w.cells" :key="c.key">
                    <button v-if="c.inRange" type="button" class="heat-cell"
                            :class="'heat-' + heatLevel(c.count, heatMax)" :data-day="c.key"
                            :tabindex="c.key === (selectedDay || todayKey) ? 0 : -1"
                            :aria-label="cellLabel(c)" :title="cellLabel(c)"
                            @focus="selectedDay = c.key" @click="selectedDay = c.key"
                            @keydown="moveDay($event, c.date)"></button>
                    <span v-else></span>
                  </template>
                </template>
              </div>
            </div>
          </div>
          <p v-if="!showTrend" class="panel-text mt-2" role="status">{{ cellLabel(selectedCell) }}</p>
          <div class="heat-footer mt-3 flex flex-wrap items-center justify-between gap-3">
            <p class="panel-note flex items-start gap-2">
              <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
              Activity is tracked from this KVR version onward. Earlier reviews are not included.
            </p>
            <div v-if="!showTrend" class="heat-legend flex items-center gap-1" aria-hidden="true">
              Less
              <span class="heat-cell heat-0"></span><span class="heat-cell heat-1"></span>
              <span class="heat-cell heat-2"></span><span class="heat-cell heat-3"></span>
              <span class="heat-cell heat-4"></span>
              More
            </div>
          </div>
        </div>

        <div v-if="hasPeriodEvents" class="panel">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-check-circle"/></svg>Ratings</h2>
          <ul class="flex list-none flex-col gap-2.5 p-0 m-0">
            <li v-for="r in ratingRows" :key="r.value" class="bar-row flex items-center gap-2.5">
              <span class="bar-name w-16 flex-none" :class="'tone-' + r.tone">{{ r.name }}</span>
              <span class="bar-track flex-1" aria-hidden="true">
                <span class="bar-fill block h-full" :class="'fill-' + r.tone" :style="{ width: r.pct + '%' }"></span>
              </span>
              <span class="bar-num">{{ r.count }}</span>
              <span class="bar-pct">{{ r.pct }}%</span>
            </li>
          </ul>
          <p class="panel-note flex items-start gap-2">
            <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
            Recall counts Hard, Good and Easy as remembered.
          </p>
        </div>

        <div v-if="hasPeriodEvents" class="panel">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg>Difficult cards</h2>
          <p class="panel-text">Highest Again share in this period, at least two tracked reviews.</p>
          <ul v-if="difficult.length" class="stat-list flex list-none flex-col gap-2 p-0 m-0">
            <li v-for="d in difficult" :key="d.id">
              <span class="stat-list-term" :class="{ 'is-deleted': d.deleted }"><WordStats :card-id="d.id">{{ d.term }}</WordStats></span>
              <span class="badge badge-again">{{ d.again }}/{{ d.total }} Again · {{ d.pct }}%</span>
            </li>
          </ul>
          <p v-else class="chart-empty">Nothing stands out in this period.</p>
        </div>

        <div v-if="hasPeriodEvents && source === 'practice'" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-study"/></svg>Practice modes</h2>
          <div class="grid grid-cols-[repeat(auto-fit,minmax(128px,1fr))] gap-2.5">
            <div v-for="m in modeRows" :key="m.value" class="mode-cell flex flex-col gap-0.5">
              <span class="mode-value">{{ m.count }}</span>
              <span class="mode-name">{{ m.label }}</span>
              <span class="mode-pct">{{ m.pct }}%</span>
            </div>
          </div>
          <p class="panel-note flex items-start gap-2">
            <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
            Practice reviews are recorded separately and never change the deck schedule.
          </p>
        </div>

        <div v-if="hasPeriodEvents" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>Study habits</h2>
          <div class="habits-grid grid grid-cols-[repeat(2,minmax(0,1fr))] gap-5">
            <figure class="mini-chart m-0 flex min-w-0 flex-col gap-2.5">
              <figcaption>
                By weekday
                <span v-if="weekdayPeak >= 0" class="chart-peak">· most on {{ WEEKDAYS[weekdayPeak] }}</span>
              </figcaption>
              <div class="flex items-stretch gap-[3px]" role="group" aria-label="Reviews by weekday">
                <div v-for="(n, i) in summary.weekdays" :key="i" class="flex min-w-0 flex-1 flex-col items-center gap-1" role="img"
                     :aria-label="`${WEEKDAYS[i]}: ${n} reviews`" :title="`${WEEKDAYS[i]}: ${n} reviews`">
                  <span class="bar-value">{{ n || '' }}</span>
                  <span class="bar-track-v flex h-[84px] w-full max-w-[26px] items-end"><span class="bar-fill-v w-full" :style="{ height: barHeight(n, maxWeekday) }"></span></span>
                  <span class="bar-label">{{ WEEKDAYS[i] }}</span>
                </div>
              </div>
            </figure>
            <figure class="mini-chart m-0 flex min-w-0 flex-col gap-2.5">
              <figcaption>
                By hour
                <span v-if="hourPeak >= 0" class="chart-peak">· peak around {{ hourLabel(hourPeak) }}</span>
              </figcaption>
              <div class="flex items-stretch gap-[3px]" role="group" aria-label="Reviews by hour of day">
                <div v-for="(n, i) in summary.hours" :key="i" class="flex min-w-0 flex-1 flex-col items-center gap-1" role="img"
                     :aria-label="`${hourLabel(i)}: ${n} reviews`" :title="`${hourLabel(i)}: ${n} reviews`">
                  <span class="bar-value">{{ n || '' }}</span>
                  <span class="bar-track-v flex h-[84px] w-full max-w-[26px] items-end"><span class="bar-fill-v w-full" :style="{ height: barHeight(n, maxHour) }"></span></span>
                  <span class="bar-label">{{ i % 6 === 0 ? hourLabel(i).slice(0, 2) : '' }}</span>
                </div>
              </div>
            </figure>
          </div>
        </div>

        <div v-if="hasPeriodEvents" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5">
            <svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg>Card breakdown
            <span class="title-tag">{{ periodLabel }}</span>
          </h2>
          <p class="panel-text">Rating counts and shares for {{ sourceLabel }} reviews, {{ periodLabel }}.</p>
          <div class="mb-3 flex items-center gap-3">
            <div class="search-box flex h-[38px] min-w-0 flex-1 items-center gap-2.5">
              <svg class="icon" aria-hidden="true"><use href="#i-search"/></svg>
              <input id="stats-word-search" v-model="wordQuery" type="search" class="h-full min-w-0 flex-1"
                     placeholder="Search keys…" aria-label="Search keys">
            </div>
            <span class="words-count">{{ wordRange }}</span>
          </div>
          <div v-if="pageWords.length" class="word-table-wrap">
            <table class="word-table">
              <thead>
                <tr>
                  <th scope="col" class="word-col">Key</th>
                  <th scope="col" class="num-cell">Reviews</th>
                  <th v-for="r in RATINGS" :key="r.value" scope="col"
                      class="num-cell" :class="'tone-' + r.tone">{{ r.name }}</th>
                  <th scope="col" class="num-cell">Recall</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="w in pageWords" :key="w.id">
                  <td class="word-col">
                    <span class="stat-list-term" :class="{ 'is-deleted': w.deleted }"><WordStats :card-id="w.id">{{ w.term }}</WordStats></span>
                  </td>
                  <td class="num-cell"><span class="cell-count">{{ w.total }}</span></td>
                  <td v-for="r in RATINGS" :key="r.value" class="num-cell">
                    <span class="cell-count">{{ w.ratings[r.value] }}</span>
                    <span class="cell-pct">{{ w.shares[r.value] }}%</span>
                  </td>
                  <td class="num-cell"><span class="cell-count">{{ w.recall }}%</span></td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="chart-empty">No keys match “{{ wordQuery }}”.</p>
          <div v-if="filteredWords.length > WORDS_PAGE_SIZE" class="mt-3 flex items-center justify-center gap-3.5">
            <button type="button" id="stats-words-prev" class="icon-btn" aria-label="Previous page"
                    :disabled="safeWordPage === 0" @click="wordPage = safeWordPage - 1">
              <svg class="icon icon-flip" aria-hidden="true"><use href="#i-chevron"/></svg>
            </button>
            <span class="pager-info">Page {{ safeWordPage + 1 }} of {{ wordPageCount }}</span>
            <button type="button" id="stats-words-next" class="icon-btn" aria-label="Next page"
                    :disabled="safeWordPage >= wordPageCount - 1" @click="wordPage = safeWordPage + 1">
              <svg class="icon" aria-hidden="true"><use href="#i-chevron"/></svg>
            </button>
          </div>
        </div>

        <div v-if="cards.length" class="stats-section col-span-full mt-2 flex flex-col gap-1">
          <h2 class="m-0 flex items-center gap-2"><svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg>Deck &amp; schedule</h2>
          <p>Driven by scheduled reviews only. Practice never changes due dates or intervals.</p>
        </div>

        <div v-if="cards.length" class="panel">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-chevron"/></svg>Forecast</h2>
          <p class="panel-text"><strong>{{ dueNow }}</strong> due now · next 14 days, overdue counted today.</p>
          <div class="flex items-stretch gap-[3px]" role="group" aria-label="Cards due per day over the next 14 days">
            <div v-for="b in due" :key="b.key" class="flex min-w-0 flex-1 flex-col items-center gap-1" :class="{ 'bar-today': b.today }" role="img"
                 :aria-label="`${formatDay(b.date)}: ${b.count} cards due`" :title="`${formatDay(b.date)}: ${b.count} cards due`">
              <span class="bar-value">{{ b.count || '' }}</span>
              <span class="bar-track-v flex h-[84px] w-full max-w-[26px] items-end"><span class="bar-fill-v w-full" :style="{ height: barHeight(b.count, maxDue) }"></span></span>
              <span class="bar-label">{{ b.date.getDate() }}</span>
            </div>
          </div>
        </div>

        <div v-if="cards.length" class="panel">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg>Deck maturity</h2>
          <ul class="flex list-none flex-col gap-2.5 p-0 m-0">
            <li v-for="m in maturityRows" :key="m.key" class="bar-row flex items-center gap-2.5">
              <span class="bar-name w-16 flex-none" :title="m.hint">{{ m.label }}</span>
              <span class="bar-track flex-1" aria-hidden="true">
                <span class="bar-fill fill-maturity block h-full" :style="{ width: m.pct + '%' }"></span>
              </span>
              <span class="bar-num">{{ m.count }}</span>
              <span class="bar-pct">{{ m.pct }}%</span>
            </li>
          </ul>
          <dl class="deck-facts mt-4 flex flex-wrap gap-x-[22px] gap-y-2.5">
            <div class="flex flex-col gap-0.5"><dt>Avg interval</dt><dd id="deck-interval">{{ deck.avgInterval }}</dd></div>
            <div class="flex flex-col gap-0.5"><dt>Avg ease</dt><dd id="deck-ease">{{ deck.avgEase }}</dd></div>
            <div class="flex flex-col gap-0.5"><dt>Lifetime reviews</dt><dd id="deck-lifetime">{{ deck.lifetime }}</dd></div>
          </dl>
        </div>

        <div v-if="top.length" class="panel col-span-full">
          <h2 class="panel-title flex items-center gap-2.5"><svg class="icon" aria-hidden="true"><use href="#i-study"/></svg>Most reviewed</h2>
          <p class="panel-text">Lifetime scheduled reviews stored on each card.</p>
          <ul class="top-pills m-0 flex list-none flex-wrap gap-2 p-0">
            <li v-for="c in top" :key="c.id" class="inline-flex max-w-full items-center gap-2">
              <span class="stat-list-term"><WordStats :card-id="c.id">{{ c.term }}</WordStats></span>
              <span class="badge">{{ c.reviews }}×</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </section>
</template>

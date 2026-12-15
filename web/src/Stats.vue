<script setup>
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue';
import {
  RATINGS, WEEKDAYS, barHeight, busiestDay, currentStreak, dailyCounts, dayKey,
  difficultCards, forecast, formatDay, heatLevel, heatWeeks, keyToDate, maturity,
  peakIndex, percent, periodStart, summarize, topReviewed,
} from './stats.js';

const props = defineProps({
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

const events = shallowRef(null);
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
    events.value = Array.isArray(list) ? list : [];
    loadError.value = '';
  } catch (e) {
    if (id !== requestId) return;
    if (events.value) emit('error', e.message);
    else loadError.value = e.message;
  } finally {
    if (id === requestId) loading.value = false;
  }
}

// The API already returns events in chronological order.
const allEvents = computed(() => events.value || []);
const hasEvents = computed(() => allEvents.value.length > 0);
const allDays = computed(() => dailyCounts(allEvents.value));
// The key is a stable primitive, so day-based charts recompute only when the
// local day changes, not on every clock tick.
const todayKey = computed(() => dayKey(new Date(clock.value)));
const today = computed(() => keyToDate(todayKey.value));
const start = computed(() => periodStart(period.value, allEvents.value, today.value));
const periodEvents = computed(() => {
  const from = start.value.getTime() / 1000;
  return allEvents.value.filter((e) => e.at >= from);
});
const summary = computed(() => summarize(periodEvents.value));
const streak = computed(() => currentStreak(allDays.value, today.value));
const todayCount = computed(() => allDays.value.get(todayKey.value) || 0);
const avgPerActive = computed(() => (summary.value.activeDays
  ? (summary.value.total / summary.value.activeDays).toFixed(1)
  : '0'));
const periodLabel = computed(() => (period.value === 'all' ? 'all time' : `last ${period.value} days`));

const heat = computed(() => heatWeeks(start.value, today.value, summary.value.days));
const heatMax = computed(() => Math.max(0, ...heat.value.flatMap(
  (w) => w.cells.map((c) => (c.inRange ? c.count : 0)),
)));
const heatSummary = computed(() => {
  const best = busiestDay(summary.value.days);
  const parts = [`${summary.value.total} reviews on ${summary.value.activeDays} active days.`];
  if (best) parts.push(`Busiest day: ${formatDay(keyToDate(best.key))} with ${best.count} reviews.`);
  return parts.join(' ');
});

function cellLabel(cell) {
  const when = formatDay(cell.date);
  return cell.count
    ? `${cell.count} review${cell.count === 1 ? '' : 's'} on ${when}`
    : `No reviews on ${when}`;
}

const ratingRows = computed(() => RATINGS.map((r) => ({
  ...r,
  count: summary.value.ratings[r.value],
  pct: percent(summary.value.ratings[r.value], summary.value.total),
})));

const weekdayPeak = computed(() => peakIndex(summary.value.weekdays));
const hourPeak = computed(() => peakIndex(summary.value.hours));
const maxWeekday = computed(() => Math.max(...summary.value.weekdays));
const maxHour = computed(() => Math.max(...summary.value.hours));
const hourLabel = (h) => `${String(h).padStart(2, '0')}:00`;

const difficult = computed(() => difficultCards(periodEvents.value, props.cards));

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
  <section id="view-stats" class="view" aria-label="Stats" :hidden="!active">
    <div class="page-column">
      <div class="stats-toolbar">
        <div id="stats-period" class="period-picker" role="group" aria-label="Stats period">
          <button v-for="p in PERIODS" :key="p.value" type="button" class="period-btn"
                  :data-period="p.value" :aria-pressed="String(period === p.value)"
                  @click="setPeriod(p.value)">{{ p.label }}</button>
        </div>
        <button type="button" id="stats-refresh" class="icon-btn" aria-label="Refresh stats"
                :disabled="loading" @click="refresh">
          <svg class="icon" :class="{ spinning: loading }" aria-hidden="true"><use href="#i-sync"/></svg>
        </button>
      </div>

      <div v-if="loadError" class="state-panel">
        <svg class="state-icon" aria-hidden="true"><use href="#i-alert"/></svg>
        <h2>Stats unavailable</h2>
        <p>{{ loadError }}</p>
        <div class="state-actions">
          <button type="button" id="stats-retry-btn" class="btn btn-primary" @click="refresh">
            <svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg><span>Retry</span>
          </button>
        </div>
      </div>
      <div v-else-if="!events" class="state-panel" role="status">
        <p>Loading stats…</p>
      </div>
      <div v-else-if="!hasEvents && cards.length === 0" class="state-panel">
        <svg class="state-icon" aria-hidden="true"><use href="#i-stats"/></svg>
        <h2>Nothing to chart yet</h2>
        <p>Add cards and review them — your activity will appear here.</p>
      </div>

      <div v-else class="stats-grid">
        <div v-if="!hasEvents" class="state-panel panel-wide">
          <svg class="state-icon" aria-hidden="true"><use href="#i-stats"/></svg>
          <h2>No activity yet</h2>
          <p>Reviews are tracked from this KVR version onward. Rate your first card and the charts will light up.</p>
        </div>

        <div v-if="hasEvents" class="panel panel-wide">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-stats"/></svg>Overview</h2>
          <div class="stat-grid">
            <div class="stat-cell">
              <span id="stat-reviews" class="stat-value">{{ summary.total }}</span>
              <span class="stat-name">Reviews</span>
              <span class="stat-hint">{{ periodLabel }}</span>
            </div>
            <div class="stat-cell">
              <span id="stat-recall" class="stat-value">{{ summary.total ? summary.recall + '%' : '—' }}</span>
              <span class="stat-name">Recall</span>
              <span class="stat-hint">not Again</span>
            </div>
            <div class="stat-cell">
              <span id="stat-today" class="stat-value">{{ todayCount }}</span>
              <span class="stat-name">Today</span>
              <span class="stat-hint">reviews so far</span>
            </div>
            <div class="stat-cell">
              <span id="stat-streak" class="stat-value">{{ streak }}</span>
              <span class="stat-name">Current streak</span>
              <span class="stat-hint">days in a row</span>
            </div>
            <div class="stat-cell">
              <span id="stat-best" class="stat-value">{{ summary.best }}</span>
              <span class="stat-name">Best streak</span>
              <span class="stat-hint">in this period</span>
            </div>
            <div class="stat-cell">
              <span id="stat-active-days" class="stat-value">{{ summary.activeDays }}</span>
              <span class="stat-name">Active days</span>
              <span class="stat-hint">with reviews</span>
            </div>
            <div class="stat-cell">
              <span id="stat-unique" class="stat-value">{{ summary.uniqueCards }}</span>
              <span class="stat-name">Cards reviewed</span>
              <span class="stat-hint">unique in period</span>
            </div>
            <div class="stat-cell">
              <span id="stat-avg" class="stat-value">{{ avgPerActive }}</span>
              <span class="stat-name">Daily average</span>
              <span class="stat-hint">per active day</span>
            </div>
          </div>
        </div>

        <div v-if="hasEvents" class="panel panel-wide">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>Daily activity</h2>
          <p class="sr-only">{{ heatSummary }}</p>
          <div class="heatmap" role="group" aria-label="Reviews per day">
            <div class="heat-months" aria-hidden="true">
              <span v-for="w in heat" :key="w.key" class="heat-month">{{ w.label }}</span>
            </div>
            <div class="heat-body">
              <div class="heat-days" aria-hidden="true">
                <span>Mon</span><span></span><span>Wed</span><span></span><span>Fri</span><span></span><span>Sun</span>
              </div>
              <div class="heat-grid">
                <template v-for="w in heat" :key="w.key">
                  <span v-for="c in w.cells" :key="c.key" class="heat-cell"
                        :class="'heat-' + heatLevel(c.inRange ? c.count : 0, heatMax)"
                        :style="{ visibility: c.inRange ? 'visible' : 'hidden' }"
                        role="img" :aria-label="cellLabel(c)" :title="cellLabel(c)"></span>
                </template>
              </div>
            </div>
          </div>
          <div class="heat-footer">
            <p class="panel-note">
              <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
              Activity is tracked from this KVR version onward. Earlier reviews are not included.
            </p>
            <div class="heat-legend" aria-hidden="true">
              Less
              <span class="heat-cell heat-0"></span><span class="heat-cell heat-1"></span>
              <span class="heat-cell heat-2"></span><span class="heat-cell heat-3"></span>
              <span class="heat-cell heat-4"></span>
              More
            </div>
          </div>
        </div>

        <div v-if="hasEvents" class="panel">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-check-circle"/></svg>Ratings</h2>
          <ul class="bar-rows">
            <li v-for="r in ratingRows" :key="r.value" class="bar-row">
              <span class="bar-name" :class="'tone-' + r.tone">{{ r.name }}</span>
              <span class="bar-track" aria-hidden="true">
                <span class="bar-fill" :class="'fill-' + r.tone" :style="{ width: r.pct + '%' }"></span>
              </span>
              <span class="bar-num">{{ r.count }}</span>
              <span class="bar-pct">{{ r.pct }}%</span>
            </li>
          </ul>
          <p class="panel-note">
            <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>
            Recall counts Hard, Good and Easy as remembered.
          </p>
        </div>

        <div v-if="hasEvents" class="panel">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg>Difficult cards</h2>
          <p class="panel-text">Highest Again share in this period, at least two tracked reviews.</p>
          <ul v-if="difficult.length" class="stat-list">
            <li v-for="d in difficult" :key="d.id">
              <span class="stat-list-term" :class="{ 'is-deleted': d.deleted }" :title="d.term">{{ d.term }}</span>
              <span class="badge badge-again">{{ d.again }}/{{ d.total }} Again · {{ d.pct }}%</span>
            </li>
          </ul>
          <p v-else class="chart-empty">Nothing stands out in this period.</p>
        </div>

        <div v-if="hasEvents" class="panel panel-wide">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>Study habits</h2>
          <div class="habits-grid">
            <figure class="mini-chart">
              <figcaption>
                By weekday
                <span v-if="weekdayPeak >= 0" class="chart-peak">· most on {{ WEEKDAYS[weekdayPeak] }}</span>
              </figcaption>
              <div class="bar-chart" role="group" aria-label="Reviews by weekday">
                <div v-for="(n, i) in summary.weekdays" :key="i" class="bar-col" role="img"
                     :aria-label="`${WEEKDAYS[i]}: ${n} reviews`" :title="`${WEEKDAYS[i]}: ${n} reviews`">
                  <span class="bar-value">{{ n || '' }}</span>
                  <span class="bar-track-v"><span class="bar-fill-v" :style="{ height: barHeight(n, maxWeekday) }"></span></span>
                  <span class="bar-label">{{ WEEKDAYS[i] }}</span>
                </div>
              </div>
            </figure>
            <figure class="mini-chart">
              <figcaption>
                By hour
                <span v-if="hourPeak >= 0" class="chart-peak">· peak around {{ hourLabel(hourPeak) }}</span>
              </figcaption>
              <div class="bar-chart" role="group" aria-label="Reviews by hour of day">
                <div v-for="(n, i) in summary.hours" :key="i" class="bar-col" role="img"
                     :aria-label="`${hourLabel(i)}: ${n} reviews`" :title="`${hourLabel(i)}: ${n} reviews`">
                  <span class="bar-value">{{ n || '' }}</span>
                  <span class="bar-track-v"><span class="bar-fill-v" :style="{ height: barHeight(n, maxHour) }"></span></span>
                  <span class="bar-label">{{ i % 6 === 0 ? hourLabel(i).slice(0, 2) : '' }}</span>
                </div>
              </div>
            </figure>
          </div>
        </div>

        <div v-if="cards.length" class="panel">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-chevron"/></svg>Forecast</h2>
          <p class="panel-text"><strong>{{ dueNow }}</strong> due now · next 14 days, overdue counted today.</p>
          <div class="bar-chart" role="group" aria-label="Cards due per day over the next 14 days">
            <div v-for="b in due" :key="b.key" class="bar-col" :class="{ 'bar-today': b.today }" role="img"
                 :aria-label="`${formatDay(b.date)}: ${b.count} cards due`" :title="`${formatDay(b.date)}: ${b.count} cards due`">
              <span class="bar-value">{{ b.count || '' }}</span>
              <span class="bar-track-v"><span class="bar-fill-v" :style="{ height: barHeight(b.count, maxDue) }"></span></span>
              <span class="bar-label">{{ b.date.getDate() }}</span>
            </div>
          </div>
        </div>

        <div v-if="cards.length" class="panel">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg>Deck maturity</h2>
          <ul class="bar-rows">
            <li v-for="m in maturityRows" :key="m.key" class="bar-row">
              <span class="bar-name" :title="m.hint">{{ m.label }}</span>
              <span class="bar-track" aria-hidden="true">
                <span class="bar-fill fill-maturity" :style="{ width: m.pct + '%' }"></span>
              </span>
              <span class="bar-num">{{ m.count }}</span>
              <span class="bar-pct">{{ m.pct }}%</span>
            </li>
          </ul>
          <dl class="deck-facts">
            <div><dt>Avg interval</dt><dd id="deck-interval">{{ deck.avgInterval }}</dd></div>
            <div><dt>Avg ease</dt><dd id="deck-ease">{{ deck.avgEase }}</dd></div>
            <div><dt>Lifetime reviews</dt><dd id="deck-lifetime">{{ deck.lifetime }}</dd></div>
          </dl>
        </div>

        <div v-if="top.length" class="panel">
          <h2 class="panel-title"><svg class="icon" aria-hidden="true"><use href="#i-study"/></svg>Most reviewed</h2>
          <p class="panel-text">Lifetime review counts stored on each card.</p>
          <ul class="stat-list">
            <li v-for="c in top" :key="c.id">
              <span class="stat-list-term" :title="c.term">{{ c.term }}</span>
              <span class="badge">{{ c.reviews }}×</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue';
import { ratingRows, statsFor, wordStatsIndex } from './wordStats.js';

const props = defineProps({
  cardId: { type: Number, required: true },
});

const history = inject('history', () => ref([]), true);
const index = wordStatsIndex(history);
const entry = computed(() => statsFor(index.value, props.cardId));
const scheduledRows = computed(() => ratingRows(entry.value.scheduled));
const practiceRows = computed(() => ratingRows(entry.value.practice));
const hasAny = computed(() => entry.value.scheduled.total + entry.value.practice.total > 0);
const totalLabel = (n) => `${n} review${n === 1 ? '' : 's'}`;

const popId = useId();
const wrapper = ref(null);
const pop = ref(null);
const open = ref(false);
const pos = ref({ left: '0px', top: '0px' });
let touchPinned = false;
let anchorRect;

function place() {
  const anchor = wrapper.value;
  const panel = pop.value;
  if (!anchor || !panel) return;
  const a = anchor.getBoundingClientRect();
  anchorRect = a;
  const p = panel.getBoundingClientRect();
  const gap = 8;
  const edge = 8;
  let top = a.top - p.height - gap;
  if (top < edge) top = a.bottom + gap;
  top = Math.max(edge, Math.min(top, window.innerHeight - p.height - edge));
  const left = Math.max(edge, Math.min(
    a.left + a.width / 2 - p.width / 2,
    window.innerWidth - p.width - edge,
  ));
  pos.value = { left: `${Math.round(left)}px`, top: `${Math.round(top)}px` };
}

function show() {
  if (open.value) return;
  open.value = true;
  nextTick(place);
}

function hide() {
  open.value = false;
  touchPinned = false;
}

function onPointerEnter(e) {
  if (e.pointerType !== 'touch') show();
}
function onPointerLeave(e) {
  if (e.pointerType !== 'touch' && !touchPinned) hide();
}
function onFocus() {
  show();
}
function onBlur() {
  if (!touchPinned) hide();
}
function onPointerDown(e) {
  if (e.pointerType !== 'touch') return;
  // No preventDefault: the click must still reach the study card to flip it.
  if (open.value && touchPinned) hide();
  else {
    touchPinned = true;
    show();
  }
}
function onDocPointerDown(e) {
  if (wrapper.value?.contains(e.target) || pop.value?.contains(e.target)) return;
  hide();
}
function onDocKeydown(e) {
  if (e.key === 'Escape') hide();
}
function onScroll(e) {
  if (pop.value?.contains(e.target)) return;
  // Focus can open the tooltip after scrolling but before the scroll event.
  const current = wrapper.value?.getBoundingClientRect();
  if (current && anchorRect && current.top === anchorRect.top && current.left === anchorRect.left) return;
  hide();
}

function removeListeners() {
  document.removeEventListener('pointerdown', onDocPointerDown, true);
  document.removeEventListener('keydown', onDocKeydown);
  window.removeEventListener('scroll', onScroll, true);
  window.removeEventListener('resize', hide);
}

watch(open, (isOpen) => {
  if (isOpen) {
    document.addEventListener('pointerdown', onDocPointerDown, true);
    document.addEventListener('keydown', onDocKeydown);
    window.addEventListener('scroll', onScroll, { capture: true, passive: true });
    window.addEventListener('resize', hide);
  } else {
    removeListeners();
  }
});

watch(() => props.cardId, hide);
onBeforeUnmount(removeListeners);
</script>

<template>
  <span ref="wrapper" class="word-stats" tabindex="0" :aria-describedby="open ? popId : null"
        @pointerenter="onPointerEnter" @pointerleave="onPointerLeave"
        @focus="onFocus" @blur="onBlur" @pointerdown="onPointerDown"><slot /><Teleport to="body">
    <div v-if="open" :id="popId" ref="pop" class="word-stats-pop" role="tooltip" :style="pos">
      <p class="ws-title">Reviews in this deck</p>
      <template v-if="hasAny">
        <section class="ws-section">
          <h3 class="ws-head m-0 mb-1.5 flex justify-between gap-3">Scheduled <span class="ws-total">{{ totalLabel(entry.scheduled.total) }}</span></h3>
          <ul v-if="entry.scheduled.total" class="m-0 grid list-none gap-1 p-0">
            <li v-for="r in scheduledRows" :key="r.value" class="grid grid-cols-[3.4em_1fr_2.4em_4.8em] items-center gap-2">
              <span class="ws-name" :class="'tone-' + r.tone">{{ r.name }}</span>
              <span class="ws-bar" aria-hidden="true">
                <span class="ws-fill block h-full" :class="'fill-' + r.tone" :style="{ width: r.pct + '%' }"></span>
              </span>
              <span class="ws-count">{{ r.count }}</span>
              <span class="ws-pct">{{ r.pct }}%</span>
            </li>
          </ul>
          <p v-else class="ws-empty">No scheduled reviews yet.</p>
        </section>
        <section class="ws-section">
          <h3 class="ws-head m-0 mb-1.5 flex justify-between gap-3">Practice <span class="ws-total">{{ totalLabel(entry.practice.total) }}</span></h3>
          <ul v-if="entry.practice.total" class="m-0 grid list-none gap-1 p-0">
            <li v-for="r in practiceRows" :key="r.value" class="grid grid-cols-[3.4em_1fr_2.4em_4.8em] items-center gap-2">
              <span class="ws-name" :class="'tone-' + r.tone">{{ r.name }}</span>
              <span class="ws-bar" aria-hidden="true">
                <span class="ws-fill block h-full" :class="'fill-' + r.tone" :style="{ width: r.pct + '%' }"></span>
              </span>
              <span class="ws-count">{{ r.count }}</span>
              <span class="ws-pct">{{ r.pct }}%</span>
            </li>
          </ul>
          <p v-else class="ws-empty">No practice reviews yet.</p>
        </section>
      </template>
      <p v-else class="ws-empty">No reviews tracked for this card yet.</p>
      <p class="ws-note">Tracked from this KVR version onward.</p>
    </div>
  </Teleport></span>
</template>

<style scoped>
.word-stats:hover,
.word-stats:focus-visible {
  text-decoration: underline dotted;
  text-decoration-color: var(--muted);
  text-underline-offset: 3px;
}

.word-stats-pop {
  position: fixed;
  z-index: 60;
  width: 280px;
  max-width: calc(100vw - 16px);
  max-height: min(60vh, 360px);
  overflow: auto;
  padding: 12px 14px;
  background: var(--slate-2);
  border: 1px solid var(--line-strong);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  font-size: 0.82rem;
  line-height: 1.45;
  color: var(--text);
}

.ws-title {
  margin: 0 0 8px;
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted);
}

.ws-section + .ws-section {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--line);
}

.ws-head {
  font-size: 0.8rem;
  font-weight: 600;
}

.ws-total {
  color: var(--muted);
  font-weight: 500;
}

.ws-name { font-weight: 600; }

.ws-bar {
  height: 5px;
  border-radius: 3px;
  background: var(--slate-3);
  overflow: hidden;
}

.ws-fill {
  border-radius: 3px;
}

.ws-count {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.ws-pct {
  text-align: right;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}

.ws-empty {
  margin: 0;
  color: var(--muted);
}

.ws-note {
  margin: 10px 0 0;
  padding-top: 8px;
  border-top: 1px solid var(--line);
  font-size: 0.72rem;
  color: var(--faint);
}
</style>

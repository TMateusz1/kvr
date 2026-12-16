<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useStorage } from '@vueuse/core';
import { isActiveCard } from './practice.js';
import { speak, stopSpeaking } from './tts.js';

const props = defineProps({
  cards: { type: Array, required: true },
  nowSeconds: { type: Number, required: true },
  direction: { type: String, default: 'forward' },
  deck: { type: Object, default: null },
  active: { type: Boolean, default: false },
});

const GAP_MS = 1200;
const recallSeconds = useStorage('kvr.recall-seconds', 4);
if (!Number.isInteger(recallSeconds.value) || recallSeconds.value < 1 || recallSeconds.value > 15) {
  recallSeconds.value = 4;
}

const status = ref('idle');
const phase = ref('prompt');
const pos = ref(0);
const countdown = ref(0);
const failed = ref(false);

const queue = computed(() => props.cards.filter((c) => isActiveCard(c, props.nowSeconds)));
const currentCard = computed(() => queue.value[pos.value] || null);
const reverseAt = (i) => (props.direction === 'mixed' ? i % 2 === 1 : props.direction === 'reverse');
const reversed = computed(() => reverseAt(pos.value));
const promptOf = (c, rev) => (rev ? c.translation : c.term);
const answerOf = (c, rev) => (rev ? c.term : c.translation);
const promptText = computed(() => (currentCard.value ? promptOf(currentCard.value, reversed.value) : ''));
const answerText = computed(() => (currentCard.value ? answerOf(currentCard.value, reversed.value) : ''));
const frontLabel = computed(() => (reversed.value ? 'Value' : 'Key'));
const backLabel = computed(() => (reversed.value ? 'Key' : 'Value'));
const flipped = computed(() => phase.value === 'answer' || phase.value === 'gap');
const inSession = computed(() => status.value === 'playing' || status.value === 'paused');
const progressWidth = computed(() => (queue.value.length ? `${((pos.value + 1) / queue.value.length) * 100}%` : '0%'));
const statusText = computed(() => {
  if (failed.value) return 'Playback failed. Check your voice settings and resume to retry.';
  if (status.value === 'paused') return 'Paused';
  if (phase.value === 'recall') return `Recall the answer · ${countdown.value}s`;
  if (phase.value === 'answer') return 'Speaking answer…';
  if (phase.value === 'gap') return 'Next card…';
  return 'Speaking prompt…';
});

let runId = 0;
let timer = null;
let wake = null;

// One wait runs at a time; cancel resolves it so the loop reaches its guard.
function wait(ms) {
  return new Promise((resolve) => {
    wake = resolve;
    timer = setTimeout(() => { timer = null; wake = null; resolve(); }, ms);
  });
}

function cancel() {
  runId += 1;
  if (timer !== null) { clearTimeout(timer); timer = null; }
  if (wake) { const resolve = wake; wake = null; resolve(); }
  stopSpeaking();
}

// A changed card means the queue shifted under us; restart the iteration.
function stale(token, card) {
  return token !== runId || status.value !== 'playing' || currentCard.value?.id !== card.id;
}

async function run(token) {
  while (token === runId && status.value === 'playing') {
    const card = currentCard.value;
    if (!card) break;
    const rev = reverseAt(pos.value);
    phase.value = 'prompt';
    const promptPlayed = await speak(promptOf(card, rev), rev ? props.deck?.valueLang : props.deck?.keyLang);
    if (stale(token, card)) continue;
    if (!promptPlayed) {
      failed.value = true;
      pause();
      return;
    }
    phase.value = 'recall';
    for (let s = recallSeconds.value; s > 0; s -= 1) {
      countdown.value = s;
      await wait(1000);
      if (stale(token, card)) break;
    }
    if (stale(token, card)) continue;
    countdown.value = 0;
    phase.value = 'answer';
    const answerPlayed = await speak(answerOf(card, rev), rev ? props.deck?.keyLang : props.deck?.valueLang);
    if (stale(token, card)) continue;
    if (!answerPlayed) {
      failed.value = true;
      pause();
      return;
    }
    phase.value = 'gap';
    await wait(GAP_MS);
    if (stale(token, card)) continue;
    pos.value += 1;
  }
  if (token === runId && status.value === 'playing') {
    stopSpeaking();
    phase.value = 'prompt';
    countdown.value = 0;
    status.value = 'finished';
  }
}

function play(at) {
  cancel();
  failed.value = false;
  pos.value = at;
  phase.value = 'prompt';
  countdown.value = 0;
  status.value = 'playing';
  void run(runId);
}

function pause() {
  cancel();
  countdown.value = 0;
  status.value = 'paused';
}

function next() {
  if (pos.value + 1 >= queue.value.length) {
    cancel();
    pos.value = queue.value.length;
    phase.value = 'prompt';
    countdown.value = 0;
    status.value = 'finished';
    return;
  }
  play(pos.value + 1);
}

watch(() => props.active, (active) => {
  if (!active && status.value === 'playing') pause();
}, { immediate: true });

watch(() => props.direction, () => {
  if (status.value === 'playing') play(pos.value);
  else cancel();
});

// Interrupt stale audio if deck eligibility changes within a turn.
watch(queue, (cards, previous) => {
  const card = cards[pos.value];
  if (status.value === 'playing' && card && card.id !== previous[pos.value]?.id) play(pos.value);
  if (!card && inSession.value) {
    cancel();
    status.value = 'finished';
  }
});

onBeforeUnmount(cancel);
</script>

<template>
  <section id="view-handsfree" class="flex flex-col gap-5"
           aria-label="Hands-free" :hidden="!active">
      <div v-if="!queue.length" class="state-panel flex flex-col items-center gap-3.5 text-center">
        <svg class="state-icon" aria-hidden="true"><use href="#i-info"/></svg>
        <h2>No cards to play</h2>
        <p>{{ cards.length ? 'Every card in this deck is suspended or buried.' : 'Create your first flashcard to start learning.' }}</p>
      </div>

      <template v-else>
        <div class="state-panel flex flex-col items-center gap-3.5 text-center" :hidden="status !== 'idle'">
          <svg class="state-icon" aria-hidden="true"><use href="#i-study"/></svg>
          <h2>Hands-free</h2>
          <p>Speaks each prompt, waits for your recall, then reveals the answer. No ratings, schedule unchanged.</p>
          <button type="button" id="hf-play-btn" class="btn btn-primary mt-1.5" @click="play(0)">
            <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 3 20 12 6 21Z"/></svg>
            <span>Play {{ queue.length }} card{{ queue.length === 1 ? '' : 's' }}</span>
          </button>
        </div>

        <div class="state-panel flex flex-col items-center gap-3.5 text-center" :hidden="status !== 'finished'">
          <svg class="state-icon" aria-hidden="true"><use href="#i-check-circle"/></svg>
          <h2>Deck complete</h2>
          <p>Playback finished. Your review schedule is unchanged.</p>
          <button type="button" id="hf-restart-btn" class="btn btn-primary mt-1.5" @click="play(0)">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
            <span>Play again</span>
          </button>
        </div>

        <div class="flex flex-col gap-5" :hidden="!inSession">
          <div class="flex flex-col gap-2">
            <div class="progress-text flex justify-between">
              <span>Hands-free</span>
              <span class="progress-count">{{ pos + 1 }} of {{ queue.length }}</span>
            </div>
            <div class="progress-track" role="progressbar" aria-label="Deck progress"
                 aria-valuemin="0" :aria-valuemax="queue.length" :aria-valuenow="pos + 1">
              <div class="progress-fill" :style="{ width: progressWidth }"></div>
            </div>
          </div>

          <div class="flashcard hf-card block w-full" :class="{ flipped }">
            <div class="flashcard-inner relative block h-full min-h-[inherit] w-full">
              <div class="face front absolute inset-0 flex flex-col items-center justify-center gap-3.5">
                <span class="side-label">{{ frontLabel }}</span>
                <span class="term">{{ promptText }}</span>
              </div>
              <div class="face back absolute inset-0 flex flex-col items-center justify-center gap-3.5">
                <span class="side-label">{{ backLabel }}</span>
                <span class="term">{{ answerText }}</span>
                <span class="notes">{{ currentCard?.notes }}</span>
              </div>
            </div>
          </div>

          <p class="hf-status" role="status">{{ statusText }}</p>

          <div class="flex flex-wrap justify-center gap-2.5">
            <button v-if="status === 'playing'" type="button" id="hf-pause-btn" class="btn btn-primary" @click="pause">
              <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/></svg>
              <span>Pause</span>
            </button>
            <button v-else type="button" id="hf-resume-btn" class="btn btn-primary" @click="play(pos)">
              <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 3 20 12 6 21Z"/></svg>
              <span>Resume</span>
            </button>
            <button type="button" id="hf-next-btn" class="btn btn-ghost" @click="next">
              <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 4 15 12 5 20Z"/><path d="M19 5v14"/></svg>
              <span>Next</span>
            </button>
          </div>
        </div>

        <div class="hf-recall control-field flex items-center gap-3">
          <label for="hf-recall-input">Recall pause</label>
          <input id="hf-recall-input" type="range" min="1" max="15" step="1" v-model.number="recallSeconds" class="min-w-0 flex-1">
          <span class="hf-recall-value">{{ recallSeconds }}s</span>
        </div>
      </template>
  </section>
</template>

<style scoped>
.hf-card { cursor: default; }
.hf-status {
  margin: 0;
  text-align: center;
  font-size: 0.85rem;
  font-weight: 650;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.hf-recall label { flex: none; }
.hf-recall input[type="range"] { accent-color: var(--orange); }
.hf-recall-value { flex: none; min-width: 3ch; color: var(--muted); font-variant-numeric: tabular-nums; }
.hf-recall { flex: none; }
</style>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue';
import { useEventListener } from '@vueuse/core';
import { fmtDue, now } from './time.js';
import { practicePool, endlessPick } from './practice.js';
import AiResponse from './AiResponse.vue';
import { api } from './api';
import WordStats from './WordStats.vue';
import PracticeMenu from './PracticeMenu.vue';

const props = defineProps({
  aiEnabled: Boolean,
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  review: { type: Function, required: true },
});

const emit = defineEmits(['add', 'browse', 'error']);

const history = inject('history', () => ref([]), true);
const practiceFn = inject('practice');

const PREFS_KEY = 'kvr.study-prefs';
const direction = ref('en-pl');
const mode = ref('reveal');
try {
  const prefs = JSON.parse(localStorage.getItem(PREFS_KEY) || '{}');
  if (prefs.direction === 'en-pl' || prefs.direction === 'pl-en') direction.value = prefs.direction;
  if (prefs.mode === 'reveal' || prefs.mode === 'write') mode.value = prefs.mode;
} catch { /* corrupted or unavailable storage falls back to defaults */ }

function savePrefs() {
  try {
    localStorage.setItem(PREFS_KEY, JSON.stringify({ direction: direction.value, mode: mode.value }));
  } catch { /* storage unavailable (private mode) — preferences stay session-only */ }
}

const session = ref(null);
const flipped = ref(false);
const busy = ref(false);
const typed = ref('');
const feedbackResult = ref('');
const feedbackText = ref('');
const flashcard = ref(null);
const flashcardInner = ref(null);
const answerInput = ref(null);

const normalizeAnswer = (s) => s.normalize('NFC').trim().replace(/\s+/g, ' ').toLowerCase();
const isWrite = computed(() => mode.value === 'write');
// Reverse practice flips the shown direction without touching saved preferences.
const effectiveDirection = computed(() => {
  if (session.value && session.value.mode === 'reverse') {
    return direction.value === 'en-pl' ? 'pl-en' : 'en-pl';
  }
  return direction.value;
});
const promptOf = (c) => (effectiveDirection.value === 'en-pl' ? c.term : c.translation);
const answerOf = (c) => (effectiveDirection.value === 'en-pl' ? c.translation : c.term);

const currentCard = computed(() => {
  const s = session.value;
  if (!s) return null;
  if (s.mode === 'endless') return props.cards.find((c) => c.id === s.currentId) || null;
  if (s.pos >= s.ids.length) return null;
  return props.cards.find((c) => c.id === s.ids[s.pos]) || null;
});

const prompt = computed(() => (currentCard.value ? promptOf(currentCard.value) : ''));
const answer = computed(() => (currentCard.value ? answerOf(currentCard.value) : ''));
const notesText = computed(() => (currentCard.value && currentCard.value.notes) || '');
const promptLang = computed(() => effectiveDirection.value.slice(0, 2));
const answerLang = computed(() => effectiveDirection.value.slice(3));
const shownLang = computed(() => (flipped.value ? answerLang.value : promptLang.value));
const frontLang = computed(() => (effectiveDirection.value === 'en-pl' ? 'English' : 'Polish'));
const backLang = computed(() => (effectiveDirection.value === 'en-pl' ? 'Polish' : 'English'));
const placeholder = computed(() => (effectiveDirection.value === 'en-pl' ? 'Type in Polish…' : 'Type in English…'));
const flipLabel = computed(() => (flipped.value ? 'Show term' : 'Show answer'));
const cardAriaLabel = computed(() => (flipped.value ? `${answer.value} ${notesText.value}` : prompt.value));

// Endless practice never fills ids, so its ratings count is the only proof a session ran.
const showSummary = computed(() => {
  const s = session.value;
  return !currentCard.value && !!s && (s.ids.length > 0 || s.pos > 0);
});
const showEmpty = computed(() => !currentCard.value && !showSummary.value);

const isPractice = computed(() => !!session.value && session.value.mode !== 'due');
const isEndless = computed(() => !!session.value && session.value.mode === 'endless');

// Ticks while the tab is active so idle panels notice cards becoming due.
const clock = ref(now());
const dueNowCount = computed(() => props.cards.filter((c) => c.due <= clock.value).length);

const PRACTICE_LABELS = {
  weak: 'Weak cards',
  mistakes: 'Recent mistakes',
  ahead: 'Ahead',
  random: 'Random mix',
  reverse: 'Reverse',
  endless: 'Endless',
  all: 'All cards',
};
const practiceTitle = computed(() => {
  const s = session.value;
  if (!s || s.mode === 'due') return '';
  return s.mode === 'endless' ? 'Endless practice' : `Bonus practice · ${PRACTICE_LABELS[s.mode]}`;
});
const practiceNote = computed(() => (session.value && session.value.mode === 'reverse'
  ? 'Direction flipped for this session. Ratings save to stats, schedule unchanged.'
  : 'Ratings save to stats, schedule unchanged.'));

const progressLabel = computed(() => {
  const s = session.value;
  if (!s || s.mode === 'due') return 'Study session';
  return s.mode === 'endless' ? 'Endless practice' : 'Practice session';
});
const progressCount = computed(() => {
  const s = session.value;
  if (!s) return '';
  if (s.mode === 'endless') return `${s.pos} rated · no end`;
  if (!s.ids.length) return '';
  return `${s.ids.length - s.pos} ${s.mode === 'due' ? 'due' : 'left'} · ${s.pos + 1} of ${s.ids.length}`;
});
const progressMax = computed(() => {
  const s = session.value;
  if (!s) return 0;
  return s.mode === 'endless' ? Math.max(s.pos, 1) : s.ids.length;
});
const progressNow = computed(() => {
  const s = session.value;
  if (!s) return 0;
  if (s.mode === 'endless') return s.pos;
  return s.ids.length ? s.pos + 1 : 0;
});
const progressWidth = computed(() => {
  const s = session.value;
  if (!s || !s.ids.length) return '0%';
  return `${((s.pos + 1) / s.ids.length) * 100}%`;
});

const summaryTotal = computed(() => {
  const counts = session.value ? session.value.counts : { 1: 0, 2: 0, 3: 0, 4: 0 };
  const total = counts[1] + counts[2] + counts[3] + counts[4];
  return `You reviewed ${total} card${total === 1 ? '' : 's'} this session.`;
});

const emptyTitle = computed(() => {
  if (props.cards.length === 0) return 'No cards yet';
  return dueNowCount.value > 0 ? 'Cards are due' : 'All caught up';
});
const emptyText = computed(() => {
  if (props.cards.length === 0) return 'Create your first flashcard to start learning.';
  const t = clock.value;
  const dueCount = props.cards.filter((c) => c.due <= t).length;
  if (dueCount > 0) {
    return `${dueCount} card${dueCount === 1 ? '' : 's'} came due while you were here. Resume studying or warm up with bonus practice.`;
  }
  const next = props.cards.reduce((min, c) => Math.min(min, c.due), Infinity);
  return `Nothing is due right now. Next review ${fmtDue(next)} · ${props.cards.length} card${props.cards.length === 1 ? '' : 's'} in your deck.`;
});

function resetAttempt() {
  flipped.value = false;
  typed.value = '';
  feedbackResult.value = '';
  feedbackText.value = '';
  nextTick(() => {
    // Finish instantly so the next answer never flashes during a reverse flip.
    if (flashcardInner.value) flashcardInner.value.getAnimations().forEach((a) => a.finish());
  });
}

function focusTarget() {
  const el = isWrite.value ? answerInput.value : flashcard.value;
  if (el) el.focus({ preventScroll: true });
}

function pickEndless(previousId) {
  const card = endlessPick(props.cards, history.value, now(), previousId);
  if (!card) {
    session.value = null;
    return;
  }
  session.value.currentId = card.id;
  resetAttempt();
}

function startSession(sessionMode) {
  const t = now();
  clock.value = t;
  let ids;
  if (sessionMode === 'due') ids = props.cards.filter((c) => c.due <= t).map((c) => c.id);
  else if (sessionMode === 'endless') ids = [];
  else ids = practicePool(sessionMode, props.cards, history.value, t).map((c) => c.id);
  session.value = {
    mode: sessionMode,
    ids,
    pos: 0,
    counts: { 1: 0, 2: 0, 3: 0, 4: 0 },
    currentId: null,
    lastId: null,
  };
  if (sessionMode === 'endless') pickEndless(null);
  resetAttempt();
}

function stopPractice() {
  const s = session.value;
  if (!s || s.mode === 'due') return;
  const total = s.counts[1] + s.counts[2] + s.counts[3] + s.counts[4];
  if (!total) session.value = null;
  else if (s.mode === 'endless') s.currentId = null;
  else s.pos = s.ids.length;
  resetAttempt();
}

function flip() {
  // Write mode reveals only through check/skip, never via click or Space.
  if (!currentCard.value || isWrite.value) return;
  flipped.value = !flipped.value;
}

function revealAnswer(result, submitted) {
  const card = currentCard.value;
  if (!card) return;
  const expected = answerOf(card);
  const messages = {
    correct: `Correct — “${submitted}”.`,
    incorrect: `Incorrect. You wrote “${submitted}” — the answer is “${expected}”.`,
    skipped: submitted
      ? `Skipped. You wrote “${submitted}” — the answer is “${expected}”.`
      : `Skipped. The answer is “${expected}”.`,
  };
  feedbackResult.value = result;
  feedbackText.value = messages[result];
  flipped.value = true;
  // Move focus off the input so 1–4 reach the rating shortcuts.
  if (flashcard.value) flashcard.value.focus({ preventScroll: true });
}

function checkAnswer() {
  if (!isWrite.value || flipped.value || !currentCard.value) return;
  const submitted = typed.value.trim();
  if (!normalizeAnswer(submitted)) {
    if (answerInput.value) answerInput.value.focus();
    return;
  }
  const correct = normalizeAnswer(submitted) === normalizeAnswer(answerOf(currentCard.value));
  revealAnswer(correct ? 'correct' : 'incorrect', submitted);
}

function skip() {
  if (!isWrite.value || flipped.value || !currentCard.value) return;
  revealAnswer('skipped', typed.value.trim());
}

async function rate(rating) {
  const card = currentCard.value;
  const s = session.value;
  if (!card || !s || !flipped.value || busy.value) return;
  busy.value = true;
  try {
    if (s.mode === 'due') await props.review(card.id, rating);
    else await practiceFn(card.id, rating, s.mode);
    s.counts[rating] += 1;
    s.pos += 1;
    if (s.mode === 'endless') s.lastId = card.id;
    clock.value = now();
    // Newly due cards outrank bonus practice, so switch queues between ratings.
    if (s.mode !== 'due' && props.cards.some((c) => c.due <= clock.value)) {
      startSession('due');
    } else if (s.mode === 'endless') {
      pickEndless(card.id);
    }
    await nextTick();
    if (props.active && currentCard.value) focusTarget();
  } catch (e) {
    emit('error', e.message);
  } finally {
    busy.value = false;
  }
}

watch(currentCard, resetAttempt);

let clockTimer = null;
function stopClock() {
  if (clockTimer !== null) {
    clearInterval(clockTimer);
    clockTimer = null;
  }
}

watch(() => props.active, (active) => {
  stopClock();
  if (!active) return;
  clock.value = now();
  clockTimer = setInterval(() => { clock.value = now(); }, 30000);
  if (showEmpty.value && dueNowCount.value > 0) startSession('due');
  if (isWrite.value && !flipped.value && currentCard.value) nextTick(focusTarget);
}, { immediate: true });

watch([direction, mode], savePrefs);

watch([effectiveDirection, mode], () => {
  resetAttempt();
  nextTick(() => {
    if (currentCard.value && props.active) focusTarget();
  });
});

watch(() => props.cards.map((c) => c.id), (ids, previous) => {
  const knownIds = new Set(previous);
  const present = new Set(ids);
  const added = ids.filter((id) => !knownIds.has(id));
  const removed = [...knownIds].filter((id) => !present.has(id));
  const s = session.value;
  if (!s) {
    if (added.length) startSession('due');
    return;
  }
  for (const id of removed) {
    const idx = s.ids.indexOf(id);
    if (idx !== -1) {
      s.ids.splice(idx, 1);
      if (idx < s.pos) s.pos -= 1;
    }
  }
  if (s.mode === 'endless') {
    if (s.currentId !== null && !present.has(s.currentId)) pickEndless(s.lastId);
    return;
  }
  if (added.length) {
    if (currentCard.value) s.ids.push(...added);
    else startSession('due');
  }
});

function onKeydown(e) {
  if (e.repeat || e.metaKey || e.ctrlKey || e.altKey) return;
  if (!props.active || document.querySelector('dialog[open]')) return;
  if (e.key === 'Escape') {
    // Escape order: the IME cancels composition, the word-stats popover closes itself, then practice stops.
    if (e.isComposing || document.querySelector('.word-stats-pop')) return;
    // Deliberately not gated on the target: Stop must work while the answer input is focused.
    if (isPractice.value && currentCard.value && !busy.value) {
      e.preventDefault();
      stopPractice();
    }
    return;
  }
  const t = e.target;
  if (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName)) return;
  if (e.code === 'Space' && !isWrite.value) {
    if (!currentCard.value) return;
    e.preventDefault();
    flip();
    return;
  }
  if (/^[1-4]$/.test(e.key)) rate(Number(e.key));
}

startSession('due');

useEventListener(document, 'keydown', onKeydown);
onBeforeUnmount(stopClock);
</script>

<template>
  <section id="view-study" class="relative flex min-h-[calc(100vh_-_56px)] flex-col overflow-hidden"
           aria-label="Study" :hidden="!active">
    <div class="study-column mx-auto flex w-full max-w-[710px] flex-col gap-[22px] px-5 pb-8 pt-[clamp(22px,4vh,60px)]">
      <div class="study-controls flex flex-wrap items-end gap-x-4 gap-y-3">
        <div class="control-field flex flex-col gap-1.5">
          <label for="study-direction">Direction</label>
          <select id="study-direction" v-model="direction" autocomplete="off">
            <option value="en-pl">English → Polish</option>
            <option value="pl-en">Polish → English</option>
          </select>
        </div>
        <div class="control-field flex flex-col gap-1.5">
          <label for="study-mode">Mode</label>
          <select id="study-mode" v-model="mode" autocomplete="off">
            <option value="reveal">Reveal</option>
            <option value="write">Write</option>
          </select>
        </div>
      </div>

      <div id="practice-bar" class="practice-bar flex items-center gap-3" :hidden="!isPractice || !currentCard">
        <svg class="icon practice-bar-icon" aria-hidden="true"><use href="#i-study"/></svg>
        <div class="practice-bar-text flex flex-1 flex-col gap-0.5">
          <span id="practice-title" class="practice-bar-title">{{ practiceTitle }}</span>
          <span class="practice-bar-note">{{ practiceNote }}</span>
        </div>
        <button type="button" id="stop-practice" class="btn btn-ghost practice-stop flex-none" :disabled="busy" @click="stopPractice">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg><span>Stop practice</span><kbd>Esc</kbd>
        </button>
      </div>

      <div id="study-progress" class="flex flex-col gap-2" :hidden="!currentCard">
        <div class="progress-text flex justify-between">
          <span id="progress-label">{{ progressLabel }}</span>
          <span id="progress-count" class="progress-count">{{ progressCount }}</span>
        </div>
        <div id="progress-track" class="progress-track" role="progressbar" aria-label="Session progress"
             :hidden="isEndless"
             aria-valuemin="0" :aria-valuemax="progressMax" :aria-valuenow="progressNow">
          <div id="progress-fill" class="progress-fill" :style="{ width: progressWidth }"></div>
        </div>
      </div>

      <div id="card-scene" class="relative flex flex-col gap-5" :hidden="!currentCard">
        <button type="button" id="flashcard" ref="flashcard" class="flashcard block w-full" :class="{ flipped }"
                :aria-pressed="String(flipped)" :aria-disabled="String(isWrite)" :tabindex="isWrite ? -1 : 0"
                :aria-label="cardAriaLabel" @click="flip">
          <span id="flashcard-inner" ref="flashcardInner" class="flashcard-inner relative block h-full min-h-[inherit] w-full">
            <span class="face front absolute inset-0 flex flex-col items-center justify-center gap-3.5">
              <span class="lang-label">{{ frontLang }}</span>
              <span id="card-term" class="term" :lang="promptLang"><WordStats v-if="currentCard" :card-id="currentCard.id">{{ prompt }}</WordStats></span>
            </span>
            <span class="face back absolute inset-0 flex flex-col items-center justify-center gap-3.5">
              <span class="lang-label">{{ backLang }}</span>
              <span id="card-translation" class="term" :lang="answerLang"><WordStats v-if="currentCard" :card-id="currentCard.id">{{ answer }}</WordStats></span>
              <span id="card-notes" class="notes">{{ notesText }}</span>
            </span>
          </span>
        </button>

        <AiResponse v-if="aiEnabled && active && currentCard"
                    :key="`${currentCard.id}-${shownLang}-${session.pos}-${mode}`"
                    id="ai-hint" class="absolute top-3 right-3" :language="shownLang"
                    :request="signal => api.hint(currentCard.id, shownLang, signal)"
                    :aria-label="shownLang === 'en' ? 'AI hint in English' : 'AI hint in Polish'">
          <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>Hint
        </AiResponse>

        <form id="answer-form" class="answer-form flex flex-col gap-2" :hidden="!isWrite || flipped || !currentCard"
              @submit.prevent="checkAnswer">
          <label for="answer-input">Type the translation</label>
          <div class="answer-row flex gap-2.5">
            <input type="text" id="answer-input" ref="answerInput" v-model="typed" :lang="answerLang"
                   class="h-[46px] min-w-0 flex-1"
                   autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" :placeholder="placeholder">
            <button type="submit" id="answer-check-btn" class="btn btn-primary">
              <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>
              <span>Check</span>
              <kbd>Enter</kbd>
            </button>
            <button type="button" id="answer-skip" class="btn btn-ghost" @click="skip">Show answer</button>
          </div>
        </form>

        <div class="flex justify-center" :hidden="flipped || isWrite">
          <button type="button" id="flip-btn" class="btn btn-primary" @click="flip">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
            <span id="flip-label">{{ flipLabel }}</span>
            <kbd>Space</kbd>
          </button>
        </div>

        <p id="answer-feedback" class="answer-feedback" role="status" :hidden="!feedbackResult"
           :data-result="feedbackResult || null">{{ feedbackText }}</p>

        <div id="rating-row" class="rating-row grid grid-cols-[repeat(4,1fr)] gap-2.5" role="group" aria-label="Rate your recall" :hidden="!flipped">
          <button type="button" class="rate-btn rate-again flex flex-col items-center gap-[5px]" data-rating="1" :disabled="busy" @click="rate(1)">
            <kbd>1</kbd><span class="rate-name">Again</span><span class="rate-hint" v-if="!isPractice">10 min</span>
          </button>
          <button type="button" class="rate-btn rate-hard flex flex-col items-center gap-[5px]" data-rating="2" :disabled="busy" @click="rate(2)">
            <kbd>2</kbd><span class="rate-name">Hard</span><span class="rate-hint" v-if="!isPractice">shorter</span>
          </button>
          <button type="button" class="rate-btn rate-good flex flex-col items-center gap-[5px]" data-rating="3" :disabled="busy" @click="rate(3)">
            <kbd>3</kbd><span class="rate-name">Good</span><span class="rate-hint" v-if="!isPractice">on time</span>
          </button>
          <button type="button" class="rate-btn rate-easy flex flex-col items-center gap-[5px]" data-rating="4" :disabled="busy" @click="rate(4)">
            <kbd>4</kbd><span class="rate-name">Easy</span><span class="rate-hint" v-if="!isPractice">longer</span>
          </button>
        </div>
      </div>

      <div id="study-empty" class="state-panel flex flex-col items-center gap-3.5 text-center" :hidden="!showEmpty">
        <svg class="state-icon" aria-hidden="true"><use href="#i-check-circle"/></svg>
        <h2 id="study-empty-title">{{ emptyTitle }}</h2>
        <p id="study-empty-text">{{ emptyText }}</p>
        <div class="mt-1.5 flex flex-wrap justify-center gap-2.5">
          <button type="button" id="resume-due-btn" class="btn btn-primary"
                  v-if="showEmpty && dueNowCount > 0" @click="startSession('due')">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
            <span>Study {{ dueNowCount }} due card{{ dueNowCount === 1 ? '' : 's' }}</span>
          </button>
          <button type="button" id="empty-add-btn" class="btn"
                  :class="dueNowCount > 0 ? 'btn-ghost' : 'btn-primary'" @click="emit('add')">
            <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>Add card</span>
          </button>
        </div>
        <PracticeMenu v-if="showEmpty && cards.length" :cards="cards" :events="history"
                      :now-seconds="clock" @start="startSession"/>
      </div>

      <div id="study-summary" class="state-panel flex flex-col items-center gap-3.5 text-center" :hidden="!showSummary">
        <svg class="state-icon" aria-hidden="true"><use href="#i-check-circle"/></svg>
        <h2>Session complete</h2>
        <p id="summary-total">{{ summaryTotal }}</p>
        <div class="summary-grid mt-1 grid w-full max-w-[420px] grid-cols-[repeat(4,1fr)] gap-2.5" v-if="session" aria-label="Session results">
          <div class="summary-cell rate-again flex flex-col gap-0.5"><span id="sum-1" class="summary-num">{{ session.counts[1] }}</span><span class="summary-name">Again</span></div>
          <div class="summary-cell rate-hard flex flex-col gap-0.5"><span id="sum-2" class="summary-num">{{ session.counts[2] }}</span><span class="summary-name">Hard</span></div>
          <div class="summary-cell rate-good flex flex-col gap-0.5"><span id="sum-3" class="summary-num">{{ session.counts[3] }}</span><span class="summary-name">Good</span></div>
          <div class="summary-cell rate-easy flex flex-col gap-0.5"><span id="sum-4" class="summary-num">{{ session.counts[4] }}</span><span class="summary-name">Easy</span></div>
        </div>
        <div class="mt-1.5 flex flex-wrap justify-center gap-2.5">
          <button type="button" id="resume-due-btn" class="btn btn-primary"
                  v-if="showSummary && dueNowCount > 0" @click="startSession('due')">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
            <span>Study {{ dueNowCount }} due card{{ dueNowCount === 1 ? '' : 's' }}</span>
          </button>
          <button type="button" id="study-again-btn" class="btn btn-primary" :hidden="dueNowCount > 0"
                  @click="startSession('due')">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg><span>Study again</span>
          </button>
          <button type="button" id="browse-cards-btn" class="btn btn-ghost" @click="emit('browse')">
            <svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg><span>Browse cards</span>
          </button>
        </div>
        <PracticeMenu v-if="showSummary && cards.length" :cards="cards" :events="history"
                      :now-seconds="clock" @start="startSession"/>
      </div>

      <p class="kbd-hints" aria-hidden="true">
        <template v-if="isWrite"><kbd>Enter</kbd> check <span class="dot">·</span> </template>
        <template v-else><kbd>Space</kbd> flip <span class="dot">·</span> </template>
        <kbd>1</kbd>–<kbd>4</kbd> rate
        <template v-if="isPractice && currentCard"> <span class="dot">·</span> <kbd>Esc</kbd> stop</template>
        <span class="dot">·</span> <kbd>N</kbd> new card
      </p>
    </div>
  </section>
</template>

<style scoped>
.practice-bar {
  padding: 10px 14px;
  background: var(--orange-dim);
  border: 1px solid rgba(255, 133, 51, 0.25);
  border-radius: var(--radius);
  animation: rise 0.25s ease;
}
.practice-bar-icon { color: var(--orange); }
.practice-bar-title { font-size: 0.85rem; font-weight: 700; color: var(--orange-soft); }
.practice-bar-note { font-size: 0.74rem; color: var(--muted); line-height: 1.4; }
.practice-stop { padding: 7px 12px; font-size: 0.82rem; }
.practice-stop kbd { background: #0001; border-color: #0002; color: inherit; }

@media (max-width: 640px) {
  .practice-bar { flex-wrap: wrap; gap: 8px 10px; }
  .practice-bar-text { flex-basis: calc(100% - 30px); }
  .practice-stop { flex: 1; }
}
</style>

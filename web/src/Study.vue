<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { fmtDue, now } from './time.js';

const props = defineProps({
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  review: { type: Function, required: true },
});

const emit = defineEmits(['add', 'browse', 'error']);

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
const promptOf = (c) => (direction.value === 'en-pl' ? c.term : c.translation);
const answerOf = (c) => (direction.value === 'en-pl' ? c.translation : c.term);

const currentCard = computed(() => {
  const s = session.value;
  if (!s || s.pos >= s.ids.length) return null;
  return props.cards.find((c) => c.id === s.ids[s.pos]) || null;
});

const prompt = computed(() => (currentCard.value ? promptOf(currentCard.value) : ''));
const answer = computed(() => (currentCard.value ? answerOf(currentCard.value) : ''));
const notesText = computed(() => (currentCard.value && currentCard.value.notes) || '');
const promptLang = computed(() => direction.value.slice(0, 2));
const answerLang = computed(() => direction.value.slice(3));
const frontLang = computed(() => (direction.value === 'en-pl' ? 'English' : 'Polish'));
const backLang = computed(() => (direction.value === 'en-pl' ? 'Polish' : 'English'));
const placeholder = computed(() => (direction.value === 'en-pl' ? 'Type in Polish…' : 'Type in English…'));
const flipLabel = computed(() => (flipped.value ? 'Show term' : 'Show answer'));
const cardAriaLabel = computed(() => (flipped.value ? `${answer.value} ${notesText.value}` : prompt.value));

const showSummary = computed(() => !currentCard.value && session.value && session.value.ids.length > 0);
const showEmpty = computed(() => !currentCard.value && !showSummary.value);

const progressLabel = computed(() => (session.value && session.value.mode === 'all' ? 'Practice session' : 'Study session'));
const progressCount = computed(() => {
  const s = session.value;
  if (!s || !s.ids.length) return '';
  return `${s.ids.length - s.pos} ${s.mode === 'all' ? 'left' : 'due'} · ${s.pos + 1} of ${s.ids.length}`;
});
const progressMax = computed(() => (session.value ? session.value.ids.length : 0));
const progressNow = computed(() => (session.value && session.value.ids.length ? session.value.pos + 1 : 0));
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

const emptyTitle = computed(() => (props.cards.length === 0 ? 'No cards yet' : 'All caught up'));
const emptyText = computed(() => {
  if (props.cards.length === 0) return 'Create your first flashcard to start learning.';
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

function startSession(sessionMode) {
  const t = now();
  const pool = sessionMode === 'all' ? props.cards : props.cards.filter((c) => c.due <= t);
  session.value = {
    mode: sessionMode,
    ids: pool.map((c) => c.id),
    pos: 0,
    counts: { 1: 0, 2: 0, 3: 0, 4: 0 },
  };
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
  if (!card || !flipped.value || busy.value) return;
  busy.value = true;
  try {
    await props.review(card.id, rating);
    session.value.counts[rating] += 1;
    session.value.pos += 1;
    await nextTick();
    if (props.active && currentCard.value) focusTarget();
  } catch (e) {
    emit('error', e.message);
  } finally {
    busy.value = false;
  }
}

watch(currentCard, resetAttempt);

watch(() => props.active, (active) => {
  if (!active) return;
  if (showEmpty.value) startSession('due');
  if (isWrite.value && !flipped.value && currentCard.value) nextTick(focusTarget);
});

watch([direction, mode], () => {
  savePrefs();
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
  for (const id of removed) {
    const idx = session.value.ids.indexOf(id);
    if (idx !== -1) {
      session.value.ids.splice(idx, 1);
      if (idx < session.value.pos) session.value.pos -= 1;
    }
  }
  if (added.length) {
    if (currentCard.value) session.value.ids.push(...added);
    else startSession('due');
  }
});

function onKeydown(e) {
  if (e.repeat || e.metaKey || e.ctrlKey || e.altKey) return;
  const t = e.target;
  if (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName)) return;
  if (!props.active || document.querySelector('dialog[open]')) return;
  if (e.code === 'Space' && !isWrite.value) {
    if (!currentCard.value) return;
    e.preventDefault();
    flip();
    return;
  }
  if (/^[1-4]$/.test(e.key)) rate(Number(e.key));
}

startSession('due');

onMounted(() => {
  document.addEventListener('keydown', onKeydown);
  if (props.active && currentCard.value && isWrite.value) {
    nextTick(() => {
      if (answerInput.value) answerInput.value.focus({ preventScroll: true });
    });
  }
});
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown));
</script>

<template>
  <section id="view-study" class="view study-view" aria-label="Study" :hidden="!active">
    <div class="study-column">
      <div class="study-controls">
        <div class="control-field">
          <label for="study-direction">Direction</label>
          <select id="study-direction" v-model="direction" autocomplete="off">
            <option value="en-pl">English → Polish</option>
            <option value="pl-en">Polish → English</option>
          </select>
        </div>
        <div class="control-field">
          <label for="study-mode">Mode</label>
          <select id="study-mode" v-model="mode" autocomplete="off">
            <option value="reveal">Reveal</option>
            <option value="write">Write</option>
          </select>
        </div>
      </div>

      <div id="study-progress" class="study-progress" :hidden="!currentCard">
        <div class="progress-text">
          <span id="progress-label">{{ progressLabel }}</span>
          <span id="progress-count" class="progress-count">{{ progressCount }}</span>
        </div>
        <div id="progress-track" class="progress-track" role="progressbar" aria-label="Session progress"
             aria-valuemin="0" :aria-valuemax="progressMax" :aria-valuenow="progressNow">
          <div id="progress-fill" class="progress-fill" :style="{ width: progressWidth }"></div>
        </div>
      </div>

      <div id="card-scene" class="card-scene" :hidden="!currentCard">
        <button type="button" id="flashcard" ref="flashcard" class="flashcard" :class="{ flipped }"
                :aria-pressed="String(flipped)" :aria-disabled="String(isWrite)" :tabindex="isWrite ? -1 : 0"
                :aria-label="cardAriaLabel" @click="flip">
          <span id="flashcard-inner" ref="flashcardInner" class="flashcard-inner">
            <span class="face front">
              <span class="lang-label">{{ frontLang }}</span>
              <span id="card-term" class="term" :lang="promptLang">{{ prompt }}</span>
            </span>
            <span class="face back">
              <span class="lang-label">{{ backLang }}</span>
              <span id="card-translation" class="term" :lang="answerLang">{{ answer }}</span>
              <span id="card-notes" class="notes">{{ notesText }}</span>
            </span>
          </span>
        </button>

        <form id="answer-form" class="answer-form" :hidden="!isWrite || flipped || !currentCard"
              @submit.prevent="checkAnswer">
          <label for="answer-input">Type the translation</label>
          <div class="answer-row">
            <input type="text" id="answer-input" ref="answerInput" v-model="typed" :lang="answerLang"
                   autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" :placeholder="placeholder">
            <button type="submit" id="answer-check-btn" class="btn btn-primary">
              <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>
              <span>Check</span>
              <kbd>Enter</kbd>
            </button>
            <button type="button" id="answer-skip" class="btn btn-ghost" @click="skip">Show answer</button>
          </div>
        </form>

        <div class="study-actions" :hidden="flipped || isWrite">
          <button type="button" id="flip-btn" class="btn btn-primary" @click="flip">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
            <span id="flip-label">{{ flipLabel }}</span>
            <kbd>Space</kbd>
          </button>
        </div>

        <p id="answer-feedback" class="answer-feedback" role="status" :hidden="!feedbackResult"
           :data-result="feedbackResult || null">{{ feedbackText }}</p>

        <div id="rating-row" class="rating-row" role="group" aria-label="Rate your recall" :hidden="!flipped">
          <button type="button" class="rate-btn rate-again" data-rating="1" :disabled="busy" @click="rate(1)">
            <kbd>1</kbd><span class="rate-name">Again</span><span class="rate-hint">10 min</span>
          </button>
          <button type="button" class="rate-btn rate-hard" data-rating="2" :disabled="busy" @click="rate(2)">
            <kbd>2</kbd><span class="rate-name">Hard</span><span class="rate-hint">shorter</span>
          </button>
          <button type="button" class="rate-btn rate-good" data-rating="3" :disabled="busy" @click="rate(3)">
            <kbd>3</kbd><span class="rate-name">Good</span><span class="rate-hint">on time</span>
          </button>
          <button type="button" class="rate-btn rate-easy" data-rating="4" :disabled="busy" @click="rate(4)">
            <kbd>4</kbd><span class="rate-name">Easy</span><span class="rate-hint">longer</span>
          </button>
        </div>
      </div>

      <div id="study-empty" class="state-panel" :hidden="!showEmpty">
        <svg class="state-icon" aria-hidden="true"><use href="#i-check-circle"/></svg>
        <h2 id="study-empty-title">{{ emptyTitle }}</h2>
        <p id="study-empty-text">{{ emptyText }}</p>
        <div class="state-actions">
          <button type="button" id="practice-all-btn" class="btn btn-ghost" :hidden="cards.length === 0"
                  @click="startSession('all')">
            <svg class="icon" aria-hidden="true"><use href="#i-study"/></svg><span>Practice all cards</span>
          </button>
          <button type="button" id="empty-add-btn" class="btn btn-primary" @click="emit('add')">
            <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>Add card</span>
          </button>
        </div>
      </div>

      <div id="study-summary" class="state-panel" :hidden="!showSummary">
        <svg class="state-icon" aria-hidden="true"><use href="#i-check-circle"/></svg>
        <h2>Session complete</h2>
        <p id="summary-total">{{ summaryTotal }}</p>
        <div class="summary-grid" aria-label="Session results">
          <div class="summary-cell rate-again"><span id="sum-1" class="summary-num">{{ session.counts[1] }}</span><span class="summary-name">Again</span></div>
          <div class="summary-cell rate-hard"><span id="sum-2" class="summary-num">{{ session.counts[2] }}</span><span class="summary-name">Hard</span></div>
          <div class="summary-cell rate-good"><span id="sum-3" class="summary-num">{{ session.counts[3] }}</span><span class="summary-name">Good</span></div>
          <div class="summary-cell rate-easy"><span id="sum-4" class="summary-num">{{ session.counts[4] }}</span><span class="summary-name">Easy</span></div>
        </div>
        <div class="state-actions">
          <button type="button" id="study-again-btn" class="btn btn-primary" @click="startSession('due')">
            <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg><span>Study again</span>
          </button>
          <button type="button" id="browse-cards-btn" class="btn btn-ghost" @click="emit('browse')">
            <svg class="icon" aria-hidden="true"><use href="#i-cards"/></svg><span>Browse cards</span>
          </button>
        </div>
      </div>

      <p class="kbd-hints" aria-hidden="true">
        <template v-if="isWrite"><kbd>Enter</kbd> check <span class="dot">·</span> </template>
        <template v-else><kbd>Space</kbd> flip <span class="dot">·</span> </template>
        <kbd>1</kbd>–<kbd>4</kbd> rate <span class="dot">·</span> <kbd>N</kbd> new card
      </p>
    </div>
  </section>
</template>

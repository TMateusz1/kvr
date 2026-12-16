<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue';
import { queueRetry } from './learningSteps.js';
import { allowedCards, introducedToday } from './newCards.js';
import { startOfDay } from './stats.js';
import { useEventListener, useIntervalFn, useStorage } from '@vueuse/core';
import { fmtDue, now } from './time.js';
import { dueQueue, practicePool, endlessPick, isActiveCard, studyDue } from './practice.js';
import { evaluateAnswer, normalizeAnswer } from './writeMatch.js';
import {
  ttsSupported, speak, stopSpeaking, listVoices, activeVoice,
  getPreferredVoiceURI, setPreferredVoiceURI, onVoicesChanged,
} from './tts.js';
import MistakeNotebook from './MistakeNotebook.vue';
import HandsFree from './HandsFree.vue';
import AiResponse from './AiResponse.vue';
import { api } from './api';
import WordStats from './WordStats.vue';
import PracticeMenu from './PracticeMenu.vue';

const props = defineProps({
  aiEnabled: Boolean,
  userId: { type: Number, required: true },
  events: { type: Array, required: true },
  historyReady: Boolean,
  deck: { type: Object, default: null },
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  review: { type: Function, required: true },
  suspend: { type: Function, default: null },
  bury: { type: Function, default: null },
});

const emit = defineEmits(['add', 'browse', 'error']);

const history = inject('history', () => ref([]), true);
const practiceFn = inject('practice');

const PREFS_KEY = 'kvr.study-prefs';
const direction = ref('forward');
const mode = ref('reveal');
const ttsOk = ttsSupported();
const listening = computed(() => mode.value === 'listen');
const handsFree = computed(() => mode.value === 'hands-free');
const allowAlternatives = ref(true);
const typoTolerance = ref(true);
const autoSpeak = ref(false);
const studyOptions = ref(null);
const notebook = ref(null);
const matchOptions = computed(() => ({
  allowAlternatives: allowAlternatives.value,
  ignoreParens: allowAlternatives.value,
  typoTolerance: typoTolerance.value,
}));
try {
  const prefs = JSON.parse(localStorage.getItem(PREFS_KEY) || '{}');
  if (prefs.direction === 'reverse' || prefs.direction === 'pl-en') direction.value = 'reverse';
  if (prefs.direction === 'mixed') direction.value = 'mixed';
  if (['reveal', 'write'].includes(prefs.mode) || (ttsOk && ['listen', 'hands-free'].includes(prefs.mode))) mode.value = prefs.mode;
  if (typeof prefs.allowAlternatives === 'boolean') allowAlternatives.value = prefs.allowAlternatives;
  if (typeof prefs.typoTolerance === 'boolean') typoTolerance.value = prefs.typoTolerance;
  if (typeof prefs.autoSpeak === 'boolean') autoSpeak.value = prefs.autoSpeak;
} catch { /* corrupted or unavailable storage falls back to defaults */ }

function savePrefs() {
  try {
    localStorage.setItem(PREFS_KEY, JSON.stringify({
      direction: direction.value,
      mode: mode.value,
      allowAlternatives: allowAlternatives.value,
      typoTolerance: typoTolerance.value,
      autoSpeak: autoSpeak.value,
    }));
  } catch { /* storage unavailable (private mode) — preferences stay session-only */ }
}

const session = ref(null);
const flipped = ref(false);
const busy = ref(false);
const typed = ref('');
const feedbackResult = ref('');
const feedbackText = ref('');
const evaluation = ref(null);
const submittedAnswer = ref('');
const flashcard = ref(null);
const flashcardInner = ref(null);
const answerInput = ref(null);

const isWrite = computed(() => mode.value === 'write' || listening.value);
// Reverse practice flips the shown direction without touching saved preferences.
const reversed = computed(() => {
  const s = session.value;
  if (direction.value === 'mixed' && s?.mode === 'due') return s.queue[s.pos]?.reverse ?? false;
  const reverse = direction.value === 'mixed' ? s?.pos % 2 === 1 : direction.value === 'reverse';
  return reverse !== (s?.mode === 'reverse');
});
const promptOf = (c) => (reversed.value ? c.translation : c.term);
const answerOf = (c) => (reversed.value ? c.term : c.translation);
const isEligible = isActiveCard;
const dueOf = c => studyDue(c, direction.value);
const feedbackDiff = computed(() => (
  evaluation.value && (feedbackResult.value === 'almost' || feedbackResult.value === 'incorrect')
    ? evaluation.value.diff : []
));

const voicesTick = ref(0);
const stopVoicesWatch = onVoicesChanged(() => { voicesTick.value += 1; });
const frontLang = computed(() => (reversed.value ? props.deck?.valueLang : props.deck?.keyLang));
const backLang = computed(() => (reversed.value ? props.deck?.keyLang : props.deck?.valueLang));
const activeLang = computed(() => (flipped.value ? backLang.value : frontLang.value));
const activeSideLabel = computed(() => (flipped.value ? backLabel.value : frontLabel.value));
// Preferences are shared by language, independent of review direction.
const voiceFields = computed(() => {
  void voicesTick.value;
  const key = props.deck?.keyLang || '';
  const value = props.deck?.valueLang || '';
  const sides = key.toLowerCase() === value.toLowerCase()
    ? [{ label: 'Key and value', lang: key }]
    : [{ label: 'Key', lang: key }, { label: 'Value', lang: value }];
  return sides.map(({ label, lang }, index) => {
    const voices = listVoices(lang);
    const preferred = getPreferredVoiceURI(lang);
    return {
      id: index === 0 ? 'study-voice-key' : 'study-voice-value',
      label, lang, voices,
      selected: voices.some(v => (v.voiceURI || v.name) === preferred) ? preferred : '',
      name: activeVoice(lang)?.name || '',
    };
  });
});
const activeVoiceField = computed(() =>
  showingValue.value && voiceFields.value.length > 1 ? voiceFields.value[1] : voiceFields.value[0]
);
const resolvedVoiceName = computed(() => activeVoiceField.value.name);
function onVoiceChange(field, uri) {
  const visible = field === activeVoiceField.value;
  setPreferredVoiceURI(field.lang, uri);
  voicesTick.value += 1;
  if (!currentCard.value) return;
  // Preview the other voice without reading a hidden answer.
  if (visible) speakActive();
  else {
    speechAttempt++;
    speak(activeVoice(field.lang)?.name, field.lang);
  }
}
let speechAttempt = 0;
async function speakActive() {
  const attempt = ++speechAttempt;
  const played = flipped.value ? await speak(answer.value, backLang.value) : await speak(prompt.value, frontLang.value);
  if (!played && attempt === speechAttempt && listening.value && props.active && !flipped.value) {
    emit('error', 'Could not play the prompt. Check the voice in Options and try Replay.');
  }
}

const currentCard = computed(() => {
  const s = session.value;
  if (!s) return null;
  if (s.mode === 'endless') return props.cards.find((c) => c.id === s.currentId) || null;
  if (s.pos >= s.queue.length) return null;
  return props.cards.find((c) => c.id === s.queue[s.pos].id) || null;
});

const prompt = computed(() => (currentCard.value ? promptOf(currentCard.value) : ''));
const answer = computed(() => (currentCard.value ? answerOf(currentCard.value) : ''));
const notesText = computed(() => (currentCard.value && currentCard.value.notes) || '');
const showingValue = computed(() => reversed.value !== flipped.value);
const frontLabel = computed(() => reversed.value ? 'Value' : 'Key');
const backLabel = computed(() => reversed.value ? 'Key' : 'Value');
const cardAriaLabel = computed(() => (flipped.value ? `${answer.value} ${notesText.value}` : listening.value ? 'Listen and type the translation' : prompt.value));

// Endless practice never fills the queue, so its ratings count is the only proof a session ran.
const showSummary = computed(() => {
  const s = session.value;
  return !currentCard.value && !!s && (s.queue.length > 0 || s.pos > 0);
});
const showEmpty = computed(() => !currentCard.value && !showSummary.value);

const learningSteps = useStorage(`kvr.learning-steps.${props.userId}`, false);
const retrying = computed(() => session.value?.queue[session.value.pos]?.retry === true);
watch(learningSteps, enabled => {
  const s = session.value;
  if (!enabled && s?.mode === 'due') s.queue = s.queue.filter((entry, i) => i < s.pos || !entry.retry);
});

const isPractice = computed(() => !!session.value && session.value.mode !== 'due');
const isEndless = computed(() => !!session.value && session.value.mode === 'endless');

// Ticks while the tab is active so idle panels notice cards becoming due.
const clock = ref(now());
const limitOptions = [1, 3, 5, 10, 15, 20, 30, 50, 100];
const newLimit = useStorage(`kvr.new-limit.${props.userId}`, -1);
if (![-1, 0, ...limitOptions].includes(newLimit.value)) newLimit.value = -1;
const today = computed(() => startOfDay(new Date(clock.value * 1000)).getTime() / 1000);
const introduced = computed(() => introducedToday(props.events, today.value));
const remaining = computed(() => {
  if (newLimit.value < 0) return Infinity;
  return props.historyReady ? Math.max(0, newLimit.value - introduced.value) : 0;
});
const scheduledCards = computed(() => {
  if (remaining.value === Infinity) return props.cards;
  const eligible = props.cards.filter(c => isEligible(c, clock.value) && dueOf(c) <= clock.value);
  return allowedCards(eligible, remaining.value);
});
const scheduledQueue = computed(() => dueQueue(scheduledCards.value, clock.value, direction.value));
const dueNowCount = computed(() => scheduledQueue.value.length);
const deferredNew = computed(() => remaining.value === 0 && props.cards.some(c =>
  !c.reviews && !c.revReviews && isEligible(c, clock.value) && dueOf(c) <= clock.value));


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
  if (retrying.value) return 'Learning step';
  if (!s || s.mode === 'due') return 'Study session';
  return s.mode === 'endless' ? 'Endless practice' : 'Practice session';
});
const progressCount = computed(() => {
  const s = session.value;
  if (!s) return '';
  if (s.mode === 'endless') return `${s.pos} rated · no end`;
  if (!s.queue.length) return '';
  return `${s.queue.length - s.pos} ${s.mode === 'due' && !learningSteps.value ? 'due' : 'left'} · ${s.pos + 1} of ${s.queue.length}`;
});
const progressMax = computed(() => {
  const s = session.value;
  if (!s) return 0;
  return s.mode === 'endless' ? Math.max(s.pos, 1) : s.queue.length;
});
const progressNow = computed(() => {
  const s = session.value;
  if (!s) return 0;
  if (s.mode === 'endless') return s.pos;
  return s.queue.length ? s.pos + 1 : 0;
});
const progressWidth = computed(() => {
  const s = session.value;
  if (!s || !s.queue.length) return '0%';
  return `${((s.pos + 1) / s.queue.length) * 100}%`;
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
  if (dueNowCount.value > 0) {
    return `${dueNowCount.value} card${dueNowCount.value === 1 ? '' : 's'} came due while you were here. Resume studying or warm up with bonus practice.`;
  }
  if (deferredNew.value && newLimit.value === 0) return 'Reviews only. Change the limit in Options to introduce new cards.';
  if (deferredNew.value) return props.historyReady
    ? 'Daily new-card limit reached. Change the limit in Options or continue with bonus practice.'
    : 'Waiting for review history before introducing new cards.';
  const next = props.cards.filter((c) => isEligible(c, clock.value)).reduce((min, c) => Math.min(min, dueOf(c)), Infinity);
  if (next === Infinity) return 'Nothing is due right now. Every card is suspended or buried.';
  return `Nothing is due right now. Next review ${fmtDue(next)} · ${props.cards.length} card${props.cards.length === 1 ? '' : 's'} in your deck.`;
});

function resetAttempt() {
  speechAttempt++;
  if (!handsFree.value) stopSpeaking();
  flipped.value = false;
  typed.value = '';
  feedbackResult.value = '';
  feedbackText.value = '';
  evaluation.value = null;
  submittedAnswer.value = '';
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
  const card = endlessPick(props.cards, history.value, now(), previousId, Math.random, reversed.value);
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
  // Assign the mode first so dueOf/reversed see the new session's direction.
  session.value = {
    mode: sessionMode,
    queue: [],
    pos: 0,
    counts: { 1: 0, 2: 0, 3: 0, 4: 0 },
    currentId: null,
    lastId: null,
  };
  const s = session.value;
  if (sessionMode === 'due') s.queue = [...scheduledQueue.value];
  else if (sessionMode !== 'endless') s.queue = practicePool(sessionMode, props.cards, history.value, t, Math.random, reversed.value).map(({ id }) => ({ id }));
  if (sessionMode === 'endless') pickEndless(null);
  resetAttempt();
}

function stopPractice() {
  const s = session.value;
  if (!s || s.mode === 'due') return;
  const total = s.counts[1] + s.counts[2] + s.counts[3] + s.counts[4];
  if (!total) session.value = null;
  else if (s.mode === 'endless') s.currentId = null;
  else s.pos = s.queue.length;
  resetAttempt();
}

function flip() {
  // Write mode reveals only through check/skip, never via click or Space.
  if (!currentCard.value || isWrite.value) return;
  flipped.value = !flipped.value;
}

function revealFeedback(status, text) {
  feedbackResult.value = status;
  feedbackText.value = text;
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
  const expected = answerOf(currentCard.value);
  const result = evaluateAnswer(submitted, expected, matchOptions.value);
  if (result.status !== 'correct') notebook.value?.record(currentCard.value, reversed.value, submitted);
  evaluation.value = result;
  submittedAnswer.value = submitted;
  let text;
  if (result.status === 'correct') {
    if (result.reason === 'alternative') text = `Correct — “${submitted}” matches “${result.matchedTarget}”.`;
    else if (result.reason === 'parens') text = `Correct — “${submitted}” (parenthetical hint ignored).`;
    else text = `Correct — “${submitted}”.`;
  } else if (result.status === 'almost') {
    text = result.reason === 'diacritic' ? 'Almost right — missing accent/diacritic.' : 'Almost right — minor typo.';
  } else {
    text = `Incorrect. You wrote “${submitted}” — the answer is “${expected}”.`;
  }
  revealFeedback(result.status, text);
}

function skip() {
  if (!isWrite.value || flipped.value || !currentCard.value) return;
  const submitted = typed.value.trim();
  const expected = answerOf(currentCard.value);
  revealFeedback('skipped', submitted
    ? `Skipped. You wrote “${submitted}” — the answer is “${expected}”.`
    : `Skipped. The answer is “${expected}”.`);
}

async function rate(rating) {
  const card = currentCard.value;
  const s = session.value;
  if (!card || !s || !flipped.value || busy.value) return;
  busy.value = true;
  try {
    const retry = retrying.value;
    if (s.mode === 'due') {
      if (!retry) await props.review(card.id, rating, reversed.value);
      if (learningSteps.value) queueRetry(s.queue, s.pos, rating);
    } else await practiceFn(card.id, rating, s.mode);
    if (!retry) s.counts[rating] += 1;
    s.pos += 1;
    if (s.mode === 'endless') s.lastId = card.id;
    clock.value = now();
    if (s.mode !== 'due' && dueNowCount.value) {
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

function removePending(s, id) {
  s.queue = s.queue.filter((entry, i) => i < s.pos || entry.id !== id);
}

function dropFromQueue(cardId) {
  const s = session.value;
  if (!s) return;
  if (s.mode === 'endless') {
    s.lastId = cardId;
    pickEndless(cardId);
    return;
  }
  removePending(s, cardId);
  resetAttempt();
  nextTick(() => {
    if (props.active && currentCard.value) focusTarget();
  });
}

async function buryCard() {
  const card = currentCard.value;
  if (!card || !props.bury || busy.value) return;
  busy.value = true;
  try {
    const until = Math.floor(new Date(new Date().setHours(24, 0, 0, 0)).getTime() / 1000);
    await props.bury(card.id, until);
    dropFromQueue(card.id);
  } catch (e) {
    emit('error', e.message);
  } finally {
    busy.value = false;
  }
}

async function suspendCard() {
  const card = currentCard.value;
  if (!card || !props.suspend || busy.value) return;
  busy.value = true;
  try {
    // The queue watcher handles suspension from either tab.
    await props.suspend(card.id, true);
  } catch (e) {
    emit('error', e.message);
  } finally {
    busy.value = false;
  }
}

watch([currentCard, () => session.value?.pos], resetAttempt);

watch([listening, session, () => props.active, () => currentCard.value?.id, prompt, reversed, () => session.value?.pos], () => {
  if (!props.active) {
    stopSpeaking();
    return;
  }
  if (listening.value && currentCard.value && !flipped.value) {
    speakActive();
    focusTarget();
  }
}, { flush: 'post' });

// A direction change re-schedules the due queue against the other side's dates.
watch(direction, () => {
  if (session.value?.mode === 'due') startSession('due');
});

watch(flipped, (on) => {
  if (on && autoSpeak.value && ttsOk) speak(answer.value, backLang.value);
});

const { pause: pauseClock, resume: resumeClock } = useIntervalFn(() => { clock.value = now(); }, 30000, { immediate: false });

watch(() => props.active, (active) => {
  pauseClock();
  if (!active) return;
  clock.value = now();
  resumeClock();
  if (showEmpty.value && dueNowCount.value > 0) startSession('due');
  if (isWrite.value && !flipped.value && currentCard.value) nextTick(focusTarget);
}, { immediate: true });

watch([direction, mode, allowAlternatives, typoTolerance, autoSpeak], savePrefs);

watch([reversed, mode], ([, nextMode], [, previousMode]) => {
  if (nextMode !== previousMode && handsFree.value) stopSpeaking();
  resetAttempt();
  nextTick(() => {
    if (currentCard.value && props.active) focusTarget();
  });
});

// Keep the active attempt and any local retries when history arrives or cards move in.
function appendScheduled(s) {
  clock.value = now();
  if (!currentCard.value) {
    startSession('due');
    return;
  }
  const queued = new Set(s.queue.slice(s.pos).map(entry => entry.id));
  const pendingNew = props.cards.filter(c => queued.has(c.id) && !c.reviews && !c.revReviews).length;
  const candidates = props.cards.filter(c => !queued.has(c.id) && isEligible(c, clock.value) && dueOf(c) <= clock.value);
  const extra = allowedCards(candidates, remaining.value - pendingNew);
  s.queue.push(...dueQueue(extra, clock.value, direction.value));
}

// A limit change affects only unstarted cards. Local retries already have a
// scheduled rating and must survive along with the session totals.
watch([newLimit, remaining], ([limit, slots], [oldLimit, oldSlots]) => {
  const s = session.value;
  if (s?.mode !== 'due') return;
  if (slots < oldSlots) {
    const fresh = new Set(props.cards.filter(c => !c.reviews && !c.revReviews).map(c => c.id));
    const admitted = new Set();
    s.queue = s.queue.filter((entry, i) => {
      if (i < s.pos || entry.retry || !fresh.has(entry.id) || admitted.has(entry.id)) return true;
      if (admitted.size >= slots) return false;
      admitted.add(entry.id);
      return true;
    });
  } else if (slots > oldSlots && (limit !== oldLimit || currentCard.value || showEmpty.value)) {
    appendScheduled(s);
  }
});

// Suspending a card in either tab removes both sides and any pending retries.
watch(() => new Map(props.cards.map(c => [c.id, c.suspended])), (cards, previous) => {
  const s = session.value;
  const t = now();
  const added = props.cards.filter(c => isEligible(c, t) &&
    (!previous.has(c.id) || (s?.mode === 'due' && previous.get(c.id))));
  if (!s) {
    if (added.length) startSession('due');
    return;
  }
  const currentId = currentCard.value?.id;
  for (const [id, suspended] of previous) {
    if (!suspended && (!cards.has(id) || cards.get(id))) {
      if (id === currentId) dropFromQueue(id);
      else removePending(s, id);
    }
  }
  if (s.mode === 'endless') {
    if (s.currentId !== null && !cards.has(s.currentId)) pickEndless(s.lastId);
    return;
  }
  if (added.length) {
    if (s.mode === 'due') appendScheduled(s);
    else if (currentCard.value) s.queue.push(...added.map(({ id }) => ({ id })));
    else startSession('due');
  }
});

function onKeydown(e) {
  if (e.repeat || e.metaKey || e.ctrlKey || e.altKey) return;
  if (handsFree.value || !props.active || document.querySelector('dialog[open]')) return;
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
onBeforeUnmount(() => {
  speechAttempt++;
  stopSpeaking();
  stopVoicesWatch();
});
</script>

<template>
  <section id="view-study" class="relative flex min-h-[calc(100vh_-_56px)] flex-col overflow-hidden"
           aria-label="Study" :hidden="!active">
    <div class="study-column mx-auto flex w-full max-w-[710px] flex-col gap-[22px] px-5 pb-8 pt-5">
      <div class="study-controls flex items-center gap-2">
        <select id="study-direction" v-model="direction" :disabled="busy" aria-label="Direction" autocomplete="off">
          <option value="forward">Key → Value</option>
          <option value="reverse">Value → Key</option>
          <option value="mixed">Mixed</option>
        </select>
        <select id="study-mode" v-model="mode" :disabled="busy" aria-label="Mode" autocomplete="off">
          <option value="reveal">Reveal</option>
          <option value="write">Write</option>
          <option v-if="ttsOk" value="listen">Listen</option>
          <option v-if="ttsOk" value="hands-free">Hands-free</option>
        </select>
        <button v-if="!handsFree" :disabled="busy" id="study-options-btn" type="button" class="btn btn-ghost ml-auto"
                aria-label="Study options" aria-haspopup="dialog" @keydown.space.stop @click="studyOptions.showModal()">
          <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M3 7h3m6 0h9M3 17h9m6 0h3"/><circle cx="9" cy="7" r="3"/><circle cx="15" cy="17" r="3"/>
          </svg>
          <span>Options</span>
        </button>
      </div>

      <HandsFree v-if="handsFree" :cards="cards" :now-seconds="clock" :deck="deck" :direction="direction" :active="active"/>
      <template v-else>
      <dialog id="study-options" ref="studyOptions" class="dialog dialog-sm" aria-labelledby="study-options-title">
        <form method="dialog" class="flex flex-col gap-5">
          <div class="dialog-head flex items-center justify-between">
            <h2 id="study-options-title">Study options</h2>
            <button type="submit" class="icon-btn" aria-label="Close"><svg class="icon" aria-hidden="true"><use href="#i-x"/></svg></button>
          </div>
          <fieldset class="control-field">
            <legend>Study limits</legend>
            <label for="new-card-limit">New cards per day</label>
            <select id="new-card-limit" v-model="newLimit" class="mt-2">
              <option :value="-1">Unlimited</option>
              <option :value="0">Reviews only</option>
              <option v-for="n in limitOptions" :key="n" :value="n">{{ n }}</option>
            </select>
            <p class="mt-2 text-sm text-muted">{{ historyReady ? introduced + ' introduced today across all decks.' : 'Review history unavailable.' }} Both directions share one slot.</p>
          </fieldset>
          <label class="study-toggle">
            <input id="learning-steps" type="checkbox" v-model="learningSteps">
            <span>Learning steps<small>Retry Again and Hard cards after two other prompts, or at the end of the session.</small></span>
          </label>
          <fieldset v-if="ttsOk">
            <legend>Pronunciation</legend>
            <div v-for="field in voiceFields" :key="field.label" class="control-field flex min-w-0 flex-col gap-2 mb-3">
              <label :for="field.id">
                {{ field.label }} voice{{ field.lang ? ` (${field.lang})` : '' }}
              </label>
              <select :id="field.id" :value="field.selected"
                      :disabled="!field.voices.length" autocomplete="off" @change="onVoiceChange(field, $event.target.value)">
                <option value="">{{ field.voices.length ? 'Auto' : 'Browser default' }}{{ field.name && !field.selected ? ` (${field.name})` : '' }}</option>
                <option v-for="v in field.voices" :key="v.voiceURI || v.name" :value="v.voiceURI || v.name">
                  {{ v.name }} · {{ v.lang }}{{ v.localService ? ' (local)' : ' (online)' }}
                </option>
              </select>
            </div>
            <label class="study-toggle">
              <input type="checkbox" v-model="autoSpeak"> Auto-speak answers
            </label>
          </fieldset>
          <fieldset v-if="isWrite">
            <legend>Answer matching</legend>
            <label class="study-toggle">
              <input type="checkbox" v-model="allowAlternatives">
              <span>Accept alternative answers<small>Ignore hints in parentheses.</small></span>
            </label>
            <label class="study-toggle">
              <input type="checkbox" v-model="typoTolerance"> Allow minor typos and accent differences
            </label>
          </fieldset>
          <button type="submit" class="btn btn-primary self-end">Done</button>
        </form>
      </dialog>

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

      <p v-if="newLimit >= 0 && historyReady" class="text-sm text-muted" id="new-card-progress">
        {{ introduced }} introduced today · {{ remaining }} new cards left across all decks
      </p>
      <p v-if="retrying" id="learning-note" class="text-sm text-muted">
        Retry only · Again or Hard repeats this card. Good or Easy finishes it. Your schedule and goal stay unchanged.
      </p>
      <div id="study-progress" class="flex flex-col gap-2" :hidden="!currentCard">
        <div class="progress-text flex justify-between">
          <span class="inline-flex items-center gap-2">
            <span id="progress-label">{{ progressLabel }}</span>
            <span v-if="currentCard && currentCard.leech" class="leech-badge"
                  title="Repeatedly missed — consider editing or suspending">Leech</span>
          </span>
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
              <span class="side-label">{{ frontLabel }}</span>
              <span v-if="listening && !flipped" class="term">Listen</span>
              <span v-else id="card-term" class="term"><WordStats v-if="currentCard" :card-id="currentCard.id">{{ prompt }}</WordStats></span>
            </span>
            <span class="face back absolute inset-0 flex flex-col items-center justify-center gap-3.5">
              <span class="side-label">{{ backLabel }}</span>
              <span v-if="!listening || flipped" id="card-translation" class="term"><WordStats v-if="currentCard" :card-id="currentCard.id">{{ answer }}</WordStats></span>
              <span v-if="!listening || flipped" id="card-notes" class="notes">{{ notesText }}</span>
            </span>
          </span>
        </button>

        <div v-if="ttsOk" class="speak-controls absolute left-3 top-3 flex items-center gap-1">
          <button type="button" class="icon-btn speak-btn" @keydown.space.stop
                  :class="{ 'speak-btn-tagged': activeLang || listening }"
                  :aria-label="`Speak ${activeSideLabel.toLowerCase()}`"
                  :title="activeLang ? `Speak ${activeSideLabel.toLowerCase()} (${activeLang}${resolvedVoiceName ? ' · ' + resolvedVoiceName : ''})` : `Speak ${activeSideLabel.toLowerCase()}${resolvedVoiceName ? ' (' + resolvedVoiceName + ')' : ''} — set language in Cards → Edit deck`"
                  @click.stop="speakActive">
            <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/></svg>
            <span v-if="listening && !flipped" class="speak-lang">Replay</span>
            <span v-else-if="activeLang" class="speak-lang">{{ activeLang }}</span>
          </button>
        </div>

        <AiResponse v-if="aiEnabled && active && currentCard && !listening"
                    :key="`${currentCard.id}-${showingValue}-${session.pos}-${mode}`"
                    id="ai-hint" class="absolute top-3 right-3"
                    :request="signal => api.hint(currentCard.id, showingValue, signal)"
                    aria-label="AI hint">
          <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>Hint
        </AiResponse>

        <form id="answer-form" class="answer-form flex flex-col gap-2" :hidden="!isWrite || flipped || !currentCard"
              @submit.prevent="checkAnswer">
          <label for="answer-input">Type the {{ backLabel.toLowerCase() }}</label>
          <div class="answer-row flex gap-2.5">
            <input type="text" id="answer-input" ref="answerInput" v-model="typed"
                   class="h-[46px] min-w-0 flex-1"
                   autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" placeholder="Your answer…">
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
            <span id="flip-label">Show answer</span>
            <kbd>Space</kbd>
          </button>
        </div>

        <p id="answer-feedback" class="answer-feedback" role="status" :hidden="!feedbackResult"
           :data-result="feedbackResult || null">{{ feedbackText }}<span v-if="feedbackDiff.length" class="diff-inline"
             aria-label="Your answer compared character by character"><template v-for="(seg, i) in feedbackDiff" :key="i"><span
               v-if="seg.type === 'eq'" class="diff-eq">{{ seg.text }}</span><del
               v-else-if="seg.type === 'del'" class="diff-del">{{ seg.text }}</del><ins
               v-else class="diff-ins">{{ seg.text }}</ins></template></span></p>

        <AiResponse v-if="aiEnabled && active && currentCard && isWrite && flipped && (feedbackResult === 'incorrect' || feedbackResult === 'almost') && submittedAnswer"
                    :key="`explain-${currentCard.id}-${session.pos}`"
                    id="ai-explain" class="self-start"
                    :request="signal => api.explain(currentCard.id, reversed, submittedAnswer, signal)"
                    aria-label="Explain my answer">
          <svg class="icon" aria-hidden="true"><use href="#i-info"/></svg>Explain my answer
        </AiResponse>

        <div id="rating-row" class="rating-row grid grid-cols-[repeat(4,1fr)] gap-2.5" role="group" aria-label="Rate your recall" :hidden="!flipped">
          <button type="button" class="rate-btn rate-again flex flex-col items-center gap-[5px]" data-rating="1" :disabled="busy" @click="rate(1)">
            <kbd>1</kbd><span class="rate-name">Again</span><span class="rate-hint" v-if="!isPractice && !retrying">10 min</span>
          </button>
          <button type="button" class="rate-btn rate-hard flex flex-col items-center gap-[5px]" data-rating="2" :disabled="busy" @click="rate(2)">
            <kbd>2</kbd><span class="rate-name">Hard</span><span class="rate-hint" v-if="!isPractice && !retrying">shorter</span>
          </button>
          <button type="button" class="rate-btn rate-good flex flex-col items-center gap-[5px]" data-rating="3" :disabled="busy" @click="rate(3)">
            <kbd>3</kbd><span class="rate-name">Good</span><span class="rate-hint" v-if="!isPractice && !retrying">on time</span>
          </button>
          <button type="button" class="rate-btn rate-easy flex flex-col items-center gap-[5px]" data-rating="4" :disabled="busy" @click="rate(4)">
            <kbd>4</kbd><span class="rate-name">Easy</span><span class="rate-hint" v-if="!isPractice && !retrying">longer</span>
          </button>
        </div>

        <div class="study-actions flex flex-wrap justify-center gap-2.5">
          <button type="button" id="bury-card-btn" class="btn" @keydown.space.stop :disabled="busy || !bury"
                  title="Hide this card until tomorrow" @click="buryCard">
            <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg><span>Bury</span><span class="action-note">until tomorrow</span>
          </button>
          <button type="button" id="suspend-card-btn" class="btn" @keydown.space.stop :disabled="busy || !suspend"
                  title="Suspend this card until you resume it" @click="suspendCard">
            <svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg><span>Suspend</span>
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
                      :now-seconds="clock" :direction="direction" @start="startSession"/>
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
                      :now-seconds="clock" :direction="direction" @start="startSession"/>
      </div>

      <MistakeNotebook ref="notebook" class="self-center" :user-id="userId" :deck-id="deck.id"
                       :cards="cards" :options="matchOptions"/>
      <p v-if="currentCard" class="kbd-hints" aria-hidden="true">
        <template v-if="isWrite"><kbd>Enter</kbd> check <span class="dot">·</span> </template>
        <template v-else><kbd>Space</kbd> flip <span class="dot">·</span> </template>
        <kbd>1</kbd>–<kbd>4</kbd> rate
        <template v-if="isPractice && currentCard"> <span class="dot">·</span> <kbd>Esc</kbd> stop</template>
        <span class="dot">·</span> <kbd>N</kbd> new card
      </p>
      </template>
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

#study-options-btn { color: var(--muted); padding: 8px 10px; font-size: .85rem; }
#study-options-btn:hover, .study-actions .btn:hover { color: var(--text); background: var(--slate-2); }
#study-options fieldset { min-width: 0; margin: 0; padding: 0; border: 0; font-size: .9rem; }
#study-options legend { color: var(--orange-soft); font-weight: 650; margin-bottom: 10px; }
#study-options fieldset + fieldset { margin-top: -6px; }
#study-options select { width: 100%; min-width: 0; text-overflow: ellipsis; }
.study-toggle { display: flex; align-items: flex-start; gap: 10px; cursor: pointer; padding: 10px 0; }
.study-toggle input { flex: none; width: 17px; height: 17px; accent-color: var(--orange); margin: 2px 0 0; }
.study-toggle small { display: block; color: var(--muted); margin-top: 3px; }

.answer-feedback[data-result="almost"] {
  color: var(--orange-soft);
  background: var(--orange-dim);
  border-color: rgba(255, 133, 51, 0.35);
}
.diff-inline {
  display: inline-block;
  margin-left: 8px;
  font-family: var(--mono);
  font-size: 0.85em;
  overflow-wrap: anywhere;
}
.diff-del {
  color: var(--danger);
  background: var(--danger-dim);
  text-decoration: line-through;
  border-radius: 3px;
  padding: 0 1px;
}
.diff-ins {
  color: var(--green);
  background: var(--green-dim);
  text-decoration: underline;
  border-radius: 3px;
  padding: 0 1px;
}

.leech-badge {
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--orange-soft);
  background: var(--orange-dim);
  border: 1px solid rgba(255, 133, 51, 0.3);
  border-radius: 999px;
  padding: 1px 8px;
}

.speak-btn { width: 44px; height: 44px; }
.speak-btn-tagged { width: auto; padding: 0 8px; gap: 5px; }
.speak-btn .icon { width: 16px; height: 16px; }
.speak-lang { font-size: 0.68rem; font-weight: 650; letter-spacing: 0.02em; }

.study-actions .btn { background: transparent; color: var(--muted); padding: 7px 12px; font-size: 0.82rem; }
.action-note { color: var(--faint); font-size: 0.74rem; }

@media (max-width: 640px) {
  .practice-bar { flex-wrap: wrap; gap: 8px 10px; }
  .practice-bar-text { flex-basis: calc(100% - 30px); }
  .practice-stop { flex: 1; }
  .study-controls select { min-width: 0; height: 44px; padding: 0 6px; }
  #study-options-btn { min-width: 44px; min-height: 44px; }
  .kbd-hints, kbd, .action-note { display: none; }
  .study-actions .btn { min-height: 44px; }
}
@media (max-width: 370px) {
  #study-options-btn span { display: none; }
}
</style>

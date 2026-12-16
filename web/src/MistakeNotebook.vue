<script setup>
import { computed, nextTick, ref, watch } from 'vue';
import { evaluateAnswer } from './writeMatch.js';
import { now } from './time.js';
import {
  directionLabel, entryKey, expectedOf, loadNotebook, promptOf,
  recordMistake, resolveEntries, saveNotebook,
} from './notebook.js';

const props = defineProps({
  options: { type: Object, required: true },
  userId: { type: Number, required: true },
  deckId: { type: Number, required: true },
  cards: { type: Array, required: true },
});

const dialog = ref(null);
const entries = ref([]);
const retryRow = ref(null);
const retryText = ref('');
const retryResult = ref(null);
const retryRevealed = ref(false);
const retryInput = ref(null);

const count = computed(() => entries.value.length);
const rows = computed(() => entries.value.map((e) => {
  const card = props.cards.find((c) => c.id === e.cardId);
  return {
    entry: e,
    key: entryKey(e),
    prompt: card ? promptOf(card, e.reverse) : '',
    expected: card ? expectedOf(card, e.reverse) : '',
    direction: directionLabel(e.reverse),
    time: new Date(e.at * 1000).toLocaleString(),
  };
}));

// The retry panel reads the live card so an edit mid-drill cannot show a stale answer.
const retryCard = computed(() =>
  (retryRow.value ? props.cards.find((c) => c.id === retryRow.value.entry.cardId) : null));
const retryPrompt = computed(() =>
  (retryCard.value ? promptOf(retryCard.value, retryRow.value.entry.reverse) : ''));
const retryExpected = computed(() =>
  (retryCard.value ? expectedOf(retryCard.value, retryRow.value.entry.reverse) : ''));

function persist() {
  saveNotebook(props.userId, props.deckId, entries.value);
}

function reload() {
  cancelRetry();
  entries.value = resolveEntries(loadNotebook(props.userId, props.deckId), props.cards, props.options);
}

watch([() => props.userId, () => props.deckId], reload, { immediate: true });
watch([() => props.cards, () => props.options], () => {
  const resolved = resolveEntries(entries.value, props.cards, props.options);
  if (JSON.stringify(resolved) !== JSON.stringify(entries.value)) {
    entries.value = resolved;
    persist();
  }
  if (retryRow.value && !resolved.some((e) => entryKey(e) === retryRow.value.key)) cancelRetry();
});

function open() {
  dialog.value.showModal();
}

function close() {
  dialog.value.close();
}

function record(card, reverse, submitted) {
  const next = recordMistake(entries.value, card, reverse, submitted, now(), props.options);
  if (next !== entries.value) {
    entries.value = next;
    persist();
  }
}

function removeEntry(key) {
  entries.value = entries.value.filter((e) => entryKey(e) !== key);
  persist();
}

function removeAndCancel(key) {
  removeEntry(key);
  if (retryRow.value?.key === key) cancelRetry();
}

function startRetry(row) {
  retryRow.value = row;
  retryText.value = '';
  retryResult.value = null;
  retryRevealed.value = false;
  nextTick(() => retryInput.value?.focus());
}

function cancelRetry() {
  retryRow.value = null;
  retryText.value = '';
  retryResult.value = null;
  retryRevealed.value = false;
}

function checkRetry() {
  if (!retryRow.value || !retryCard.value) return;
  const text = retryText.value.trim();
  if (!text) {
    retryInput.value?.focus();
    return;
  }
  const result = evaluateAnswer(text, retryExpected.value, props.options);
  if (result.status === 'correct') {
    retryResult.value = { status: 'correct', text: `Correct — “${text}”.` };
    removeEntry(retryRow.value.key);
    return;
  }
  retryResult.value = result.status === 'almost'
    ? { status: 'almost', text: result.reason === 'diacritic' ? 'Almost — missing accent/diacritic.' : 'Almost — minor typo.' }
    : { status: 'incorrect', text: 'Not quite — try again or show the answer.' };
}

defineExpose({ record });
</script>

<template>
  <div class="inline-flex">
    <button id="notebook-toggle" type="button" class="btn btn-ghost" @keydown.space.stop @click="open"
            :aria-label="`Mistake notebook, ${count} saved`">
      <svg class="icon" aria-hidden="true"><use href="#i-alert"/></svg>
      Mistakes
      <span v-if="count" class="badge badge-due">{{ count }}</span>
    </button>

    <dialog @close="cancelRetry" id="notebook-dialog" ref="dialog" class="dialog" aria-labelledby="notebook-title">
      <div class="dialog-head mb-[18px] flex items-center justify-between gap-3">
        <h2 id="notebook-title">Mistake notebook</h2>
        <button type="button" class="icon-btn" id="notebook-close" aria-label="Close" @click="close">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
        </button>
      </div>
      <p class="panel-text">This browser saves up to 50 mistakes per deck. A correct retry removes the entry without changing your schedule.</p>

      <div v-if="retryRow" id="notebook-retry" class="mb-4 rounded-card border border-line-strong bg-slate-2 p-3.5">
        <p class="m-0 font-semibold">{{ retryPrompt }}</p>
        <p class="m-0 mb-2.5 text-sm text-muted">{{ directionLabel(retryRow.entry.reverse) }}</p>
        <template v-if="retryResult?.status === 'correct'">
          <p role="status" data-result="correct" class="m-0 mb-2 text-sm font-semibold text-green">{{ retryResult.text }}</p>
          <p class="m-0 mb-2.5 text-sm">Answer: <span class="text-green">{{ retryExpected }}</span></p>
          <button type="button" class="btn btn-ghost" @click="cancelRetry">Done</button>
        </template>
        <template v-else>
          <form class="flex flex-wrap items-end gap-2" novalidate @submit.prevent="checkRetry">
            <div class="field flex min-w-[180px] flex-1 flex-col gap-1.5">
              <label for="notebook-retry-input">Your answer</label>
              <input id="notebook-retry-input" spellcheck="false" autocorrect="off" autocapitalize="off" ref="retryInput" v-model="retryText" type="text" autocomplete="off">
            </div>
            <button type="submit" class="btn btn-primary">
              <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg>Check
            </button>
            <button type="button" class="btn btn-ghost" @click="retryRevealed = !retryRevealed">
              <svg class="icon" aria-hidden="true"><use :href="retryRevealed ? '#i-eye-off' : '#i-eye'"/></svg>
              {{ retryRevealed ? 'Hide answer' : 'Show answer' }}
            </button>
          </form>
          <p v-if="retryRevealed" class="m-0 mt-2.5 text-sm">Answer: <span class="text-green">{{ retryExpected }}</span></p>
          <p v-if="retryResult" role="status" :data-result="retryResult.status"
             class="m-0 mt-2 text-sm" :class="retryResult.status === 'almost' ? 'text-orange' : 'text-danger'">
            {{ retryResult.text }}
          </p>
          <button type="button" class="btn btn-ghost mt-2.5" @click="cancelRetry">Cancel</button>
        </template>
      </div>

      <ul v-else-if="rows.length" class="m-0 flex list-none flex-col gap-3 p-0">
        <li v-for="row in rows" :key="row.key" class="rounded-card border border-line bg-obsidian p-3.5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0 [overflow-wrap:anywhere]">
              <p class="m-0 font-semibold">{{ row.prompt }}</p>
              <p class="m-0 mt-1 text-sm">You typed: <span class="text-danger">{{ row.entry.submitted }}</span></p>
              <p class="m-0 text-sm">Expected: <span class="text-green">{{ row.expected }}</span></p>
              <p class="m-0 mt-1 text-xs text-faint">{{ row.direction }} · {{ row.time }}</p>
            </div>
            <div class="flex flex-none gap-1">
              <button type="button" class="icon-btn" data-action="retry" aria-label="Retry this mistake" @click="startRetry(row)">
                <svg class="icon" aria-hidden="true"><use href="#i-flip"/></svg>
              </button>
              <button type="button" class="icon-btn danger" data-action="remove" aria-label="Remove this mistake" @click="removeAndCancel(row.key)">
                <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg>
              </button>
            </div>
          </div>
        </li>
      </ul>
      <p v-else class="panel-text">No mistakes yet. Keep studying — incorrect and almost answers will appear here.</p>
    </dialog>
  </div>
</template>

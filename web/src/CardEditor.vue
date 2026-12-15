<script setup>
import { computed, ref } from 'vue';

const props = defineProps({
  deckId: { type: Number, required: true },
  decks: { type: Array, required: true },
  save: { type: Function, required: true },
});

const cardDialog = ref(null);
const termInput = ref(null);
const translationInput = ref(null);

const editingId = ref(null);
const targetDeck = ref(null);
const term = ref('');
const translation = ref('');
const notes = ref('');
const formError = ref('');
const saving = ref(false);

const isEdit = computed(() => editingId.value !== null);
const dialogTitle = computed(() => (isEdit.value ? 'Edit card' : 'Add card'));
const saveLabel = computed(() => (isEdit.value ? 'Save changes' : 'Add card'));

function open(card = null) {
  targetDeck.value = card?.deckId ?? props.deckId;
  editingId.value = card ? card.id : null;
  term.value = card ? card.term : '';
  translation.value = card ? card.translation : '';
  notes.value = card ? card.notes : '';
  formError.value = '';
  cardDialog.value.showModal();
  termInput.value.focus();
}

function close() {
  cardDialog.value.close();
}

async function saveCard() {
  if (saving.value) return;
  const payload = {
    deckId: targetDeck.value,
    term: term.value.trim(),
    translation: translation.value.trim(),
    notes: notes.value.trim(),
  };
  if (!payload.term || !payload.translation) {
    formError.value = 'Key and value are both required.';
    (payload.term ? translationInput.value : termInput.value).focus();
    return;
  }
  saving.value = true;
  try {
    await props.save(editingId.value, payload);
    cardDialog.value.close();
  } catch (err) {
    formError.value = err.message;
  } finally {
    saving.value = false;
  }
}

defineExpose({ open });
</script>

<template>
  <dialog id="card-dialog" ref="cardDialog" class="dialog" aria-labelledby="card-dialog-title">
    <form id="card-form" method="dialog" novalidate @submit.prevent="saveCard">
      <div class="dialog-head mb-[18px] flex items-center justify-between gap-3">
        <h2 id="card-dialog-title">{{ dialogTitle }}</h2>
        <button type="button" class="icon-btn" id="card-dialog-close" aria-label="Close" @click="close">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
        </button>
      </div>
      <p class="panel-text">Keep each key–value pair short. Use notes for definitions and extra context.</p>
      <div v-if="decks.length > 1" class="control-field mb-3.5 flex flex-col gap-1.5">
        <label for="card-deck-select">Deck</label>
        <select id="card-deck-select" v-model="targetDeck" class="min-w-0 truncate">
          <option v-for="item in decks" :key="item.id" :value="item.id">{{ item.title }}</option>
        </select>
        <span v-if="isEdit && targetDeck !== deckId" class="text-sm text-muted">
          The schedule moves with the card. Past reviews stay in the original deck’s stats.
        </span>
      </div>
      <div class="field mb-3.5 flex flex-col gap-1.5">
        <label for="term-input" class="flex items-center gap-2">Key <span class="optional-tag">prompt</span></label>
        <input type="text" id="term-input" ref="termInput" v-model="term" required autocomplete="off" placeholder="e.g. Japan">
      </div>
      <div class="field mb-3.5 flex flex-col gap-1.5">
        <label for="translation-input" class="flex items-center gap-2">Value <span class="optional-tag">short answer</span></label>
        <input type="text" id="translation-input" ref="translationInput" v-model="translation" required autocomplete="off" placeholder="e.g. Tokyo">
      </div>
      <div class="field mb-3.5 flex flex-col gap-1.5">
        <label for="notes-input" class="flex items-center gap-2">Notes <span class="optional-tag">optional</span></label>
        <textarea id="notes-input" v-model="notes" rows="3" placeholder="Context, example sentence, mnemonic…"></textarea>
      </div>
      <p id="card-form-error" class="form-error" role="alert" :hidden="!formError">{{ formError }}</p>
      <div class="mt-[18px] flex justify-end gap-2.5">
        <button type="button" class="btn btn-ghost" id="card-cancel-btn" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" id="card-save-btn" :disabled="saving">
          <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg><span id="card-save-label">{{ saveLabel }}</span>
        </button>
      </div>
    </form>
  </dialog>
</template>

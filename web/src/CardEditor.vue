<script setup>
import { computed, ref } from 'vue';

const props = defineProps({
  save: { type: Function, required: true },
});

const cardDialog = ref(null);
const termInput = ref(null);
const translationInput = ref(null);

const editingId = ref(null);
const term = ref('');
const translation = ref('');
const notes = ref('');
const formError = ref('');
const saving = ref(false);

const isEdit = computed(() => editingId.value !== null);
const dialogTitle = computed(() => (isEdit.value ? 'Edit card' : 'Add card'));
const saveLabel = computed(() => (isEdit.value ? 'Save changes' : 'Add card'));

function open(card = null) {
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
    term: term.value.trim(),
    translation: translation.value.trim(),
    notes: notes.value.trim(),
  };
  if (!payload.term || !payload.translation) {
    formError.value = 'Term and translation are both required.';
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
      <div class="dialog-head">
        <h2 id="card-dialog-title">{{ dialogTitle }}</h2>
        <button type="button" class="icon-btn" id="card-dialog-close" aria-label="Close" @click="close">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
        </button>
      </div>
      <div class="field">
        <label for="term-input">Term <span class="lang-tag">English</span></label>
        <input type="text" id="term-input" ref="termInput" v-model="term" required autocomplete="off" placeholder="e.g. Serendipity">
      </div>
      <div class="field">
        <label for="translation-input">Translation <span class="lang-tag">Polish</span></label>
        <input type="text" id="translation-input" ref="translationInput" v-model="translation" required autocomplete="off" placeholder="e.g. Szczęśliwy traf">
      </div>
      <div class="field">
        <label for="notes-input">Notes <span class="optional-tag">optional</span></label>
        <textarea id="notes-input" v-model="notes" rows="3" placeholder="Context, example sentence, mnemonic…"></textarea>
      </div>
      <p id="card-form-error" class="form-error" role="alert" :hidden="!formError">{{ formError }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn btn-ghost" id="card-cancel-btn" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" id="card-save-btn" :disabled="saving">
          <svg class="icon" aria-hidden="true"><use href="#i-check"/></svg><span id="card-save-label">{{ saveLabel }}</span>
        </button>
      </div>
    </form>
  </dialog>
</template>

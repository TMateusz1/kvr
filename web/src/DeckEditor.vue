<script setup>
import { ref } from 'vue'
import { api } from './api'

const emit = defineEmits(['saved'])
const dialog = ref(null)
const id = ref(null)
const title = ref('')
const description = ref('')
const error = ref('')
const saving = ref(false)

function open(deck) {
  id.value = deck?.id
  title.value = deck?.title ?? ''
  description.value = deck?.description ?? ''
  error.value = ''
  dialog.value.showModal()
}

async function save() {
  if (saving.value || !title.value.trim()) return
  saving.value = true
  try {
    const input = { title: title.value.trim(), description: description.value.trim() }
    const deck = id.value ? await api.updateDeck(id.value, input) : await api.createDeck(input)
    dialog.value.close()
    emit('saved', deck)
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

defineExpose({ open })
</script>

<template>
  <dialog ref="dialog" class="dialog" aria-labelledby="deck-dialog-title" @cancel="saving && $event.preventDefault()">
    <form class="flex flex-col gap-4" @submit.prevent="save">
      <div class="dialog-head flex items-center justify-between gap-3">
        <h2 id="deck-dialog-title">{{ id ? 'Edit deck' : 'New deck' }}</h2>
        <button type="button" class="icon-btn" aria-label="Close" :disabled="saving" @click="dialog.close()">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
        </button>
      </div>
      <div class="field flex flex-col gap-1.5">
        <label for="deck-title-input">Title</label>
        <input id="deck-title-input" v-model="title" maxlength="100" required autofocus
               :disabled="saving" placeholder="World capitals">
      </div>
      <div class="field flex flex-col gap-1.5">
        <label for="deck-description-input">Description <span class="optional-tag">optional</span></label>
        <textarea id="deck-description-input" v-model="description" rows="3" maxlength="1000"
                  :disabled="saving" placeholder="Use the country as the key and its capital as the value."></textarea>
        <span class="text-sm text-muted">Describe what belongs on each side. AI uses this context when enabled.</span>
      </div>
      <p v-if="error" class="form-error" role="alert">{{ error }}</p>
      <div class="flex justify-end gap-2.5">
        <button type="button" class="btn btn-ghost" :disabled="saving" @click="dialog.close()">Cancel</button>
        <button id="deck-save-btn" type="submit" class="btn btn-primary" :disabled="saving || !title.trim()">
          {{ id ? 'Save changes' : 'Create deck' }}
        </button>
      </div>
    </form>
  </dialog>
</template>

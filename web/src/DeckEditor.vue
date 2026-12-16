<script setup>
import { ref } from 'vue'
import { api } from './api'
import { COMMON_LANGS } from './tts.js'

const emit = defineEmits(['saved'])
const dialog = ref(null)
const id = ref(null)
const title = ref('')
const description = ref('')
const keyLang = ref('')
const valueLang = ref('')
const error = ref('')
const saving = ref(false)

function open(deck) {
  id.value = deck?.id
  title.value = deck?.title ?? ''
  description.value = deck?.description ?? ''
  keyLang.value = deck?.keyLang ?? ''
  valueLang.value = deck?.valueLang ?? ''
  error.value = ''
  dialog.value.showModal()
}

async function save() {
  if (saving.value || !title.value.trim()) return
  saving.value = true
  try {
    const input = {
      title: title.value.trim(),
      description: description.value.trim(),
      keyLang: keyLang.value.trim(),
      valueLang: valueLang.value.trim(),
    }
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
      <div class="grid grid-cols-2 gap-4">
        <div class="field flex min-w-0 flex-col gap-1.5">
          <label for="deck-key-lang-input">Key language <span class="optional-tag">optional</span></label>
          <input id="deck-key-lang-input" v-model="keyLang" list="bcp47-langs"
                 :disabled="saving" placeholder="e.g. ja-JP">
        </div>
        <div class="field flex min-w-0 flex-col gap-1.5">
          <label for="deck-value-lang-input">Value language <span class="optional-tag">optional</span></label>
          <input id="deck-value-lang-input" v-model="valueLang" list="bcp47-langs"
                 :disabled="saving" placeholder="e.g. en-US">
        </div>
      </div>
      <datalist id="bcp47-langs">
        <option v-for="lang in COMMON_LANGS" :key="lang.code" :value="lang.code">{{ lang.label }}</option>
      </datalist>
      <span class="text-sm text-muted">Optional BCP-47 tags enable browser text-to-speech pronunciation during study.</span>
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

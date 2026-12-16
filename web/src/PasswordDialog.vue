<script setup>
import { ref } from 'vue'
import NewPasswordField from './NewPasswordField.vue'
import SecretInput from './SecretInput.vue'
import { api } from './api'

const emit = defineEmits(['saved'])

const dialog = ref(null)
const currentPassword = ref('')
const newPassword = ref('')
const error = ref('')
const saving = ref(false)
const currentInput = ref(null)
const newInput = ref(null)

function clear() {
  currentPassword.value = ''
  newPassword.value = ''
  error.value = ''
}

function open() {
  dialog.value.showModal()
}

async function save() {
  if (saving.value) return
  error.value = ''
  if (!currentPassword.value) {
    error.value = 'Current password is required.'
    currentInput.value?.focus()
    return
  }
  error.value = newInput.value.validate()
  if (error.value) return
  saving.value = true
  try {
    await api.changePassword(currentPassword.value, newPassword.value)
    dialog.value.close()
    emit('saved')
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

defineExpose({ open })
</script>

<template>
  <dialog ref="dialog" class="dialog" @close="clear" aria-labelledby="password-dialog-title" @cancel="saving && $event.preventDefault()">
    <form class="flex flex-col gap-4" novalidate @submit.prevent="save">
      <div class="dialog-head flex items-center justify-between gap-3">
        <h2 id="password-dialog-title">Change password</h2>
        <button type="button" class="icon-btn" aria-label="Close" :disabled="saving" @click="dialog.close()">
          <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
        </button>
      </div>
      <p class="m-0 text-sm leading-relaxed text-muted">
        This session stays signed in. Every other session is signed out.
      </p>
      <div class="field flex flex-col gap-1.5">
        <label for="password-current">Current password</label>
        <SecretInput id="password-current" ref="currentInput" v-model="currentPassword" name="current-password"
                 label="current password" required autofocus
                 autocomplete="current-password" :disabled="saving" placeholder="Enter your current password" />
      </div>
      <NewPasswordField id="password-new" ref="newInput" v-model="newPassword" label="New password" :disabled="saving" />
      <p v-if="error" id="password-error" class="form-error mb-0" role="alert">{{ error }}</p>
      <div class="flex justify-end gap-2.5">
        <button type="button" class="btn btn-ghost" :disabled="saving" @click="dialog.close()">Cancel</button>
        <button id="password-save-btn" type="submit" class="btn btn-primary" :disabled="saving">
          <svg v-if="saving" class="icon spinning" aria-hidden="true"><use href="#i-sync"/></svg>
          <span>{{ saving ? 'Saving…' : 'Change password' }}</span>
        </button>
      </div>
    </form>
  </dialog>
</template>

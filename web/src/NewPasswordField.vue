<script setup>
import { computed, ref } from 'vue'
import SecretInput from './SecretInput.vue'

defineProps({
  id: { type: String, required: true },
  label: { type: String, required: true },
  disabled: Boolean,
})
const password = defineModel({ type: String, required: true })
const input = ref(null)
const length = computed(() => [...password.value].length)
const valid = computed(() => length.value >= 15 && length.value <= 128)

function validate() {
  if (valid.value) return ''
  input.value.focus()
  return 'Password must be 15–128 characters and avoid common passwords.'
}
defineExpose({ validate, focus: () => input.value.focus() })
</script>

<template>
  <div class="field flex flex-col gap-1.5">
    <div class="flex items-center justify-between gap-2">
      <label :for="id">{{ label }}</label>
      <span class="password-count" :class="{ 'is-ok': valid, 'is-bad': length > 128 }">
        {{ length }} / 15–128
      </span>
    </div>
    <SecretInput :id="id" ref="input" v-model="password" name="new-password"
                 :label="label.toLowerCase()" required autocomplete="new-password"
                 :disabled="disabled" placeholder="At least 15 characters" :aria-describedby="id + '-hint'" />
    <p :id="id + '-hint'" class="password-hint" :class="{ 'is-ok': valid, 'is-bad': length > 128 }">
      15–128 characters. Use a unique passphrase and avoid common passwords.
    </p>
  </div>
</template>

<style scoped>
.password-hint {
  margin: 0;
  font-size: 0.78rem;
  line-height: 1.45;
  color: var(--faint);
  transition: color 0.15s;
}
.password-hint.is-ok,
.password-count.is-ok {
  color: var(--green);
}
.password-hint.is-bad,
.password-count.is-bad {
  color: var(--danger);
}

.password-count {
  font-size: 0.74rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--faint);
  transition: color 0.15s;
}
</style>

<script setup>
import { ref, watch } from 'vue'

defineOptions({ inheritAttrs: false })
defineProps({
  label: { type: String, required: true },
  disabled: Boolean,
})
const value = defineModel({ type: String, required: true })
const visible = ref(false)
const input = ref(null)
watch(value, next => { if (!next) visible.value = false })
defineExpose({ focus: () => input.value.focus() })
</script>

<template>
  <div class="relative flex items-center">
    <input ref="input" v-bind="$attrs" v-model="value" :type="visible ? 'text' : 'password'"
           :disabled="disabled" class="w-full pr-11">
    <button type="button" class="icon-btn password-toggle"
            :aria-label="(visible ? 'Hide ' : 'Show ') + label"
            :aria-pressed="String(visible)" :disabled="disabled" @click="visible = !visible">
      <svg class="icon" aria-hidden="true"><use :href="visible ? '#i-eye-off' : '#i-eye'"/></svg>
    </button>
  </div>
</template>

<style scoped>
.password-toggle {
  position: absolute;
  right: 5px;
  width: 32px;
  height: 32px;
}
</style>

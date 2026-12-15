<script setup>
import { onBeforeUnmount, ref } from 'vue';

defineOptions({ inheritAttrs: false });
const props = defineProps({
  request: { type: Function, required: true },
  language: { type: String, default: 'en' },
});

const controller = new AbortController();
onBeforeUnmount(() => controller.abort());
const loading = ref(false);
const text = ref('');
const error = ref('');

async function run() {
  if (loading.value) return;
  loading.value = true;
  error.value = '';
  try {
    text.value = (await props.request(controller.signal)).text;
  } catch (e) {
    error.value = e.message;
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <button type="button" class="btn btn-ghost" v-bind="$attrs" :disabled="loading"
          @keydown.space.stop @click="run">
    <svg v-if="loading" class="icon spinning" aria-hidden="true"><use href="#i-sync"/></svg>
    <slot v-else/>
    <span class="ai-badge">AI</span>
  </button>
  <div v-if="loading || text || error" role="status" class="w-full whitespace-pre-wrap text-sm leading-relaxed [overflow-wrap:anywhere]">
    <p v-if="error" class="form-error">{{ error }}</p>
    <p v-else-if="loading" class="m-0 text-muted">Waiting for the model…</p>
    <p v-else class="m-0" :lang="language">{{ text }}</p>
  </div>
</template>

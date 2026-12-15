<script setup>
import { ref } from 'vue';
import { api } from './api';

const props = defineProps({ deck: { type: Object, required: true } });
const emit = defineEmits(['generated']);
const dialog = ref(null);
const form = ref(null);
const topic = ref('');
const count = ref(5);
const busy = ref(false);
const error = ref('');

async function generate() {
  if (busy.value || !form.value.reportValidity()) return;
  busy.value = true;
  error.value = '';
  try {
    const cards = await api.generate(props.deck.id, topic.value.trim(), count.value);
    emit('generated', cards);
    dialog.value.close();
    topic.value = '';
  } catch (e) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <button type="button" class="btn btn-ghost" id="ai-open-generator" @click="dialog.showModal()">
    <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg>Generate cards<span class="ai-badge">AI</span>
  </button>
  <dialog ref="dialog" class="dialog" aria-labelledby="ai-generator-title"
          @cancel="busy && $event.preventDefault()" @close="error = ''">
    <div class="dialog-head mb-3 flex items-center justify-between gap-3">
      <h2 id="ai-generator-title">Generate cards</h2>
      <button type="button" class="icon-btn" aria-label="Close" :disabled="busy" @click="dialog.close()">
        <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
      </button>
    </div>
    <p class="panel-text [overflow-wrap:anywhere]">
      AI uses the title and description of <strong>{{ deck.title }}</strong> to add key–value pairs directly to this deck (up to 80 characters per side).
      Check the new cards for accuracy before studying.
    </p>
    <form ref="form" class="flex flex-col gap-3.5" @submit.prevent>
      <div class="field flex flex-col gap-1.5">
        <label for="ai-topic">Focus <span class="optional-tag">optional</span></label>
        <textarea id="ai-topic" v-model="topic" rows="4" maxlength="1000" autofocus
                  :disabled="busy" placeholder="South America only. Country → capital, both in Spanish."></textarea>
      </div>
      <div class="field flex flex-col gap-1.5">
        <label for="ai-count">Number of cards (1–30)</label>
        <input id="ai-count" v-model.number="count" type="number" step="1" min="1" max="30" required :disabled="busy">
      </div>
      <p v-if="error" class="form-error" role="alert">{{ error }}</p>
      <button id="ai-generate" type="button" class="btn btn-primary self-end"
              :disabled="busy" @click="generate">
        <span role="status">{{ busy ? 'Generating…' : 'Generate and add' }}</span>
        <span class="ai-badge">AI</span>
      </button>
    </form>
  </dialog>
</template>

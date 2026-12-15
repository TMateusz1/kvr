<script setup>
import { computed, ref } from 'vue';
import { useEventListener } from '@vueuse/core';
import { fmtDue, now } from './time.js';
import AiGenerator from './AiGenerator.vue';
import WordStats from './WordStats.vue';

const props = defineProps({
  aiEnabled: Boolean,
  deck: { type: Object, required: true },
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  remove: { type: Function, required: true },
});

const emit = defineEmits(['add', 'edit', 'edit-deck', 'error', 'generated']);

const query = ref('');
const searchInput = ref(null);
const confirmDialog = ref(null);
const pendingDelete = ref(null);
const deleting = ref(false);

const trimmedQuery = computed(() => query.value.trim());

const shown = computed(() => {
  const q = trimmedQuery.value.toLowerCase();
  if (!q) return props.cards;
  return props.cards.filter((c) =>
    [c.term, c.translation, c.notes].some((f) => (f || '').toLowerCase().includes(q)));
});

const countLabel = computed(() => trimmedQuery.value
  ? `${shown.value.length} of ${props.cards.length} cards`
  : `${props.cards.length} card${props.cards.length === 1 ? '' : 's'}`);

const emptyTitle = computed(() => (trimmedQuery.value ? 'No matches' : 'No cards yet'));
const emptyText = computed(() => trimmedQuery.value
  ? `Nothing matches “${trimmedQuery.value}”. Try a different search.`
  : 'Create your first flashcard to start learning.');

function askDelete(card) {
  pendingDelete.value = card;
  confirmDialog.value.showModal();
}

function closeConfirm() {
  confirmDialog.value.close();
}

async function confirmDelete() {
  const card = pendingDelete.value;
  if (!card || deleting.value) return;
  deleting.value = true;
  try {
    await props.remove(card.id);
    confirmDialog.value.close();
  } catch (e) {
    emit('error', e.message);
  } finally {
    deleting.value = false;
  }
}

function onConfirmClose() {
  pendingDelete.value = null;
}

function onKeydown(e) {
  if (e.repeat || e.metaKey || e.ctrlKey || e.altKey) return;
  const t = e.target;
  if (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName)) return;
  if (document.querySelector('dialog[open]')) return;
  if (e.key === '/' && props.active) {
    e.preventDefault();
    searchInput.value.focus();
  }
}

useEventListener(document, 'keydown', onKeydown);
</script>

<template>
  <section id="view-cards" class="min-h-[calc(100vh_-_56px)]" aria-label="Cards" :hidden="!active">
    <div class="mx-auto max-w-[860px] px-5 pb-20 pt-5">
      <div class="mb-5">
        <div class="flex items-center gap-2">
          <h1 class="m-0 text-2xl font-bold tracking-tight [overflow-wrap:anywhere]">{{ deck.title }}</h1>
          <button type="button" class="icon-btn shrink-0" id="edit-deck-btn" aria-label="Edit deck"
                  title="Edit deck" @click="emit('edit-deck')">
            <svg class="icon" aria-hidden="true"><use href="#i-edit"/></svg>
          </button>
        </div>
        <p v-if="deck.description" class="mt-1 mb-0 whitespace-pre-wrap text-sm leading-relaxed text-muted [overflow-wrap:anywhere]">{{ deck.description }}</p>
        <p class="mb-0 mt-2 text-sm text-muted">
          Each card pairs a <strong class="text-ink">key</strong> with a short <strong class="text-ink">value</strong>.
          Put longer explanations in notes.
        </p>
      </div>
      <div class="cards-toolbar mb-5 flex items-center gap-4">
        <div class="search-box flex min-w-0 h-[42px] flex-1 items-center gap-2.5">
          <svg class="icon" aria-hidden="true"><use href="#i-search"/></svg>
          <input type="search" id="search-input" ref="searchInput" v-model="query" class="h-full min-w-0 flex-1"
                 placeholder="Search keys, values, notes…" aria-label="Search cards" autocomplete="off">
          <kbd>/</kbd>
        </div>
        <span id="cards-count" class="cards-count" role="status">{{ countLabel }}</span>
        <AiGenerator v-if="aiEnabled" :deck="deck" @generated="emit('generated', $event)" />
      </div>
      <ul id="cards-list" class="flex list-none flex-col gap-2.5 p-0 m-0" :hidden="shown.length === 0">
        <li v-for="c in shown" :key="c.id" class="card-row flex items-center gap-4" :data-id="c.id">
          <div class="card-main min-w-0 flex-1">
            <div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-1.5">
              <WordStats class="card-term" :card-id="c.id">{{ c.term }}</WordStats>
              <svg class="icon card-arrow" aria-hidden="true"><use href="#i-chevron"/></svg>
              <WordStats class="card-translation" :card-id="c.id">{{ c.translation }}</WordStats>
            </div>
            <p v-if="c.notes" class="card-notes">{{ c.notes }}</p>
          </div>
          <div class="card-meta flex flex-wrap items-center justify-end gap-2">
            <span class="badge" :class="{ 'badge-due': c.due <= now() }" title="Next review">
              <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>{{ fmtDue(c.due) }}
            </span>
            <span class="badge" :title="`Interval ${c.interval} days · ease ${Number(c.ease).toFixed(2)}`">
              <svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>{{ c.reviews }}×
            </span>
          </div>
          <div class="card-actions flex gap-1">
            <button type="button" class="icon-btn" data-action="edit" :aria-label="`Edit ${c.term}`"
                    @click="emit('edit', c)">
              <svg class="icon" aria-hidden="true"><use href="#i-edit"/></svg>
            </button>
            <button type="button" class="icon-btn danger" data-action="delete" :aria-label="`Delete ${c.term}`"
                    @click="askDelete(c)">
              <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg>
            </button>
          </div>
        </li>
      </ul>
      <div id="cards-empty" class="state-panel flex flex-col items-center gap-3.5 text-center"
           :hidden="shown.length > 0">
        <svg class="state-icon" aria-hidden="true"><use href="#i-cards"/></svg>
        <h2 id="cards-empty-title">{{ emptyTitle }}</h2>
        <p id="cards-empty-text">{{ emptyText }}</p>
        <div class="flex flex-wrap justify-center gap-2.5 mt-1.5">
          <button type="button" id="cards-add-btn" class="btn btn-primary" :hidden="!!trimmedQuery"
                  @click="emit('add')">
            <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>Add card</span>
          </button>
        </div>
      </div>
    </div>
  </section>

  <dialog id="confirm-dialog" ref="confirmDialog" class="dialog dialog-sm" aria-labelledby="confirm-title"
          @close="onConfirmClose">
    <div class="dialog-head mb-[18px] flex items-center justify-between gap-3">
      <h2 id="confirm-title">Delete card?</h2>
      <button type="button" class="icon-btn" id="confirm-close" aria-label="Close" @click="closeConfirm">
        <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
      </button>
    </div>
    <p class="panel-text">“<strong id="confirm-term">{{ pendingDelete ? pendingDelete.term : '' }}</strong>” will be permanently removed. This cannot be undone.</p>
    <div class="mt-[18px] flex justify-end gap-2.5">
      <button type="button" class="btn btn-ghost" id="confirm-cancel-btn" @click="closeConfirm">Cancel</button>
      <button type="button" class="btn btn-danger" id="confirm-delete-btn" :disabled="deleting" @click="confirmDelete">
        <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg><span>Delete</span>
      </button>
    </div>
  </dialog>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { fmtDue, now } from './time.js';
import WordStats from './WordStats.vue';

const props = defineProps({
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  remove: { type: Function, required: true },
});

const emit = defineEmits(['add', 'edit', 'error']);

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

onMounted(() => document.addEventListener('keydown', onKeydown));
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown));
</script>

<template>
  <section id="view-cards" class="view" aria-label="Cards" :hidden="!active">
    <div class="page-column">
      <div class="cards-toolbar">
        <div class="search-box">
          <svg class="icon" aria-hidden="true"><use href="#i-search"/></svg>
          <input type="search" id="search-input" ref="searchInput" v-model="query"
                 placeholder="Search term, translation, notes…" aria-label="Search cards" autocomplete="off">
          <kbd>/</kbd>
        </div>
        <span id="cards-count" class="cards-count" role="status">{{ countLabel }}</span>
      </div>
      <ul id="cards-list" class="cards-list" :hidden="shown.length === 0">
        <li v-for="c in shown" :key="c.id" class="card-row" :data-id="c.id">
          <div class="card-main">
            <div class="card-terms">
              <WordStats class="card-term" :card-id="c.id">{{ c.term }}</WordStats>
              <svg class="icon card-arrow" aria-hidden="true"><use href="#i-chevron"/></svg>
              <WordStats class="card-translation" :card-id="c.id">{{ c.translation }}</WordStats>
            </div>
            <p v-if="c.notes" class="card-notes">{{ c.notes }}</p>
          </div>
          <div class="card-meta">
            <span class="badge" :class="{ 'badge-due': c.due <= now() }" title="Next review">
              <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>{{ fmtDue(c.due) }}
            </span>
            <span class="badge" :title="`Interval ${c.interval} days · ease ${Number(c.ease).toFixed(2)}`">
              <svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>{{ c.reviews }}×
            </span>
          </div>
          <div class="card-actions">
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
      <div id="cards-empty" class="state-panel" :hidden="shown.length > 0">
        <svg class="state-icon" aria-hidden="true"><use href="#i-cards"/></svg>
        <h2 id="cards-empty-title">{{ emptyTitle }}</h2>
        <p id="cards-empty-text">{{ emptyText }}</p>
        <div class="state-actions">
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
    <div class="dialog-head">
      <h2 id="confirm-title">Delete card?</h2>
      <button type="button" class="icon-btn" id="confirm-close" aria-label="Close" @click="closeConfirm">
        <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
      </button>
    </div>
    <p class="panel-text">“<strong id="confirm-term">{{ pendingDelete ? pendingDelete.term : '' }}</strong>” will be permanently removed. This cannot be undone.</p>
    <div class="dialog-actions">
      <button type="button" class="btn btn-ghost" id="confirm-cancel-btn" @click="closeConfirm">Cancel</button>
      <button type="button" class="btn btn-danger" id="confirm-delete-btn" :disabled="deleting" @click="confirmDelete">
        <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg><span>Delete</span>
      </button>
    </div>
  </dialog>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue';
import { useEventListener } from '@vueuse/core';
import { fmtDue, now } from './time.js';
import { speak, ttsSupported } from './tts.js';
import { MASTERY_LEVELS, cardMastery, masteryBadges } from './mastery.js';
import AiGenerator from './AiGenerator.vue';
import WordStats from './WordStats.vue';

const props = defineProps({
  aiEnabled: Boolean,
  deck: { type: Object, required: true },
  decks: { type: Array, default: () => [] },
  cards: { type: Array, required: true },
  active: { type: Boolean, default: false },
  remove: { type: Function, required: true },
  bulk: { type: Function, default: null },
  suspend: { type: Function, default: null },
});

const emit = defineEmits(['add', 'edit', 'edit-deck', 'error', 'generated']);

const history = inject('history', () => ref([]), true);
const canSpeak = ttsSupported();

const query = ref('');
const searchInput = ref(null);
const confirmDialog = ref(null);
const pendingDelete = ref(null);
const pendingBulk = ref(false);
const deleting = ref(false);
const bulkBusy = ref(false);
const suspendBusyId = ref(null);
const filter = ref('all');
const masteryFilter = ref('all');
const sortBy = ref('due');
const selectedIds = ref(new Set());
const moveTarget = ref(null);

const masteryById = computed(() => new Map(props.cards.map((c) => [c.id, cardMastery(c)])));
const masteryOf = (c) => masteryById.value.get(c.id);

const failRates = computed(() => {
  const rates = new Map();
  for (const e of history.value) {
    const entry = rates.get(e.cardId) || { total: 0, fails: 0 };
    entry.total += 1;
    if (e.rating === 1 || e.rating === 2) entry.fails += 1;
    rates.set(e.cardId, entry);
  }
  return rates;
});

function failureRate(c) {
  const entry = failRates.value.get(c.id);
  return entry && entry.total ? entry.fails / entry.total : 0;
}

const FILTERS = {
  all: () => true,
  due: (c, t) => !c.suspended && !(c.buriedUntil > t) && c.due <= t,
  new: (c) => masteryOf(c).level === 'new',
  weak: (c) => Boolean(c.leech) || failureRate(c) >= 0.35,
  suspended: (c) => Boolean(c.suspended),
};
const CHIP_LABELS = { all: 'All', due: 'Due', new: 'New', weak: 'Weak / Leech', suspended: 'Suspended' };
const chips = computed(() => {
  const t = now();
  return Object.keys(FILTERS).map((value) => ({
    value,
    label: CHIP_LABELS[value],
    count: props.cards.filter((c) => FILTERS[value](c, t)).length,
  }));
});

const SORTS = {
  due: (a, b) => a.due - b.due || a.id - b.id,
  ease: (a, b) => a.ease - b.ease || a.id - b.id,
  failRate: (a, b) => failureRate(b) - failureRate(a) || a.id - b.id,
  reviews: (a, b) => b.reviews - a.reviews || a.id - b.id,
};

const trimmedQuery = computed(() => query.value.trim());
const narrowed = computed(() => Boolean(trimmedQuery.value)
  || filter.value !== 'all' || masteryFilter.value !== 'all');

const shown = computed(() => {
  const q = trimmedQuery.value.toLowerCase();
  const t = now();
  return props.cards
    .filter((c) => FILTERS[filter.value](c, t)
      && (masteryFilter.value === 'all' || masteryOf(c).level === masteryFilter.value)
      && (!q || [c.term, c.translation, c.notes].some((f) => (f || '').toLowerCase().includes(q))))
    .sort(SORTS[sortBy.value]);
});

const countLabel = computed(() => (narrowed.value
  ? `${shown.value.length} of ${props.cards.length} cards`
  : `${props.cards.length} card${props.cards.length === 1 ? '' : 's'}`));

const emptyTitle = computed(() => (narrowed.value ? 'No matches' : 'No cards yet'));
const emptyText = computed(() => {
  if (trimmedQuery.value) return `Nothing matches “${trimmedQuery.value}”. Try a different search.`;
  if (filter.value !== 'all' || masteryFilter.value !== 'all') return 'No cards match this filter.';
  return 'Create your first flashcard to start learning.';
});

const otherDecks = computed(() => props.decks.filter((d) => d.id !== props.deck.id));
const allShownSelected = computed(() => shown.value.length > 0
  && shown.value.every((c) => selectedIds.value.has(c.id)));

watch(() => props.cards, (cards) => {
  const ids = new Set(cards.map((c) => c.id));
  for (const id of selectedIds.value) if (!ids.has(id)) selectedIds.value.delete(id);
});
watch(otherDecks, (list) => {
  if (!list.some((d) => d.id === moveTarget.value)) moveTarget.value = list[0]?.id ?? null;
}, { immediate: true });

function toggleSelect(id) {
  if (selectedIds.value.has(id)) selectedIds.value.delete(id);
  else selectedIds.value.add(id);
}

function toggleSelectShown() {
  if (allShownSelected.value) selectedIds.value.clear();
  else for (const c of shown.value) selectedIds.value.add(c.id);
}

async function runBulk(action, target) {
  if (!props.bulk || bulkBusy.value || !selectedIds.value.size) return;
  bulkBusy.value = true;
  try {
    await props.bulk([...selectedIds.value], action, target);
    selectedIds.value.clear();
  } catch (e) {
    emit('error', e.message);
  } finally {
    bulkBusy.value = false;
  }
}

async function toggleSuspend(c) {
  if (!props.suspend || suspendBusyId.value != null) return;
  suspendBusyId.value = c.id;
  try {
    await props.suspend(c.id, !c.suspended);
  } catch (e) {
    emit('error', e.message);
  } finally {
    suspendBusyId.value = null;
  }
}

function askDelete(card) {
  pendingBulk.value = false;
  pendingDelete.value = card;
  confirmDialog.value.showModal();
}

function askBulkDelete() {
  if (!props.bulk || !selectedIds.value.size) return;
  pendingBulk.value = true;
  pendingDelete.value = null;
  confirmDialog.value.showModal();
}

function closeConfirm() {
  confirmDialog.value.close();
}

async function confirmDelete() {
  if (deleting.value || (!pendingBulk.value && !pendingDelete.value)) return;
  deleting.value = true;
  try {
    if (pendingBulk.value) {
      await props.bulk([...selectedIds.value], 'delete');
      selectedIds.value.clear();
    } else {
      await props.remove(pendingDelete.value.id);
    }
    confirmDialog.value.close();
  } catch (e) {
    emit('error', e.message);
  } finally {
    deleting.value = false;
  }
}

function onConfirmClose() {
  pendingDelete.value = null;
  pendingBulk.value = false;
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
      <div class="mb-5 flex flex-wrap items-center gap-3">
        <div class="period-picker inline-flex min-w-0 flex-wrap gap-0.5" role="group" aria-label="Filter cards">
          <button v-for="f in chips" :key="f.value" type="button" class="period-btn" :data-filter="f.value"
                  :aria-pressed="String(filter === f.value)" @click="filter = f.value">
            {{ f.label }} <span class="text-faint tabular-nums">{{ f.count }}</span>
          </button>
        </div>
        <div class="control-field ml-auto flex items-center gap-2">
          <label for="cards-mastery">Mastery</label>
          <select id="cards-mastery" v-model="masteryFilter" autocomplete="off"
                  title="Level of the weaker studied direction.">
            <option value="all">All levels</option>
            <option v-for="l in MASTERY_LEVELS" :key="l.value" :value="l.value" :title="l.when">{{ l.label }}</option>
          </select>
        </div>
        <div class="control-field flex items-center gap-2">
          <label for="cards-sort">Sort</label>
          <select id="cards-sort" v-model="sortBy">
            <option value="due">Due date</option>
            <option value="ease">Lowest ease</option>
            <option value="failRate">Highest failure rate</option>
            <option value="reviews">Most reviewed</option>
          </select>
        </div>
      </div>
      <div v-if="selectedIds.size" class="bulk-bar mb-2.5 flex flex-wrap items-center gap-2 rounded-[10px] border border-line-strong bg-slate px-3 py-2"
           role="toolbar" aria-label="Bulk actions">
        <span class="text-sm font-semibold tabular-nums">{{ selectedIds.size }} selected</span>
        <button type="button" class="btn btn-ghost" @click="toggleSelectShown">
          {{ allShownSelected ? 'Clear' : 'Select all shown' }}
        </button>
        <template v-if="bulk">
          <div v-if="decks.length > 1" class="control-field flex items-center gap-2">
            <select v-model="moveTarget" aria-label="Move to deck">
              <option v-for="d in otherDecks" :key="d.id" :value="d.id">{{ d.title }}</option>
            </select>
            <button type="button" class="btn btn-ghost" :disabled="bulkBusy || moveTarget == null"
                    @click="runBulk('move', moveTarget)">Move</button>
          </div>
          <button type="button" class="btn btn-ghost" :disabled="bulkBusy" @click="runBulk('suspend')">Suspend</button>
          <button type="button" class="btn btn-ghost" :disabled="bulkBusy" @click="runBulk('unsuspend')">Unsuspend</button>
          <button type="button" class="btn btn-danger" :disabled="bulkBusy" @click="askBulkDelete">
            <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg><span>Delete selected</span>
          </button>
        </template>
      </div>
      <ul id="cards-list" class="flex list-none flex-col gap-2.5 p-0 m-0" :hidden="shown.length === 0">
        <li v-for="c in shown" :key="c.id" class="card-row flex items-center gap-4" :data-id="c.id">
          <input type="checkbox" class="size-4 shrink-0 self-center [accent-color:var(--orange)]"
                 :checked="selectedIds.has(c.id)" :aria-label="`Select ${c.term}`" @change="toggleSelect(c.id)">
          <div class="card-main min-w-0 flex-1">
            <div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-1.5">
              <WordStats class="card-term" :card-id="c.id">{{ c.term }}</WordStats>
              <button v-if="canSpeak && deck.keyLang" type="button" class="icon-btn speak-btn" data-action="speak-key"
                      :aria-label="`Pronounce ${c.term}`" title="Pronounce" @click="speak(c.term, deck.keyLang)">
                <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M11 5 6 9H2v6h4l5 4V5Z"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
              </button>
              <svg class="icon card-arrow" aria-hidden="true"><use href="#i-chevron"/></svg>
              <WordStats class="card-translation" :card-id="c.id">{{ c.translation }}</WordStats>
              <button v-if="canSpeak && deck.valueLang" type="button" class="icon-btn speak-btn" data-action="speak-value"
                      :aria-label="`Pronounce ${c.translation}`" title="Pronounce" @click="speak(c.translation, deck.valueLang)">
                <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M11 5 6 9H2v6h4l5 4V5Z"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
              </button>
            </div>
            <p v-if="c.notes" class="card-notes">{{ c.notes }}</p>
          </div>
          <div class="card-meta flex flex-wrap items-center justify-end gap-2">
            <span v-for="b in masteryBadges(masteryOf(c))" :key="b.side" class="badge mastery-badge"
                  :data-mastery="b.level" :data-side="b.side" :title="b.title">{{ b.text }}</span>
            <span v-if="c.leech" class="badge badge-due">Leech</span>
            <span v-if="c.suspended" class="badge">Suspended</span>
            <span v-else-if="c.buriedUntil > now()" class="badge">Buried</span>
            <span class="badge" :class="{ 'badge-due': c.due <= now() }" title="Next review">
              <svg class="icon" aria-hidden="true"><use href="#i-clock"/></svg>{{ fmtDue(c.due) }}
            </span>
            <span class="badge" :title="`Interval ${c.interval} days · ease ${Number(c.ease).toFixed(2)}`">
              <svg class="icon" aria-hidden="true"><use href="#i-sync"/></svg>{{ c.reviews }}×
            </span>
          </div>
          <div class="card-actions flex gap-1">
            <button v-if="suspend" type="button" class="icon-btn" data-action="suspend"
                    :aria-label="`${c.suspended ? 'Unsuspend' : 'Suspend'} ${c.term}`"
                    :title="c.suspended ? 'Unsuspend' : 'Suspend'"
                    :disabled="suspendBusyId != null" @click="toggleSuspend(c)">
              <svg class="icon" aria-hidden="true"><use :href="c.suspended ? '#i-eye' : '#i-eye-off'"/></svg>
            </button>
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
          <button type="button" id="cards-add-btn" class="btn btn-primary" :hidden="narrowed"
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
      <h2 id="confirm-title">{{ pendingBulk ? `Delete ${selectedIds.size} cards?` : 'Delete card?' }}</h2>
      <button type="button" class="icon-btn" id="confirm-close" aria-label="Close" @click="closeConfirm">
        <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
      </button>
    </div>
    <p v-if="pendingBulk" class="panel-text"><strong id="confirm-term">{{ selectedIds.size }} selected card{{ selectedIds.size === 1 ? '' : 's' }}</strong> will be permanently removed. This cannot be undone.</p>
    <p v-else class="panel-text">“<strong id="confirm-term">{{ pendingDelete ? pendingDelete.term : '' }}</strong>” will be permanently removed. This cannot be undone.</p>
    <div class="mt-[18px] flex justify-end gap-2.5">
      <button type="button" class="btn btn-ghost" id="confirm-cancel-btn" @click="closeConfirm">Cancel</button>
      <button type="button" class="btn btn-danger" id="confirm-delete-btn" :disabled="deleting" @click="confirmDelete">
        <svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg><span>Delete</span>
      </button>
    </div>
  </dialog>
</template>

<style scoped>
.bulk-bar .btn { padding: 6px 12px; font-size: 0.82rem; }
.speak-btn { width: 24px; height: 24px; align-self: center; border-radius: 7px; }
.speak-btn .icon { width: 14px; height: 14px; }
.mastery-badge[data-mastery='mastered'] {
  color: var(--green);
  background: var(--green-dim);
  border-color: rgba(74, 222, 128, 0.3);
}
</style>

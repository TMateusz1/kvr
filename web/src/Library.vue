<script setup>
import { computed, onMounted, provide, ref } from 'vue'
import { useEventListener, useStorage } from '@vueuse/core'
import { api } from './api'
import Study from './Study.vue'
import DailyGoal from './DailyGoal.vue'
import Cards from './Cards.vue'
import Stats from './Stats.vue'
import Settings from './Settings.vue'
import DeckEditor from './DeckEditor.vue'
import CardEditor from './CardEditor.vue'
import PasswordDialog from './PasswordDialog.vue'

const props = defineProps({ user: { type: Object, required: true } })
const emit = defineEmits(['signed-out'])
const signingOut = ref(false)
const visibleTabs = { study: 'Study', cards: 'Cards', stats: 'Stats' }
if (props.user.admin) visibleTabs.settings = 'Settings'
const ready = ref(false)
const aiEnabled = computed(() => settings.value?.ai?.enabled ?? props.user.aiEnabled)
async function logout() {
  signingOut.value = true
  try {
    await api.logout()
    emit('signed-out')
  } catch (error) {
    report(error)
  } finally {
    signingOut.value = false
  }
}

const view = ref('study')
const decks = ref([])
const deckId = useStorage(`kvr.deck.${props.user.id}`, 0, undefined, { listenToStorageChanges: false })
const deck = computed(() => decks.value.find(item => item.id === deckId.value))
const deckEditor = ref(null)
const passwordDialog = ref(null)
const cards = ref([])
const deckCards = computed(() => cards.value.filter(card => card.deckId === deckId.value))
const settings = ref(null)
const editor = ref(null)
const loadError = ref('')
const messages = ref([])
let nextMessage = 0

function notify(text, kind = 'success') {
  const id = ++nextMessage
  messages.value.push({ id, text, kind })
  setTimeout(() => dismiss(id), 4200)
}
function dismiss(id) {
  messages.value = messages.value.filter(item => item.id !== id)
}
function report(error) {
  notify(error.message || error, 'error')
}

async function load() {
  loadError.value = ''
  // Stats must never block studying; the Stats tab surfaces its own errors.
  loadStats().catch(() => {})
  try {
    const [list, config, deckList] = await Promise.all([api.cards(), props.user.admin ? api.settings() : null, api.decks()])
    decks.value = deckList
    if (!deck.value) deckId.value = deckList[0].id
    cards.value = list
    settings.value = config
    ready.value = true
  } catch (error) {
    loadError.value = error.message
  }
}

function saveDeck(saved) {
  const index = decks.value.findIndex(item => item.id === saved.id)
  if (index < 0) {
    decks.value.push(saved)
    deckId.value = saved.id
    view.value = 'cards'
    notify('Deck created')
  } else {
    decks.value[index] = saved
    notify('Deck saved')
  }
}

function openEditor(card = null) {
  editor.value?.open(card)
}
function dueOrder(a, b) {
  return a.due - b.due || a.id - b.id
}
function addGenerated(batch) {
  cards.value = [...cards.value, ...batch].sort(dueOrder)
  notify(batch.length === 1 ? '1 card added' : `${batch.length} cards added`)
}
function replaceCard(card) {
  cards.value = [...cards.value.filter(c => c.id !== card.id), card]
    .sort(dueOrder)
  return card
}
async function save(id, input) {
  const card = id == null ? await api.create(input) : await api.update(id, input)
  if (card.deckId === deckId.value) {
    notify(id == null ? 'Card added' : 'Changes saved')
  } else {
    const target = decks.value.find(item => item.id === card.deckId)
    notify(`Card ${id == null ? 'added' : 'moved'} to ${target.title}`)
  }
  return replaceCard(card)
}
async function remove(id) {
  await api.remove(id)
  cards.value = cards.value.filter(card => card.id !== id)
  notify('Card deleted')
}
async function suspendCard(id, suspended) {
  const card = replaceCard(await api.suspend(id, suspended))
  notify(suspended ? 'Card suspended' : 'Card unsuspended')
  return card
}
async function buryCard(id, until = 0) {
  const card = replaceCard(await api.bury(id, until))
  notify('Card buried until tomorrow')
  return card
}
async function bulkCards(ids, action, targetDeckId = 0) {
  const res = await api.bulkCards(ids, action, targetDeckId)
  if (action === 'delete') {
    const removed = new Set(ids)
    cards.value = cards.value.filter(card => !removed.has(card.id))
    notify(`${res.affected} card(s) deleted`)
  } else {
    const updated = new Map(res.cards.map(card => [card.id, card]))
    cards.value = cards.value.map(card => updated.get(card.id) || card).sort(dueOrder)
    const verb = { move: 'moved', suspend: 'suspended', unsuspend: 'unsuspended' }[action] || action
    notify(`${res.affected} card(s) ${verb}`)
  }
  return res
}
async function savePath(path) {
  settings.value = await api.savePath(path)
  notify('Path saved. Restart KVR to switch databases.')
}

async function saveAI(options) {
  settings.value = await api.saveAI(options)
  notify('AI settings saved')
}

async function saveScheduler(scheduler) {
  settings.value = await api.saveScheduler(scheduler)
  notify(`Scheduler updated to ${scheduler.toUpperCase()}`)
}

async function saveRegistration(options) {
  settings.value = await api.saveRegistration(options)
  notify('Registration settings saved')
}

const history = ref([])
const historyReady = ref(false)
// Always the latest unhandled write, and it settles after that write appends
// its event, so awaiting it means every earlier append is already visible.
let pending = Promise.resolve()

function settle(write) {
  pending = write.catch(() => {})
  return write
}
function record(event) {
  history.value.push(event)
}
// Recover the server's review timestamp from lastReview when set, otherwise
// due minus the interval in days (ten minutes when Again clears it).
function scheduledAt(card, reverse = false) {
  const last = reverse ? card.revLastReview : card.lastReview
  if (last > 0) return last
  const due = reverse ? card.revDue : card.due
  const interval = reverse ? card.revInterval : card.interval
  return due - (interval * 86400 || 600)
}
async function loadStats() {
  while (true) {
    // A rating commits before its response reaches us, so a snapshot may already
    // hold an event that local append would add again. Adopt it only while the
    // same write is still pending, otherwise wait for it and refetch.
    const seen = pending
    await seen
    if (pending !== seen) continue
    const list = await api.stats()
    if (pending !== seen) continue
    const server = Array.isArray(list) ? list : []
    history.value = server
    historyReady.value = true
    return server
  }
}
async function reviewCard(id, rating, reverse = false) {
  const card = replaceCard(await api.review(id, rating, reverse))
  record({ cardId: id, deckId: card.deckId, at: scheduledAt(card, reverse), rating, ...(reverse ? { reverse: true } : {}) })
  return card
}
async function practiceCard(id, rating, mode) {
  const event = await api.practice(id, rating, mode)
  record(event)
  return event
}
// The catch copy keeps rejections handled because only a waiting load reads it.
const review = (id, rating, reverse = false) => settle(reviewCard(id, rating, reverse))
const practice = (id, rating, mode) => settle(practiceCard(id, rating, mode))
provide('history', computed(() => history.value.filter(event => event.deckId === deckId.value)))
provide('practice', practice)
function shortcut(event) {
  if (event.repeat || event.metaKey || event.ctrlKey || event.altKey || event.isComposing) return
  if (event.target.closest('input, textarea, select, [contenteditable]') || document.querySelector('dialog[open]')) return
  if (event.key.toLowerCase() === 'n') {
    event.preventDefault()
    openEditor()
  }
}
useEventListener(document, 'keydown', shortcut)
onMounted(load)
</script>

<template>
  <header class="topbar sticky top-0 z-20">
    <div class="topbar-inner mx-auto flex h-14 max-w-[1060px] items-center gap-4 px-5">
      <div class="flex shrink-0 items-center gap-2.5">
        <svg class="size-7" viewBox="0 0 32 32" aria-hidden="true" focusable="false">
          <defs>
            <linearGradient id="logo-grad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0" stop-color="#FFA45C"/>
              <stop offset="1" stop-color="#FF8533"/>
            </linearGradient>
          </defs>
          <rect x="8" y="5" width="17" height="22" rx="4" transform="rotate(-14 16 16)" fill="#FF8533" opacity="0.25"/>
          <rect x="8" y="5" width="17" height="22" rx="4" transform="rotate(-7 16 16)" fill="#FF8533" opacity="0.5"/>
          <rect x="8" y="5" width="17" height="22" rx="4" fill="url(#logo-grad)"/>
          <path d="M12.5 12h8M12.5 16h5.5" stroke="#0B0E14" stroke-width="2" stroke-linecap="round"/>
        </svg>
        <span class="wordmark">KVR</span>
      </div>
      <nav class="tabs ml-2 flex min-w-0 gap-1 overflow-x-auto [scrollbar-width:none]" aria-label="Primary">
        <button v-for="(label, name) in visibleTabs" :key="name" type="button" class="tab flex shrink-0 items-center gap-2"
                :data-view="name" :aria-current="view === name ? 'page' : null" @click="view = name">
          <svg class="icon" aria-hidden="true"><use :href="'#i-' + name"/></svg><span>{{ label }}</span>
        </button>
      </nav>
      <div class="topbar-actions ml-auto flex shrink-0 items-center gap-2">
        <button type="button" aria-label="Add card" id="add-card-btn" class="btn btn-primary topbar-add"
                :disabled="!ready || !deck" @click="openEditor()">
          <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>Add card</span>
        </button>
        <button type="button" class="account-pill flex min-w-0 items-center gap-1.5"
                aria-label="Change password" title="Change password" :disabled="!ready" @click="passwordDialog.open()">
          <svg class="icon account-icon" aria-hidden="true"><use href="#i-user"/></svg>
          <span id="current-username" class="account-name truncate">{{ user.username }}</span>
          <span v-if="user.admin" class="admin-tag">Admin</span>
        </button>
        <button type="button" id="sign-out-btn" class="btn btn-ghost sign-out-btn"
                aria-label="Sign out" title="Sign out" :disabled="signingOut" @click="logout">
          <svg class="icon" aria-hidden="true"><use href="#i-logout"/></svg>
          <span>Sign out</span>
        </button>
      </div>
    </div>
  </header>

  <main v-if="ready" class="relative">
    <div v-if="view !== 'settings'" class="mx-auto flex items-center gap-3 pt-5"
         :class="view === 'study' ? 'max-w-[710px] px-3.5 sm:px-5' : 'max-w-[860px] px-5'">
      <div v-if="decks.length" class="control-field flex min-w-0 flex-1 items-center gap-2">
        <label for="deck-select">Deck</label>
        <select id="deck-select" v-model="deckId" class="min-w-0 max-w-full truncate" :title="deck?.title">
          <option v-for="item in decks" :key="item.id" :value="item.id">{{ item.title }}</option>
        </select>
      </div>
      <button id="new-deck-btn" type="button" class="btn btn-ghost shrink-0" @keydown.space.stop @click="deckEditor.open()">
        <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg>New deck
      </button>
    </div>
    <div v-if="view === 'study'" class="mx-auto w-full max-w-[710px] px-3.5 pt-4 sm:px-5">
      <DailyGoal :user-id="user.id" :events="history" />
    </div>
    <DeckEditor ref="deckEditor" @saved="saveDeck" />
    <Study v-if="deck" :user-id="user.id" :events="history" :history-ready="historyReady" :key="`study-${deckId}`" :active="view === 'study'" :cards="deckCards" :ai-enabled="aiEnabled" :review="review"
           :deck="deck" :suspend="suspendCard" :bury="buryCard"
           @add="openEditor()" @browse="view = 'cards'" @error="report" />
    <Cards v-if="deck" :key="`cards-${deckId}`" :deck="deck" @edit-deck="deckEditor.open(deck)"
           :active="view === 'cards'" :cards="deckCards" :ai-enabled="aiEnabled" :remove="remove"
           :decks="decks" :bulk="bulkCards" :suspend="suspendCard"
           @generated="addGenerated" @edit="openEditor" @add="openEditor()" @error="report" />
    <Stats v-if="deck" :key="`stats-${deckId}`" :deck-id="deckId"
           :active="view === 'stats'" :cards="deckCards" :ai-enabled="aiEnabled" :load="loadStats" @error="report" />
    <Settings v-if="user.admin && view === 'settings' && settings" :settings="settings" :save="savePath" :save-ai="saveAI"
              :save-scheduler="saveScheduler" :save-registration="saveRegistration" @error="report" />
    <CardEditor v-if="deck" ref="editor" :decks="decks" :deck-id="deckId" :save="save" />
    <PasswordDialog ref="passwordDialog" @saved="notify('Password changed. Other sessions were signed out.')" />
  </main>
  <main v-else class="mx-auto mt-10 max-w-[520px] px-5">
    <div class="state-panel relative flex flex-col items-center gap-3.5 text-center" role="status">
      <p>{{ loadError || 'Loading cards…' }}</p>
      <button v-if="loadError" type="button" class="btn btn-primary" @click="load">Retry</button>
    </div>
  </main>

  <div id="toasts" class="fixed bottom-5 right-5 z-50 flex max-w-[min(380px,calc(100vw_-_40px))] flex-col gap-2.5"
       role="status" aria-live="polite">
    <div v-for="message in messages" :key="message.id" class="toast flex items-start gap-2.5"
         :class="'toast-' + message.kind">
      <svg class="icon" aria-hidden="true"><use :href="message.kind === 'error' ? '#i-alert' : '#i-check-circle'"/></svg>
      <span class="toast-msg">{{ message.text }}</span>
      <button type="button" class="icon-btn" aria-label="Dismiss notification" @click="dismiss(message.id)">
        <svg class="icon" aria-hidden="true"><use href="#i-x"/></svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.topbar .topbar-add {
  margin-left: 0;
}

.account-pill {
  height: 36px;
  max-width: 190px;
  padding: 0 11px;
  background: var(--slate);
  border: 1px solid var(--line-strong);
  border-radius: 999px;
  font-family: inherit;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--text);
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s;
}
.account-pill:hover {
  background: var(--slate-2);
  border-color: var(--orange);
}

.account-icon {
  width: 15px;
  height: 15px;
  color: var(--orange);
}

.account-name {
  min-width: 0;
}

.admin-tag {
  flex: none;
  padding: 2px 6px;
  border-radius: 999px;
  font-size: 0.62rem;
  font-weight: 750;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--orange);
  background: var(--orange-dim);
  border: 1px solid rgba(255, 133, 51, 0.25);
}

.sign-out-btn {
  height: 36px;
  padding: 0 12px;
  font-size: 0.84rem;
}

@media (max-width: 760px) {
  .sign-out-btn span {
    display: none;
  }
  .sign-out-btn {
    padding: 0 9px;
  }
  .admin-tag {
    display: none;
  }
  .account-pill {
    max-width: 118px;
    padding: 0 9px;
  }
}

@media (max-width: 640px) {
  .topbar-inner {
    height: auto;
    flex-wrap: wrap;
    padding-block: 8px;
  }
  .tabs {
    order: 1;
    width: 100%;
    justify-content: space-around;
  }
  .topbar-actions {
    gap: 6px;
  }
  .account-pill {
    max-width: 88px;
    padding: 0 8px;
    font-size: 0.78rem;
  }
  .account-icon {
    display: none;
  }
}
</style>

<script setup>
import { computed, onMounted, provide, ref } from 'vue'
import { useEventListener, useStorage } from '@vueuse/core'
import { api } from './api'
import Study from './Study.vue'
import Cards from './Cards.vue'
import Stats from './Stats.vue'
import Settings from './Settings.vue'
import DeckEditor from './DeckEditor.vue'
import CardEditor from './CardEditor.vue'

const tabs = { study: 'Study', cards: 'Cards', stats: 'Stats', settings: 'Settings' }
const view = ref('study')
const decks = ref([])
const deckId = useStorage('kvr.deck', 1, undefined, { listenToStorageChanges: false })
const deck = computed(() => decks.value.find(item => item.id === deckId.value))
const deckEditor = ref(null)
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
    const [list, config, deckList] = await Promise.all([api.cards(), api.settings(), api.decks()])
    decks.value = deckList
    if (!deck.value) deckId.value = deckList[0].id
    cards.value = list
    settings.value = config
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
async function savePath(path) {
  settings.value = await api.savePath(path)
  notify('Path saved. Restart KVR to switch databases.')
}

async function saveAI(options) {
  settings.value = await api.saveAI(options)
  notify('AI settings saved')
}

const history = ref([])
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
// Scheduled reviews only return the card. The scheduler saves due as the review
// time plus the interval in days, or ten minutes when Again clears it, so the
// server's own timestamp is recovered exactly rather than guessed from the clock.
function scheduledAt(card) {
  return card.due - (card.interval * 86400 || 600)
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
    return server
  }
}
async function reviewCard(id, rating) {
  const card = replaceCard(await api.review(id, rating))
  record({ cardId: id, deckId: card.deckId, at: scheduledAt(card), rating })
  return card
}
async function practiceCard(id, rating, mode) {
  const event = await api.practice(id, rating, mode)
  record(event)
  return event
}
// The catch copy keeps rejections handled because only a waiting load reads it.
const review = (id, rating) => settle(reviewCard(id, rating))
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
  <svg class="absolute size-0 overflow-hidden" aria-hidden="true" focusable="false">
    <defs>
      <symbol id="i-study" viewBox="0 0 24 24"><path d="M12 2 2 7l10 5 10-5-10-5Z"/><path d="m2 17 10 5 10-5"/><path d="m2 12 10 5 10-5"/></symbol>
      <symbol id="i-cards" viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></symbol>
      <symbol id="i-stats" viewBox="0 0 24 24"><path d="M3 3v16a2 2 0 0 0 2 2h16"/><path d="M18 17V9"/><path d="M13 17V5"/><path d="M8 17v-3"/></symbol>
      <symbol id="i-settings" viewBox="0 0 24 24"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></symbol>
      <symbol id="i-plus" viewBox="0 0 24 24"><path d="M12 5v14"/><path d="M5 12h14"/></symbol>
      <symbol id="i-search" viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></symbol>
      <symbol id="i-edit" viewBox="0 0 24 24"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/><path d="m15 5 4 4"/></symbol>
      <symbol id="i-trash" viewBox="0 0 24 24"><path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/></symbol>
      <symbol id="i-x" viewBox="0 0 24 24"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></symbol>
      <symbol id="i-flip" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/></symbol>
      <symbol id="i-check-circle" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></symbol>
      <symbol id="i-check" viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5"/></symbol>
      <symbol id="i-alert" viewBox="0 0 24 24"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/></symbol>
      <symbol id="i-info" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></symbol>
      <symbol id="i-clock" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/></symbol>
      <symbol id="i-db" viewBox="0 0 24 24"><ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/></symbol>
      <symbol id="i-folder" viewBox="0 0 24 24"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></symbol>
      <symbol id="i-sync" viewBox="0 0 24 24"><path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/></symbol>
      <symbol id="i-chevron" viewBox="0 0 24 24"><path d="m9 18 6-6-6-6"/></symbol>
    </defs>
  </svg>

  <header class="topbar sticky top-0 z-20">
    <div class="topbar-inner mx-auto flex h-14 max-w-[1060px] items-center gap-5 px-5">
      <div class="flex items-center gap-2.5">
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
        <button v-for="(label, name) in tabs" :key="name" type="button" class="tab flex items-center gap-2"
                :data-view="name" :aria-current="view === name ? 'page' : null" @click="view = name">
          <svg class="icon" aria-hidden="true"><use :href="'#i-' + name"/></svg><span>{{ label }}</span>
        </button>
      </nav>
      <button type="button" aria-label="Add card" id="add-card-btn" class="btn btn-primary"
              :disabled="!settings" @click="openEditor()">
        <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg><span>Add card</span>
      </button>
    </div>
  </header>

  <main v-if="settings" class="relative">
    <div v-if="view !== 'settings'" class="mx-auto flex items-center gap-3 pt-5"
         :class="view === 'study' ? 'max-w-[710px] px-3.5 sm:px-5' : 'max-w-[860px] px-5'">
      <div class="control-field flex min-w-0 flex-1 items-center gap-2">
        <label for="deck-select">Deck</label>
        <select id="deck-select" v-model="deckId" class="min-w-0 max-w-full truncate" :title="deck.title">
          <option v-for="item in decks" :key="item.id" :value="item.id">{{ item.title }}</option>
        </select>
      </div>
      <button id="new-deck-btn" type="button" class="btn btn-ghost shrink-0" @keydown.space.stop @click="deckEditor.open()">
        <svg class="icon" aria-hidden="true"><use href="#i-plus"/></svg>New deck
      </button>
    </div>
    <DeckEditor ref="deckEditor" @saved="saveDeck" />
    <Study :key="`study-${deckId}`" :active="view === 'study'" :cards="deckCards" :ai-enabled="settings.ai?.enabled" :review="review"
           @add="openEditor()" @browse="view = 'cards'" @error="report" />
    <Cards :key="`cards-${deckId}`" :deck="deck" @edit-deck="deckEditor.open(deck)"
           :active="view === 'cards'" :cards="deckCards" :ai-enabled="settings.ai?.enabled" :remove="remove"
           @generated="addGenerated" @edit="openEditor" @add="openEditor()" @error="report" />
    <Stats :key="`stats-${deckId}`" :deck-id="deckId"
           :active="view === 'stats'" :cards="deckCards" :ai-enabled="settings.ai?.enabled" :load="loadStats" @error="report" />
    <Settings v-if="view === 'settings'" :settings="settings" :save="savePath" :save-ai="saveAI" @error="report" />
    <CardEditor ref="editor" :decks="decks" :deck-id="deckId" :save="save" />
  </main>
  <main v-else class="state-panel relative flex flex-col items-center gap-3.5 text-center" role="status">
    <p>{{ loadError || 'Loading cards…' }}</p>
    <button v-if="loadError" class="btn btn-primary" @click="load">Retry</button>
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

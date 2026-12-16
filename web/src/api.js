let unauthorizedHandler = null

export function onUnauthorized(handler) {
  unauthorizedHandler = handler
}

async function request(path, method = 'GET', body, { signal, auth = true } = {}) {
  const response = await fetch('/api/' + path, {
    method,
    signal,
    credentials: 'same-origin',
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (response.status === 204) return
  let data = null
  try {
    data = await response.json()
  } catch {
    data = null
  }
  if (!response.ok) {
    if (response.status === 401 && auth) {
      unauthorizedHandler?.()
    }
    const error = new Error(data?.error || (response.status === 401 ? 'Authentication required' : 'Request failed'))
    error.status = response.status
    throw error
  }
  return data
}

export const api = {
  me: () => request('me', 'GET', undefined, { auth: false }),
  login: (username, password) => request('login', 'POST', { username, password }, { auth: false }),
  register: (username, password, appToken) => request('register', 'POST',
    { username, password, ...(appToken ? { appToken } : {}) }, { auth: false }),
  registration: () => request('registration', 'GET', undefined, { auth: false }),
  changePassword: (currentPassword, newPassword) => request('password', 'PUT', { currentPassword, newPassword }),
  logout: () => request('logout', 'POST', undefined, { auth: false }),
  decks: () => request('decks'),
  createDeck: deck => request('decks', 'POST', deck),
  updateDeck: (id, deck) => request(`decks/${id}`, 'PUT', deck),
  cards: () => request('cards'),
  stats: () => request('stats'),
  settings: () => request('settings'),
  savePath: dbPath => request('settings', 'PUT', { dbPath }),
  saveAI: settings => request('settings/ai', 'PUT', settings),
  saveScheduler: scheduler => request('settings/scheduler', 'PUT', { scheduler }),
  saveRegistration: settings => request('settings/registration', 'PUT', settings),
  backupUrl: '/api/settings/backup',
  hint: (cardId, reverse, signal) => request('ai/hint', 'POST', { cardId, reverse }, { signal }),
  summary: (deckId, signal) => request('ai/summary', 'POST', { deckId }, { signal }),
  explain: (cardId, reverse, answer, signal) => request('ai/explain', 'POST', { cardId, reverse, answer }, { signal }),
  generate: (deckId, topic, count) => request('ai/generate', 'POST', { deckId, topic, count }),
  create: card => request('cards', 'POST', card),
  update: (id, card) => request(`cards/${id}`, 'PUT', card),
  remove: id => request(`cards/${id}`, 'DELETE'),
  review: (id, rating, reverse = false) => request(`cards/${id}/review`, 'POST', { rating, reverse }),
  suspend: (id, suspended) => request(`cards/${id}/suspend`, 'POST', { suspended }),
  bury: (id, until = 0) => request(`cards/${id}/bury`, 'POST', { until }),
  bulkCards: (ids, action, deckId = 0) => request('cards/bulk', 'POST', { ids, action, deckId }),
  practice: (id, rating, mode) => request(`cards/${id}/practice`, 'POST', { rating, practice: mode }),
}

async function request(path, method = 'GET', body, signal) {
  const response = await fetch('/api/' + path, {
    method,
    signal,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (response.status === 204) return
  const data = await response.json()
  if (!response.ok) throw new Error(data.error || 'Request failed')
  return data
}

export const api = {
  decks: () => request('decks'),
  createDeck: deck => request('decks', 'POST', deck),
  updateDeck: (id, deck) => request(`decks/${id}`, 'PUT', deck),
  cards: () => request('cards'),
  stats: () => request('stats'),
  settings: () => request('settings'),
  savePath: dbPath => request('settings', 'PUT', { dbPath }),
  saveAI: settings => request('settings/ai', 'PUT', settings),
  hint: (cardId, reverse, signal) => request('ai/hint', 'POST', { cardId, reverse }, signal),
  summary: (deckId, signal) => request('ai/summary', 'POST', { deckId }, signal),
  generate: (deckId, topic, count) => request('ai/generate', 'POST', { deckId, topic, count }),
  create: card => request('cards', 'POST', card),
  update: (id, card) => request(`cards/${id}`, 'PUT', card),
  remove: id => request(`cards/${id}`, 'DELETE'),
  review: (id, rating) => request(`cards/${id}/review`, 'POST', { rating }),
  practice: (id, rating, mode) => request(`cards/${id}/practice`, 'POST', { rating, practice: mode }),
}

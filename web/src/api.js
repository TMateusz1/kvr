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
  cards: () => request('cards'),
  stats: () => request('stats'),
  settings: () => request('settings'),
  savePath: dbPath => request('settings', 'PUT', { dbPath }),
  saveAI: settings => request('settings/ai', 'PUT', settings),
  hint: (cardId, language, signal) => request('ai/hint', 'POST', { cardId, language }, signal),
  summary: signal => request('ai/summary', 'POST', {}, signal),
  generate: (topic, count) => request('ai/generate', 'POST', { topic, count }),
  create: card => request('cards', 'POST', card),
  update: (id, card) => request(`cards/${id}`, 'PUT', card),
  remove: id => request(`cards/${id}`, 'DELETE'),
  review: (id, rating) => request(`cards/${id}/review`, 'POST', { rating }),
  practice: (id, rating, mode) => request(`cards/${id}/practice`, 'POST', { rating, practice: mode }),
}

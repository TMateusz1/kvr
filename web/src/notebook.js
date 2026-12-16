// Pure mistake-notebook helpers. Entries persist per user and deck in
// localStorage. Expected text is always read from the live card, so edits and
// deletions never leave a stale mistake behind. Inputs are never mutated.
import { evaluateAnswer } from './writeMatch.js';

export const NOTEBOOK_LIMIT = 50;
export const MISTAKE_STATUSES = ['incorrect', 'almost'];

export function notebookKey(userId, deckId) {
  return `kvr.notebook.${userId}.${deckId}`;
}

export function entryKey(entry) {
  return `${entry.cardId}:${entry.reverse ? 1 : 0}`;
}

export function expectedOf(card, reverse) {
  return reverse ? card.term : card.translation;
}

export function promptOf(card, reverse) {
  return reverse ? card.translation : card.term;
}

export function directionLabel(reverse) {
  return reverse ? 'Value → Key' : 'Key → Value';
}

// Stored data is user-editable, so only well-formed mistake entries survive.
function sanitizeEntry(raw) {
  if (!raw || typeof raw !== 'object') return null;
  const { cardId, reverse, submitted, at, status } = raw;
  if (!Number.isInteger(cardId) || cardId <= 0) return null;
  if (typeof reverse !== 'boolean') return null;
  if (typeof submitted !== 'string' || !submitted.trim()) return null;
  if (!Number.isFinite(at) || at <= 0) return null;
  if (!MISTAKE_STATUSES.includes(status)) return null;
  return { cardId, reverse, submitted: submitted.trim(), at, status };
}

// Newest first, one entry per card side, bounded so storage cannot grow forever.
function normalizeList(entries) {
  const seen = new Map();
  for (const e of entries) {
    const key = entryKey(e);
    const prev = seen.get(key);
    if (!prev || e.at >= prev.at) seen.set(key, e);
  }
  return [...seen.values()]
    .sort((a, b) => b.at - a.at || a.cardId - b.cardId || (a.reverse ? 1 : 0) - (b.reverse ? 1 : 0))
    .slice(0, NOTEBOOK_LIMIT);
}

export function loadNotebook(userId, deckId) {
  let raw;
  try {
    raw = JSON.parse(localStorage.getItem(notebookKey(userId, deckId)) || '[]');
  } catch {
    return [];
  }
  if (!Array.isArray(raw)) return [];
  return normalizeList(raw.map(sanitizeEntry).filter(Boolean));
}

export function saveNotebook(userId, deckId, entries) {
  try {
    localStorage.setItem(notebookKey(userId, deckId), JSON.stringify(normalizeList(entries)));
  } catch { /* storage unavailable */ }
}

// Returns the same array when nothing was recorded, so callers can skip saving.
export function recordMistake(entries, card, reverse, submitted, at, options) {
  const text = String(submitted ?? '').trim();
  if (!card || !Number.isInteger(card.id) || !text) return entries;
  const rev = !!reverse;
  const result = evaluateAnswer(text, expectedOf(card, rev), options);
  if (!MISTAKE_STATUSES.includes(result.status)) return entries;
  const entry = { cardId: card.id, reverse: rev, submitted: text, at, status: result.status };
  return normalizeList([entry, ...entries.filter((e) => entryKey(e) !== entryKey(entry))]);
}

// Drops deleted cards and mistakes an edit has since resolved, and refreshes
// each status against the current card text.
export function resolveEntries(entries, cards, options) {
  const byId = new Map(cards.map((c) => [c.id, c]));
  const out = [];
  for (const e of entries) {
    const card = byId.get(e.cardId);
    if (!card) continue;
    const result = evaluateAnswer(e.submitted, expectedOf(card, e.reverse), options);
    if (!MISTAKE_STATUSES.includes(result.status)) continue;
    out.push({ ...e, status: result.status });
  }
  return normalizeList(out);
}

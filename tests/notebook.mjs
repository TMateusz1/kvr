import test from 'node:test';
import assert from 'node:assert/strict';
import {
  NOTEBOOK_LIMIT, MISTAKE_STATUSES, notebookKey, entryKey, expectedOf, promptOf,
  directionLabel, loadNotebook, saveNotebook, recordMistake, resolveEntries,
} from '../web/src/notebook.js';

const card = (id, term, translation) => ({ id, term, translation });

function mockStorage(t) {
  const store = new Map();
  globalThis.localStorage = {
    getItem: (k) => (store.has(k) ? store.get(k) : null),
    setItem: (k, v) => { store.set(k, String(v)); },
    removeItem: (k) => { store.delete(k); },
  };
  t.after(() => { delete globalThis.localStorage; });
  return store;
}

test('key, direction and side helpers', () => {
  assert.equal(notebookKey(3, 7), 'kvr.notebook.3.7');
  assert.equal(entryKey({ cardId: 5, reverse: false }), '5:0');
  assert.equal(entryKey({ cardId: 5, reverse: true }), '5:1');
  const c = card(1, 'city', 'Łódź');
  assert.equal(expectedOf(c, false), 'Łódź');
  assert.equal(expectedOf(c, true), 'city');
  assert.equal(promptOf(c, false), 'city');
  assert.equal(promptOf(c, true), 'Łódź');
  assert.equal(directionLabel(false), 'Key → Value');
  assert.equal(directionLabel(true), 'Value → Key');
});

test('recordMistake keeps only incorrect and almost, ignores correct and blank', () => {
  const c = card(1, 'city', 'Łódź');
  const base = [];
  assert.equal(recordMistake(base, c, false, 'Łódź', 10), base);
  assert.equal(recordMistake(base, c, false, '   ', 10), base);
  assert.equal(recordMistake(base, null, false, 'x', 10), base);
  const wrong = recordMistake(base, c, false, 'Warszawa', 10);
  assert.deepEqual(wrong[0], { cardId: 1, reverse: false, submitted: 'Warszawa', at: 10, status: 'incorrect' });
  assert.equal(recordMistake(base, c, false, 'lodz', 11)[0].status, 'almost');
  assert.ok(MISTAKE_STATUSES.includes('incorrect') && MISTAKE_STATUSES.includes('almost'));
});

test('recordMistake dedupes per card side and keeps directions separate', () => {
  const c = card(1, 'city', 'Łódź');
  let list = recordMistake([], c, false, 'aaa', 10);
  list = recordMistake(list, c, false, 'bbb', 20);
  assert.equal(list.length, 1);
  assert.equal(list[0].submitted, 'bbb');
  assert.equal(list[0].at, 20);
  list = recordMistake(list, c, true, 'ccc', 30);
  assert.equal(list.length, 2);
  assert.equal(list[0].reverse, true);
  assert.equal(list[1].reverse, false);
});

test('recordMistake bounds the notebook, dropping the oldest', () => {
  let list = [];
  for (let i = 1; i <= NOTEBOOK_LIMIT + 1; i += 1) {
    list = recordMistake(list, card(i, 'k', 'v'), false, 'wrong', i);
  }
  assert.equal(list.length, NOTEBOOK_LIMIT);
  assert.equal(list[0].cardId, NOTEBOOK_LIMIT + 1);
  assert.ok(!list.some((e) => e.cardId === 1));
});

test('loadNotebook survives malformed storage', (t) => {
  const store = mockStorage(t);
  const key = notebookKey(1, 1);
  assert.deepEqual(loadNotebook(1, 1), []);
  store.set(key, '{not json');
  assert.deepEqual(loadNotebook(1, 1), []);
  store.set(key, JSON.stringify({ a: 1 }));
  assert.deepEqual(loadNotebook(1, 1), []);
  store.set(key, JSON.stringify([
    null, 42, 'x',
    { cardId: 0, reverse: false, submitted: 'a', at: 1, status: 'incorrect' },
    { cardId: 2, reverse: 'no', submitted: 'a', at: 1, status: 'incorrect' },
    { cardId: 3, reverse: false, submitted: '  ', at: 1, status: 'incorrect' },
    { cardId: 4, reverse: false, submitted: 'a', at: -1, status: 'incorrect' },
    { cardId: 5, reverse: false, submitted: 'a', at: 1, status: 'correct' },
    { cardId: 6, reverse: false, submitted: ' a ', at: 5, status: 'almost' },
  ]));
  assert.deepEqual(loadNotebook(1, 1), [
    { cardId: 6, reverse: false, submitted: 'a', at: 5, status: 'almost' },
  ]);
});

test('loadNotebook dedupes and bounds stored entries', (t) => {
  const store = mockStorage(t);
  const raw = [];
  for (let i = 1; i <= NOTEBOOK_LIMIT + 5; i += 1) {
    raw.push({ cardId: i, reverse: false, submitted: 'x', at: i, status: 'incorrect' });
  }
  raw.push({ cardId: 1, reverse: false, submitted: 'newer', at: 999, status: 'incorrect' });
  store.set(notebookKey(1, 1), JSON.stringify(raw));
  const loaded = loadNotebook(1, 1);
  assert.equal(loaded.length, NOTEBOOK_LIMIT);
  assert.equal(loaded[0].cardId, 1);
  assert.equal(loaded[0].submitted, 'newer');
});

test('saveNotebook round-trips and isolates user and deck', (t) => {
  mockStorage(t);
  const c = card(1, 'city', 'Łódź');
  const list = recordMistake([], c, false, 'lodz', 10);
  saveNotebook(1, 1, list);
  saveNotebook(2, 1, recordMistake([], c, false, 'aaa', 11));
  assert.deepEqual(loadNotebook(1, 1), list);
  assert.equal(loadNotebook(2, 1)[0].submitted, 'aaa');
  assert.deepEqual(loadNotebook(1, 2), []);
});

test('storage failures are swallowed', (t) => {
  globalThis.localStorage = {
    getItem: () => { throw new Error('blocked'); },
    setItem: () => { throw new Error('blocked'); },
  };
  t.after(() => { delete globalThis.localStorage; });
  assert.deepEqual(loadNotebook(1, 1), []);
  assert.doesNotThrow(() => saveNotebook(1, 1, []));
});

test('missing localStorage is safe', () => {
  delete globalThis.localStorage;
  assert.deepEqual(loadNotebook(1, 1), []);
  assert.doesNotThrow(() => saveNotebook(1, 1, []));
});

test('resolveEntries drops deleted cards and mistakes an edit resolved', () => {
  const c1 = card(1, 'city', 'Łódź');
  const c2 = card(2, 'dog', 'pies');
  let list = recordMistake([], c1, false, 'lodz', 10);
  list = recordMistake(list, c2, false, 'kot', 20);
  let resolved = resolveEntries(list, [c1]);
  assert.equal(resolved.length, 1);
  assert.equal(resolved[0].cardId, 1);
  resolved = resolveEntries(list, [card(1, 'city', 'lodz'), c2]);
  assert.equal(resolved.length, 1);
  assert.equal(resolved[0].cardId, 2);
  resolved = resolveEntries(list, [card(1, 'city', 'Warszawa'), c2]);
  assert.equal(resolved.find((e) => e.cardId === 1).status, 'incorrect');
});

test('resolveEntries and recordMistake do not mutate inputs', () => {
  const c = card(1, 'city', 'Łódź');
  const list = Object.freeze([Object.freeze({ cardId: 1, reverse: false, submitted: 'lodz', at: 10, status: 'almost' })]);
  assert.doesNotThrow(() => resolveEntries(list, [c]));
  assert.doesNotThrow(() => recordMistake(list, c, false, 'aaa', 20));
});

test('notebook respects strict Study matching when saving and resolving', () => {
  const c = card(1, 'city', 'Warsaw (capital)');
  const strict = { allowAlternatives: false, ignoreParens: false, typoTolerance: false };
  const entries = recordMistake([], c, false, 'Warsaw', 10, strict);
  assert.equal(entries.length, 1);
  assert.equal(resolveEntries(entries, [c], strict).length, 1);
  assert.equal(resolveEntries(entries, [c]).length, 0);
});

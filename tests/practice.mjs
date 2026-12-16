import test from 'node:test';
import assert from 'node:assert/strict';
import { practicePool, endlessPick, dueQueue } from '../web/src/practice.js';

const NOW = 1800000000;
const DAY = 86400;
const card = (id, due = NOW - DAY, ease = 2.5) => ({ id, term: `t${id}`, due, ease, interval: 1, reviews: 1 });
const ev = (cardId, at, rating, practice) => (practice ? { cardId, at, rating, practice } : { cardId, at, rating });
const queue = (values) => { let i = 0; return () => values[i++]; };
const lcg = (seed) => () => (seed = (seed * 1664525 + 1013904223) >>> 0) / 2 ** 32;
const ids = (list) => list.map((c) => c.id);

test('weak ranks failure ratio then ease, combines practice events, skips unreviewed and deleted', () => {
  const cards = [card(1), card(2, NOW - DAY, 2.2), card(3), card(4)];
  const events = [
    ev(1, NOW - 3 * DAY, 1), ev(1, NOW - 2 * DAY, 3),
    ev(2, NOW - 3 * DAY, 2), ev(2, NOW - 2 * DAY, 4),
    ev(3, NOW - 3 * DAY, 3), ev(3, NOW - 2 * DAY, 1, 'weak'),
    ev(99, NOW - DAY, 1),
  ];
  assert.deepEqual(ids(practicePool('weak', cards, events, NOW)), [2, 1, 3]);
});

test('weak caps at 15 cards', () => {
  const cards = Array.from({ length: 17 }, (_, i) => card(i + 1));
  const events = cards.map((c) => ev(c.id, NOW - DAY, 1));
  assert.deepEqual(ids(practicePool('weak', cards, events, NOW)), cards.slice(0, 15).map((c) => c.id));
});

test('mistakes are unique recent Again/Hard ordered by recency, 7-day window inclusive', () => {
  const cards = [card(1), card(2), card(3), card(4)];
  const events = [
    ev(1, NOW - DAY, 1), ev(1, NOW, 3),
    ev(2, NOW - 2 * DAY, 2), ev(2, NOW - 3600, 2, 'mistakes'),
    ev(3, NOW - 8 * DAY, 1),
    ev(4, NOW - 7 * DAY, 2),
    ev(99, NOW, 1),
  ];
  assert.deepEqual(ids(practicePool('mistakes', cards, events, NOW)), [2, 1, 4]);
});

test('ahead covers the next 7 days only, ordered by due', () => {
  const cards = [card(1, NOW + 7 * DAY + 1), card(2, NOW - 100), card(3, NOW + 7 * DAY), card(4, NOW + 1)];
  assert.deepEqual(ids(practicePool('ahead', cards, [], NOW)), [4, 3]);
});

test('random and reverse shuffle deterministically, cap at 20, keep inputs intact', () => {
  const cards = Array.from({ length: 25 }, (_, i) => card(i + 1));
  const before = JSON.stringify(cards);
  const a = practicePool('random', cards, [], NOW, lcg(42));
  const b = practicePool('reverse', cards, [], NOW, lcg(42));
  assert.deepEqual(ids(a), ids(b));
  assert.equal(a.length, 20);
  assert.equal(new Set(ids(a)).size, 20);
  assert.ok(a.every((c) => cards.includes(c)));
  assert.notDeepEqual(ids(a), ids(cards.slice(0, 20)));
  assert.equal(JSON.stringify(cards), before);
});

test('all returns every card ordered by due then id without mutating input', () => {
  const cards = [card(1, NOW + 2), card(2, NOW + 1), card(3, NOW + 1)];
  const pool = practicePool('all', cards, [], NOW);
  assert.deepEqual(ids(pool), [2, 3, 1]);
  assert.deepEqual(ids(cards), [1, 2, 3]);
  assert.notEqual(pool, cards);
});

test('endless picks from the weighted pool chosen by the first rng draw', () => {
  const cards = [card(1), card(2), card(3, NOW + DAY), card(4, NOW + 30 * DAY)];
  const events = [ev(1, NOW - 2 * DAY, 1), ev(2, NOW - 2 * DAY, 3)];
  // pools: weak [1,2] w=.4, mistakes [1] w=.25, ahead [3] w=.2, random [1..4] w=.15
  assert.equal(endlessPick(cards, events, NOW, null, queue([0.1, 0])).id, 1);
  assert.equal(endlessPick(cards, events, NOW, null, queue([0.5, 0])).id, 1);
  assert.equal(endlessPick(cards, events, NOW, null, queue([0.7, 0])).id, 3);
  assert.equal(endlessPick(cards, events, NOW, null, queue([0.9, 0.99])).id, 4);
});

test('endless redistributes weights when pools are empty and avoids immediate repeats', () => {
  const cards = [card(1, NOW + 30 * DAY), card(2, NOW + 40 * DAY)];
  assert.equal(endlessPick(cards, [], NOW, null, queue([0, 0.99])).id, 2);
  assert.equal(endlessPick(cards, [], NOW, 1, queue([0.99, 0.99])).id, 2);
  const single = [card(7)];
  assert.equal(endlessPick(single, [], NOW, 7, queue([0.99, 0.99])).id, 7);
  assert.equal(endlessPick([], [], NOW, null), null);
});

test('endless mode yields one pick, unknown modes yield empty pools', () => {
  const cards = [card(1)];
  assert.deepEqual(practicePool('endless', cards, [], NOW, queue([0, 0])), cards);
  assert.deepEqual(practicePool('endless', [], [], NOW), []);
  assert.deepEqual(practicePool('bogus', cards, [], NOW), []);
});

test('mixed study alternates due sides and drains the remaining side', () => {
  const cards = [
    { ...card(1), revDue: NOW + DAY },
    { ...card(2, NOW + DAY), revDue: NOW },
    card(3), { ...card(4), suspended: true }, { ...card(5), buriedUntil: NOW + DAY },
    { ...card(6), revDue: NOW + DAY },
  ];
  assert.deepEqual(dueQueue(cards, NOW, 'mixed'), [
    { id: 1, reverse: false }, { id: 2, reverse: true },
    { id: 3, reverse: false }, { id: 3, reverse: true },
    { id: 6, reverse: false },
  ]);
  assert.deepEqual(dueQueue(cards, NOW, 'reverse').map(c => c.id), [2, 3]);
  assert.deepEqual(dueQueue(cards, NOW, 'forward').map(c => c.id), [1, 3, 6]);
});

test('mixed study spaces out inverse prompts when both sides are due', () => {
  const turns = dueQueue([card(1), card(2), card(3), card(4)], NOW, 'mixed');
  assert.deepEqual(turns.map(t => t.id), [1, 3, 2, 4, 3, 1, 4, 2]);
  assert.ok(turns.every((t, i) => t.reverse === (i % 2 === 1)));
});

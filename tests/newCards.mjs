process.env.TZ = 'Europe/Warsaw'; // pin the zone so DST assertions hold on any host
import test from 'node:test';
import assert from 'node:assert/strict';
import { allowedCards, introducedToday } from '../web/src/newCards.js';

const secs = (y, m, d, h = 12, min = 0) => new Date(y, m - 1, d, h, min).getTime() / 1000;
const ev = (cardId, at, extra = {}) => ({ cardId, deckId: 1, at, rating: 3, ...extra });
const card = (id, reviews = 0, revReviews = 0) => ({ id, reviews, revReviews });

test('introducedToday counts unique first scheduled ratings across decks and sides', () => {
  const events = [
    ev(1, secs(2026, 6, 10, 9)),
    ev(1, secs(2026, 6, 9, 8)), // first was yesterday, today is a repeat
    ev(2, secs(2026, 6, 10, 8), { reverse: true }),
    ev(2, secs(2026, 6, 10, 10)), // other side of the same card, still one
    ev(3, secs(2026, 6, 10, 7), { practice: 'weak' }),
    ev(3, secs(2026, 6, 10, 9)), // practice first does not introduce
    ev(4, secs(2026, 6, 10, 9), { practice: 'reverse', reverse: true }),
    ev(5, secs(2026, 6, 10, 0), { deckId: 2, reverse: true }),
    ev(6, secs(2026, 6, 11, 0)),
  ];
  assert.equal(introducedToday(events, secs(2026, 6, 10, 21)), 3); // cards 2, 3, 5
  assert.equal(introducedToday([], secs(2026, 6, 10)), 0);
});

test('spring-forward rollover keeps introductions on their local day', () => {
  const events = [
    ev(1, secs(2026, 3, 28, 23, 30)),
    ev(2, secs(2026, 3, 29, 0, 30)),
    ev(3, secs(2026, 3, 29, 23, 30)),
    ev(2, secs(2026, 3, 30, 1)),
    ev(4, secs(2026, 3, 30, 0, 5)),
  ];
  assert.equal(introducedToday(events, secs(2026, 3, 28, 12)), 1);
  assert.equal(introducedToday(events, secs(2026, 3, 29, 12)), 2);
  assert.equal(introducedToday(events, secs(2026, 3, 30, 0, 15)), 1);
});

test('autumn 25-hour day stays one introduction day, midnight resets', () => {
  const events = [
    ev(1, secs(2026, 10, 24, 23, 59)),
    ev(1, secs(2026, 10, 25, 0, 30)), // repeat after yesterday's introduction
    ev(2, secs(2026, 10, 25, 2, 30)), // ambiguous hour still belongs to the 25th
    ev(3, secs(2026, 10, 25, 23, 30)),
    ev(4, secs(2026, 10, 26, 0, 30)),
  ];
  assert.equal(introducedToday(events, secs(2026, 10, 25, 12)), 2);
  assert.equal(introducedToday(events, secs(2026, 10, 26, 1)), 1);
});

test('allowedCards keeps reviewed cards and admits new ones in input order', () => {
  const cards = [card(1), card(2, 3, 0), card(3), card(4, 0, 2), card(5), card(6)];
  const snapshot = structuredClone(cards);
  assert.deepEqual(allowedCards(cards, 2).map((c) => c.id), [1, 2, 3, 4]);
  assert.deepEqual(allowedCards(cards, 1).map((c) => c.id), [1, 2, 4]);
  assert.deepEqual(allowedCards(cards, 0).map((c) => c.id), [2, 4]);
  assert.deepEqual(allowedCards(cards, 99).map((c) => c.id), [1, 2, 3, 4, 5, 6]);
  assert.deepEqual(cards, snapshot);
});

test('Infinity is unlimited and empty input stays empty', () => {
  const cards = [card(1), card(2), card(3, 1, 1)];
  const all = allowedCards(cards, Infinity);
  assert.deepEqual(all, cards);
  assert.notEqual(all, cards);
  assert.deepEqual(allowedCards([], 5), []);
  assert.deepEqual(allowedCards([], Infinity), []);
});

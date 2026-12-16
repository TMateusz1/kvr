process.env.TZ = 'Europe/Warsaw'; // pin the zone so DST assertions hold on any host
import test from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_GOAL, GOAL_OPTIONS, goalProgress, normalizeGoal, reviewsToday } from '../web/src/dailyGoal.js';

const secs = (y, m, d, h = 12, min = 0) => new Date(y, m - 1, d, h, min).getTime() / 1000;
const ev = (at, extra = {}) => ({ cardId: 1, deckId: 1, at, rating: 3, ...extra });

test('normalizeGoal keeps sane integers, rejects tampered values', () => {
  for (const value of GOAL_OPTIONS) assert.equal(normalizeGoal(value), value);
  for (const value of [-1, 17, 1000, 1001, 2.5, NaN, '25', null, undefined, true]) {
    assert.equal(normalizeGoal(value), DEFAULT_GOAL);
  }
  assert.ok(GOAL_OPTIONS.includes(0) && GOAL_OPTIONS.includes(DEFAULT_GOAL));
});

test('every rating today counts across decks, modes and directions', () => {
  const events = [
    ev(secs(2026, 6, 10, 0)),
    ev(secs(2026, 6, 10, 8), { deckId: 2, practice: 'weak' }),
    ev(secs(2026, 6, 10, 9), { reverse: true }),
    ev(secs(2026, 6, 9, 23, 59), { deckId: 2 }),
    ev(secs(2026, 6, 11, 0), { practice: 'all' }),
  ];
  assert.equal(reviewsToday(events, new Date(2026, 5, 10, 21)), 3);
  assert.equal(reviewsToday([], new Date(2026, 5, 10)), 0);
});

test('spring-forward rollover keeps reviews on their local day', () => {
  const events = [ev(secs(2026, 3, 28, 23, 30)), ev(secs(2026, 3, 29, 0, 30)), ev(secs(2026, 3, 29, 23, 30))];
  assert.equal(reviewsToday(events, new Date(2026, 2, 28, 12)), 1);
  assert.equal(reviewsToday(events, new Date(2026, 2, 29, 12)), 2);
  assert.equal(reviewsToday(events, new Date(2026, 2, 30, 0, 15)), 0);
});

test('autumn 25-hour day stays one goal day, midnight resets', () => {
  const events = [ev(secs(2026, 10, 25, 0, 30)), ev(secs(2026, 10, 25, 23, 30)), ev(secs(2026, 10, 26, 0, 30))];
  assert.equal(reviewsToday(events, new Date(2026, 9, 25, 12)), 2);
  assert.equal(reviewsToday(events, new Date(2026, 9, 26, 1)), 1);
});

test('goalProgress handles off, partial, reached and overshoot', () => {
  assert.deepEqual(goalProgress(7, 0), { enabled: false, reached: false, remaining: 0, pct: 0 });
  assert.deepEqual(goalProgress(0, 20), { enabled: true, reached: false, remaining: 20, pct: 0 });
  assert.deepEqual(goalProgress(5, 20), { enabled: true, reached: false, remaining: 15, pct: 25 });
  assert.deepEqual(goalProgress(20, 20), { enabled: true, reached: true, remaining: 0, pct: 100 });
  assert.deepEqual(goalProgress(30, 20), { enabled: true, reached: true, remaining: 0, pct: 100 });
  assert.equal(goalProgress(1, 3).pct, 33);
});

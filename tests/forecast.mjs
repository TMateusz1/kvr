process.env.TZ = 'Europe/Warsaw'; // pin the zone so DST assertions hold on any host
import test from 'node:test';
import assert from 'node:assert/strict';
import { reviewForecast } from '../web/src/forecast.js';

const secs = (y, m, d, h = 12) => new Date(y, m - 1, d, h).getTime() / 1000;
const card = (id, due, extra = {}) => ({ id, due, ...extra });
const total = (buckets) => buckets.reduce((sum, b) => sum + b.count, 0);
const today = new Date(2026, 2, 29, 18);

test('30 zero-filled local days, overdue folded into today, half-open horizon', () => {
  const buckets = reviewForecast([
    card(1, secs(2026, 3, 20)),
    card(2, secs(2026, 3, 29, 0) - 1),
    card(3, secs(2026, 3, 29, 1)),
    card(4, secs(2026, 3, 30, 0)),
    card(5, secs(2026, 4, 28, 0)),
  ], today, 'forward');
  assert.equal(buckets.length, 30);
  assert.equal(buckets[0].key, '2026-03-29');
  assert.equal(buckets[0].today, true);
  assert.equal(buckets[0].count, 3);
  assert.equal(buckets[1].count, 1);
  assert.equal(buckets[1].today, false);
  assert.equal(buckets[29].key, '2026-04-27');
  assert.equal(total(buckets), 4);
  assert.equal(total(reviewForecast([], today)), 0);
  assert.equal(total(reviewForecast([card(1, secs(2026, 3, 31, 9))], today, 'forward', 2)), 0);
});

test('reverse follows revDue with due fallback, combined counts both sides', () => {
  const cards = [
    card(1, secs(2026, 3, 29, 9), { revDue: secs(2026, 3, 31, 9) }),
    card(2, secs(2026, 3, 30, 9), { revDue: null }),
  ];
  const forward = reviewForecast(cards, today, 'forward');
  assert.equal(forward[0].count, 1);
  assert.equal(forward[1].count, 1);
  assert.equal(forward[2].count, 0);
  const reverse = reviewForecast(cards, today, 'reverse');
  assert.equal(reverse[0].count, 0);
  assert.equal(reverse[1].count, 1);
  assert.equal(reverse[2].count, 1);
  const combined = reviewForecast(cards, today);
  assert.equal(combined[0].count, 1);
  assert.equal(combined[1].count, 2);
  assert.equal(combined[2].count, 1);
  assert.equal(total(combined), 4);
});

test('suspended never count, buried cards return when the burial expires', () => {
  const cards = [
    card(1, secs(2026, 3, 29, 9), { suspended: true }),
    card(2, secs(2026, 3, 29, 9), { buriedUntil: secs(2026, 3, 31, 8) }),
    card(3, secs(2026, 3, 29, 9), { buriedUntil: secs(2026, 3, 28, 9) }),
    card(4, secs(2026, 3, 29, 9), { buriedUntil: secs(2026, 5, 1, 9) }),
  ];
  const buckets = reviewForecast(cards, today, 'forward');
  assert.equal(buckets[0].count, 1);
  assert.equal(buckets[2].count, 1);
  assert.equal(total(buckets), 2);
  const buriedBoth = card(5, secs(2026, 3, 29, 9), {
    revDue: secs(2026, 3, 30, 9), buriedUntil: secs(2026, 3, 31, 8),
  });
  assert.equal(reviewForecast([buriedBoth], today)[2].count, 2);
});

test('DST transitions keep reviews on their local day', () => {
  const spring = reviewForecast([card(1, secs(2026, 3, 29, 23))], new Date(2026, 2, 28, 12), 'forward');
  assert.equal(spring[1].key, '2026-03-29');
  assert.equal(spring[1].count, 1);
  const autumn = reviewForecast([card(1, secs(2026, 10, 25, 23))], new Date(2026, 9, 25, 12), 'forward');
  assert.equal(autumn[0].count, 1);
  assert.equal(autumn[1].key, '2026-10-26');
  assert.equal(autumn[1].count, 0);
});

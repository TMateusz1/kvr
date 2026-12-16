process.env.TZ = 'Europe/Warsaw'; // pin the zone so DST assertions hold on any host
import test from 'node:test';
import assert from 'node:assert/strict';
import { reviewForecast } from '../web/src/forecast.js';
import { addDays, heatWeeks, heatLevel, dayKey, startOfDay, periodStart, dailyCounts, dailySeries, currentStreak,
  bestStreak, summarize, difficultCards, maturity, practiceModeRows, wordRows, topReviewed } from '../web/src/stats.js';

const secs = (y, m, d, h = 12) => new Date(y, m - 1, d, h).getTime() / 1000;
const ev = (cardId, at, rating) => ({ cardId, at, rating });

test('spring DST keeps reviews on their local day', () => {
  const counts = dailyCounts([ev(1, secs(2026, 3, 28, 23), 3), ev(1, secs(2026, 3, 29, 0), 3), ev(1, secs(2026, 3, 29, 23), 4)]);
  assert.equal(counts.get('2026-03-28'), 1);
  assert.equal(counts.get('2026-03-29'), 2);
  assert.equal(dayKey(addDays(new Date(2026, 2, 28), 1)), '2026-03-29');
  assert.equal(startOfDay(new Date(2026, 2, 29, 12)).getHours(), 0);
});

test('autumn 25-hour day stays one local day', () => {
  const counts = dailyCounts([ev(1, secs(2026, 10, 25, 0), 3), ev(1, secs(2026, 10, 25, 23), 3), ev(1, secs(2026, 10, 26, 1), 3)]);
  assert.equal(counts.get('2026-10-25'), 2);
  assert.equal(counts.get('2026-10-26'), 1);
  assert.equal(dayKey(addDays(new Date(2026, 9, 25), 1)), '2026-10-26');
});

test('streaks cross DST and month ends, gaps reset', () => {
  const days = new Set(['2026-03-29', '2026-03-30', '2026-03-31', '2026-04-01']);
  assert.equal(currentStreak(days, new Date(2026, 3, 1)), 4);
  assert.equal(currentStreak(new Set(['2026-03-30', '2026-03-31']), new Date(2026, 3, 1)), 2);
  assert.equal(currentStreak(new Set(['2026-03-30']), new Date(2026, 3, 1)), 0);
  assert.equal(bestStreak(new Set(['2026-03-20', '2026-03-29', '2026-03-30', '2026-03-31', '2026-04-01', '2026-04-03'])), 4);
});

test('periodStart window, earliest event and empty all', () => {
  const today = new Date(2026, 3, 1, 15);
  assert.equal(dayKey(periodStart('7', [], today)), '2026-03-26');
  assert.equal(dayKey(periodStart('all', [ev(1, secs(2026, 3, 29, 1), 3)], today)), '2026-03-29');
  assert.equal(dayKey(periodStart('all', [], today)), '2026-04-01');
});

test('recall is non-Again percentage, empty stats are zero', () => {
  const empty = summarize([]);
  assert.equal(empty.total, 0);
  assert.equal(empty.recall, 0);
  const s = summarize([ev(1, secs(2026, 3, 29, 10), 1), ev(1, secs(2026, 3, 29, 11), 3), ev(2, secs(2026, 3, 30, 10), 4)]);
  assert.equal(s.recall, 67);
  assert.equal(s.uniqueCards, 2);
  assert.equal(s.activeDays, 2);
  assert.equal(s.best, 2);
});

test('forecast folds overdue into today, buckets are half-open', () => {
  const today = new Date(2026, 2, 29, 18);
  const cards = [
    { id: 1, due: secs(2026, 3, 29, 0) - 3600 },
    { id: 2, due: secs(2026, 3, 29, 1) },
    { id: 3, due: secs(2026, 3, 30, 0) },
  ];
  const buckets = reviewForecast(cards, today, 'forward', 2);
  assert.equal(buckets[0].count, 2);
  assert.equal(buckets[0].today, true);
  assert.equal(buckets[1].key, '2026-03-30');
  assert.equal(buckets[1].count, 1);
});

test('difficultCards ranks Again ratio and labels deleted cards', () => {
  const events = [ev(1, 100, 1), ev(1, 200, 1), ev(1, 300, 3), ev(2, 400, 1), ev(2, 500, 3), ev(3, 600, 1), ev(4, 700, 3), ev(4, 800, 3)];
  const rows = difficultCards(events, [{ id: 1, term: 'ser' }]);
  assert.deepEqual(rows.map((r) => r.id), [1, 2]);
  assert.equal(rows[0].term, 'ser');
  assert.equal(rows[0].pct, 67);
  assert.equal(rows[1].deleted, true);
  assert.equal(rows[1].term, 'Removed card #2');
  assert.equal(rows[1].pct, 50);
});

test('maturity buckets at 7/21 days, averages skip fresh cards', () => {
  const m = maturity([
    { id: 1, reviews: 0, interval: 0, ease: 2.5 },
    { id: 2, reviews: 2, interval: 3, ease: 2.5 },
    { id: 3, reviews: 5, interval: 7, ease: 2.4 },
    { id: 4, reviews: 9, interval: 21, ease: 2.6 },
  ]);
  assert.deepEqual(m.buckets, { fresh: 1, learning: 1, young: 1, mature: 1 });
  assert.equal(m.lifetime, 16);
  assert.equal(m.avgInterval, '10.3 d');
  assert.equal(m.avgEase, '2.50');
  assert.equal(maturity([]).avgInterval, '—');
  assert.equal(maturity([]).avgEase, '—');
});

test('topReviewed ranks forward+reverse totals, keeps reverse-only cards, ties by id', () => {
  const cards = [
    { id: 1, term: 'a', reviews: 3, revReviews: 0 },
    { id: 2, term: 'b', reviews: 0, revReviews: 4 },
    { id: 3, term: 'c', reviews: 2, revReviews: 2 },
    { id: 4, term: 'd', reviews: 0, revReviews: 0 },
    { id: 5, term: 'e', reviews: 4 },
    { id: 6, term: 'f', reviews: 1, revReviews: 3 },
  ];
  const rows = topReviewed(cards);
  assert.deepEqual(rows.map((r) => r.id), [2, 3, 5, 6, 1]);
  assert.deepEqual(rows.map((r) => r.total), [4, 4, 4, 4, 3]);
  assert.equal(rows[0].term, 'b');
  assert.deepEqual(topReviewed(cards, 2).map((r) => r.id), [2, 3]);
  assert.deepEqual(topReviewed([{ id: 7, term: 'g', reviews: 0, revReviews: 0 }]), []);
  assert.deepEqual(topReviewed([]), []);
});

test('dailySeries zero-fills quiet days across the DST gap', () => {
  const counts = dailyCounts([ev(1, secs(2026, 3, 28, 23), 3), ev(1, secs(2026, 3, 29, 0), 3), ev(1, secs(2026, 3, 29, 23), 4), ev(1, secs(2026, 4, 1, 9), 1)]);
  const series = dailySeries(new Date(2026, 2, 28, 22), new Date(2026, 3, 1, 8), counts);
  assert.deepEqual(series.map((d) => d.key), ['2026-03-28', '2026-03-29', '2026-03-30', '2026-03-31', '2026-04-01']);
  assert.deepEqual(series.map((d) => d.count), [1, 2, 0, 0, 1]);
  assert.deepEqual(series.filter((d) => d.today).map((d) => d.key), ['2026-04-01']);
  assert.equal(series[0].date.getHours(), 0);
  assert.deepEqual(dailySeries(new Date(2026, 3, 1, 23), new Date(2026, 3, 1, 8), counts).map((d) => d.count), [1]);
});

test('wordRows two-decimal shares, recall counts, deleted labels', () => {
  const events = [ev(1, 100, 1), ev(1, 200, 3), ev(1, 300, 4), ev(9, 400, 1), ev(9, 500, 2), ev(2, 600, 3)];
  const rows = wordRows(events, [{ id: 1, term: 'zebra' }, { id: 2, term: 'apple' }]);
  assert.deepEqual(rows.map((r) => r.id), [1, 9, 2]);
  assert.equal(rows[0].term, 'zebra');
  assert.equal(rows[0].deleted, false);
  assert.deepEqual(rows[0].shares, { 1: '33.33', 2: '0.00', 3: '33.33', 4: '33.33' });
  assert.equal(rows[0].recall, '66.67');
  assert.deepEqual(rows[1].shares, { 1: '50.00', 2: '50.00', 3: '0.00', 4: '0.00' });
  assert.equal(rows[1].term, 'Removed card #9');
  assert.equal(rows[1].deleted, true);
  assert.equal(rows[1].recall, '50.00');
  assert.equal(rows[2].recall, '100.00');
  assert.deepEqual(wordRows([], [{ id: 1, term: 'x' }]), []);
});

test('practiceModeRows skips scheduled reviews, exact percentages', () => {
  const events = [
    ev(1, 100, 3),
    { cardId: 1, at: 110, rating: 3, practice: '' },
    { cardId: 2, at: 120, rating: 1, practice: 'weak' },
    { cardId: 2, at: 130, rating: 3, practice: 'weak' },
    { cardId: 3, at: 140, rating: 4, practice: 'endless' },
    { cardId: 4, at: 150, rating: 2, practice: 'mistakes' },
  ];
  const rows = practiceModeRows(events);
  assert.deepEqual(rows.map((r) => r.value), ['weak', 'endless', 'mistakes']);
  assert.equal(rows[0].label, 'Weak spots');
  assert.equal(rows[0].count, 2);
  assert.equal(rows[0].pct, '50.00');
  assert.equal(rows[1].label, 'Endless');
  assert.equal(rows[1].pct, '25.00');
  assert.deepEqual(practiceModeRows([ev(1, 100, 3), { cardId: 2, at: 110, rating: 1, practice: 'zephyr' }]),
    [{ value: 'zephyr', label: 'zephyr', count: 1, pct: '100.00' }]);
});

test('year heatmap includes 365 local dates through today, aligned Monday to Sunday', () => {
  const today = new Date(2026, 11, 16);
  const start = periodStart('365', [], today);
  const weeks = heatWeeks(start, today, new Map([['2026-03-29', 5]]));
  const days = weeks.flatMap(w => w.cells).filter(c => c.inRange);
  assert.equal(days.length, 365);
  assert.equal(days[0].key, '2025-12-17');
  assert.equal(days.at(-1).key, '2026-12-16');
  assert.ok(weeks.every(w => w.cells[0].date.getDay() === 1));
  assert.equal(heatLevel(days.find(c => c.key === '2026-03-29').count, 5), 4);
  assert.equal(heatLevel(days[0].count, 5), 0);
});

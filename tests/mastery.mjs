import test from 'node:test';
import assert from 'node:assert/strict';
import { MASTERY_LEVELS, cardMastery, masteryBadges, sideLevel } from '../web/src/mastery.js';
import { maturity } from '../web/src/stats.js';

const card = (over = {}) => ({ id: 1, reviews: 0, interval: 0, revReviews: 0, revInterval: 0, ...over });

test('levels stay ordered New, Learning, Familiar, Mastered', () => {
  assert.deepEqual(MASTERY_LEVELS.map((l) => l.value), ['new', 'learning', 'familiar', 'mastered']);
});

test('side boundaries reuse the stats maturity buckets', () => {
  const samples = [[0, 0], [0, 30], [1, 0], [3, 6], [4, 7], [5, 20], [6, 21], [9, 36500]];
  for (const [reviews, interval] of samples) {
    const { buckets } = maturity([{ reviews, interval, ease: 2.5 }]);
    const expected = MASTERY_LEVELS.find((l) => buckets[l.bucket] > 0).value;
    assert.equal(sideLevel(reviews, interval), expected, `reviews=${reviews} interval=${interval}`);
  }
  assert.equal(sideLevel(0, 99), 'new');
  assert.equal(sideLevel(2, 6.9), 'learning');
  assert.equal(sideLevel(2, 7), 'familiar');
  assert.equal(sideLevel(2, 21), 'mastered');
});

test('card level is the weaker of the two independent sides', () => {
  assert.deepEqual(cardMastery(card()), { key: 'new', value: 'new', level: 'new' });
  assert.deepEqual(cardMastery(card({ reviews: 5, interval: 30, revReviews: 2, revInterval: 3 })),
    { key: 'mastered', value: 'learning', level: 'learning' });
  assert.deepEqual(cardMastery(card({ reviews: 2, interval: 10, revReviews: 4, revInterval: 25 })),
    { key: 'familiar', value: 'mastered', level: 'familiar' });
  assert.equal(cardMastery(card({ reviews: 4, interval: 21, revReviews: 4, revInterval: 21 })).level, 'mastered');
  assert.equal(cardMastery(card({ reviews: 4, interval: 21 })).level, 'mastered');
  const { revReviews, revInterval, ...legacy } = card({ reviews: 3, interval: 9 });
  assert.deepEqual(cardMastery(legacy), { key: 'familiar', value: 'new', level: 'familiar' });
});

test('equal sides collapse to one badge, split sides label both directions', () => {
  const both = masteryBadges(cardMastery(card({ reviews: 3, interval: 25, revReviews: 2, revInterval: 21 })));
  assert.deepEqual(both, [{ side: 'both', level: 'mastered', text: 'Mastered', title: 'Both directions: interval 21 days or more' }]);
  const split = masteryBadges(cardMastery(card({ reviews: 3, interval: 25, revReviews: 1, revInterval: 2 })));
  assert.deepEqual(split, [
    { side: 'key', level: 'mastered', text: 'Key → Value: Mastered', title: 'Key → Value: interval 21 days or more' },
    { side: 'value', level: 'learning', text: 'Value → Key: Learning', title: 'Value → Key: interval under 7 days' },
  ]);
  assert.equal(masteryBadges(cardMastery(card()))[0].text, 'New');
});

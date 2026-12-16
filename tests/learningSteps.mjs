import test from 'node:test';
import assert from 'node:assert/strict';
import { queueRetry } from '../web/src/learningSteps.js';

const item = (id, reverse = false) => ({ id, reverse });
const retry = (id, reverse = false) => ({ id, reverse, retry: true });

test('Again and Hard insert a retry after two intervening cards', () => {
  const queue = [item(1), item(2), item(3), item(4), item(5)];
  assert.equal(queueRetry(queue, 0, 1), queue); // mutates in place
  assert.deepEqual(queue, [item(1), item(2), item(3), retry(1), item(4), item(5)]);
  const mixed = [item(9), item(7, true), item(8), item(6), item(5)];
  queueRetry(mixed, 1, 2);
  assert.deepEqual(mixed, [item(9), item(7, true), item(8), item(6), retry(7, true), item(5)]);
});

test('fewer than two remaining cards puts the retry at the end', () => {
  const queue = [item(1), item(2)];
  queueRetry(queue, 0, 1);
  assert.deepEqual(queue, [item(1), item(2), retry(1)]);
  const solo = [item(4, true)];
  queueRetry(solo, 0, 2);
  assert.deepEqual(solo, [item(4, true), retry(4, true)]);
});

test('Good and Easy leave the queue untouched, even on a retry', () => {
  for (const rating of [3, 4]) {
    const queue = [retry(1), item(2), item(3)];
    const snapshot = structuredClone(queue);
    assert.equal(queueRetry(queue, 0, rating), queue);
    assert.deepEqual(queue, snapshot);
  }
});

test('a failed retry queues again', () => {
  const queue = [retry(1, true), item(2), item(3), item(4)];
  queueRetry(queue, 0, 1);
  assert.deepEqual(queue, [retry(1, true), item(2), item(3), retry(1, true), item(4)]);
});

test('retry landing before the opposite side moves past it', () => {
  const queue = [item(1), item(2), item(3), item(1, true), item(4)];
  queueRetry(queue, 0, 1);
  assert.deepEqual(queue, [item(1), item(2), item(3), item(1, true), item(4), retry(1)]);
});

test('retry landing right after the opposite side moves one further', () => {
  const queue = [item(1), item(2), item(1, true), item(3), item(4)];
  queueRetry(queue, 0, 2);
  assert.deepEqual(queue, [item(1), item(2), item(1, true), item(3), retry(1), item(4)]);
});

test('opposite side last still ends with the retry after it', () => {
  const queue = [item(1), item(2), item(1, true)];
  queueRetry(queue, 0, 1);
  assert.deepEqual(queue, [item(1), item(2), item(1, true), retry(1)]);
});

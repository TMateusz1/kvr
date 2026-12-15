import { computed } from 'vue';
import { RATINGS } from './stats.js';

const indexes = new WeakMap();

function emptyBucket() {
  return { total: 0, counts: { 1: 0, 2: 0, 3: 0, 4: 0 } };
}

export function emptyEntry() {
  return { scheduled: emptyBucket(), practice: emptyBucket() };
}

// One shared computed per history ref, so any number of WordStats instances
// reuse a single index that rebuilds only when the events change.
export function wordStatsIndex(history) {
  let index = indexes.get(history);
  if (!index) {
    index = computed(() => {
      const byCard = new Map();
      for (const event of history.value) {
        let entry = byCard.get(event.cardId);
        if (!entry) {
          entry = emptyEntry();
          byCard.set(event.cardId, entry);
        }
        const bucket = event.practice ? entry.practice : entry.scheduled;
        bucket.total += 1;
        bucket.counts[event.rating] += 1;
      }
      return byCard;
    });
    indexes.set(history, index);
  }
  return index;
}

export function statsFor(index, cardId) {
  return index.get(cardId) || emptyEntry();
}

export function ratingRows(bucket) {
  return RATINGS.map((r) => ({
    ...r,
    count: bucket.counts[r.value],
    pct: bucket.total ? ((bucket.counts[r.value] / bucket.total) * 100).toFixed(2) : '0.00',
  }));
}

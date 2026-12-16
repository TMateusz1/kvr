// Pure review forecast over local calendar days. Suspended cards never count;
// buried cards return on the day their burial expires.

import { addDays, dayKey, startOfDay } from './stats.js';

export const FORECAST_DIRECTIONS = [
  { value: 'forward', label: 'Forward' },
  { value: 'reverse', label: 'Reverse' },
  { value: 'combined', label: 'Combined' },
];

export function reviewForecast(cards, today, direction = 'combined', days = 30) {
  const first = startOfDay(today);
  const buckets = [];
  const byKey = new Map();
  for (let i = 0; i < days; i += 1) {
    const date = addDays(first, i);
    const bucket = { key: dayKey(date), date, count: 0, today: i === 0 };
    buckets.push(bucket);
    byKey.set(bucket.key, bucket);
  }
  const start = first.getTime() / 1000;
  const end = addDays(first, days).getTime() / 1000;
  for (const c of cards) {
    if (c.suspended) continue;
    const reverse = c.revDue ?? c.due;
    const sides = direction === 'forward' ? [c.due]
      : direction === 'reverse' ? [reverse] : [c.due, reverse];
    for (const due of sides) {
      const at = Math.max(due, c.buriedUntil || 0, start);
      if (at < end) byKey.get(dayKey(new Date(at * 1000))).count += 1;
    }
  }
  return buckets;
}

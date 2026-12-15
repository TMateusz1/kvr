// Pure statistics helpers. Day math goes through local calendar arithmetic
// (year/month/day constructors), never millisecond division, so DST shifts
// cannot move a review into the wrong day.

export const RATINGS = [
  { value: 1, name: 'Again', tone: 'again' },
  { value: 2, name: 'Hard', tone: 'hard' },
  { value: 3, name: 'Good', tone: 'good' },
  { value: 4, name: 'Easy', tone: 'easy' },
];

export const WEEKDAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

export const PRACTICE_MODES = [
  { value: 'weak', label: 'Weak spots' },
  { value: 'mistakes', label: 'Mistakes' },
  { value: 'ahead', label: 'Ahead' },
  { value: 'random', label: 'Random' },
  { value: 'reverse', label: 'Reverse' },
  { value: 'endless', label: 'Endless' },
  { value: 'all', label: 'All cards' },
];

export function startOfDay(date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

export function addDays(date, n) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + n);
}

export function dayKey(date) {
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${m}-${d}`;
}

export function keyToDate(key) {
  const [y, m, d] = key.split('-').map(Number);
  return new Date(y, m - 1, d);
}

export function formatDay(date) {
  return date.toLocaleDateString(undefined, {
    weekday: 'short', year: 'numeric', month: 'short', day: 'numeric',
  });
}

export function periodStart(period, events, today) {
  if (period !== 'all') return addDays(startOfDay(today), -(Number(period) - 1));
  if (!events.length) return startOfDay(today);
  const earliest = events.reduce((min, e) => Math.min(min, e.at), Infinity);
  return startOfDay(new Date(earliest * 1000));
}

export function dailyCounts(events) {
  const counts = new Map();
  for (const e of events) {
    const key = dayKey(new Date(e.at * 1000));
    counts.set(key, (counts.get(key) || 0) + 1);
  }
  return counts;
}

// A streak stays alive through today until the day ends without a review.
export function currentStreak(days, today) {
  let cursor = days.has(dayKey(today)) ? startOfDay(today) : addDays(today, -1);
  let streak = 0;
  while (days.has(dayKey(cursor))) {
    streak += 1;
    cursor = addDays(cursor, -1);
  }
  return streak;
}

export function bestStreak(days) {
  let best = 0;
  let run = 0;
  let prev = null;
  for (const key of [...days.keys()].sort()) {
    run = prev !== null && dayKey(addDays(keyToDate(prev), 1)) === key ? run + 1 : 1;
    prev = key;
    if (run > best) best = run;
  }
  return best;
}

export function busiestDay(days) {
  let best = null;
  for (const [key, count] of days) {
    if (!best || count > best.count) best = { key, count };
  }
  return best;
}

export function summarize(events) {
  const ratings = { 1: 0, 2: 0, 3: 0, 4: 0 };
  const weekdays = Array(7).fill(0);
  const hours = Array(24).fill(0);
  const cardIds = new Set();
  for (const e of events) {
    if (e.rating >= 1 && e.rating <= 4) ratings[e.rating] += 1;
    const d = new Date(e.at * 1000);
    weekdays[(d.getDay() + 6) % 7] += 1;
    hours[d.getHours()] += 1;
    cardIds.add(e.cardId);
  }
  const total = ratings[1] + ratings[2] + ratings[3] + ratings[4];
  const days = dailyCounts(events);
  return {
    total,
    ratings,
    recall: total ? Math.round(((ratings[2] + ratings[3] + ratings[4]) / total) * 100) : 0,
    activeDays: days.size,
    uniqueCards: cardIds.size,
    weekdays,
    hours,
    days,
    best: bestStreak(days),
  };
}

export function percent(part, total) {
  return total ? Math.round((part / total) * 100) : 0;
}

export function percentPrecise(part, total) {
  return total ? ((part / total) * 100).toFixed(2) : '0.00';
}

export function barHeight(count, max) {
  return max > 0 && count > 0 ? `${Math.max((count / max) * 100, 4)}%` : '0%';
}

export function heatLevel(count, max) {
  if (!count || !max) return 0;
  return Math.max(1, Math.ceil((count / max) * 4));
}

export function heatWeeks(start, today, counts) {
  const first = startOfDay(start);
  const last = startOfDay(today);
  let cursor = addDays(first, -((first.getDay() + 6) % 7));
  const weeks = [];
  let prevMonth = -1;
  while (cursor <= last) {
    const cells = [];
    for (let i = 0; i < 7; i += 1) {
      const date = addDays(cursor, i);
      const key = dayKey(date);
      cells.push({
        key,
        date,
        inRange: date >= first && date <= last,
        count: counts.get(key) || 0,
      });
    }
    const anchor = cells.find((c) => c.inRange);
    const month = anchor ? anchor.date.getMonth() : prevMonth;
    const label = anchor && month !== prevMonth
      ? anchor.date.toLocaleDateString(undefined, { month: 'short' })
      : '';
    weeks.push({ key: dayKey(cursor), cells, label });
    prevMonth = month;
    cursor = addDays(cursor, 7);
  }
  return weeks;
}

export function dailySeries(start, today, counts) {
  const series = [];
  const last = startOfDay(today);
  const lastKey = dayKey(last);
  for (let date = startOfDay(start); date <= last; date = addDays(date, 1)) {
    const key = dayKey(date);
    series.push({ key, date, count: counts.get(key) || 0, today: key === lastKey });
  }
  return series;
}

export function practiceModeRows(events) {
  const labels = new Map(PRACTICE_MODES.map((m) => [m.value, m.label]));
  const tally = new Map();
  let total = 0;
  for (const e of events) {
    if (!e.practice) continue;
    tally.set(e.practice, (tally.get(e.practice) || 0) + 1);
    total += 1;
  }
  return [...tally.entries()]
    .map(([value, count]) => ({
      value,
      label: labels.get(value) || value,
      count,
      pct: percentPrecise(count, total),
    }))
    .sort((a, b) => b.count - a.count || a.value.localeCompare(b.value));
}

export function wordRows(events, cards) {
  const byId = new Map(cards.map((c) => [c.id, c]));
  const tally = new Map();
  for (const e of events) {
    let row = tally.get(e.cardId);
    if (!row) {
      row = { id: e.cardId, total: 0, ratings: { 1: 0, 2: 0, 3: 0, 4: 0 } };
      tally.set(e.cardId, row);
    }
    row.total += 1;
    if (e.rating >= 1 && e.rating <= 4) row.ratings[e.rating] += 1;
  }
  return [...tally.values()]
    .map((r) => {
      const card = byId.get(r.id);
      const shares = {};
      for (const rt of RATINGS) shares[rt.value] = percentPrecise(r.ratings[rt.value], r.total);
      return {
        ...r,
        term: card ? card.term : `Deleted card #${r.id}`,
        deleted: !card,
        shares,
        recall: percentPrecise(r.ratings[2] + r.ratings[3] + r.ratings[4], r.total),
      };
    })
    .sort((a, b) => b.total - a.total || a.term.localeCompare(b.term) || a.id - b.id);
}

export function difficultCards(events, cards, limit = 5) {
  const byId = new Map(cards.map((c) => [c.id, c]));
  const tally = new Map();
  for (const e of events) {
    let row = tally.get(e.cardId);
    if (!row) {
      row = { id: e.cardId, total: 0, again: 0 };
      tally.set(e.cardId, row);
    }
    row.total += 1;
    if (e.rating === 1) row.again += 1;
  }
  return [...tally.values()]
    .filter((r) => r.total >= 2 && r.again > 0)
    .map((r) => {
      const card = byId.get(r.id);
      const ratio = r.again / r.total;
      return {
        ...r,
        term: card ? card.term : `Deleted card #${r.id}`,
        deleted: !card,
        pct: Math.round(ratio * 100),
        ratio,
      };
    })
    .sort((a, b) => b.ratio - a.ratio || b.again - a.again || b.total - a.total || a.id - b.id)
    .slice(0, limit);
}

export function forecast(cards, today, days = 14) {
  const first = startOfDay(today);
  const buckets = [];
  for (let i = 0; i < days; i += 1) {
    const date = addDays(first, i);
    const from = date.getTime() / 1000;
    const to = addDays(date, 1).getTime() / 1000;
    let count = 0;
    for (const c of cards) {
      if (c.due >= from && c.due < to) count += 1;
      else if (i === 0 && c.due < from) count += 1;
    }
    buckets.push({ key: dayKey(date), date, count, today: i === 0 });
  }
  return buckets;
}

export function maturity(cards) {
  const buckets = { fresh: 0, learning: 0, young: 0, mature: 0 };
  let intervalSum = 0;
  let reviewed = 0;
  let easeSum = 0;
  let lifetime = 0;
  for (const c of cards) {
    if (c.reviews === 0) buckets.fresh += 1;
    else if (c.interval < 7) buckets.learning += 1;
    else if (c.interval < 21) buckets.young += 1;
    else buckets.mature += 1;
    if (c.reviews > 0) {
      intervalSum += c.interval;
      reviewed += 1;
    }
    easeSum += c.ease;
    lifetime += c.reviews;
  }
  return {
    buckets,
    lifetime,
    avgInterval: reviewed ? `${(intervalSum / reviewed).toFixed(1)} d` : '—',
    avgEase: cards.length ? (easeSum / cards.length).toFixed(2) : '—',
  };
}

export function topReviewed(cards, limit = 5) {
  return cards
    .filter((c) => c.reviews > 0)
    .sort((a, b) => b.reviews - a.reviews || a.id - b.id)
    .slice(0, limit);
}

export function peakIndex(values) {
  let best = -1;
  for (let i = 0; i < values.length; i += 1) {
    if (values[i] > 0 && (best === -1 || values[i] > values[best])) best = i;
  }
  return best;
}

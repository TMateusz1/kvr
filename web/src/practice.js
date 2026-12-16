// Pure practice-mode helpers. Pools draw on the combined history of scheduled
// reviews and practice events, and ignore events whose card was deleted.
// Inputs are never mutated. Callers handle newly due scheduled reviews.

const DAY = 86400;
export const SHUFFLE_LIMIT = 20;

export function isActiveCard(c, nowSeconds) {
  return !c.suspended && !(c.buriedUntil > nowSeconds);
}

function dueOf(c, reverse) {
  return reverse ? (c.revDue ?? c.due) : c.due;
}

export function studyDue(c, direction) {
  if (direction === 'mixed') return Math.min(c.due, dueOf(c, true));
  return dueOf(c, direction === 'reverse');
}

function shuffled(cards, rng) {
  const out = [...cards];
  for (let i = out.length - 1; i > 0; i -= 1) {
    const j = Math.floor(rng() * (i + 1));
    [out[i], out[j]] = [out[j], out[i]];
  }
  return out;
}

function liveEvents(cards, events) {
  const ids = new Set(cards.map((c) => c.id));
  return events.filter((e) => ids.has(e.cardId));
}

function weakCards(cards, events) {
  const byId = new Map(cards.map((c) => [c.id, c]));
  const tally = new Map();
  for (const e of liveEvents(cards, events)) {
    let row = tally.get(e.cardId);
    if (!row) {
      row = { total: 0, fails: 0 };
      tally.set(e.cardId, row);
    }
    row.total += 1;
    if (e.rating <= 2) row.fails += 1;
  }
  return [...tally.entries()]
    .map(([id, r]) => ({ card: byId.get(id), ratio: r.fails / r.total }))
    .sort((a, b) => b.ratio - a.ratio || a.card.ease - b.card.ease || a.card.id - b.card.id)
    .map((r) => r.card);
}

function mistakeCards(cards, events, nowSeconds) {
  const byId = new Map(cards.map((c) => [c.id, c]));
  const latest = new Map();
  for (const e of liveEvents(cards, events)) {
    if (e.rating > 2 || e.at < nowSeconds - 7 * DAY) continue;
    if (!latest.has(e.cardId) || e.at > latest.get(e.cardId)) latest.set(e.cardId, e.at);
  }
  return [...latest.entries()]
    .sort((a, b) => b[1] - a[1] || a[0] - b[0])
    .map(([id]) => byId.get(id));
}

function upcomingCards(cards, nowSeconds, reverse) {
  return cards
    .filter((c) => dueOf(c, reverse) > nowSeconds && dueOf(c, reverse) <= nowSeconds + 7 * DAY)
    .sort((a, b) => dueOf(a, reverse) - dueOf(b, reverse) || a.id - b.id);
}

export function practicePool(mode, cards, events, nowSeconds, rng = Math.random, reverse = false) {
  const active = cards.filter((c) => isActiveCard(c, nowSeconds));
  switch (mode) {
    case 'weak': return weakCards(active, events).slice(0, 15);
    case 'mistakes': return mistakeCards(active, events, nowSeconds);
    case 'ahead': return upcomingCards(active, nowSeconds, reverse);
    case 'random':
    case 'reverse': return shuffled(active, rng).slice(0, SHUFFLE_LIMIT);
    case 'all': return [...active].sort((a, b) => dueOf(a, reverse) - dueOf(b, reverse) || a.id - b.id);
    case 'endless': {
      const pick = endlessPick(active, events, nowSeconds, null, rng, reverse);
      return pick ? [pick] : [];
    }
    default: return [];
  }
}

// Weighted pick across weak/mistakes/upcoming/random pools. Weights of empty
// pools redistribute proportionally over the remaining ones. The previous
// card is excluded unless it is the only active card in the collection.
export function endlessPick(cards, events, nowSeconds, previousId, rng = Math.random, reverse = false) {
  const active = cards.filter((c) => isActiveCard(c, nowSeconds));
  if (!active.length) return null;
  const allow = (list) => (active.length === 1 ? list : list.filter((c) => c.id !== previousId));
  const pools = [
    { weight: 0.4, cards: allow(weakCards(active, events).slice(0, 15)) },
    { weight: 0.25, cards: allow(mistakeCards(active, events, nowSeconds)) },
    { weight: 0.2, cards: allow(upcomingCards(active, nowSeconds, reverse)) },
    { weight: 0.15, cards: allow([...active]) },
  ].filter((p) => p.cards.length > 0);
  const total = pools.reduce((sum, p) => sum + p.weight, 0);
  let roll = rng() * total;
  for (const p of pools) {
    roll -= p.weight;
    if (roll < 0) return p.cards[Math.floor(rng() * p.cards.length)];
  }
  const last = pools[pools.length - 1];
  return last.cards[Math.floor(rng() * last.cards.length)];
}
// A scheduled attempt belongs to a specific side, even when the other side
// of the same card is also due. Keep alternating until one pool runs out.
export function dueQueue(cards, nowSeconds, direction) {
  const active = cards.filter(c => isActiveCard(c, nowSeconds));
  const side = reverse => active.filter(c => dueOf(c, reverse) <= nowSeconds)
    .map(c => ({ id: c.id, reverse }));
  if (direction !== 'mixed') return side(direction === 'reverse');
  const forward = side(false);
  const reverse = side(true);
  // Offset identical pools to leave space between a prompt and its inverse.
  if (reverse.length > 1 && reverse[0].id === forward[0]?.id) {
    reverse.push(...reverse.splice(0, Math.ceil(reverse.length / 2)));
  }
  const queue = [];
  for (let i = 0; i < Math.max(forward.length, reverse.length); i++) {
    if (forward[i]) queue.push(forward[i]);
    if (reverse[i]) queue.push(reverse[i]);
  }
  return queue;
}

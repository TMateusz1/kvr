// Pure practice-mode helpers. Pools draw on the combined history of scheduled
// reviews and practice events, and ignore events whose card was deleted.
// Inputs are never mutated. Callers handle newly due scheduled reviews.

const DAY = 86400;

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

function upcomingCards(cards, nowSeconds) {
  return cards
    .filter((c) => c.due > nowSeconds && c.due <= nowSeconds + 7 * DAY)
    .sort((a, b) => a.due - b.due || a.id - b.id);
}

export function practicePool(mode, cards, events, nowSeconds, rng = Math.random) {
  switch (mode) {
    case 'weak': return weakCards(cards, events).slice(0, 15);
    case 'mistakes': return mistakeCards(cards, events, nowSeconds);
    case 'ahead': return upcomingCards(cards, nowSeconds);
    case 'random': return shuffled(cards, rng).slice(0, 20);
    case 'reverse': return shuffled(cards, rng).slice(0, 20);
    case 'all': return [...cards].sort((a, b) => a.due - b.due || a.id - b.id);
    case 'endless': {
      const pick = endlessPick(cards, events, nowSeconds, null, rng);
      return pick ? [pick] : [];
    }
    default: return [];
  }
}

// Weighted pick across weak/mistakes/upcoming/random pools. Weights of empty
// pools redistribute proportionally over the remaining ones. The previous
// card is excluded unless it is the only card in the collection.
export function endlessPick(cards, events, nowSeconds, previousId, rng = Math.random) {
  if (!cards.length) return null;
  const allow = (list) => (cards.length === 1 ? list : list.filter((c) => c.id !== previousId));
  const pools = [
    { weight: 0.4, cards: allow(weakCards(cards, events).slice(0, 15)) },
    { weight: 0.25, cards: allow(mistakeCards(cards, events, nowSeconds)) },
    { weight: 0.2, cards: allow(upcomingCards(cards, nowSeconds)) },
    { weight: 0.15, cards: allow([...cards]) },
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

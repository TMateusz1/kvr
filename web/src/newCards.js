// Pure daily new-card helpers. A card is introduced by its first scheduled
// rating on either side, practice never introduces, and callers prefilter
// suspended and buried cards before allowedCards.
import { addDays, startOfDay } from './stats.js';

export function introducedToday(events, nowSeconds) {
  const start = startOfDay(new Date(nowSeconds * 1000));
  const from = start.getTime() / 1000;
  const until = addDays(start, 1).getTime() / 1000;
  const first = new Map();
  for (const e of events) {
    if (e.practice) continue;
    const prev = first.get(e.cardId);
    if (prev === undefined || e.at < prev) first.set(e.cardId, e.at);
  }
  let count = 0;
  for (const at of first.values()) {
    if (at >= from && at < until) count += 1;
  }
  return count;
}

// Reviewed cards never consume the budget; new cards draw from it in input
// order, and Infinity stays unlimited because Infinity - 1 is still Infinity.
export function allowedCards(cards, remaining) {
  let budget = remaining;
  return cards.filter((c) => {
    if (c.reviews > 0 || c.revReviews > 0) return true;
    if (budget <= 0) return false;
    budget -= 1;
    return true;
  });
}

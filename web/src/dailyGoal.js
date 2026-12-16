// Pure daily-goal helpers. Day matching goes through the local calendar boundaries
// from stats.js so DST shifts cannot move a review across the goal's day edge.
import { startOfDay } from './stats.js';

export const DEFAULT_GOAL = 20;
export const GOAL_OPTIONS = [0, 5, 10, 20, 30, 50, 100];

// The stored preference is user-editable, so only selectable targets survive.
export function normalizeGoal(value) {
  return GOAL_OPTIONS.includes(value) ? value : DEFAULT_GOAL;
}

// Every rating counts, scheduled and practice, forward and reverse, all decks.
export function reviewsToday(events, today) {
  const start = startOfDay(today);
  const end = new Date(start);
  end.setDate(end.getDate() + 1);
  const from = start.getTime() / 1000;
  const until = end.getTime() / 1000;
  let count = 0;
  for (const e of events) {
    if (e.at >= from && e.at < until) count += 1;
  }
  return count;
}

export function goalProgress(count, target) {
  const enabled = target > 0;
  return {
    enabled,
    reached: enabled && count >= target,
    remaining: enabled ? Math.max(0, target - count) : 0,
    pct: enabled ? Math.min(100, Math.round((count / target) * 100)) : 0,
  };
}

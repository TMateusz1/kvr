export const MASTERY_LEVELS = [
  { value: 'new', bucket: 'fresh', label: 'New', hint: 'no reviews yet', when: 'neither direction reviewed' },
  { value: 'learning', bucket: 'learning', label: 'Learning', hint: 'interval under 7 days', when: 'shortest studied interval under 7 days' },
  { value: 'familiar', bucket: 'young', label: 'Familiar', hint: 'interval 7–20 days', when: 'shortest studied interval 7–20 days' },
  { value: 'mastered', bucket: 'mature', label: 'Mastered', hint: 'interval 21 days or more', when: 'all studied directions at 21 days or more' },
];

export function sideLevel(reviews, interval) {
  if (!reviews) return 'new';
  if (interval < 7) return 'learning';
  return interval < 21 ? 'familiar' : 'mastered';
}

// A deck can be studied in one direction only. Once both are in use,
// the shorter interval determines which level needs work.
export function cardMastery(c) {
  const key = sideLevel(c.reviews, c.interval);
  const value = sideLevel(c.revReviews ?? 0, c.revInterval ?? 0);
  if (key === 'new') return { key, value, level: value };
  if (value === 'new') return { key, value, level: key };
  const rank = (v) => MASTERY_LEVELS.findIndex((l) => l.value === v);
  return { key, value, level: MASTERY_LEVELS[Math.min(rank(key), rank(value))].value };
}

const DIRECTIONS = { key: 'Key → Value', value: 'Value → Key' };

export function masteryBadges(m) {
  const level = (v) => MASTERY_LEVELS.find((l) => l.value === v);
  if (m.key === m.value) {
    const l = level(m.level);
    return [{ side: 'both', level: m.level, text: l.label, title: `Both directions: ${l.hint}` }];
  }
  return ['key', 'value'].map((side) => {
    const l = level(m[side]);
    const dir = DIRECTIONS[side];
    return { side, level: m[side], text: `${dir}: ${l.label}`, title: `${dir}: ${l.hint}` };
  });
}

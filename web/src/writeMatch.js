// Pure write-mode answer matching. Comparisons normalize case, whitespace and
// NFC; candidates keep their original spelling for display.

export function normalizeAnswer(s) {
  return String(s ?? '').normalize('NFC').trim().replace(/\s+/g, ' ').toLowerCase();
}

export function stripDiacritics(s) {
  // ł has no NFD decomposition, so fold it explicitly for Polish.
  return normalizeAnswer(s).normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/ł/g, 'l').normalize('NFC');
}

export function stripParentheticals(s) {
  return String(s ?? '').replace(/\([^)]*\)|\[[^\]]*\]/g, ' ').replace(/\s+/g, ' ').trim();
}

export function acceptedAnswers(expected, { allowAlternatives = true, ignoreParens = true } = {}) {
  const out = [];
  const add = (value) => {
    const trimmed = String(value ?? '').trim();
    const variants = ignoreParens ? [trimmed, stripParentheticals(trimmed)] : [trimmed];
    for (const cand of variants) {
      if (cand && !out.includes(cand)) out.push(cand);
    }
  };
  add(expected);
  if (allowAlternatives) {
    for (const part of String(expected ?? '').split(/\s*[/;]\s*/)) add(part);
  }
  return out;
}

export function levenshtein(a, b) {
  const x = [...a];
  const y = [...b];
  let prev = Array.from({ length: y.length + 1 }, (_, j) => j);
  for (let i = 1; i <= x.length; i += 1) {
    const curr = [i];
    for (let j = 1; j <= y.length; j += 1) {
      curr[j] = Math.min(prev[j] + 1, curr[j - 1] + 1, prev[j - 1] + (x[i - 1] === y[j - 1] ? 0 : 1));
    }
    prev = curr;
  }
  return prev[y.length];
}

export function charDiff(submitted, expected) {
  const a = [...String(submitted ?? '')];
  const b = [...String(expected ?? '')];
  const dp = Array.from({ length: a.length + 1 }, () => new Array(b.length + 1).fill(0));
  for (let i = a.length - 1; i >= 0; i -= 1) {
    for (let j = b.length - 1; j >= 0; j -= 1) {
      dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    }
  }
  const segs = [];
  const push = (type, ch) => {
    const last = segs[segs.length - 1];
    if (last && last.type === type) last.text += ch;
    else segs.push({ type, text: ch });
  };
  let i = 0;
  let j = 0;
  while (i < a.length && j < b.length) {
    if (a[i] === b[j]) { push('eq', a[i]); i += 1; j += 1; }
    else if (dp[i + 1][j] >= dp[i][j + 1]) { push('del', a[i]); i += 1; }
    else { push('ins', b[j]); j += 1; }
  }
  while (i < a.length) { push('del', a[i]); i += 1; }
  while (j < b.length) { push('ins', b[j]); j += 1; }
  return segs;
}

export function evaluateAnswer(submitted, expected, options = {}) {
  const { allowAlternatives = true, ignoreParens = true, typoTolerance = true } = options;
  const raw = String(submitted ?? '').trim();
  const norm = normalizeAnswer(submitted);
  const full = String(expected ?? '').trim();
  const candidates = acceptedAnswers(expected, { allowAlternatives, ignoreParens });
  const done = (status, reason, target) => ({ status, reason, matchedTarget: target, diff: charDiff(raw, target) });

  if (norm === normalizeAnswer(expected)) return done('correct', 'exact', full);
  const bare = stripParentheticals(expected);
  if (ignoreParens && bare && norm === normalizeAnswer(bare)) return done('correct', 'parens', bare);
  for (const c of candidates) {
    if (norm === normalizeAnswer(c)) return done('correct', 'alternative', c);
  }
  if (typoTolerance) {
    for (const c of candidates) {
      if (stripDiacritics(submitted) === stripDiacritics(c)) return done('almost', 'diacritic', c);
      if ([...c].length >= 4 && levenshtein(norm, normalizeAnswer(c)) === 1) return done('almost', 'typo', c);
    }
  }
  let best = full;
  let bestDist = Infinity;
  for (const c of candidates) {
    const d = levenshtein(norm, normalizeAnswer(c));
    if (d < bestDist) { best = c; bestDist = d; }
  }
  return done('incorrect', '', best);
}
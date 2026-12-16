import test from 'node:test';
import assert from 'node:assert/strict';
import {
  normalizeAnswer, stripDiacritics, stripParentheticals, acceptedAnswers,
  levenshtein, charDiff, evaluateAnswer,
} from '../web/src/writeMatch.js';

test('normalizeAnswer trims, collapses whitespace, lowercases and NFC-composes', () => {
  assert.equal(normalizeAnswer('  Café   AU   Lait '), 'café au lait');
  assert.equal(normalizeAnswer('cafe\u0301'), 'café');
  assert.equal(normalizeAnswer(null), '');
  assert.equal(normalizeAnswer(undefined), '');
});

test('stripDiacritics folds accents including Polish ł', () => {
  assert.equal(stripDiacritics('café'), 'cafe');
  assert.equal(stripDiacritics('Łódź'), 'lodz');
});

test('stripParentheticals removes () and [] hints and collapses whitespace', () => {
  assert.equal(stripParentheticals('bank (river)'), 'bank');
  assert.equal(stripParentheticals('to run [fast]'), 'to run');
  assert.equal(stripParentheticals('a (x)  b [y]'), 'a b');
  assert.equal(stripParentheticals('(only hint)'), '');
});

test('acceptedAnswers keeps original, paren-free and alternative variants uniquely', () => {
  assert.deepEqual(acceptedAnswers('autumn / fall'), ['autumn / fall', 'autumn', 'fall']);
  assert.deepEqual(acceptedAnswers('a; b'), ['a; b', 'a', 'b']);
  assert.deepEqual(acceptedAnswers('bank (river)'), ['bank (river)', 'bank']);
  assert.deepEqual(acceptedAnswers('fall / fall'), ['fall / fall', 'fall']);
  assert.deepEqual(acceptedAnswers('autumn / fall', { allowAlternatives: false }), ['autumn / fall']);
  assert.deepEqual(acceptedAnswers('bank (river)', { ignoreParens: false }), ['bank (river)']);
  assert.deepEqual(acceptedAnswers('  '), []);
});

test('levenshtein counts edits over Unicode code points', () => {
  assert.equal(levenshtein('Warsa', 'Warsaw'), 1);
  assert.equal(levenshtein('Wasraw', 'Warsaw'), 2);
  assert.equal(levenshtein('', 'abc'), 3);
  assert.equal(levenshtein('same', 'same'), 0);
  assert.equal(levenshtein('🇵🇱', '🇵'), 1);
});

test('charDiff merges LCS segments into eq/del/ins runs', () => {
  assert.deepEqual(charDiff('Warsa', 'Warsaw'), [{ type: 'eq', text: 'Warsa' }, { type: 'ins', text: 'w' }]);
  assert.deepEqual(charDiff('Wasraw', 'Warsaw'), [
    { type: 'eq', text: 'Wa' }, { type: 'del', text: 's' }, { type: 'eq', text: 'r' },
    { type: 'ins', text: 's' }, { type: 'eq', text: 'aw' },
  ]);
  assert.deepEqual(charDiff('', 'ab'), [{ type: 'ins', text: 'ab' }]);
  assert.deepEqual(charDiff('ab', ''), [{ type: 'del', text: 'ab' }]);
  assert.deepEqual(charDiff('same', 'same'), [{ type: 'eq', text: 'same' }]);
});

test('exact match normalizes case, whitespace and NFC', () => {
  const r = evaluateAnswer('  BANK ', 'Bank');
  assert.equal(r.status, 'correct');
  assert.equal(r.reason, 'exact');
  assert.equal(r.matchedTarget, 'Bank');
  assert.equal(evaluateAnswer('cafe\u0301', 'café').reason, 'exact');
});

test('parenthetical hints and alternatives are accepted', () => {
  const p = evaluateAnswer('bank', 'bank (river)');
  assert.equal(p.status, 'correct');
  assert.equal(p.reason, 'parens');
  assert.equal(p.matchedTarget, 'bank');
  const a = evaluateAnswer('fall', 'autumn / fall');
  assert.equal(a.reason, 'alternative');
  assert.equal(a.matchedTarget, 'fall');
  assert.equal(evaluateAnswer('b', 'a; b').reason, 'alternative');
});

test('missing diacritics are almost right', () => {
  for (const [submitted, expected] of [['cafe', 'café'], ['lodz', 'Łódź']]) {
    const r = evaluateAnswer(submitted, expected);
    assert.equal(r.status, 'almost');
    assert.equal(r.reason, 'diacritic');
    assert.equal(r.matchedTarget, expected);
  }
  assert.deepEqual(evaluateAnswer('cafe', 'café').diff, [
    { type: 'eq', text: 'caf' }, { type: 'del', text: 'e' }, { type: 'ins', text: 'é' },
  ]);
});

test('single-edit typos are almost, two edits incorrect, short words never typo', () => {
  const t = evaluateAnswer('Warsa', 'Warsaw');
  assert.equal(t.status, 'almost');
  assert.equal(t.reason, 'typo');
  assert.equal(t.matchedTarget, 'Warsaw');
  assert.deepEqual(t.diff, [{ type: 'eq', text: 'Warsa' }, { type: 'ins', text: 'w' }]);
  const w = evaluateAnswer('Wasraw', 'Warsaw');
  assert.equal(w.status, 'incorrect');
  assert.equal(w.reason, '');
  assert.equal(w.matchedTarget, 'Warsaw');
  assert.equal(evaluateAnswer('kat', 'cat').status, 'incorrect');
});

test('disabled options remove alternative, paren and typo forgiveness', () => {
  assert.equal(evaluateAnswer('fall', 'autumn / fall', { allowAlternatives: false }).status, 'incorrect');
  assert.equal(evaluateAnswer('bank', 'bank (river)', { ignoreParens: false }).status, 'incorrect');
  assert.equal(evaluateAnswer('cafe', 'café', { typoTolerance: false }).status, 'incorrect');
  assert.equal(evaluateAnswer('Warsa', 'Warsaw', { typoTolerance: false }).status, 'incorrect');
});

test('incorrect answers match the closest candidate', () => {
  const r = evaluateAnswer('falxx', 'autumn / fall');
  assert.equal(r.status, 'incorrect');
  assert.equal(r.matchedTarget, 'fall');
  assert.deepEqual(r.diff, [{ type: 'eq', text: 'fal' }, { type: 'del', text: 'xx' }, { type: 'ins', text: 'l' }]);
});

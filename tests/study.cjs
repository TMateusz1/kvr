// Run through smoke.sh so reviews only affect the disposable database.
const assert = require('node:assert/strict');
const { chromium } = require('playwright');

async function study(browser, url, moonId) {
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const select = (name, value) => page.selectOption('#study-' + name, value);
  const key = value => page.keyboard.press(value);
  const input = page.locator('#answer-input');
  const result = () => page.getAttribute('#answer-feedback', 'data-result');
  const ratings = page.locator('#rating-row');
  const term = page.locator('#card-term');

  await require('./signin.cjs')(page, url);
  await page.waitForSelector('#card-term:not(:empty)');
  assert.equal(await term.textContent(), 'Poland');
  await page.click('#study-options-btn');
  await page.selectOption('#new-card-limit', '0');
  await key('Escape');
  await page.waitForSelector('#study-empty');
  assert.match(await page.innerText('#study-empty-text'), /Reviews only/i);
  await page.click('#study-options-btn');
  await page.selectOption('#new-card-limit', '3');
  await key('Escape');
  // One deleted card was introduced earlier today by smoke.sh.
  await page.waitForFunction(() => document.querySelector('#progress-count').textContent.includes('of 2'));
  await page.click('#study-options-btn');
  await page.selectOption('#new-card-limit', '-1');
  await key('Escape');
  await page.focus('#flashcard');
  await key('Space');
  assert.equal(await page.textContent('#card-translation'), 'Warsaw');
  // Cards-tab suspension must drop the pending entry from the live study queue.
  await page.click('[data-view="cards"]');
  await page.fill('#search-input', 'Poland');
  await page.click('[aria-label="Suspend Poland"]');
  await page.waitForSelector('[aria-label="Unsuspend Poland"]');
  await page.click('[data-view="study"]');
  await page.waitForFunction(() => document.querySelector('#card-term')?.textContent === 'Japan');
  await page.click('[data-view="cards"]');
  await page.fill('#search-input', 'Poland');
  await page.click('[aria-label="Unsuspend Poland"]');
  await page.waitForSelector('[aria-label="Suspend Poland"]');
  await page.reload();
  await page.waitForSelector('#card-term:not(:empty)');
  assert.equal(await term.textContent(), 'Poland');
  await select('direction', 'reverse');
  assert.equal(await term.textContent(), 'Warsaw');
  await key('Space');
  assert(await ratings.isVisible());
  assert.equal(await page.textContent('#card-translation'), 'Poland');

  await select('mode', 'write');
  await page.click('#flashcard', { force: true });
  assert(await ratings.isHidden());
  await input.fill('xyz 123');
  await key('Enter');
  assert.equal(await result(), 'incorrect');
  await select('direction', 'forward');
  assert.equal(await input.inputValue(), '');
  await input.fill('  WARSAW  '.normalize('NFD'));
  await key('Enter');
  assert.equal(await result(), 'correct');
  const cards = await (await page.request.get(url + '/api/cards')).json();
  assert.equal(cards[0].reviews, 0);
  await key('3');
  await input.waitFor();
  assert.equal(await term.textContent(), 'Japan');

  await select('direction', 'reverse');
  await page.setViewportSize({ width: 375, height: 740 });
  await page.reload();
  await input.waitFor();
  assert.equal(await term.textContent(), 'Tokyo');
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await page.click('#notebook-toggle');
  const notebook = page.locator('#notebook-dialog');
  assert.match(await notebook.innerText(), /xyz 123/);
  await notebook.locator('[data-action="retry"]').click();
  assert.doesNotMatch(await notebook.innerText(), /Poland/);
  await page.fill('#notebook-retry-input', 'Poland');
  await key('Enter');
  await notebook.locator('[data-result="correct"]').waitFor();
  await key('Escape');
  await page.click('#notebook-toggle');
  assert.match(await notebook.innerText(), /No mistakes/);
  await key('Escape');
  const rowBoxes = await page.evaluate(() =>
    ['#study-options-btn', '#study-direction', '#study-mode']
      .map(sel => document.querySelector(sel).getBoundingClientRect()));
  assert(rowBoxes.every(b => b.width > 0 && b.height > 0));
  assert(Math.max(...rowBoxes.map(b => b.top)) < Math.min(...rowBoxes.map(b => b.bottom)));
  const options = page.locator('#study-options');
  assert(await options.isHidden());
  const progressBefore = await page.textContent('#progress-count');
  await input.fill('Nippon');
  await page.click('#study-options-btn');
  await options.waitFor({ state: 'visible' });
  await options.getByText('Accept alternative answers').waitFor({ state: 'visible' });
  await options.getByText('Allow minor typos and accent differences').waitFor({ state: 'visible' });
  await key('Escape');
  await options.waitFor({ state: 'hidden' });
  assert.equal(await input.inputValue(), 'Nippon');
  assert.equal(await page.textContent('#progress-count'), progressBefore);
  assert.equal(await term.textContent(), 'Tokyo');
  await input.fill('Japan');
  await key('Enter');
  assert.equal(await result(), 'correct');
  await key('1');
  await input.waitFor();
  await page.click('#answer-skip');
  assert.equal(await result(), 'skipped');

  const statsResponse = page.waitForResponse(response =>
    response.request().method() === 'GET' && response.url() === url + '/api/stats' && response.ok());
  await page.click('[data-view="stats"]');
  const events = await (await statsResponse).json();
  assert(Array.isArray(events));
  assert.equal(events.length, 4);
  assert.deepEqual(events.map(event => event.reverse), [undefined, undefined, undefined, true]);
  for (const event of events) {
    const keys = ['at', 'cardId', 'deckId', 'rating'];
    if (event.reverse) keys.push('reverse');
    assert.deepEqual(Object.keys(event).sort(), keys);
    assert(Number.isInteger(event.at));
    assert(Number.isInteger(event.rating) && event.rating >= 1 && event.rating <= 4);
  }
  for (let i = 1; i < events.length; i += 1) assert(events[i - 1].at <= events[i].at);
  const collection = await (await page.request.get(url + '/api/cards')).json();
  const idOf = term => collection.find(card => card.term === term).id;
  assert.deepEqual(events.map(({ cardId, rating }) => ({ cardId, rating })), [
    { cardId: moonId, rating: 3 },
    { cardId: moonId, rating: 1 },
    { cardId: idOf('Poland'), rating: 3 },
    { cardId: idOf('Japan'), rating: 1 },
  ]);
  await page.waitForSelector('[data-view="stats"][aria-current="page"]');
  await page.waitForSelector('#stat-reviews', { state: 'visible' });
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  assert.equal(await page.textContent('#stat-reviews'), '4');
  assert.equal(await page.textContent('#stat-recall'), '50%');
  assert.equal(await page.textContent('#stat-unique'), '3');
  const forecast = page.locator('#review-forecast');
  assert.equal(await forecast.locator('.forecast-col').count(), 30);
  assert.equal(await forecast.locator('#forecast-total').textContent(), '16');
  await forecast.locator('[data-direction="reverse"]').click();
  assert.equal(await forecast.locator('#forecast-total').textContent(), '8');
  await page.click('[data-period="365"]');
  assert.equal(await page.locator('.heat-grid button').count(), 365);
  await page.focus('.heat-grid button[tabindex="0"]');
  await key('ArrowLeft');
  assert(await page.locator('.heat-grid button').nth(-8).evaluate(el => el === document.activeElement));
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));

  await page.click('[data-view="cards"]');
  await page.selectOption('#cards-mastery', 'learning');
  assert.equal(await page.locator('#cards-list li').count(), 2);
  assert.equal(await page.locator('[data-mastery="learning"]').count(), 2);
  await page.selectOption('#cards-mastery', 'all');
  await page.click('#add-card-btn');
  await page.fill('#term-input', 'Autumn');
  await page.fill('#translation-input', 'jesień');
  await page.fill('#notes-input', 'season');
  await page.click('#card-save-btn');
  await page.waitForSelector('#card-dialog', { state: 'hidden' });
  await page.fill('#search-input', 'jesień');
  const results = page.locator('#cards-list li');
  assert.equal(await results.count(), 1);
  await results.locator('[data-action="edit"]').click();
  await page.fill('#term-input', 'Fall');
  await page.click('#card-save-btn');
  await page.waitForSelector('#card-dialog', { state: 'hidden' });
  assert.equal(await results.locator('.card-term').textContent(), 'Fall');
  await results.locator('[data-action="delete"]').click();
  await page.click('#confirm-delete-btn');
  await page.waitForSelector('#confirm-dialog', { state: 'hidden' });
  assert.equal(await results.count(), 0);

  await page.click('[data-view="settings"]');
  const active = await page.textContent('#set-dbpath');
  await page.fill('#dbpath-input', active + '.next');
  await page.click('#path-save-btn');
  await page.waitForFunction(path => document.querySelector('#set-nextpath').textContent === path, active + '.next');
  assert.equal(await page.textContent('#set-dbpath'), active);
  assert.deepEqual(errors, []);
}

async function decks(browser, url) {
  const page = await browser.newPage({ viewport: { width: 375, height: 740 } });
  page.setDefaultTimeout(5000);
  const tab = name => page.click('[data-view="' + name + '"]');
  await require('./signin.cjs')(page, url);
  await tab('cards');
  await page.click('#new-deck-btn');
  await page.fill('#deck-title-input', 'Chemistry');
  await page.fill('#deck-key-lang-input', 'en-US');
  await page.fill('#deck-value-lang-input', 'pl-PL');
  await page.fill('#deck-description-input', 'Element to symbol');
  await page.click('#deck-save-btn');
  await page.getByText('Element to symbol', { exact: true }).waitFor();
  await page.click('#edit-deck-btn');
  await page.fill('#deck-title-input', 'Elements');
  await page.click('#deck-save-btn');
  await page.waitForFunction(() => document.querySelector('#deck-select').selectedOptions[0].textContent.includes('Elements'));
  assert.equal(await page.locator('#cards-list .card-term').count(), 0);
  await page.click('#add-card-btn');
  await page.fill('#term-input', 'Silver');
  await page.fill('#translation-input', 'Ag');
  await page.click('#card-save-btn');
  await page.locator('#cards-list .card-term').filter({ hasText: 'Silver' }).waitFor();
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await page.addInitScript(() => {
    window.previews = [];
    window.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
    Object.defineProperty(window, 'speechSynthesis', { value: {
      cancel() {},
      getVoices: () => [
        { name: 'Alex', lang: 'en-US', voiceURI: 'alex' },
        { name: 'Ewa', lang: 'pl-PL', voiceURI: 'ewa' },
      ],
      speak: u => { window.previews.push([u.text, u.voice?.name]); queueMicrotask(() => u.onend()); },
    } });
  });
  await page.reload();
  await page.waitForSelector('#card-term:not(:empty)');
  assert.equal(await page.textContent('#card-term'), 'Silver');
  await page.click('#study-options-btn');
  const keyVoice = page.getByLabel('Key voice (en-US)');
  const valueVoice = page.getByLabel('Value voice (pl-PL)');
  await keyVoice.selectOption('alex');
  await valueVoice.selectOption('ewa');
  assert.deepEqual(await page.evaluate(() => window.previews), [['Silver', 'Alex'], ['Ewa', 'Ewa']]);
  await page.keyboard.press('Escape');
  await page.selectOption('#study-direction', 'reverse');
  await page.reload();
  await page.waitForSelector('#card-term:not(:empty)');
  assert.equal(await page.textContent('#card-term'), 'Ag');
  await page.click('#study-options-btn');
  assert.equal(await keyVoice.inputValue(), 'alex');
  assert.equal(await valueVoice.inputValue(), 'ewa');
  await page.check('#learning-steps');
  await page.click('#study-options button.btn-primary');
  await tab('stats');
  await page.getByText('No activity yet', { exact: true }).waitFor();
  await tab('study');
  await page.selectOption('#daily-goal-select', '100');
  const before = Number(await page.getAttribute('#daily-goal-track', 'aria-valuenow'));
  await page.selectOption('#study-direction', 'mixed');
  await page.selectOption('#study-mode', 'listen');
  const spoken = () => page.evaluate(() => window.previews.at(-1));
  assert.deepEqual(await spoken(), ['Silver', 'Alex']);
  assert.doesNotMatch(await page.innerText('#card-scene'), /Silver|\bAg\b/);
  assert.doesNotMatch(await page.getAttribute('#flashcard', 'aria-label'), /Silver|\bAg\b/);
  await page.click('.speak-btn');
  assert.deepEqual(await spoken(), ['Silver', 'Alex']);
  await page.fill('#answer-input', 'Ag');
  await page.click('#answer-check-btn');
  assert.equal(await page.getAttribute('#answer-feedback', 'data-result'), 'correct');
  await page.click('[data-rating="3"]');
  await page.waitForSelector('#answer-input');
  assert.deepEqual(await spoken(), ['Ag', 'Ewa']);
  await page.fill('#answer-input', 'Silver');
  await page.click('#answer-check-btn');
  assert.equal(await page.getAttribute('#answer-feedback', 'data-result'), 'correct');
  await page.click('[data-rating="2"]');
  await page.waitForSelector('#learning-note');
  await page.click('#study-options-btn');
  await page.selectOption('#new-card-limit', '0');
  await page.keyboard.press('Escape');
  await page.waitForSelector('#learning-note');
  assert.deepEqual(await spoken(), ['Ag', 'Ewa']);
  await page.fill('#answer-input', 'Silver');
  await page.click('#answer-check-btn');
  await page.click('[data-rating="3"]');
  await page.waitForSelector('#study-summary');
  assert.equal(await page.textContent('#sum-2'), '1');
  assert.equal(await page.textContent('#sum-3'), '1');
  assert.equal(Number(await page.getAttribute('#daily-goal-track', 'aria-valuenow')), before + 2);
  await page.reload();
  await page.waitForSelector('#study-empty');
  assert.equal(await page.inputValue('#daily-goal-select'), '100');
  assert.equal(await page.inputValue('#study-direction'), 'mixed');
  assert.equal(await page.inputValue('#study-mode'), 'listen');
  await page.selectOption('#study-mode', 'hands-free');
  await page.locator('#hf-recall-input').press('Home');
  await page.click('#hf-play-btn');
  assert.deepEqual(await spoken(), ['Silver', 'Alex']);
  await page.click('#hf-pause-btn');
  await page.click('#hf-resume-btn');
  await page.waitForSelector('#hf-restart-btn');
  assert.deepEqual(await page.evaluate(() => window.previews), [
    ['Silver', 'Alex'], ['Silver', 'Alex'], ['Ag', 'Ewa'],
  ]);
  assert.equal(Number(await page.getAttribute('#daily-goal-track', 'aria-valuenow')), before + 2);
  await tab('cards');
  await page.locator('[data-action="edit"]').click();
  await page.selectOption('#card-deck-select', '1');
  await page.click('#card-save-btn');
  await page.waitForSelector('#card-dialog', { state: 'hidden' });
  assert.equal(await page.locator('#cards-list .card-term').count(), 0);
  await page.selectOption('#deck-select', '1');
  const moved = page.locator('#cards-list li').filter({ hasText: 'Silver' });
  await moved.locator('[data-action="delete"]').click();
  await page.click('#confirm-delete-btn');
  await moved.waitFor({ state: 'detached' });
  await tab('study');
  const deck = await (await page.request.get(url + '/api/cards')).json();
  const active = deck.filter(c => c.deckId === 1 && !c.suspended && !(c.buriedUntil > Date.now() / 1000));
  await page.evaluate(() => { window.previews = []; });
  await page.click('#hf-play-btn');
  await page.waitForFunction(() => window.previews.length >= 3);
  await page.click('#hf-pause-btn');
  assert.deepEqual(await page.evaluate(() => window.previews.slice(0, 3).map(p => p[0])),
    [active[0].term, active[0].translation, active[1].translation]);
  await page.close();
}

async function practice(browser, url) {
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const key = value => page.keyboard.press(value);
  const summary = page.locator('#study-summary');
  const ratings = page.locator('#rating-row');
  const posted = path => page.waitForResponse(response =>
    response.request().method() === 'POST' && response.url().endsWith(path) && response.ok());

  await require('./signin.cjs')(page, url);
  await page.waitForSelector('#card-term:not(:empty)');
  await page.selectOption('#study-mode', 'reveal');
  await page.focus('#flashcard');
  while (await summary.isHidden()) {
    await key('Space');
    await ratings.waitFor({ state: 'visible' });
    const reviewed = posted('/review');
    await key('3');
    await reviewed;
    await ratings.waitFor({ state: 'hidden' });
  }

  const before = await (await page.request.get(url + '/api/cards')).json();
  await page.click('[data-practice="random"]');
  await page.waitForSelector('#flashcard', { state: 'visible' });
  await key('Space');
  await ratings.waitFor({ state: 'visible' });
  const practiced = posted('/practice');
  await key('3');
  const event = await (await practiced).json();
  assert.equal(event.practice, 'random');
  await page.click('#stop-practice');

  await page.click('[data-practice="endless"]');
  await page.waitForSelector('#flashcard', { state: 'visible' });
  await page.click('#stop-practice');

  const after = await (await page.request.get(url + '/api/cards')).json();
  assert.deepEqual(after, before);
  const events = await (await page.request.get(url + '/api/stats')).json();
  const bonus = events.filter(entry => 'practice' in entry);
  assert.equal(bonus.length, 1);
  assert.deepEqual(bonus[0], event);

  const stats = page.waitForResponse(response =>
    response.request().method() === 'GET' && response.url().endsWith('/api/stats') && response.ok());
  await page.click('[data-view="stats"]');
  await stats;
  await page.click('[data-source="practice"]');
  await page.waitForFunction(() => document.querySelector('#stat-reviews')?.textContent === '1');
  const word = page.locator('.word-table .word-stats');
  await word.waitFor({ state: 'visible' });
  // Focus before Chromium dispatches the scroll that brought the word into view.
  await word.evaluate(async el => {
    el.scrollIntoView({ block: 'center', behavior: 'instant' });
    el.focus();
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  });
  const pop = page.locator('.word-stats-pop');
  await pop.waitFor({ state: 'visible' });
  assert.equal(await pop.locator('.ws-section').count(), 2);
  assert.equal(await pop.locator('.ws-section').last().locator('.ws-pct').nth(2).textContent(), '100.00%');
  await key('Escape');
  await pop.waitFor({ state: 'hidden' });
  await word.blur();
  await word.focus();
  await pop.waitFor({ state: 'visible' });
  await page.evaluate(() => window.scrollTo(0, 0));
  await pop.waitFor({ state: 'hidden' });
  assert.deepEqual(errors, []);
}

async function practiceMenu(browser, url) {
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const post = async (path, data) => (await page.request.post(url + '/api/' + path, { data })).json();
  const dueIs = text => page.waitForFunction(t => document.querySelector('#practice-next-due')?.textContent === t, text);
  const aheadIs = count => page.waitForFunction(n => document.querySelector('[data-practice="ahead"] .practice-count')?.textContent === n, count);
  const ahead = page.locator('[data-practice="ahead"]');

  await require('./signin.cjs')(page, url);
  const deck = await post('decks', { title: 'Menu regression' });
  const comet = await post('cards', { term: 'Comet', translation: 'Kometa', deckId: deck.id });
  const nebula = await post('cards', { term: 'Nebula', translation: 'Mgławica', deckId: deck.id });
  // Two Goods push the forward side 8 days out (beyond Ahead); a first reverse
  // Hard lands 1 day out. Suspending Nebula leaves Comet as the only active card.
  await post(`cards/${comet.id}/review`, { rating: 3 });
  await post(`cards/${comet.id}/review`, { rating: 3 });
  await post(`cards/${comet.id}/review`, { rating: 2, reverse: true });
  await post(`cards/${nebula.id}/suspend`, { suspended: true });

  await page.reload();
  await page.selectOption('#deck-select', String(deck.id));
  await page.waitForSelector('#study-empty');
  await dueIs('in 8d');
  await aheadIs('0');
  assert(await ahead.isDisabled());
  assert(await page.locator('[data-practice="endless"]').isEnabled());

  await page.selectOption('#study-direction', 'reverse');
  await dueIs('in 1d');
  await aheadIs('1');
  await ahead.click();
  await page.waitForSelector('#flashcard', { state: 'visible' });
  assert.equal(await page.textContent('#card-term'), 'Kometa');
  // Resuming an unrelated card must not extend an in-progress Ahead session.
  await page.click('[data-view="cards"]');
  await page.click('[aria-label="Unsuspend Nebula"]');
  await page.waitForSelector('[aria-label="Suspend Nebula"]');
  await page.click('[data-view="study"]');
  assert.match(await page.textContent('#progress-count'), /1 of 1$/);
  await page.click('[data-view="cards"]');
  await page.click('[aria-label="Suspend Nebula"]');
  await page.waitForSelector('[aria-label="Unsuspend Nebula"]');
  await page.click('[data-view="study"]');
  await page.click('#stop-practice');
  await page.waitForSelector('#study-empty');

  await page.selectOption('#study-direction', 'mixed');
  await dueIs('in 1d');
  await aheadIs('0');

  await post(`cards/${comet.id}/suspend`, { suspended: true });
  await page.reload();
  await page.waitForSelector('#study-empty');
  await dueIs('—');
  assert(await page.locator('[data-practice="endless"]').isDisabled());
  assert(await page.locator('#practice-all-btn').isDisabled());
  for (const card of [comet, nebula]) {
    assert((await page.request.delete(`${url}/api/cards/${card.id}`)).ok());
  }
  assert.deepEqual(errors, []);
  await page.close();
}

(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
  try {
    await require('./accounts.cjs')(browser, process.argv[2]);
    await study(browser, process.argv[2], Number(process.argv[3]));
    await require('./ai.cjs')(browser, process.argv[2]);
    await practice(browser, process.argv[2]);
    await decks(browser, process.argv[2]);
    await practiceMenu(browser, process.argv[2]);
    console.log('Study browser checks passed');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});

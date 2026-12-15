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

  await page.goto(url);
  await page.waitForSelector('#card-term:not(:empty)');
  assert.equal(await term.textContent(), 'Serendipity');
  await key('Space');
  assert.equal(await page.textContent('#card-translation'), 'Szczęśliwy traf');
  await select('direction', 'pl-en');
  assert.equal(await term.textContent(), 'Szczęśliwy traf');
  await key('Space');
  assert(await ratings.isVisible());
  assert.equal(await page.textContent('#card-translation'), 'Serendipity');

  await select('mode', 'write');
  await page.click('#flashcard', { force: true });
  assert(await ratings.isHidden());
  await input.fill('xyz 123');
  await key('Enter');
  assert.equal(await result(), 'incorrect');
  await select('direction', 'en-pl');
  assert.equal(await input.inputValue(), '');
  await input.fill('  SZCZĘŚLIWY    traf  '.normalize('NFD'));
  await key('Enter');
  assert.equal(await result(), 'correct');
  const cards = await (await page.request.get(url + '/api/cards')).json();
  assert.equal(cards[0].reviews, 0);
  await key('3');
  await input.waitFor();
  assert.equal(await term.textContent(), 'Resilience');

  await select('direction', 'pl-en');
  await page.setViewportSize({ width: 375, height: 740 });
  await page.reload();
  await input.waitFor();
  assert.equal(await term.textContent(), 'Odporność');
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await input.fill('Resilience');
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
  for (const event of events) {
    assert.deepEqual(Object.keys(event).sort(), ['at', 'cardId', 'rating']);
    assert(Number.isInteger(event.at));
    assert(Number.isInteger(event.rating) && event.rating >= 1 && event.rating <= 4);
  }
  for (let i = 1; i < events.length; i += 1) assert(events[i - 1].at <= events[i].at);
  const collection = await (await page.request.get(url + '/api/cards')).json();
  const idOf = term => collection.find(card => card.term === term).id;
  assert.deepEqual(events.map(({ cardId, rating }) => ({ cardId, rating })), [
    { cardId: moonId, rating: 3 },
    { cardId: moonId, rating: 1 },
    { cardId: idOf('Serendipity'), rating: 3 },
    { cardId: idOf('Resilience'), rating: 1 },
  ]);
  await page.waitForSelector('[data-view="stats"][aria-current="page"]');
  await page.waitForSelector('#stat-reviews', { state: 'visible' });
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  assert.equal(await page.textContent('#stat-reviews'), '4');
  assert.equal(await page.textContent('#stat-recall'), '50%');
  assert.equal(await page.textContent('#stat-unique'), '3');

  await page.click('[data-view="cards"]');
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

(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
  try {
    await study(browser, process.argv[2], Number(process.argv[3]));
    console.log('Study browser checks passed');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});

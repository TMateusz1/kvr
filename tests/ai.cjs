// Runs between study and practice in the disposable browser smoke database.
const assert = require('node:assert/strict');
const http = require('node:http');
const { once } = require('node:events');

module.exports = async function ai(browser, url) {
  const calls = [];
  const replies = ['Think of the city near the Andes.', 'A short mistake summary.',
    '[{"term":"Gold","translation":"Au"}]'];
  let pending;
  const provider = http.createServer(async (req, res) => {
    let raw = '';
    for await (const chunk of req) raw += chunk;
    if (pending) {
      pending(res);
      return;
    }
    const content = replies[calls.length];
    calls.push({ path: req.url, auth: req.headers.authorization, ...JSON.parse(raw) });
    res.end(JSON.stringify({ choices: [{ message: { content } }] }));
  });
  await new Promise(resolve => provider.listen(0, '127.0.0.1', resolve));
  const page = await browser.newPage({ viewport: { width: 375, height: 740 } });
  page.setDefaultTimeout(5000);
  const tab = name => page.click('[data-view="' + name + '"]');
  const save = async () => {
    const response = page.waitForResponse(r => r.url().endsWith('/api/settings/ai'));
    await page.click('#ai-save');
    assert((await response).ok());
    await page.waitForSelector('#ai-save:enabled');
  };
  try {
    await require('./signin.cjs')(page, url);
    await page.waitForSelector('#flashcard');
    assert.equal(await page.locator('.ai-badge').count(), 0);
    await tab('settings');
    await page.check('#ai-enabled');
    await page.fill('#ai-key', 'previous-provider-key');
    await page.fill('#ai-url', 'http://127.0.0.1:' + provider.address().port + '/v1');
    assert.equal(await page.inputValue('#ai-key'), '');
    await page.fill('#ai-model', 'test-model');
    await page.fill('#ai-key', 'smoke-key');
    await save();
    await page.reload();
    await page.waitForSelector('#ai-hint');
    assert.equal(calls.length, 0);
    // Changing study mode should cancel an in-flight hint, including at the provider.
    let attempts = 0;
    pending = () => { attempts++; };
    const started = once(provider, 'request', { signal: AbortSignal.timeout(5000) });
    await page.locator('#ai-hint').evaluate(button => { button.click(); button.click(); });
    const [, response] = await started;
    const cancelled = once(response, 'close', { signal: AbortSignal.timeout(5000) });
    assert(await page.isDisabled('#ai-hint'));
    await page.selectOption('#study-mode', 'write');
    await cancelled;
    assert.equal(attempts, 1);
    pending = res => res.writeHead(429).end();
    await page.click('#ai-hint');
    await page.getByText(/HTTP 429/).waitFor();
    assert(await page.isEnabled('#ai-hint'));
    pending = null;
    await page.click('#ai-hint');
    await page.getByText(replies[0]).waitFor();
    assert.equal(await page.getAttribute('#flashcard', 'aria-pressed'), 'false');
    await page.selectOption('#study-direction', 'reverse');
    await page.getByText(replies[0]).waitFor({ state: 'hidden' });
    await page.route('**/api/ai/explain', route => route.fulfill({ json: { text: 'Check the country.' } }));
    await page.fill('#answer-input', 'Incorrect country');
    await page.click('#answer-check-btn');
    const explanation = page.waitForRequest(req => req.url().endsWith('/api/ai/explain'));
    await page.click('#ai-explain');
    assert.equal((await explanation).postDataJSON().reverse, true);
    await page.getByText('Check the country.').waitFor();
    await tab('stats');
    await page.waitForSelector('#ai-summary');
    assert.equal(calls.length, 1);
    await page.click('#ai-summary');
    await page.getByText(replies[1]).waitFor();
    await tab('cards');
    await page.click('#new-deck-btn');
    await page.fill('#deck-title-input', 'Chemistry');
    await page.fill('#deck-description-input', 'Element to symbol');
    await page.click('#deck-save-btn');
    await page.getByText('Element to symbol', { exact: true }).waitFor();
    const deckId = Number(await page.inputValue('#deck-select'));
    await page.click('#ai-open-generator');
    await page.fill('#ai-count', '1');
    assert.equal(calls.length, 2);
    await page.click('#ai-generate');
    await page.locator('#cards-list .card-term').filter({ hasText: 'Gold' }).waitFor();
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const cards = await (await page.request.get(url + '/api/cards')).json();
    const added = cards.find(card => card.term === 'Gold');
    assert.equal(added.translation, 'Au');
    assert.equal(added.deckId, deckId);
    assert.equal(added.reviews, 0);
    assert((await page.request.delete(url + '/api/cards/' + added.id)).ok());
    await tab('settings');
    await page.uncheck('#ai-enabled');
    await save();
    await tab('study');
    assert.equal(await page.locator('.ai-badge').count(), 0);
    assert.equal(calls.length, 3);
    const mistakes = JSON.parse(calls[1].messages[1].content);
    assert.deepEqual(mistakes.cards.map(word => [word.term, word.again, word.hard]), [['Japan', 1, 0]]);
    assert.equal(mistakes.title, 'World capitals');
    assert.equal(JSON.parse(calls[0].messages[1].content).title, 'World capitals');
    assert.deepEqual(JSON.parse(calls[2].messages[1].content), {
      title: 'Chemistry', description: 'Element to symbol', focus: '',
    });
    for (const call of calls) {
      assert.equal(call.path, '/v1/chat/completions');
      assert.equal(call.model, 'test-model');
      assert.equal(call.auth, 'Bearer smoke-key');
    }
  } finally {
    await page.close();
    provider.close();
    provider.closeAllConnections();
  }
};

// Run from the repository root after mise run build. See docs/development.md.
const { spawn } = require('node:child_process');
const { once } = require('node:events');
const { mkdtempSync, mkdirSync, rmSync, copyFileSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join } = require('node:path');
const { DatabaseSync } = require('node:sqlite');
const { randomUUID } = require('node:crypto');
const { chromium } = require('playwright');
const seed = require('./demo-data.cjs');
const signIn = require('../tests/signin.cjs');

const today = new Date('2026-12-16T00:00:00Z');
const password = randomUUID();

async function withServer(root, run) {
  const child = spawn('./kvr', ['-addr', '127.0.0.1:0', '-db', join(root, 'demo.db')], {
    env: { XDG_CONFIG_HOME: join(root, 'config'), XDG_DATA_HOME: join(root, 'data'), KVR_ADMIN_PASSWORD: password },
    stdio: ['ignore', 'ignore', 'pipe'],
  });
  const closed = once(child, 'close');
  try {
    const url = await new Promise((resolve, reject) => {
      let log = '';
      child.stderr.on('data', chunk => {
        log = (log + chunk).slice(-4096);
        const match = log.match(/KVR at (http:\/\/127\.0\.0\.1:\d+)\s/);
        if (match) resolve(match[1]);
      });
      closed.then(() => reject(new Error(log || 'KVR failed to start')), reject);
    });
    await run(url);
  } finally {
    child.kill('SIGTERM');
    await closed;
  }
}

async function capture(page, url, root) {
  const names = [];
  page.setDefaultTimeout(10000);
  await page.clock.setFixedTime(new Date(today.getTime() + 18 * 3600000));
  // Headless Chromium has no installed voices. Complete each utterance silently.
  await page.addInitScript(() => {
    Object.defineProperty(window, 'speechSynthesis', { value: {
      cancel() {}, getVoices: () => [], speak: u => queueMicrotask(() => u.onend?.()),
    } });
  });
  const tab = name => page.click(`[data-view="${name}"]`);
  const mode = value => page.selectOption('#study-mode', value);
  async function shot(name, end, start) {
    await page.mouse.move(0, 0);
    await page.evaluate(() => { document.activeElement?.blur(); window.scrollTo(0, 0); });
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const first = start ? await page.locator(start).boundingBox() : null;
    const last = await page.locator(end).boundingBox();
    const y = first ? Math.max(0, Math.floor(first.y) - 14) : 0;
    const height = Math.ceil(last.y + last.height) + (name === 'cards' ? 8 : 12) - y;
    const width = page.viewportSize().width;
    await page.screenshot({ path: join(root, name + '.png'), animations: 'disabled',
      fullPage: true, clip: { x: 0, y, width, height } });
    names.push(name);
  }

  await signIn(page, url, 'admin', password);
  await page.getByText('12 / 20 today', { exact: true }).waitFor();
  await page.click('#flip-btn');
  await shot('study', '#rating-row');
  await mode('write');
  await page.fill('#answer-input', 'dworzec kolejow');
  await page.click('#answer-check-btn');
  await page.locator('#answer-feedback[data-result="almost"]').waitFor();
  await shot('write', '#rating-row', '.study-controls');
  await page.selectOption('#study-direction', 'reverse');
  await page.waitForSelector('#answer-input');
  await page.fill('#answer-input', 'platform');
  await page.click('#answer-check-btn');
  await page.click('#notebook-toggle');
  await page.locator('#notebook-dialog li').nth(1).waitFor();
  await page.locator('#notebook-dialog').screenshot({ path: join(root, 'notebook.png'), animations: 'disabled' });
  names.push('notebook');
  await page.keyboard.press('Escape');
  await page.selectOption('#study-direction', 'forward');
  await mode('hands-free');
  await page.click('#hf-play-btn');
  await page.getByText(/Recall the answer/).waitFor();
  await shot('hands-free', '.hf-recall', '.study-controls');

  await page.click('#hf-pause-btn');
  await tab('cards');
  await shot('cards', '#cards-list li:nth-child(4)');
  await tab('stats');
  await page.click('[data-period="365"]');
  await page.waitForSelector('.heatmap');
  await shot('activity', '.panel:has(.heatmap)');
  await shot('forecast', '.panel:has(#deck-interval)', '.stats-section');

  await tab('study');
  await mode('listen');
  await page.setViewportSize({ width: 390, height: 900 });
  await page.fill('#answer-input', 'dworzec kolejowy');
  await shot('mobile', '#notebook-toggle');
  mkdirSync('docs/screenshots', { recursive: true });
  for (const name of names) copyFileSync(join(root, name + '.png'), 'docs/screenshots/' + name + '.png');
}

async function main() {
  const root = mkdtempSync(join(tmpdir(), 'kvr-screens-'));
  try {
    // Migrate first, then seed only while KVR is stopped.
    await withServer(root, () => {});
    const db = new DatabaseSync(join(root, 'demo.db'));
    try { seed(db, today); } finally { db.close(); }
    await withServer(root, async url => {
      const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
      try {
        const page = await browser.newPage({ viewport: { width: 1060, height: 1080 },
          timezoneId: 'UTC', locale: 'en-US', reducedMotion: 'reduce' });
        await capture(page, url, root);
      } finally { await browser.close(); }
    });
  } finally { rmSync(root, { recursive: true, force: true }); }
}

main().catch(error => { console.error(error); process.exitCode = 1; });

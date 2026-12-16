import test from 'node:test';
import assert from 'node:assert/strict';
import { ttsSupported, speak, stopSpeaking, COMMON_LANGS } from '../web/src/tts.js';

const flush = () => new Promise((resolve) => setImmediate(resolve));
const EWA = { name: 'Ewa (Premium)', lang: 'pl-PL', voiceURI: 'urn:moz-tts:osx:ewa' };

function mockSynth(t, voices = []) {
  const synth = {
    voices,
    spoken: [],
    cancels: 0,
    listeners: new Set(),
    getVoices() { return this.voices; },
    cancel() { this.cancels += 1; },
    speak(u) { this.spoken.push(u); },
    addEventListener(type, fn) { if (type === 'voiceschanged') this.listeners.add(fn); },
    removeEventListener(type, fn) { this.listeners.delete(fn); },
    emitVoicesChanged() { for (const fn of [...this.listeners]) fn(); },
  };
  globalThis.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
  globalThis.window = { speechSynthesis: synth };
  t.after(() => {
    stopSpeaking();
    delete globalThis.window;
    delete globalThis.SpeechSynthesisUtterance;
  });
  return synth;
}

function mockEwaAudio(t) {
  const instances = [];
  globalThis.window.Audio = class {
    constructor(url) { this.url = url; this.paused = false; instances.push(this); }
    play() { return Promise.resolve(); }
    pause() { this.paused = true; }
  };
  return instances;
}

test('speak resolves false when unsupported or text is blank', async (t) => {
  assert.equal(await speak('hello'), false);
  const synth = mockSynth(t, [{ lang: 'en-US' }]);
  assert.equal(await speak('   ', 'en-US'), false);
  assert.equal(synth.spoken.length, 0);
  assert.equal(synth.cancels, 0);
});

test('speak resolves true on end and false on error', async (t) => {
  const synth = mockSynth(t, [{ lang: 'en-US' }]);
  const ended = speak('hello', 'en-US');
  assert.equal(synth.spoken.length, 1);
  synth.spoken[0].onend();
  assert.equal(await ended, true);
  const failed = speak('hello', 'en-US');
  synth.spoken[1].onerror();
  assert.equal(await failed, false);
});

test('a newer speak settles the replaced one false', async (t) => {
  const synth = mockSynth(t, [{ lang: 'en-US' }]);
  const first = speak('one', 'en-US');
  const second = speak('two', 'en-US');
  assert.equal(await first, false);
  assert.equal(synth.spoken.length, 2);
  synth.spoken[1].onend();
  assert.equal(await second, true);
});

test('stopSpeaking settles pending speech false without waiting for events', async (t) => {
  const synth = mockSynth(t, [{ lang: 'en-US' }]);
  const pending = speak('hello', 'en-US');
  stopSpeaking();
  assert.equal(await pending, false);
  assert.ok(synth.cancels >= 1);
});

test('empty voice list waits for voiceschanged before speaking', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const voices = [];
  const synth = mockSynth(t, voices);
  const pending = speak('hello', 'pl-PL');
  assert.equal(synth.spoken.length, 0);
  voices.push({ lang: 'pl-PL' });
  synth.emitVoicesChanged();
  assert.equal(synth.spoken.length, 1);
  assert.equal(synth.listeners.size, 0);
  synth.spoken[0].onend();
  assert.equal(await pending, true);
});

test('voice wait starts after the 250ms timeout', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const synth = mockSynth(t, []);
  const pending = speak('hello', 'pl-PL');
  assert.equal(synth.spoken.length, 0);
  t.mock.timers.tick(250);
  assert.equal(synth.spoken.length, 1);
  synth.spoken[0].onend();
  assert.equal(await pending, true);
});

test('stop during the voice wait settles false and never speaks', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const synth = mockSynth(t, []);
  const pending = speak('hello', 'pl-PL');
  stopSpeaking();
  assert.equal(await pending, false);
  synth.emitVoicesChanged();
  t.mock.timers.tick(250);
  assert.equal(synth.spoken.length, 0);
});

test('Ewa WAV resolves true when the audio ends', async (t) => {
  const synth = mockSynth(t, [EWA]);
  const audios = mockEwaAudio(t);
  window.fetch = async () => ({ ok: true, blob: async () => new Blob(['wav']) });
  const pending = speak('Dzień dobry', 'pl-PL');
  await flush();
  assert.equal(audios.length, 1);
  assert.equal(synth.spoken.length, 0);
  audios[0].onended();
  assert.equal(await pending, true);
});

test('Ewa fetch failure falls back to live speech and resolves on its end', async (t) => {
  const synth = mockSynth(t, [EWA]);
  mockEwaAudio(t);
  window.fetch = async () => ({ ok: false });
  const pending = speak('Dzień dobry', 'pl-PL');
  await flush();
  assert.equal(synth.spoken.length, 1);
  assert.equal(synth.spoken[0].text, 'Dzień dobry');
  synth.spoken[0].onend();
  assert.equal(await pending, true);
});

test('Ewa audio error falls back; a fallback error resolves false', async (t) => {
  const synth = mockSynth(t, [EWA]);
  const audios = mockEwaAudio(t);
  window.fetch = async () => ({ ok: true, blob: async () => new Blob(['wav']) });
  const pending = speak('Dzień dobry', 'pl-PL');
  await flush();
  audios[0].onerror();
  assert.equal(audios[0].paused, true);
  assert.equal(synth.spoken.length, 1);
  synth.spoken[0].onerror();
  assert.equal(await pending, false);
});

test('stop during Ewa playback settles false, pauses and blocks fallback', async (t) => {
  const synth = mockSynth(t, [EWA]);
  const audios = mockEwaAudio(t);
  window.fetch = async () => ({ ok: true, blob: async () => new Blob(['wav']) });
  const pending = speak('Dzień dobry', 'pl-PL');
  await flush();
  stopSpeaking();
  assert.equal(await pending, false);
  assert.equal(audios[0].paused, true);
  assert.equal(synth.spoken.length, 0);
});

test('stop during the Ewa fetch settles false before any audio is created', async (t) => {
  mockSynth(t, [EWA]);
  const audios = mockEwaAudio(t);
  let resolveFetch;
  window.fetch = () => new Promise((resolve) => { resolveFetch = resolve; });
  const pending = speak('Dzień dobry', 'pl-PL');
  stopSpeaking();
  assert.equal(await pending, false);
  resolveFetch({ ok: true, blob: async () => new Blob(['wav']) });
  await flush();
  assert.equal(audios.length, 0);
});

test('tts is unsupported without window', async () => {
  assert.equal(ttsSupported(), false);
  assert.equal(await speak('hello'), false);
  stopSpeaking();
});

test('tts cancels first, trims text and picks an exact or primary-subtag voice', async (t) => {
  const calls = [];
  const voices = [{ lang: 'en-US' }, { lang: 'ja-JP' }, { lang: 'pl-PL' }];
  globalThis.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
  globalThis.window = {
    AudioContext: t.mock.fn(),
    speechSynthesis: {
      cancel: () => calls.push(['cancel']),
      getVoices: () => voices,
      speak: (u) => calls.push(['speak', u]),
    },
  };
  try {
    assert.equal(ttsSupported(), true);
    assert.equal(await speak('   '), false);
    const first = speak('  hello  ', 'JA-jp');
    assert.equal(calls[0][0], 'cancel');
    assert.equal(calls[1][1].text, 'hello');
    assert.equal(calls[1][1].lang, 'JA-jp');
    assert.equal(calls[1][1].voice, voices[1]);
    calls[1][1].onend?.();
    assert.equal(await first, true);
    assert.equal(window.AudioContext.mock.callCount(), 0, 'speech should not open a second audio stream');
    const second = speak('hi', 'pl');
    assert.equal(calls[3][1].voice, voices[2]);
    stopSpeaking();
    assert.equal(await second, false);
    assert.equal(calls[4][0], 'cancel');
    assert.equal(COMMON_LANGS.length, 16);
    assert.ok(COMMON_LANGS.every((l) => l.code && l.label));
  } finally {
    delete globalThis.window;
    delete globalThis.SpeechSynthesisUtterance;
  }
});
test('Firefox Ewa Premium plays local audio and stops it on card change', async (t) => {
  const voice = { name: 'Ewa (Premium)', lang: 'pl-PL', voiceURI: 'urn:moz-tts:osx:ewa' };
  const speakNative = t.mock.fn();
  const play = t.mock.fn(async () => {});
  const pause = t.mock.fn();
  globalThis.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
  globalThis.window = {
    speechSynthesis: { cancel() {}, getVoices: () => [voice], speak: speakNative },
    Audio: class { play = play; pause = pause; },
    fetch: t.mock.fn(async () => ({ ok: true, blob: async () => new Blob(['sample'], { type: 'audio/wav' }) })),
  };
  t.after(() => {
    stopSpeaking();
    delete globalThis.window;
    delete globalThis.SpeechSynthesisUtterance;
  });
  speak('Dzień dobry', 'pl-PL');
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(play.mock.callCount(), 1);
  assert.equal(speakNative.mock.callCount(), 0);
  stopSpeaking();
  assert.equal(pause.mock.callCount(), 1);

  speak('Old card', 'pl-PL');
  stopSpeaking();
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(play.mock.callCount(), 1);
  window.fetch = async () => new Response(null, { status: 503 });
  speak('Fallback', 'pl-PL');
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(speakNative.mock.callCount(), 1);
  assert.equal(speakNative.mock.calls[0].arguments[0].text, 'Fallback');
});
